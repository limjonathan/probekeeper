package probe

import (
	"context"
	"fmt"
	"net"
	"time"
)

type TCP struct{}

func init() { Register(&TCP{}) }

func (t *TCP) ID() string {
	return "tcp"
}

func (t *TCP) Check(ctx context.Context, target string, timeout time.Duration) (Vars, error) {
	start := time.Now()
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", target)
	if err != nil {
		return nil, fmt.Errorf("dial failed: %w", err)
	}
	defer func() { _ = conn.Close() }()
	latency := time.Since(start).Milliseconds()
	return Vars{
		"CONNECTED":     true,
		"RESPONSE_TIME": latency,
	}, nil
}
