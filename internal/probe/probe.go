package probe

import (
	"context"
	"fmt"
	"sort"
	"time"
)

type Vars map[string]any

type Probe interface {
	ID() string
	Check(ctx context.Context, target string, timeout time.Duration) (Vars, error)
}

type registryType map[string]Probe

var registry = registryType{}

func Register(p Probe) {
	if p == nil || p.ID() == "" {
		return
	}
	registry[p.ID()] = p
}

func Get(id string) (Probe, error) {
	p, ok := registry[id]
	if !ok {
		return nil, fmt.Errorf("unknown probe type %q (known: %s)", id, IDs())
	}
	return p, nil
}

func IDs() []string {
	out := make([]string, 0, len(registry))
	for id := range registry {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func WithRetries(ctx context.Context, attempts int, fn func() (Vars, error)) (Vars, error) {
	var lastErr error
	for i := 0; i <= attempts; i++ {
		if err := ctx.Err(); err != nil {
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, err
		}
		vars, err := fn()
		if err == nil {
			return vars, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("all %d attempts failed: %w", attempts+1, lastErr)
}
