package incident

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func bytesReader(data []byte) *bytes.Reader {
	return bytes.NewReader(data)
}

func Dir(root string) string {
	return filepath.Join(root, IncidentsDirName)
}

func SlugFor(service string, ts time.Time) string {
	u := ts.UTC()
	return u.Format("2006-01-02") + "-" + service + "-" + u.Format("150405")
}

func List(root string) ([]*Incident, error) {
	dir := Dir(root)
	files, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading incidents dir: %w", err)
	}
	var out []*Incident
	for _, f := range files {
		if f.IsDir() || (!strings.HasSuffix(f.Name(), ".yaml") && !strings.HasSuffix(f.Name(), ".yml")) {
			continue
		}
		inc, err := Load(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, fmt.Errorf("loading incident: %w", err)
		}
		out = append(out, inc)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.After(out[j].StartedAt) })
	return out, nil
}

func FindOpenByService(root, service string) (*Incident, error) {
	list, err := List(root)
	if err != nil {
		return nil, err
	}
	for _, inc := range list {
		if inc.Status == StateResolved {
			continue
		}
		for _, a := range inc.Affected {
			if a == service {
				return inc, nil
			}
		}
	}
	return nil, nil
}

func FindBySlug(root, slug string) (string, error) {
	return findBySlug(root, slug)
}

func findBySlug(root, slug string) (string, error) {
	dir := Dir(root)
	exact := filepath.Join(dir, slug+".yaml")
	if _, err := os.Stat(exact); err == nil {
		return exact, nil
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*-"+slug+".yaml"))
	if err != nil {
		return "", fmt.Errorf("matching slug: %w", err)
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, filepath.Base(m))
		}
		return "", fmt.Errorf("ambiguous slug %q matches: %s", slug, strings.Join(names, ", "))
	}
	return "", fmt.Errorf("no incident found for slug %q", slug)
}
