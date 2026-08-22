package sitegen

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
	"github.com/limjonathan/probekeeper/internal/history"
	"github.com/limjonathan/probekeeper/internal/incident"
)

func fixture(t *testing.T) (string, *config.Config) {
	t.Helper()
	root := t.TempDir()
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	entries := []history.Entry{
		{TS: now.Add(-48 * time.Hour), Service: "api", OK: true, LatencyMS: 100},
		{TS: now.Add(-24 * time.Hour), Service: "api", OK: false, LatencyMS: 0, Error: "boom"},
		{TS: now.Add(-time.Hour), Service: "api", OK: true, LatencyMS: 120},
	}
	for _, e := range entries {
		if _, err := history.Append(root, "api", e); err != nil {
			t.Fatal(err)
		}
	}
	resolved := now.Add(-30 * time.Minute)
	inc := &incident.Incident{
		Title:      "API blip",
		Status:     incident.StateResolved,
		Affected:   []string{"api"},
		StartedAt:  now.Add(-26 * time.Hour),
		ResolvedAt: &resolved,
		Updates:    []incident.Update{{At: resolved, Status: incident.StateResolved, Body: "Fixed"}},
	}
	if err := incident.Save(filepath.Join(root, "incidents", "2026-08-21-api-blip.yaml"), inc); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Site:    config.Site{Title: "Test Status"},
		Probes:  []config.Probe{{Name: "api", Type: "http", Target: "https://x", Interval: config.Duration(time.Minute)}},
		History: config.History{RetentionDays: 90},
	}
	return root, cfg
}

func TestGenerateProducesSiteArtifacts(t *testing.T) {
	root, cfg := fixture(t)
	out := filepath.Join(root, "site")
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	if err := Generate(root, cfg, out, now); err != nil {
		t.Fatalf("generate: %v", err)
	}

	htmlBytes, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatalf("index.html missing: %v", err)
	}
	html := string(htmlBytes)
	for _, want := range []string{"Test Status", "All systems operational", "Operational", "90d uptime", "API blip", "resolved"} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html missing %q", want)
		}
	}
	if strings.Contains(html, "<div class=\"bar \">") || strings.Contains(html, "{{") {
		t.Error("template artifacts leaked into output")
	}

	apiBytes, err := os.ReadFile(filepath.Join(out, "api", "status.json"))
	if err != nil {
		t.Fatalf("status.json missing: %v", err)
	}
	var api StatusAPI
	if err := json.Unmarshal(apiBytes, &api); err != nil {
		t.Fatalf("status.json invalid: %v", err)
	}
	if api.Overall != StatusUp || len(api.Services) != 1 || api.Services[0].Name != "api" {
		t.Errorf("api payload wrong: %+v", api)
	}
	if api.Services[0].Samples != 3 {
		t.Errorf("samples = %d, want 3", api.Services[0].Samples)
	}

	badge, err := os.ReadFile(filepath.Join(out, "badges", "api.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(badge), "#4c1") {
		t.Errorf("up badge should be green: %s", badge)
	}
	overallBadge, _ := os.ReadFile(filepath.Join(out, "badges", "status.svg"))
	if !strings.Contains(string(overallBadge), "#4c1") {
		t.Errorf("overall badge should be green: %s", overallBadge)
	}
}

func TestGenerateDownServiceColorsRed(t *testing.T) {
	root, cfg := fixture(t)
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	last := now
	if _, err := history.Append(root, "api", history.Entry{TS: last, Service: "api", OK: false, Error: "503"}); err != nil {
		t.Fatal(err)
	}
	cfg.Probes = append(cfg.Probes, config.Probe{Name: "ghost", Type: "http", Target: "https://y"})
	out := filepath.Join(root, "site")
	if err := Generate(root, cfg, out, now); err != nil {
		t.Fatal(err)
	}
	badge, _ := os.ReadFile(filepath.Join(out, "badges", "api.svg"))
	if !strings.Contains(string(badge), "#e05d44") {
		t.Errorf("down badge should be red: %s", badge)
	}
	ghostBadge, _ := os.ReadFile(filepath.Join(out, "badges", "ghost.svg"))
	if !strings.Contains(string(ghostBadge), "#9f9f9f") {
		t.Errorf("unknown badge should be gray: %s", ghostBadge)
	}
	var api StatusAPI
	apiBytes, _ := os.ReadFile(filepath.Join(out, "api", "status.json"))
	_ = json.Unmarshal(apiBytes, &api)
	if api.Overall != StatusDown {
		t.Errorf("overall = %q, want down when any service down", api.Overall)
	}
}

func TestGenerateEmptyRepoNoPanic(t *testing.T) {
	root := t.TempDir()
	cfg := &config.Config{
		Site:   config.Site{Title: "Empty"},
		Probes: []config.Probe{{Name: "nothing", Type: "http", Target: "https://x"}},
	}
	if err := Generate(root, cfg, filepath.Join(root, "site"), time.Now()); err != nil {
		t.Fatalf("empty repo should generate fine: %v", err)
	}
}

func TestOverallLogic(t *testing.T) {
	d := &PageData{}
	if d.Overall() != StatusUnknown {
		t.Errorf("no services = unknown, got %q", d.Overall())
	}
	d.Services = []ServiceView{{Status: StatusUp}, {Status: StatusDown}}
	if d.Overall() != StatusDown {
		t.Errorf("any down wins, got %q", d.Overall())
	}
	d.Services = []ServiceView{{Status: StatusUp}}
	if d.Overall() != StatusUp {
		t.Errorf("all up = up, got %q", d.Overall())
	}
	d.Services = []ServiceView{{Status: StatusUnknown}}
	if d.Overall() != StatusUnknown {
		t.Errorf("only unknown stays unknown, got %q", d.Overall())
	}
}

func TestBadgeEscapingAndServing(t *testing.T) {
	svg := renderBadge("<a&b>", "100%", "#4c1")
	if strings.Contains(svg, "<a&b>") || !strings.Contains(svg, "&lt;a&amp;b&gt;") {
		t.Errorf("badge label not escaped: %s", svg)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "b.svg"), []byte(svg), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/b.svg")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("serve badge: %v %v", resp, err)
	}
	_ = resp.Body.Close()
}
