package config

import (
	"bytes"
	"fmt"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

var envRefPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

type options struct {
	knownProbeTypes []string
}

type Option func(*options)

func WithKnownProbeTypes(types []string) Option {
	return func(o *options) {
		o.knownProbeTypes = types
	}
}

func Load(path string, opts ...Option) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	cfg, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}
	if err := Validate(cfg, o); err != nil {
		return nil, fmt.Errorf("validating %s: %w", path, err)
	}
	return cfg, nil
}

func decode(data []byte) (*Config, error) {
	cfg := &Config{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil {
		return nil, err
	}
	cfg.applyDefaults()
	if err := cfg.expandEnv(os.Getenv); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) applyDefaults() {
	c.Incident = c.Incident.WithDefaults()
	if c.History.RetentionDays <= 0 {
		c.History.RetentionDays = DefaultRetentionDays
	}
	for i, p := range c.Probes {
		c.Probes[i] = p.WithDefaults()
	}
}

func (c *Config) expandEnv(lookup func(string) string) error {
	resolve := func(key string) (string, bool) {
		v, ok := os.LookupEnv(key)
		return v, ok && v != ""
	}
	for i, p := range c.Probes {
		if !envRefPattern.MatchString(p.Target) {
			continue
		}
		resolved, err := expandEnv(p.Target, resolve)
		if err != nil {
			return fmt.Errorf("probe %q target: %w", p.Name, err)
		}
		c.Probes[i].Target = resolved
	}
	return nil
}

func expandEnv(s string, lookup func(string) (string, bool)) (string, error) {
	var missing []string
	resolved := envRefPattern.ReplaceAllStringFunc(s, func(match string) string {
		key := match[2 : len(match)-1]
		if v, ok := lookup(key); ok {
			return v
		}
		missing = append(missing, key)
		return ""
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("unset environment variable(s): %s", joinStrings(missing, ", "))
	}
	return resolved, nil
}

func joinStrings(items []string, sep string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
