package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
)

func writePluginScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil { //nolint:gosec // plugin scripts must be executable
		t.Fatal(err)
	}
	return path
}

func TestExternalProbePluginEndToEnd(t *testing.T) {
	f := newFixture(t, 200)
	scriptDir := t.TempDir()
	probePath := writePluginScript(t, scriptDir, "custom.sh",
		"#!/bin/sh\nread -r SPEC\necho '{\"ok\":false,\"error\":\"plugin says no\",\"vars\":{\"STATUS\":500}}'\n")
	alertOut := filepath.Join(scriptDir, "alerted.json")
	alertPath := writePluginScript(t, scriptDir, "alerter.sh", "#!/bin/sh\ncat > "+alertOut+"\n")

	f.cfg.Plugins = config.Plugins{
		Probes: map[string]config.PluginDef{"custom": {Path: probePath}},
		Alerts: map[string]config.PluginDef{"pager": {Path: alertPath}},
	}
	f.cfg.Probes = append(f.cfg.Probes, config.Probe{
		Name:             "via-plugin",
		Type:             "custom",
		Target:           "anything",
		Interval:         config.Duration(time.Minute),
		Timeout:          config.Duration(5 * time.Second),
		Alerts:           []string{"pager"},
		ManagesIncidents: true,
	})
	f.cfg.Alerts = append(f.cfg.Alerts, config.Alert{ID: "pager", Type: "pager", WebhookEnv: "IRRELEVANT_FOR_PLUGIN"})
	f.cfg.Incident.FailureThreshold = 1

	r := f.runner(t)
	results, err := r.Cycle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d", len(results))
	}
	pluginRes := results[1]
	if pluginRes.OK || !strings.Contains(pluginRes.Error, "plugin says no") || pluginRes.Action != "opened" {
		t.Fatalf("plugin result wrong: %+v", pluginRes)
	}
	payloadBytes, err := os.ReadFile(alertOut)
	if err != nil {
		t.Fatalf("alert plugin never received payload: %v\nrunner stdout:\n%s", err, f.stdout.String())
	}
	var payload map[string]string
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["service"] != "via-plugin" {
		t.Errorf("payload = %v", payload)
	}
}

func TestRegisterExternalMissingPathFails(t *testing.T) {
	f := newFixture(t, 200)
	f.cfg.Plugins = config.Plugins{
		Probes: map[string]config.PluginDef{"ghost-probe": {Path: "/nonexistent/probe.sh"}},
	}
	if _, err := New(f.root, f.cfg, nil); err == nil || !strings.Contains(err.Error(), "ghost-probe") {
		t.Fatalf("missing plugin path must fail at construction: %v", err)
	}
}
