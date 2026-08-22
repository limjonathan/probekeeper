package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
	"github.com/limjonathan/probekeeper/internal/history"
)

func TestScaffoldCreatesAndRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	path, err := scaffold(dir)
	if err != nil {
		t.Fatalf("scaffold: %v", err)
	}
	if filepath.Base(path) != "status.yaml" {
		t.Errorf("path = %q", path)
	}
	if _, err := config.Load(path); err != nil {
		t.Fatalf("generated template must be valid: %v", err)
	}
	if _, err := scaffold(dir); err == nil {
		t.Fatal("second scaffold must refuse to overwrite")
	}
}

func TestBuildCommandGeneratesSite(t *testing.T) {
	dir := t.TempDir()
	cfgYAML := "site:\n  title: Build Test\nprobes:\n  - name: api\n    type: http\n    target: https://example.invalid\n"
	if err := os.WriteFile(filepath.Join(dir, "status.yaml"), []byte(cfgYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := history.Append(dir, "api", historyEntryForTest()); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	cmd := newRootCmd()
	cmd.SetArgs([]string{"build"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("build: %v", err)
	}
	idx, err := os.ReadFile(filepath.Join(dir, "site", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(idx), "Build Test") || !strings.Contains(string(idx), "api") {
		t.Error("generated index missing expected content")
	}
	jsonBytes, err := os.ReadFile(filepath.Join(dir, "site", "api", "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(jsonBytes), `"overall"`) {
		t.Error("status.json missing overall field")
	}
}

func TestServeRejectsMissingSite(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "status.yaml"), []byte("site:\n  title: T\nprobes:\n  - name: a\n    type: http\n    target: https://x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	cmd := newRootCmd()
	cmd.SetArgs([]string{"serve"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "build") {
		t.Fatalf("serve without build must instruct build, got: %v", err)
	}
}

func TestSiteHandlerServesIndex(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>ok</h1>"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(siteHandler(dir))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func historyEntryForTest() history.Entry {
	return history.Entry{
		TS:        time.Now().UTC(),
		Service:   "api",
		OK:        true,
		LatencyMS: 12,
	}
}
