package probe

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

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

func coerceVar(key string, v any) any {
	f, ok := v.(float64)
	if !ok {
		return v
	}
	switch key {
	case "STATUS":
		return int(f)
	case "RESPONSE_TIME":
		return int64(f)
	default:
		if f == float64(int64(f)) {
			return int64(f)
		}
		return f
	}
}

func (e *External) ID() string { return e.id }

func (e *External) Check(ctx context.Context, target string, timeout time.Duration) (Vars, error) {
	res, err := plugin.RunProbe(ctx, e.path, plugin.ProbeSpec{
		Target:    target,
		TimeoutMS: timeout.Milliseconds(),
	})
	if err != nil {
		return nil, err
	}
	vars := Vars{}
	for k, v := range res.Vars {
		vars[k] = coerceVar(k, v)
	}
	if !res.OK {
		msg := res.Error
		if msg == "" {
			msg = "check failed"
		}
		return vars, errors.New(msg)
	}
	return vars, nil
}
