package gitutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func initRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-b", "main")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %s %v", out, err)
	}
	return dir
}

func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCommitCreatesHash(t *testing.T) {
	dir := initRepo(t)
	c := New(dir)
	write(t, dir, "history/api/2026-08-22.jsonl", "{}\n")
	if err := c.Add("history"); err != nil {
		t.Fatal(err)
	}
	hash, err := c.Commit("probe: api results")
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if hash == "" {
		t.Fatal("expected commit hash")
	}
	out, _ := c.run("log", "--oneline")
	if !strings.Contains(out, "probe: api results") {
		t.Errorf("log missing message: %s", out)
	}
}

func TestCommitNothingStagedReturnsEmpty(t *testing.T) {
	dir := initRepo(t)
	c := New(dir)
	write(t, dir, "untracked.txt", "x")
	hash, err := c.Commit("should not happen")
	if err != nil {
		t.Fatal(err)
	}
	if hash != "" {
		t.Errorf("hash = %q, want empty", hash)
	}
}

func TestAddOnlyRequestedPaths(t *testing.T) {
	dir := initRepo(t)
	c := New(dir)
	write(t, dir, "history/api/a.jsonl", "a\n")
	write(t, dir, "incidents/x.yaml", "title: x\nstatus: investigating\nstarted_at: 2026-08-22T10:00:00Z\n")
	if err := c.Add("incidents"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Commit("incident only"); err != nil {
		t.Fatal(err)
	}
	status, _ := c.run("status", "--porcelain")
	if !strings.Contains(status, "history") {
		t.Errorf("history dir must remain untracked, status:\n%s", status)
	}
	tracked, _ := c.run("ls-files")
	if strings.Contains(tracked, "history/") {
		t.Errorf("history must NOT be tracked after incidents-only commit:\n%s", tracked)
	}
}

func TestIsRepoFalseOutsideRepo(t *testing.T) {
	if New(t.TempDir()).IsRepo() {
		t.Fatal("temp dir is not a repo (unless git init template... )")
	}
}

func TestTwoRunnerDisjointCommitsNoConflicts(t *testing.T) {
	dir := initRepo(t)
	runnerA := New(dir).WithAuthor("runner-a", "a@x")
	runnerB := New(dir).WithAuthor("runner-b", "b@x")

	write(t, dir, "history/api/day.jsonl", "{\"service\":\"api\"}\n")
	if err := runnerA.Add("history/api"); err != nil {
		t.Fatal(err)
	}
	h1, err := runnerA.Commit("probe: api [runner-a]")
	if err != nil || h1 == "" {
		t.Fatalf("runner A commit: %v %q", err, h1)
	}
	write(t, dir, "history/web/day.jsonl", "{\"service\":\"web\"}\n")
	if err := runnerB.Add("history/web"); err != nil {
		t.Fatal(err)
	}
	h2, err := runnerB.Commit("probe: web [runner-b]")
	if err != nil || h2 == "" {
		t.Fatalf("runner B commit: %v %q", err, h2)
	}
	log, _ := c0(dir).run("log", "--oneline")
	for _, want := range []string{"[runner-a]", "[runner-b]"} {
		if !strings.Contains(log, want) {
			t.Errorf("log missing %q:\n%s", want, log)
		}
	}
	tracked, _ := c0(dir).run("ls-files")
	if !strings.Contains(tracked, "history/api") || !strings.Contains(tracked, "history/web") {
		t.Errorf("both histories must be tracked:\n%s", tracked)
	}
}

func c0(dir string) *Client { return New(dir) }

func TestPushToLocalBareRemote(t *testing.T) {
	bare := t.TempDir()
	cmd := exec.Command("git", "init", "--bare", "-b", "main", ".")
	cmd.Dir = bare
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bare init: %s %v", out, err)
	}
	work := initRepo(t)
	c := New(work)
	write(t, work, "history/api/day.jsonl", "{}\n")
	if _, err := c.run("remote", "add", "origin", bare); err != nil {
		t.Fatal(err)
	}
	if err := c.Add("history"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Commit("first"); err != nil {
		t.Fatal(err)
	}
	if err := c.Push("origin"); err != nil {
		t.Fatalf("push to local bare remote failed: %v", err)
	}
}
