package cli

import (
	"time"
)

func openIncident(slug, title string) error {
	return errNotImplemented("incident open")
}

func updateIncident(slug, state, body string) error {
	return errNotImplemented("incident update")
}

func resolveIncident(slug, body string, now time.Time) error {
	return errNotImplemented("incident resolve")
}

func isValidIncidentState(state string) bool {
	switch state {
	case "investigating", "identified", "monitoring":
		return true
	}
	return false
}
