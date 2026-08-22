package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validYAML = `
site:
  title: My Status
  url: https://status.example.com
probes:
  - name: api
    type: http
    target: ${API_URL}
    interval: 60s
    timeout: 10s
    conditions:
      - "STATUS == 200"
    alerts: [slack-prod]
alerts:
  - id: slack-prod
    type: slack
    webhook_env: SLACK_WEBHOOK
incident:
  failure_threshold: 3
  recovery_threshold: 2
`

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "status.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadValidConfig(t *testing.T) {
	t.Setenv("API_URL", "https://api.example.com/health")
	cfg, err := Load(writeFile(t, validYAML))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Site.Title != "My Status" {
		t.Errorf("title = %q, want %q", cfg.Site.Title, "My Status")
	}
	p := cfg.Probes[0]
	if p.Target != "https://api.example.com/health" {
		t.Errorf("target not expanded: %q", p.Target)
	}
	if p.Interval.String() != "1m0s" {
		t.Errorf("interval = %s, want 1m0s", p.Interval)
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	minimal := `
site:
  title: Minimal
probes:
  - name: web
    type: http
    target: https://example.com
`
	cfg, err := Load(writeFile(t, minimal))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	p := cfg.Probes[0]
	if p.Interval.String() != "1m0s" {
		t.Errorf("interval default = %s, want 1m0s", p.Interval)
	}
	if p.Timeout.String() != "10s" {
		t.Errorf("timeout default = %s, want 10s", p.Timeout)
	}
	if cfg.Incident.FailureThreshold != 3 {
		t.Errorf("failure_threshold default = %d, want 3", cfg.Incident.FailureThreshold)
	}
	if cfg.Incident.RecoveryThreshold != 2 {
		t.Errorf("recovery_threshold default = %d, want 2", cfg.Incident.RecoveryThreshold)
	}
	if cfg.History.RetentionDays != 90 {
		t.Errorf("retention_days default = %d, want 90", cfg.History.RetentionDays)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	bad := strings.Replace(validYAML, "title: My Status", "title: X\n  unknown_field: yes", 1)
	t.Setenv("API_URL", "https://api.example.com/health")
	if _, err := Load(writeFile(t, bad)); err == nil {
		t.Fatal("expected strict decode error for unknown field, got nil")
	} else if !strings.Contains(err.Error(), "unknown_field") && !strings.Contains(err.Error(), "unmarshal") && !strings.Contains(err.Error(), "unknown") {
		t.Logf("error: %v", err)
	}
}

func TestLoadMissingEnvVarFails(t *testing.T) {
	_ = os.Unsetenv("API_URL")
	_, err := Load(writeFile(t, validYAML))
	if err == nil {
		t.Fatal("expected error for missing env var, got nil")
	}
	if !strings.Contains(err.Error(), "API_URL") {
		t.Errorf("error should name missing var API_URL, got: %v", err)
	}
}

func TestValidateMissingTitle(t *testing.T) {
	yml := `
site: {}
probes:
  - name: a
    type: http
    target: https://x.example.com
`
	_, err := Load(writeFile(t, yml))
	if err == nil || !strings.Contains(err.Error(), "title") {
		t.Fatalf("expected title validation error, got: %v", err)
	}
}

func TestValidateNoProbes(t *testing.T) {
	yml := `
site:
  title: Empty
`
	_, err := Load(writeFile(t, yml))
	if err == nil || !strings.Contains(err.Error(), "probe") {
		t.Fatalf("expected probe count validation error, got: %v", err)
	}
}

func TestValidateDuplicateProbeNames(t *testing.T) {
	yml := `
site:
  title: Dupes
probes:
  - name: api
    type: http
    target: https://a.example.com
  - name: api
    type: http
    target: https://b.example.com
`
	_, err := Load(writeFile(t, yml))
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate name error, got: %v", err)
	}
}

func TestValidateBadSlugName(t *testing.T) {
	yml := `
site:
  title: Bad
probes:
  - name: "Bad Name!"
    type: http
    target: https://a.example.com
`
	_, err := Load(writeFile(t, yml))
	if err == nil || !strings.Contains(err.Error(), "name") {
		t.Fatalf("expected slug validation error, got: %v", err)
	}
}

func TestValidateUnknownProbeType(t *testing.T) {
	yml := `
site:
  title: T
probes:
  - name: weird
    type: telepathy
    target: https://a.example.com
`
	_, err := Load(writeFile(t, yml), WithKnownProbeTypes([]string{"http", "tcp"}))
	if err == nil || !strings.Contains(err.Error(), "telepathy") {
		t.Fatalf("expected unknown probe type error, got: %v", err)
	}
}

func TestValidateDanglingAlertRef(t *testing.T) {
	yml := `
site:
  title: T
probes:
  - name: api
    type: http
    target: https://a.example.com
    alerts: [ghost]
`
	_, err := Load(writeFile(t, yml))
	if err == nil || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("expected dangling alert ref error, got: %v", err)
	}
}

func TestValidateWebhookEnvMustBeEnvVarName(t *testing.T) {
	cases := map[string]bool{
		"SLACK_WEBHOOK":             true,
		"_OK":                       true,
		"A1_B":                      true,
		"https://hooks.slack.com/x": false,
		"lower":                     false,
		"":                          false,
		"with space":                false,
	}
	for input, ok := range cases {
		err := validateEnvVarName(input)
		if ok && err != nil {
			t.Errorf("webhook_env %q should be valid, got %v", input, err)
		}
		if !ok && err == nil {
			t.Errorf("webhook_env %q should be invalid", input)
		}
	}
}

func TestValidateAlertLiteralSecretRejected(t *testing.T) {
	yml := `
site:
  title: T
probes:
  - name: api
    type: http
    target: https://a.example.com
alerts:
  - id: s
    type: slack
    webhook_url: https://hooks.slack.com/services/T000/B000/xxxx
`
	if _, err := Load(writeFile(t, yml)); err == nil {
		t.Fatal("expected literal webhook_url to be rejected (env refs only)")
	}
}

func TestValidateThresholdsAndInterval(t *testing.T) {
	yml := `
site:
  title: T
probes:
  - name: api
    type: http
    target: https://a.example.com
    interval: 2s
incident:
  failure_threshold: 0
`
	_, err := Load(writeFile(t, yml))
	if err == nil {
		t.Fatal("expected threshold/interval validation error, got nil")
	}
}

func TestExpandEnvSyntax(t *testing.T) {
	lookup := func(key string) (string, bool) {
		if key == "PRESENT" {
			return "value", true
		}
		return "", false
	}
	got, err := expandEnv("https://${PRESENT}/x", lookup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "https://value/x" {
		t.Errorf("got %q", got)
	}
	if _, err := expandEnv("${MISSING}", lookup); err == nil {
		t.Error("expected missing env error")
	}
	if _, err := expandEnv("$NOBRACES", lookup); err != nil {
		t.Errorf("bare $ must be left alone, got err: %v", err)
	}
}

func TestLoadFileNotFound(t *testing.T) {
	if _, err := Load("/nonexistent/status.yaml"); err == nil {
		t.Fatal("expected file-not-found error")
	}
}
