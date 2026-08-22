package alert

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/limjonathan/probekeeper/pkg/plugin"
)

type External struct {
	id   string
	path string
}

func RegisterExternal(id, path string) error {
	if id == "" {
		return errors.New("plugin id is required")
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("plugin %q: %w", id, err)
	}
	Register(&External{id: id, path: path})
	return nil
}

func (e *External) ID() string { return e.id }

func (e *External) Send(ctx context.Context, _ string, p Payload) error {
	return plugin.SendAlert(ctx, e.path, plugin.AlertPayload{
		Service:  p.Service,
		Title:    p.Title,
		Body:     p.Body,
		Severity: string(p.Severity),
	})
}

func (e *External) NeedsURL() bool { return false }
