package alert

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
)

type Severity string

const (
	SeverityDown      Severity = "down"
	SeverityRecovered Severity = "recovered"
	SeverityInfo      Severity = "info"
)

type Payload struct {
	Service  string
	Title    string
	Body     string
	Severity Severity
	At       time.Time
}

type Sender interface {
	ID() string
	NeedsURL() bool
	Send(ctx context.Context, webhookURL string, p Payload) error
}

var registry = map[string]Sender{}

func Register(s Sender) {
	if s == nil || s.ID() == "" {
		return
	}
	registry[s.ID()] = s
}

func Get(id string) (Sender, error) {
	s, ok := registry[id]
	if !ok {
		return nil, fmt.Errorf("unknown alert channel %q (known: %s)", id, IDs())
	}
	return s, nil
}

func IDs() []string {
	out := make([]string, 0, len(registry))
	for id := range registry {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func WebhookURLEnv(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("webhook_env is required")
	}
	url, ok := lookupEnv(name)
	if !ok || url == "" {
		return "", fmt.Errorf("environment variable %s is not set", name)
	}
	return url, nil
}

func Send(ctx context.Context, cfg config.Alert, p Payload) error {
	sender, err := Get(cfg.Type)
	if err != nil {
		return err
	}
	url := ""
	if sender.NeedsURL() {
		url, err = WebhookURLEnv(cfg.WebhookEnv)
		if err != nil {
			return fmt.Errorf("alert %q: %w", cfg.ID, err)
		}
	}
	if err := sender.Send(ctx, url, p); err != nil {
		return fmt.Errorf("alert %q (%s): %w", cfg.ID, cfg.Type, err)
	}
	return nil
}
