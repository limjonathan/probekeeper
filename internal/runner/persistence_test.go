package runner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/history"
	"github.com/limjonathan/probekeeper/internal/incident"
)

func TestFailureStreakCarriesAcrossRestarts(t *testing.T) {
	f := newFixture(t, 500)
	f.cfg.Probes[0].Conditions = nil
	initRepo(t, f.root)
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)

	for i := range 2 {
		if _, err := history.Append(f.root, "api", history.Entry{
			TS: now.Add(time.Duration(i) * time.Minute), Service: "api", OK: false, Error: "boom",
		}); err != nil {
			t.Fatal(err)
		}
	}
	r := f.runner(t)
	results, err := r.Cycle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Action != incident.ActionOpened {
		t.Fatalf("streak from disk (2) + live failure must reach threshold 3, got %v", results[0].Action)
	}
	open, _ := incident.FindOpenByService(f.root, "api")
	if open == nil {
		t.Fatal("incident file missing")
	}
}

func TestRecoveredHistoryResetsStreakOnRestart(t *testing.T) {
	f := newFixture(t, 500)
	f.cfg.Probes[0].Conditions = nil
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	entries := []history.Entry{
		{TS: now, Service: "api", OK: false, Error: "old"},
		{TS: now.Add(time.Minute), Service: "api", OK: true},
	}
	for _, e := range entries {
		if _, err := history.Append(f.root, "api", e); err != nil {
			t.Fatal(err)
		}
	}
	r := f.runner(t)
	results, _ := r.Cycle(context.Background())
	if results[0].Action != incident.ActionNone {
		t.Fatalf("recovery in history must reset streak: %v", results[0].Action)
	}
}

func TestCLIEndToEndThreeInvocationsOpenIncident(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(503)
	}))
	defer srv.Close()
	cfg := "site:\n  title: T\nprobes:\n  - name: api\n    type: http\n    target: " + srv.URL + "\n    manages_incidents: true\nincident:\n  failure_threshold: 3\n  recovery_threshold: 1\n"
	if err := os.WriteFile(filepath.Join(dir, "status.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-qb", "main")
	for range 2 {
		out := runBin(t, bin, dir)
		if strings.Contains(out, "incident") {
			t.Fatalf("incident opened too early:\n%s", out)
		}
	}
	out := runBin(t, bin, dir)
	if !strings.Contains(out, "[incident opened]") {
		t.Fatalf("third invocation must open incident:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "incidents")); err != nil {
		t.Fatal("incidents dir missing")
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...) //nolint:gosec // test fixture runs git against temp repo
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %s", args, out)
	}
}

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "probekeeper")
	_, self, _, _ := runtime.Caller(0)
	moduleRoot := filepath.Join(filepath.Dir(self), "..", "..")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/probekeeper") //nolint:gosec // builds the CLI under test
	cmd.Dir = moduleRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build binary: %s %v", out, err)
	}
	return bin
}

func runBin(t *testing.T, bin, dir string) string {
	t.Helper()
	cmd := exec.Command(bin, "run") //nolint:gosec // executes freshly built test binary
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run: %s %v", out, err)
	}
	return string(out)
}
