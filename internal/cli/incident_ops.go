package cli

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/limjonathan/probekeeper/internal/gitutil"
	"github.com/limjonathan/probekeeper/internal/incident"
	"github.com/limjonathan/probekeeper/internal/repo"
)

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func validSlug(slug string) bool {
	return slugRe.MatchString(slug)
}

func openIncident(slug, title string) error {
	root, err := repo.FindRoot(".")
	if err != nil {
		return err
	}
	if !validSlug(slug) {
		return errors.New("slug must be lowercase letters, digits, hyphens")
	}
	path, err := incident.Open(root, slug, title, time.Now())
	if err != nil {
		return err
	}
	return commitIncidentChange(root, path, fmt.Sprintf("incident: open %s — %s", slug, title))
}

func updateIncident(slug, state, body string) error {
	root, err := repo.FindRoot(".")
	if err != nil {
		return err
	}
	st, err := incident.ParseState(state)
	if err != nil {
		return err
	}
	if err := incident.AppendUpdate(root, slug, st, body, time.Now()); err != nil {
		return err
	}
	path, pathErr := incident.FindBySlug(root, slug)
	if pathErr != nil {
		return pathErr
	}
	return commitIncidentChange(root, path, fmt.Sprintf("incident: update %s -> %s", slug, state))
}

func resolveIncident(slug, body string, now time.Time) error {
	root, err := repo.FindRoot(".")
	if err != nil {
		return err
	}
	if err := incident.Resolve(root, slug, body, now); err != nil {
		return err
	}
	path, pathErr := incident.FindBySlug(root, slug)
	if pathErr != nil {
		return pathErr
	}
	return commitIncidentChange(root, path, fmt.Sprintf("incident: resolve %s", slug))
}

func commitIncidentChange(root, path, message string) error {
	g := gitutil.New(root)
	if !g.IsRepo() {
		fmt.Println(path)
		return nil
	}
	if err := g.Add(path); err != nil {
		return err
	}
	hash, err := g.Commit(message)
	if err != nil {
		return err
	}
	fmt.Printf("%s  %s\n", display(hash), message)
	return nil
}

func display(hash string) string {
	if hash == "" {
		return "(uncommitted)"
	}
	return hash
}
