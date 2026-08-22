package probe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HTTP struct {
	Client *http.Client
}

func init() { Register(&HTTP{}) }

func (h *HTTP) ID() string {
	return "http"
}

func (h *HTTP) Check(ctx context.Context, target string, timeout time.Duration) (Vars, error) {
	client := h.Client
	if client == nil {
		client = &http.Client{}
	}
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("User-Agent", "probekeeper/0.1 (+https://github.com/limjonathan/probekeeper)")
	ctxTimeout, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	resp, err := client.Do(req.WithContext(ctxTimeout))
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
	}()
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("reading body: %w", err)
	}
	latency := time.Since(start).Milliseconds()
	return Vars{
		"STATUS":        resp.StatusCode,
		"RESPONSE_TIME": latency,
		"BODY":          string(bodyBytes),
	}, nil
}

const maxBodyBytes = 512 * 1024
