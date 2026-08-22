package incident

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

const IncidentsDirName = "incidents"

type State string

const (
	StateInvestigating State = "investigating"
	StateIdentified    State = "identified"
	StateMonitoring    State = "monitoring"
	StateResolved      State = "resolved"
)

func ParseState(s string) (State, error) {
	st := State(s)
	switch st {
	case StateInvestigating, StateIdentified, StateMonitoring, StateResolved:
		return st, nil
	}
	return "", fmt.Errorf("invalid incident state %q (want investigating|identified|monitoring|resolved)", s)
}

func (s *State) UnmarshalYAML(node *yaml.Node) error {
	var str string
	if err := node.Decode(&str); err != nil {
		return err
	}
	parsed, err := ParseState(str)
	if err != nil {
		return fmt.Errorf("line %d: %w", node.Line, err)
	}
	*s = parsed
	return nil
}

type Update struct {
	At     time.Time `yaml:"at"`
	Status State     `yaml:"status"`
	Body   string    `yaml:"body"`
}

type Incident struct {
	Title      string     `yaml:"title"`
	Status     State      `yaml:"status"`
	Affected   []string   `yaml:"affected,omitempty"`
	StartedAt  time.Time  `yaml:"started_at"`
	ResolvedAt *time.Time `yaml:"resolved_at,omitempty"`
	Updates    []Update   `yaml:"updates"`
	File       string     `yaml:"-"`
}

func Save(path string, inc *Incident) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating incidents dir: %w", err)
	}
	data, err := yaml.Marshal(inc)
	if err != nil {
		return fmt.Errorf("marshaling incident: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing incident: %w", err)
	}
	inc.File = path
	return nil
}

func Load(path string) (*Incident, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading incident: %w", err)
	}
	inc := &Incident{}
	dec := yaml.NewDecoder(bytesReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(inc); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filepath.Base(path), err)
	}
	if inc.Title == "" {
		return nil, fmt.Errorf("%s: title is required", filepath.Base(path))
	}
	if inc.StartedAt.IsZero() {
		return nil, fmt.Errorf("%s: started_at is required", filepath.Base(path))
	}
	inc.File = path
	return inc, nil
}
