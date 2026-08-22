package repo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindRootFindsConfigUpward(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "status.yaml"), []byte("site:\n  title: t\nprobes: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := FindRoot(nested)
	if err != nil {
		t.Fatalf("find from nested dir: %v", err)
	}
	if got != root {
		t.Errorf("root = %q, want %q", got, root)
	}
}

func TestFindRootMissing(t *testing.T) {
	if _, err := FindRoot(t.TempDir()); err == nil {
		t.Fatal("expected error when no status.yaml exists upward")
	}
}

func TestIncidentsPath(t *testing.T) {
	p := IncidentsPath("/r")
	if filepath.Base(p) != "incidents" {
		t.Errorf("path = %q", p)
	}
}
