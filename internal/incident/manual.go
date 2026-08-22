package incident

import (
	"fmt"
	"time"
)

func Open(root, slug, title string, now time.Time) (string, error) {
	path := FilePath(root, slug)
	if _, err := Load(path); err == nil {
		return "", fmt.Errorf("incident file already exists: %s", path)
	}
	inc := &Incident{
		Title:     title,
		Status:    StateInvestigating,
		Affected:  nil,
		StartedAt: now.UTC(),
		Updates: []Update{{
			At:     now.UTC(),
			Status: StateInvestigating,
			Body:   "Incident opened.",
		}},
	}
	if err := Save(path, inc); err != nil {
		return "", err
	}
	return path, nil
}

func AppendUpdate(root, slug string, state State, body string, now time.Time) error {
	path, err := findBySlug(root, slug)
	if err != nil {
		return err
	}
	inc, err := Load(path)
	if err != nil {
		return err
	}
	if inc.Status == StateResolved {
		return fmt.Errorf("incident %q is already resolved", slug)
	}
	inc.Status = state
	inc.Updates = append(inc.Updates, Update{At: now.UTC(), Status: state, Body: body})
	return Save(path, inc)
}

func Resolve(root, slug, body string, now time.Time) error {
	path, err := findBySlug(root, slug)
	if err != nil {
		return err
	}
	inc, err := Load(path)
	if err != nil {
		return err
	}
	if inc.Status == StateResolved {
		return fmt.Errorf("incident %q is already resolved", slug)
	}
	at := now.UTC()
	inc.Status = StateResolved
	inc.ResolvedAt = &at
	if body == "" {
		body = "Resolved."
	}
	inc.Updates = append(inc.Updates, Update{At: at, Status: StateResolved, Body: body})
	return Save(path, inc)
}
