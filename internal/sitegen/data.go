package sitegen

import (
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
	"github.com/limjonathan/probekeeper/internal/history"
	"github.com/limjonathan/probekeeper/internal/incident"
)

const (
	StatusUp      = "up"
	StatusDown    = "down"
	StatusUnknown = "unknown"
)

type ServiceView struct {
	Name      string              `json:"name"`
	Status    string              `json:"status"`
	UptimePct float64             `json:"uptime_pct"`
	Samples   int                 `json:"samples"`
	AvgMS     float64             `json:"avg_ms"`
	P95MS     int64               `json:"p95_ms"`
	LastCheck time.Time           `json:"last_check,omitempty"`
	Days      []history.DayBucket `json:"days,omitempty"`
}

type UpdateView struct {
	At     string
	Status string
	Body   string
}

type IncidentView struct {
	Title     string       `json:"title"`
	Status    string       `json:"status"`
	Affected  []string     `json:"affected"`
	StartedAt time.Time    `json:"started_at"`
	Resolved  bool         `json:"resolved"`
	Updates   []UpdateView `json:"updates"`
}

func toUpdateViews(updates []incident.Update) []UpdateView {
	out := make([]UpdateView, 0, len(updates))
	for _, u := range updates {
		out = append(out, UpdateView{
			At:     u.At.UTC().Format("Jan 02 15:04 UTC"),
			Status: string(u.Status),
			Body:   u.Body,
		})
	}
	return out
}

type PageData struct {
	Site      config.Site
	Generated time.Time
	Services  []ServiceView
	Incidents []IncidentView
}

func BuildPageData(root string, cfg *config.Config, now time.Time) (*PageData, error) {
	data := &PageData{
		Site:      cfg.Site,
		Generated: now.UTC(),
	}
	window := time.Duration(cfg.History.RetentionDays) * 24 * time.Hour
	for _, p := range cfg.Probes {
		sv, err := serviceView(root, p.Name, window, now)
		if err != nil {
			return nil, err
		}
		data.Services = append(data.Services, sv)
	}
	list, err := incident.List(root)
	if err != nil {
		return nil, err
	}
	for _, inc := range list {
		data.Incidents = append(data.Incidents, IncidentView{
			Title:     inc.Title,
			Status:    string(inc.Status),
			Affected:  inc.Affected,
			StartedAt: inc.StartedAt,
			Resolved:  inc.Status == incident.StateResolved,
			Updates:   toUpdateViews(inc.Updates),
		})
	}
	return data, nil
}

func serviceView(root, service string, window time.Duration, now time.Time) (ServiceView, error) {
	entries, err := history.ReadService(root, service)
	if err != nil {
		return ServiceView{}, err
	}
	sum := history.Summarize(service, entries, window, now)
	sv := ServiceView{
		Name:      service,
		Status:    StatusUnknown,
		UptimePct: sum.UptimePct,
		Samples:   sum.Samples,
		AvgMS:     sum.AvgMS,
		P95MS:     sum.P95MS,
	}
	if len(entries) > 0 {
		last := entries[len(entries)-1]
		sv.LastCheck = last.TS
		if last.OK {
			sv.Status = StatusUp
		} else {
			sv.Status = StatusDown
		}
	}
	sv.Days = history.DailyBuckets(entries, 90, now)
	return sv, nil
}

func (d *PageData) Overall() string {
	if len(d.Services) == 0 {
		return StatusUnknown
	}
	anyUp := false
	for _, s := range d.Services {
		if s.Status == StatusDown {
			return StatusDown
		}
		if s.Status == StatusUp {
			anyUp = true
		}
	}
	if anyUp {
		return StatusUp
	}
	return StatusUnknown
}
