package config

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Site     Site     `yaml:"site"`
	Probes   []Probe  `yaml:"probes"`
	Alerts   []Alert  `yaml:"alerts"`
	Incident Incident `yaml:"incident"`
	History  History  `yaml:"history"`
	Plugins  Plugins  `yaml:"plugins,omitempty"`
}

type Plugins struct {
	Probes map[string]PluginDef `yaml:"probes,omitempty"`
	Alerts map[string]PluginDef `yaml:"alerts,omitempty"`
}

type PluginDef struct {
	Path string `yaml:"path"`
}

type Site struct {
	Title string `yaml:"title"`
	URL   string `yaml:"url,omitempty"`
	Logo  string `yaml:"logo,omitempty"`
}

type Probe struct {
	Name             string   `yaml:"name"`
	Type             string   `yaml:"type"`
	Target           string   `yaml:"target"`
	Interval         Duration `yaml:"interval,omitempty"`
	Timeout          Duration `yaml:"timeout,omitempty"`
	Retries          int      `yaml:"retries,omitempty"`
	Conditions       []string `yaml:"conditions,omitempty"`
	Alerts           []string `yaml:"alerts,omitempty"`
	ManagesIncidents bool     `yaml:"manages_incidents,omitempty"`
}

func (p Probe) WithDefaults() Probe {
	out := p
	if out.Interval == 0 {
		out.Interval = Duration(DefaultInterval)
	}
	if out.Timeout == 0 {
		out.Timeout = Duration(DefaultTimeout)
	}
	if out.Retries < 0 {
		out.Retries = 0
	}
	return out
}

type Alert struct {
	ID         string `yaml:"id"`
	Type       string `yaml:"type"`
	WebhookEnv string `yaml:"webhook_env"`
}

type Incident struct {
	FailureThreshold  int `yaml:"failure_threshold,omitempty"`
	RecoveryThreshold int `yaml:"recovery_threshold,omitempty"`
}

func (i Incident) WithDefaults() Incident {
	out := i
	if out.FailureThreshold <= 0 {
		out.FailureThreshold = DefaultFailureThreshold
	}
	if out.RecoveryThreshold <= 0 {
		out.RecoveryThreshold = DefaultRecoveryThreshold
	}
	return out
}

type History struct {
	RetentionDays int `yaml:"retention_days,omitempty"`
}

const (
	DefaultInterval          = 60 * time.Second
	DefaultTimeout           = 10 * time.Second
	MinInterval              = 5 * time.Second
	DefaultFailureThreshold  = 3
	DefaultRecoveryThreshold = 2
	DefaultRetentionDays     = 90
)

type Duration time.Duration

func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

func (d Duration) String() string {
	return time.Duration(d).String()
}

func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	var s string
	if err := node.Decode(&s); err != nil {
		var n int64
		if err2 := node.Decode(&n); err2 != nil {
			return fmt.Errorf("invalid duration %q: %w", node.Value, err)
		}
		if n < 0 {
			return fmt.Errorf("duration must be positive, got %d", n)
		}
		*d = Duration(n)
		return nil
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", s, err)
	}
	if parsed < 0 {
		return fmt.Errorf("duration must be positive, got %q", s)
	}
	*d = Duration(parsed)
	return nil
}

func (d Duration) MarshalYAML() (any, error) {
	return d.String(), nil
}
