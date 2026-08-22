package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/history"
	"github.com/limjonathan/probekeeper/internal/incident"
)

func repoWithProbes(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cfgYAML := "site:\n  title: Cmd Test\nprobes:\n  - name: api\n    type: http\n    target: https://example.invalid\n    manages_incidents: true\nincident:\n  failure_threshold: 1\n  recovery_threshold: 1\n"
	if err := os.WriteFile(filepath.Join(dir, "status.yaml"), []byte(cfgYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", "-b", "main")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %s %v", out, err)
	}
	t.Chdir(dir)
	return dir
}

func execRoot(t *testing.T, args ...string) error {
	t.Helper()
	root := newRootCmd()
	root.SetArgs(args)
	return root.Execute()
}

func TestRunCommandCommitsCycle(t *testing.T) {
	dir := repoWithProbes(t)
	if _, err := history.Append(dir, "api", history.Entry{TS: time.Now().UTC(), Service: "api", OK: true}); err != nil {
		t.Fatal(err)
	}
	err := execRoot(t, "run", "--commit")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	out := gitLog(t, dir)
	if !strings.Contains(out, "probe: cycle at") {
		t.Errorf("expected probe commit, log:\n%s", out)
	}
}

func gitLog(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "log", "--oneline")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git log: %s %v", out, err)
	}
	return string(out)
}

func TestValidateCommandFailsOnBadConfig(t *testing.T) {
	repoWithProbes(t)
	broken := "site:\n  title: X\nprobes:\n  - name: api\n    type: telepathy\n    target: https://x\n"
	if err := os.WriteFile("status.yaml", []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := execRoot(t, "validate"); err == nil || !strings.Contains(err.Error(), "telepathy") {
		t.Fatalf("validate must reject unknown type, got: %v", err)
	}
}

func TestIncidentCommandLifecycle(t *testing.T) {
	repoWithProbes(t)
	if err := execRoot(t, "incident", "open", "outage-1", "--title", "Things broke"); err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := execRoot(t, "incident", "update", "outage-1", "--status", "identified", "--body", "found it"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := execRoot(t, "incident", "resolve", "outage-1", "--body", "fixed"); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	path := filepath.Join(incidentsPathCWD(), "outage-1.yaml")
	inc, err := incident.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if inc.Status != incident.StateResolved || len(inc.Updates) != 3 {
		t.Fatalf("lifecycle result wrong: %+v", inc)
	}
	log := gitLog(t, ".")
	for _, want := range []string{"incident: open", "incident: update", "incident: resolve"} {
		if !strings.Contains(log, want) {
			t.Errorf("log missing %q:\n%s", want, log)
		}
	}
}

func incidentsPathCWD() string {
	cwd, _ := os.Getwd()
	return filepath.Join(cwd, "incidents")
}

func TestInitCommandViaCLI(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := execRoot(t, "init"); err != nil {
		t.Fatalf("init: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "status.yaml")); err != nil {
		t.Fatal("status.yaml not created")
	}
	if err := execRoot(t, "init"); err == nil {
		t.Fatal("second init must fail")
	}
}
