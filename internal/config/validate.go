package config

import (
	"fmt"
	"os"
	"regexp"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
var envNamePattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

func Validate(cfg *Config, o *options) error {
	if err := validateSite(&cfg.Site); err != nil {
		return err
	}
	knownAlerts := make(map[string]struct{}, len(cfg.Alerts))
	for _, a := range cfg.Alerts {
		if err := validateAlert(a); err != nil {
			return err
		}
		if _, dup := knownAlerts[a.ID]; dup {
			return fmt.Errorf("duplicate alert id %q", a.ID)
		}
		knownAlerts[a.ID] = struct{}{}
	}
	if len(cfg.Probes) == 0 {
		return fmt.Errorf("at least one probe is required")
	}
	seen := make(map[string]struct{}, len(cfg.Probes))
	for i := range cfg.Probes {
		p := &cfg.Probes[i]
		if err := validateProbe(p, knownAlerts, o); err != nil {
			return fmt.Errorf("probe %q: %w", p.Name, err)
		}
		if _, dup := seen[p.Name]; dup {
			return fmt.Errorf("duplicate probe name %q", p.Name)
		}
		seen[p.Name] = struct{}{}
	}
	for _, scope := range []struct {
		kind string
		defs map[string]PluginDef
	}{
		{"probe", cfg.Plugins.Probes},
		{"alert", cfg.Plugins.Alerts},
	} {
		for id, def := range scope.defs {
			if err := validatePluginDef(scope.kind, id, def); err != nil {
				return err
			}
		}
	}
	if cfg.Incident.FailureThreshold < 1 {
		return fmt.Errorf("incident.failure_threshold must be >= 1")
	}
	if cfg.Incident.RecoveryThreshold < 1 {
		return fmt.Errorf("incident.recovery_threshold must be >= 1")
	}
	return nil
}

func validateSite(s *Site) error {
	if s.Title == "" {
		return fmt.Errorf("site.title is required")
	}
	return nil
}

func validateProbe(p *Probe, knownAlerts map[string]struct{}, o *options) error {
	if !slugPattern.MatchString(p.Name) {
		return fmt.Errorf("name must be a slug (lowercase letters, digits, hyphens), got %q", p.Name)
	}
	if p.Type == "" {
		return fmt.Errorf("type is required")
	}
	if o != nil && o.knownProbeTypes != nil && !contains(o.knownProbeTypes, p.Type) {
		return fmt.Errorf("unknown probe type %q (known: %s)", p.Type, joinStrings(o.knownProbeTypes, ", "))
	}
	if p.Target == "" {
		return fmt.Errorf("target is required")
	}
	if d := p.Interval.Duration(); d > 0 && d < MinInterval {
		return fmt.Errorf("interval %s is below the minimum of %s", p.Interval, MinInterval)
	}
	for i, c := range p.Conditions {
		if c == "" {
			return fmt.Errorf("condition #%d is empty", i+1)
		}
	}
	for _, ref := range p.Alerts {
		if _, ok := knownAlerts[ref]; !ok {
			return fmt.Errorf("references unknown alert %q", ref)
		}
	}
	return nil
}

func validateAlert(a Alert) error {
	if a.ID == "" {
		return fmt.Errorf("alert id is required")
	}
	if a.Type == "" {
		return fmt.Errorf("alert type is required for alert %q", a.ID)
	}
	if err := validateEnvVarName(a.WebhookEnv); err != nil {
		return fmt.Errorf("alert %q webhook_env: %w", a.ID, err)
	}
	return nil
}

func validateEnvVarName(name string) error {
	if name == "" {
		return fmt.Errorf("webhook_env is required; literal secrets are not allowed in status.yaml")
	}
	if !envNamePattern.MatchString(name) {
		return fmt.Errorf("webhook_env must be an environment variable name matching ^[A-Z_][A-Z0-9_]*$, got %q — literal secrets are forbidden in status.yaml", name)
	}
	return nil
}

func validatePluginDef(kind, id string, def PluginDef) error {
	if !slugPattern.MatchString(id) {
		return fmt.Errorf("%s plugin id must be a slug, got %q", kind, id)
	}
	if def.Path == "" {
		return fmt.Errorf("%s plugin %q: path is required", kind, id)
	}
	if _, err := os.Stat(def.Path); err != nil {
		return fmt.Errorf("%s plugin %q: path not found: %s", kind, id, def.Path)
	}
	return nil
}

func contains(items []string, want string) bool {
	for _, it := range items {
		if it == want {
			return true
		}
	}
	return false
}
