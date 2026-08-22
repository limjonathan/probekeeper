package incident

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var base = time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC)

func TestParseState(t *testing.T) {
	valid := map[string]State{
		"investigating": StateInvestigating,
		"identified":    StateIdentified,
		"monitoring":    StateMonitoring,
		"resolved":      StateResolved,
	}
	for in, want := range valid {
		got, err := ParseState(in)
		if err != nil || got != want {
			t.Errorf("ParseState(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := ParseState("onfire"); err == nil {
		t.Error("invalid state must error")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inc1.yaml")
	resolved := base.Add(90 * time.Minute)
	inc := &Incident{
		Title:      "API returning 503s",
		Status:     StateResolved,
		Affected:   []string{"api"},
		StartedAt:  base,
		ResolvedAt: &resolved,
		Updates: []Update{
			{At: base.Add(5 * time.Minute), Status: StateInvestigating, Body: "We are aware"},
			{At: resolved, Status: StateResolved, Body: "Fixed"},
		},
	}
	if err := Save(path, inc); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.Title != inc.Title || got.Status != StateResolved {
		t.Errorf("mismatch: %+v", got)
	}
	if got.ResolvedAt == nil || !got.ResolvedAt.Equal(resolved) {
		t.Errorf("resolved_at = %v", got.ResolvedAt)
	}
	if len(got.Updates) != 2 || got.Updates[1].Body != "Fixed" {
		t.Errorf("updates mismatch: %+v", got.Updates)
	}
	if !got.StartedAt.Equal(base) {
		t.Errorf("started_at = %v, want %v", got.StartedAt, base)
	}
}

func TestLoadRejectsInvalidState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.yaml")
	bad := "title: x\nstatus: onfire\nstarted_at: 2026-08-22T10:00:00Z\n"
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected invalid state error")
	}
}

func TestListSortedNewestFirst(t *testing.T) {
	root := t.TempDir()
	older := &Incident{Title: "old", Status: StateResolved, Affected: []string{"a"}, StartedAt: base}
	newer := &Incident{Title: "new", Status: StateInvestigating, Affected: []string{"b"}, StartedAt: base.Add(time.Hour)}
	if err := Save(filepath.Join(root, IncidentsDirName, "2026-08-22-a.yaml"), older); err != nil {
		t.Fatal(err)
	}
	if err := Save(filepath.Join(root, IncidentsDirName, "2026-08-22-b.yaml"), newer); err != nil {
		t.Fatal(err)
	}
	list, err := List(root)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("list = %d entries", len(list))
	}
	if list[0].Title != "new" {
		t.Errorf("first = %q, want newest first", list[0].Title)
	}
}

func TestListEmptyDir(t *testing.T) {
	list, err := List(t.TempDir())
	if err != nil {
		t.Fatalf("missing incidents dir should not error: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("list = %d, want 0", len(list))
	}
}

func TestFSMOpensIncidentAtThreshold(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, 3, 2)
	m.now = func() time.Time { return base }

	var opened string
	for i := range 3 {
		action, path, err := m.Observe(true, "api", false)
		if err != nil {
			t.Fatalf("observe %d: %v", i, err)
		}
		if action == ActionOpened {
			opened = path
		} else if i < 2 && action != ActionNone {
			t.Errorf("iteration %d: unexpected action %v", i, action)
		}
	}
	if opened == "" {
		t.Fatal("threshold crossed but no incident opened")
	}
	if !strings.Contains(opened, "api") {
		t.Errorf("file name should contain service: %s", opened)
	}
	inc, err := Load(opened)
	if err != nil {
		t.Fatalf("load opened incident: %v", err)
	}
	if inc.Status != StateInvestigating {
		t.Errorf("status = %s, want investigating", inc.Status)
	}
	if len(inc.Affected) != 1 || inc.Affected[0] != "api" {
		t.Errorf("affected = %v", inc.Affected)
	}
	if !inc.StartedAt.Equal(base) {
		t.Errorf("started_at = %v", inc.StartedAt)
	}
	if len(inc.Updates) != 1 {
		t.Errorf("open should log one update entry, got %d", len(inc.Updates))
	}
}

func TestFSMIdempotentWhileOpen(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, 1, 2)
	m.now = func() time.Time { return base }
	if _, p, _ := m.Observe(true, "api", false); p == "" {
		t.Fatal("expected open")
	}
	for range 5 {
		action, path, err := m.Observe(true, "api", false)
		if err != nil {
			t.Fatal(err)
		}
		if action != ActionNone || path != "" {
			t.Fatalf("subsequent failures must be no-ops, got %v %q", action, path)
		}
	}
	list, _ := List(root)
	if len(list) != 1 {
		t.Fatalf("incident count = %d, want 1 (idempotent opens)", len(list))
	}
}

func TestFSMRecoveryRequiresStreak(t *testing.T) {
	root := t.TempDir()
	clock := base
	m := NewManager(root, 2, 2)
	m.now = func() time.Time {
		clock = clock.Add(time.Minute)
		return clock
	}
	if a, _, _ := m.Observe(true, "api", false); a != ActionNone {
		t.Fatalf("failure below threshold must not open: %v", a)
	}
	if _, p, _ := m.Observe(true, "api", false); p == "" {
		t.Fatal("expected open at threshold")
	}
	if a, p, _ := m.Observe(true, "api", true); a != ActionNone || p != "" {
		t.Fatalf("single recovery must not resolve: %v %q", a, p)
	}
	action, path, err := m.Observe(true, "api", true)
	if err != nil {
		t.Fatal(err)
	}
	if action != ActionResolved {
		t.Fatalf("second recovery should resolve, got %v", action)
	}
	inc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if inc.Status != StateResolved {
		t.Errorf("status = %s", inc.Status)
	}
	if inc.ResolvedAt == nil || inc.ResolvedAt.Before(base.Add(2*time.Minute)) {
		t.Errorf("resolved_at = %v", inc.ResolvedAt)
	}
	last := inc.Updates[len(inc.Updates)-1]
	if last.Status != StateResolved {
		t.Errorf("last update status = %s", last.Status)
	}
}

func TestFSMFailureResetsRecoveryStreak(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, 1, 2)
	m.now = func() time.Time { return base }
	if _, p, _ := m.Observe(true, "api", false); p == "" {
		t.Fatal("expected open")
	}
	if _, _, _ = m.Observe(true, "api", true); true {
	}
	if _, _, _ = m.Observe(true, "api", false); true {
	}
	action, path, err := m.Observe(true, "api", true)
	if err != nil {
		t.Fatal(err)
	}
	if action != ActionNone || path != "" {
		t.Fatalf("streak was reset; must not resolve: %v %q", action, path)
	}
}

func TestFSMIgnoresNonManagingProbes(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, 1, 1)
	for range 10 {
		action, path, err := m.Observe(false, "api", false)
		if err != nil {
			t.Fatal(err)
		}
		if action != ActionNone || path != "" {
			t.Fatalf("non-managing probe must never write: %v %q", action, path)
		}
	}
	if _, err := os.Stat(filepath.Join(root, IncidentsDirName)); !os.IsNotExist(err) {
		t.Fatal("no incidents dir should exist")
	}
}

func TestFSMReopensAfterResolve(t *testing.T) {
	root := t.TempDir()
	clock := base
	m := NewManager(root, 1, 1)
	m.now = func() time.Time { return clock }
	if _, p, _ := m.Observe(true, "api", false); p == "" {
		t.Fatal("expected open")
	}
	if _, p, _ := m.Observe(true, "api", true); p == "" {
		t.Fatal("expected resolve")
	}
	clock = base.Add(time.Hour)
	action, path, err := m.Observe(true, "api", false)
	if err != nil {
		t.Fatal(err)
	}
	if action != ActionOpened || path == "" {
		t.Fatalf("must reopen new incident window: %v %q", action, path)
	}
	list, _ := List(root)
	if len(list) != 2 {
		t.Fatalf("incident count = %d, want 2", len(list))
	}
}

func TestFSMPicksUpOpenIncidentFromDiskOnRestart(t *testing.T) {
	root := t.TempDir()
	m1 := NewManager(root, 1, 5)
	m1.now = func() time.Time { return base }
	if _, p, _ := m1.Observe(true, "api", false); p == "" {
		t.Fatal("expected open")
	}
	m2 := NewManager(root, 1, 5)
	m2.now = func() time.Time { return base.Add(time.Minute) }
	action, _, err := m2.Observe(true, "api", true)
	if err != nil {
		t.Fatal(err)
	}
	if action != ActionNone {
		t.Fatalf("fresh manager must see open incident from disk, got %v", action)
	}
	m2.recoveryThreshold = 1
	action, _, err = m2.Observe(true, "api", true)
	if err != nil || action != ActionResolved {
		t.Fatalf("restart manager must resolve loaded incident: %v %v", action, err)
	}
}

func TestSlugEmbedsTimestamp(t *testing.T) {
	s := SlugFor("api", base)
	want := "2026-08-22-api-100000"
	if s != want {
		t.Errorf("slug = %q, want %q", s, want)
	}
}

func TestFindOpenByServiceAcrossRestarts(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, 1, 99)
	m.now = func() time.Time { return base }
	m.Observe(true, "api", false)
	found, err := FindOpenByService(root, "api")
	if err != nil {
		t.Fatal(err)
	}
	if found == nil {
		t.Fatal("open incident not discoverable")
	}
	if found.Affected[0] != "api" {
		t.Errorf("wrong incident: %+v", found)
	}
	none, err := FindOpenByService(root, "other")
	if err != nil || none != nil {
		t.Errorf("unaffected service must find nothing: %v %v", none, err)
	}
}

func TestManualOpenUpdateResolve(t *testing.T) {
	root := t.TempDir()
	path, err := Open(root, "db-migration", "DB migration issues", base)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if filepath.Base(path) != "db-migration.yaml" {
		t.Errorf("manual slug file name = %s", filepath.Base(path))
	}
	if err := AppendUpdate(root, "db-migration", StateIdentified, "Bad index found", base.Add(30*time.Minute)); err != nil {
		t.Fatalf("update: %v", err)
	}
	inc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if inc.Status != StateIdentified || len(inc.Updates) != 2 {
		t.Fatalf("after update: %+v", inc)
	}
	if err := Resolve(root, "db-migration", "Rolled back", base.Add(time.Hour)); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	inc, _ = Load(path)
	if inc.Status != StateResolved || inc.ResolvedAt == nil {
		t.Fatalf("after resolve: %+v", inc)
	}
}

func TestAppendUpdateMissingIncidentFails(t *testing.T) {
	if err := AppendUpdate(t.TempDir(), "ghost", StateMonitoring, "x", base); err == nil {
		t.Fatal("expected missing incident error")
	}
}

func TestResolveUnresolvedFileFailsCleanly(t *testing.T) {
	root := t.TempDir()
	if _, err := Open(root, "x", "X", base); err != nil {
		t.Fatal(err)
	}
	if err := Resolve(root, "ghost-x", "", base); err == nil {
		t.Fatal("resolving unknown slug must fail")
	}
}
