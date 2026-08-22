package history

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Entry struct {
	TS        time.Time `json:"ts"`
	Service   string    `json:"service"`
	OK        bool      `json:"ok"`
	LatencyMS int64     `json:"latency_ms"`
	Error     string    `json:"error,omitempty"`
}

func Append(root, service string, e Entry) (string, error) {
	dir := ServiceDir(root, service)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("creating history dir: %w", err)
	}
	path := DayPath(root, service, e.TS)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return "", fmt.Errorf("opening history file: %w", err)
	}
	defer func() { _ = f.Close() }()
	line, err := json.Marshal(e)
	if err != nil {
		return "", fmt.Errorf("encoding entry: %w", err)
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		return "", fmt.Errorf("writing entry: %w", err)
	}
	return path, nil
}

func ServiceDir(root, service string) string {
	return filepath.Join(root, "history", service)
}

func DayPath(root, service string, ts time.Time) string {
	day := ts.UTC().Format("2006-01-02")
	return filepath.Join(ServiceDir(root, service), day+".jsonl")
}

func ReadService(root, service string) ([]Entry, error) {
	dir := ServiceDir(root, service)
	files, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading history dir: %w", err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })
	var out []Entry
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".jsonl") {
			continue
		}
		entries, err := readDayFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", f.Name(), err)
		}
		out = append(out, entries...)
	}
	return out, nil
}

func readDayFile(path string) ([]Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	out := make([]Entry, 0, len(lines))
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out = append(out, e)
	}
	return out, nil
}
