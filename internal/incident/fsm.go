package incident

import (
	"fmt"
	"path/filepath"
	"time"
)

type Action string

const (
	ActionNone     Action = "none"
	ActionOpened   Action = "opened"
	ActionResolved Action = "resolved"
)

type Manager struct {
	root              string
	failureThreshold  int
	recoveryThreshold int
	now               func() time.Time
	open              map[string]*Incident
	fails             map[string]int
	recovers          map[string]int
	loaded            map[string]bool
}

func NewManager(root string, failureThreshold, recoveryThreshold int) *Manager {
	if failureThreshold < 1 {
		failureThreshold = 1
	}
	if recoveryThreshold < 1 {
		recoveryThreshold = 1
	}
	return &Manager{
		root:              root,
		failureThreshold:  failureThreshold,
		recoveryThreshold: recoveryThreshold,
		now:               func() time.Time { return time.Now().UTC() },
		open:              map[string]*Incident{},
		fails:             map[string]int{},
		recovers:          map[string]int{},
		loaded:            map[string]bool{},
	}
}

func (m *Manager) Observe(manages bool, service string, ok bool) (Action, string, error) {
	if !manages {
		return ActionNone, "", nil
	}
	m.loadOpenOnce(service)
	if !ok {
		return m.observeFailure(service)
	}
	return m.observeRecovery(service)
}

func (m *Manager) SeedFailures(service string, count int) {
	if count <= 0 {
		return
	}
	if _, tracked := m.fails[service]; !tracked {
		m.fails[service] = count
	}
}

func (m *Manager) loadOpenOnce(service string) {
	if m.loaded[service] {
		return
	}
	m.loaded[service] = true
	inc, err := FindOpenByService(m.root, service)
	if err != nil || inc == nil {
		return
	}
	m.open[service] = inc
}

func (m *Manager) observeFailure(service string) (Action, string, error) {
	m.recovers[service] = 0
	m.fails[service]++
	inc := m.open[service]
	if inc != nil || m.fails[service] < m.failureThreshold {
		return ActionNone, "", nil
	}
	now := m.now().UTC()
	newIncident := &Incident{
		Title:     fmt.Sprintf("%s is down", service),
		Status:    StateInvestigating,
		Affected:  []string{service},
		StartedAt: now,
		Updates: []Update{{
			At:     now,
			Status: StateInvestigating,
			Body:   fmt.Sprintf("Automatically opened after %d consecutive failed checks.", m.fails[service]),
		}},
	}
	path := FilePath(m.root, SlugFor(service, now))
	if err := Save(path, newIncident); err != nil {
		return ActionNone, "", fmt.Errorf("opening incident: %w", err)
	}
	m.open[service] = newIncident
	return ActionOpened, path, nil
}

func (m *Manager) observeRecovery(service string) (Action, string, error) {
	m.fails[service] = 0
	inc := m.open[service]
	if inc == nil {
		return ActionNone, "", nil
	}
	m.recovers[service]++
	if m.recovers[service] < m.recoveryThreshold {
		return ActionNone, "", nil
	}
	now := m.now().UTC()
	inc.Status = StateResolved
	inc.ResolvedAt = &now
	inc.Updates = append(inc.Updates, Update{
		At:     now,
		Status: StateResolved,
		Body:   fmt.Sprintf("Automatically resolved after %d consecutive successful checks.", m.recovers[service]),
	})
	if err := Save(inc.File, inc); err != nil {
		return ActionNone, "", fmt.Errorf("resolving incident: %w", err)
	}
	delete(m.open, service)
	m.recovers[service] = 0
	return ActionResolved, inc.File, nil
}

func FilePath(root, slug string) string {
	return filepath.Join(Dir(root), slug+".yaml")
}
