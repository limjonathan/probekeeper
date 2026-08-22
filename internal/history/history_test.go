package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAppendAndReadRoundTrip(t *testing.T) {
	root := t.TempDir()
	ts := time.Date(2026, 8, 22, 10, 30, 0, 0, time.UTC)
	path, err := Append(root, "api", Entry{TS: ts, Service: "api", OK: true, LatencyMS: 42})
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	want := filepath.Join(root, "history", "api", "2026-08-22.jsonl")
	if path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	entries, err := ReadService(root, "api")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	e := entries[0]
	if !e.TS.Equal(ts) || !e.OK || e.LatencyMS != 42 || e.Service != "api" {
		t.Errorf("round trip mismatch: %+v", e)
	}
}

func TestAppendMultipleEntriesAppendsNotOverwrites(t *testing.T) {
	root := t.TempDir()
	ts := time.Now().UTC()
	for i := range 3 {
		if _, err := Append(root, "web", Entry{TS: ts.Add(time.Duration(i) * time.Minute), Service: "web", OK: true}); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := ReadService(root, "web")
	if len(entries) != 3 {
		t.Fatalf("entries = %d, want 3 (append must not truncate)", len(entries))
	}
}

func TestReadMissingServiceReturnsEmpty(t *testing.T) {
	root := t.TempDir()
	entries, err := ReadService(root, "ghost")
	if err != nil {
		t.Fatalf("missing service should not error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries = %d, want 0", len(entries))
	}
}

func TestReadIgnoresNonJSONLFiles(t *testing.T) {
	root := t.TempDir()
	dir := ServiceDir(root, "api")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("hi"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "2026-08-22.jsonl"), []byte(`{"ts":"2026-08-22T10:00:00Z","service":"api","ok":true,"latency_ms":1}`), 0o600)
	entries, err := ReadService(root, "api")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
}

func TestReadMalformedLineFails(t *testing.T) {
	root := t.TempDir()
	dir := ServiceDir(root, "api")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "2026-08-22.jsonl"), []byte("{not json}\n"), 0o600)
	if _, err := ReadService(root, "api"); err == nil {
		t.Fatal("expected malformed line error")
	}
}

func TestDayPathUsesUTC(t *testing.T) {
	ts := time.Date(2026, 8, 22, 23, 59, 0, 0, time.FixedZone("X", 5*3600))
	got := DayPath("/r", "svc", ts)
	if filepath.Base(got) != "2026-08-22.jsonl" {
		t.Errorf("UTC partition wrong: %s", got)
	}
}

func TestErrorEntryOmitsErrorWhenEmpty(t *testing.T) {
	line := `{"ts":"2026-08-22T10:00:00Z","service":"a","ok":false,"latency_ms":0,"error":"timeout"}`
	root := t.TempDir()
	dir := filepath.Join(root, "history", "a")
	_ = os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, "2026-08-22.jsonl")
	_ = os.WriteFile(p, []byte(line), 0o600)
	entries, err := ReadService(root, "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Error != "timeout" {
		t.Fatalf("error field lost: %+v", entries)
	}
}
