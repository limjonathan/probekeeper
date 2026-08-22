package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/alert"
	"github.com/limjonathan/probekeeper/internal/config"
	"github.com/limjonathan/probekeeper/internal/history"
	"github.com/limjonathan/probekeeper/internal/incident"
)

func init() {
	alert.Register(&alert.Slack{})
	alert.Register(&alert.Discord{})
	alert.Register(&alert.Webhook{})
}

type hook struct {
	mu     sync.Mutex
	bodies []string
}

func (h *hook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	buf := make([]byte, 4096)
	n, _ := r.Body.Read(buf)
	h.mu.Lock()
	h.bodies = append(h.bodies, string(buf[:n]))
	h.mu.Unlock()
	w.WriteHeader(200)
}

func (h *hook) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.bodies)
}

type fixture struct {
	root        string
	upstream    *httptest.Server
	status      *atomic.Int32
	receiver    *hook
	receiverSrv *httptest.Server
	stdout      bytes.Buffer
	cfg         *config.Config
	clock       time.Time
}

func (f *fixture) setStatus(code int32) {
	f.status.Store(code)
}

func newFixture(t *testing.T, status int32) *fixture {
	t.Helper()
	f := &fixture{
		root:     t.TempDir(),
		receiver: &hook{},
		status:   &atomic.Int32{},
		clock:    time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC),
	}
	f.status.Store(status)
	f.upstream = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(int(f.status.Load()))
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	f.receiverSrv = httptest.NewServer(f.receiver)
	t.Cleanup(func() {
		f.upstream.Close()
		f.receiverSrv.Close()
	})
	if err := os.WriteFile(filepath.Join(f.root, "status.yaml"), []byte("site:\n  title: T\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.cfg = &config.Config{
		Site: config.Site{Title: "Test Status"},
		Probes: []config.Probe{{
			Name:             "api",
			Type:             "http",
			Target:           f.upstream.URL,
			Interval:         config.Duration(time.Minute),
			Timeout:          config.Duration(5 * time.Second),
			Retries:          0,
			Conditions:       []string{"STATUS == 200"},
			Alerts:           []string{"ops"},
			ManagesIncidents: true,
		}},
		Alerts: []config.Alert{{
			ID:         "ops",
			Type:       "webhook",
			WebhookEnv: "TEST_WEBHOOK_URL",
		}},
		Incident: config.Incident{FailureThreshold: 2, RecoveryThreshold: 2},
		History:  config.History{RetentionDays: 90},
	}
	t.Setenv("TEST_WEBHOOK_URL", f.receiverSrv.URL)
	return f
}

func (f *fixture) runner(t *testing.T) *Runner {
	t.Helper()
	r, err := New(f.root, f.cfg, &f.stdout)
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	r.SetNow(func() time.Time {
		f.clock = f.clock.Add(time.Minute)
		return f.clock
	})
	return r
}

func TestHealthyCycleWritesHistoryOnly(t *testing.T) {
	f := newFixture(t, 200)
	r := f.runner(t)
	results, err := r.Cycle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || !results[0].OK || results[0].Action != incident.ActionNone {
		t.Fatalf("results = %+v", results)
	}
	entries, _ := history.ReadService(f.root, "api")
	if len(entries) != 1 || !entries[0].OK || entries[0].LatencyMS < 0 {
		t.Fatalf("entries = %+v", entries)
	}
	if _, err := os.Stat(filepath.Join(f.root, "incidents")); !os.IsNotExist(err) {
		t.Error("healthy cycle must not create incidents dir")
	}
}

func TestFailingCycleOpensIncidentAndFiresAlertAtThreshold(t *testing.T) {
	f := newFixture(t, 500)
	f.cfg.Probes[0].Conditions = nil
	r := f.runner(t)

	res1, err := r.Cycle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res1[0].OK || res1[0].Action != incident.ActionNone {
		t.Fatalf("first failure below threshold: %+v", res1[0])
	}
	if f.receiver.count() != 1 {
		t.Fatalf("down alert should fire on first observed failure, got %d", f.receiver.count())
	}
	res2, _ := r.Cycle(context.Background())
	if res2[0].Action != incident.ActionOpened {
		t.Fatalf("second failure must open incident: %+v", res2[0])
	}
	open, _ := incident.FindOpenByService(f.root, "api")
	if open == nil {
		t.Fatal("open incident missing on disk")
	}
	entries, _ := history.ReadService(f.root, "api")
	if len(entries) != 2 || entries[0].OK || entries[0].Error == "" {
		t.Fatalf("history entries wrong: %+v", entries)
	}
}

func TestRecoveryResolvesIncidentAndFiresRecoveredAlert(t *testing.T) {
	f := newFixture(t, 500)
	f.cfg.Probes[0].Conditions = nil
	r := f.runner(t)
	_, _ = r.Cycle(context.Background())
	_, _ = r.Cycle(context.Background())

	f.setStatus(200)

	for range 2 {
		res, err := r.Cycle(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if res[0].OK && res[0].Action == incident.ActionResolved {
			break
		}
	}
	open, _ := incident.FindOpenByService(f.root, "api")
	if open != nil {
		t.Fatalf("incident must be resolved: %+v", open)
	}
	kinds := alertKinds(f.receiver)
	if !contains(kinds, "[DOWN] api") || !contains(kinds, "[RECOVERED] api") {
		t.Errorf("alerts = %v", kinds)
	}
}

func alertKinds(h *hook) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, 0, len(h.bodies))
	for _, b := range h.bodies {
		var m map[string]string
		_ = json.Unmarshal([]byte(b), &m)
		out = append(out, m["title"])
	}
	return out
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if strings.Contains(s, want) {
			return true
		}
	}
	return false
}

func TestConditionFailureMarksNotOK(t *testing.T) {
	f := newFixture(t, 200)
	f.cfg.Probes[0].Conditions = []string{"STATUS == 418"}
	r := f.runner(t)
	results, err := r.Cycle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if results[0].OK || results[0].Error != "conditions not met" {
		t.Fatalf("results = %+v", results)
	}
}

func TestCommitStagesHistoryAndIncidentsTogether(t *testing.T) {
	f := newFixture(t, 500)
	f.cfg.Probes[0].Conditions = nil
	initRepo(t, f.root)
	r := f.runner(t)
	_, _ = r.Cycle(context.Background())
	_, _ = r.Cycle(context.Background())
	if err := r.Commit("probe: cycle"); err != nil {
		t.Fatalf("commit: %v", err)
	}
	tracked := gitOutput(t, f.root, "ls-files")
	if !strings.Contains(tracked, "history/api") {
		t.Errorf("history not committed:\n%s", tracked)
	}
	if !strings.Contains(tracked, "incidents/") {
		t.Errorf("incident not committed:\n%s", tracked)
	}
	status := gitOutput(t, f.root, "status", "--porcelain")
	if strings.TrimSpace(status) != "" {
		t.Errorf("worktree not clean after commit:\n%s", status)
	}
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "init", "-b", "main")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %s %v", out, err)
	}
	add := exec.Command("git", "add", "status.yaml")
	add.Dir = dir
	if out, err := add.CombinedOutput(); err != nil {
		t.Fatalf("git add: %s %v", out, err)
	}
	ci := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "init status.yaml")
	ci.Dir = dir
	if out, err := ci.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %s %v", out, err)
	}
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...) //nolint:gosec // test fixture runs git in temp repo
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s %v", args, out, err)
	}
	return string(out)
}

func TestNewRejectsUnknownAlertChannel(t *testing.T) {
	f := newFixture(t, 200)
	f.cfg.Alerts[0].Type = "fax"
	if _, err := New(f.root, f.cfg, nil); err == nil {
		t.Fatal("unknown channel must fail at construction")
	}
}

func TestNewRejectsBadCondition(t *testing.T) {
	f := newFixture(t, 200)
	f.cfg.Probes[0].Conditions = []string{"NOT_A_VAR > 1"}
	if _, err := New(f.root, f.cfg, nil); err == nil {
		t.Fatal("bad condition must fail at construction")
	}
}
