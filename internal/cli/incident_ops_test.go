package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/incident"
)

func scaffoldRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "status.yaml"), []byte("site:\n  title: T\nprobes:\n  - name: api\n    type: http\n    target: https://example.com\n"), 0o600); err != nil {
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

func TestIncidentOpsEndToEnd(t *testing.T) {
	root := scaffoldRepo(t)
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)

	if err := openIncident("api-outage", "API is down"); err != nil {
		t.Fatalf("open: %v", err)
	}
	files, _ := os.ReadDir(filepath.Join(root, "incidents"))
	if len(files) != 1 || files[0].Name() != "api-outage.yaml" {
		t.Fatalf("incident file wrong: %v", files)
	}
	inc, err := incident.Load(filepath.Join(root, "incidents", "api-outage.yaml"))
	if err != nil || inc.Status != incident.StateInvestigating {
		t.Fatalf("loaded: %+v %v", inc, err)
	}

	if err = updateIncident("api-outage", "identified", "Bad deploy found"); err != nil {
		t.Fatalf("update: %v", err)
	}
	inc, _ = incident.Load(filepath.Join(root, "incidents", "api-outage.yaml"))
	if inc.Status != incident.StateIdentified || len(inc.Updates) != 2 {
		t.Fatalf("after update: %+v", inc)
	}

	if err = resolveIncident("api-outage", "Rolled back", now); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	inc, _ = incident.Load(filepath.Join(root, "incidents", "api-outage.yaml"))
	if inc.Status != incident.StateResolved || inc.ResolvedAt == nil {
		t.Fatalf("after resolve: %+v", inc)
	}

	cmd := exec.Command("git", "log", "--oneline")
	cmd.Dir = root
	log, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"incident: open", "incident: update", "incident: resolve"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("log missing %q:\n%s", want, log)
		}
	}
}

func TestOpenRejectsBadSlug(t *testing.T) {
	scaffoldRepo(t)
	if err := openIncident("Bad Slug!", "x"); err == nil {
		t.Fatal("expected slug rejection")
	}
}

func TestUpdateMissingIncidentFails(t *testing.T) {
	scaffoldRepo(t)
	if err := updateIncident("ghost", "monitoring", "x"); err == nil {
		t.Fatal("expected missing incident error")
	}
}
