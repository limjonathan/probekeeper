package runner

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/limjonathan/probekeeper/internal/alert"
	"github.com/limjonathan/probekeeper/internal/cond"
	"github.com/limjonathan/probekeeper/internal/config"
	"github.com/limjonathan/probekeeper/internal/gitutil"
	"github.com/limjonathan/probekeeper/internal/history"
	"github.com/limjonathan/probekeeper/internal/incident"
	"github.com/limjonathan/probekeeper/internal/probe"
)

type ServiceResult struct {
	Service   string
	OK        bool
	LatencyMS int64
	Error     string
	Action    incident.Action
}

type Runner struct {
	root         string
	cfg          *config.Config
	conds        map[string]*cond.Set
	mgr          *incident.Manager
	git          *gitutil.Client
	now          func() time.Time
	stdout       io.Writer
	prevDown     map[string]bool
	alertsByID   map[string]config.Alert
	changedPaths []string
}

func New(root string, cfg *config.Config, stdout io.Writer) (*Runner, error) {
	for id, def := range cfg.Plugins.Probes {
		if err := probe.RegisterExternal(id, def.Path); err != nil {
			return nil, fmt.Errorf("registering probe plugin: %w", err)
		}
	}
	for id, def := range cfg.Plugins.Alerts {
		if err := alert.RegisterExternal(id, def.Path); err != nil {
			return nil, fmt.Errorf("registering alert plugin: %w", err)
		}
	}
	r := &Runner{
		root:       root,
		cfg:        cfg,
		conds:      make(map[string]*cond.Set, len(cfg.Probes)),
		mgr:        incident.NewManager(root, cfg.Incident.FailureThreshold, cfg.Incident.RecoveryThreshold),
		git:        gitutil.New(root),
		now:        func() time.Time { return time.Now().UTC() },
		stdout:     stdout,
		prevDown:   map[string]bool{},
		alertsByID: map[string]config.Alert{},
	}
	for _, a := range cfg.Alerts {
		if _, err := alert.Get(a.Type); err != nil {
			return nil, fmt.Errorf("alert %q: %w", a.ID, err)
		}
		r.alertsByID[a.ID] = a
	}
	for _, p := range cfg.Probes {
		set, err := cond.Compile(p.Conditions)
		if err != nil {
			return nil, fmt.Errorf("probe %q: %w", p.Name, err)
		}
		r.conds[p.Name] = set
		if p.ManagesIncidents {
			r.seedFailureStreak(p.Name)
		}
	}
	return r, nil
}

func (r *Runner) seedFailureStreak(service string) {
	entries, err := history.ReadService(r.root, service)
	if err != nil {
		return
	}
	streak := 0
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].OK {
			break
		}
		streak++
	}
	r.mgr.SeedFailures(service, streak)
}

func (r *Runner) SetNow(f func() time.Time) { r.now = f }

func (r *Runner) Cycle(ctx context.Context) ([]ServiceResult, error) {
	results := make([]ServiceResult, 0, len(r.cfg.Probes))
	for _, p := range r.cfg.Probes {
		res := r.runProbe(ctx, p)
		results = append(results, res)
	}
	return results, nil
}

func (r *Runner) runProbe(ctx context.Context, p config.Probe) ServiceResult {
	res := ServiceResult{Service: p.Name, OK: true}
	impl, err := probe.Get(p.Type)
	if err != nil {
		res.OK = false
		res.Error = err.Error()
		r.recordFailure(p, &res)
		return res
	}
	vars, checkErr := probe.WithRetries(ctx, p.Retries, func() (probe.Vars, error) {
		return impl.Check(ctx, p.Target, p.Timeout.Duration())
	})
	if checkErr == nil && !r.conds[p.Name].Empty() {
		var passed bool
		passed, checkErr = r.conds[p.Name].Evaluate(vars)
		if checkErr == nil && !passed {
			checkErr = fmt.Errorf("conditions not met")
		}
	} else if checkErr == nil {
		if err := defaultStatusCheck(vars); err != nil {
			checkErr = err
		}
	}
	if checkErr != nil {
		res.OK = false
		res.Error = checkErr.Error()
	} else {
		res.LatencyMS = latencyOf(vars)
	}
	entry := history.Entry{
		TS:        r.now(),
		Service:   p.Name,
		OK:        res.OK,
		LatencyMS: res.LatencyMS,
		Error:     res.Error,
	}
	path, err := history.Append(r.root, p.Name, entry)
	if err != nil {
		if r.stdout != nil {
			fmt.Fprintf(r.stdout, "warn: %v\n", err)
		}
	} else {
		r.changedPaths = append(r.changedPaths, path)
	}
	wasDown := r.isDown(p.Name)
	action, incPath := r.observeIncidents(p, res.OK)
	res.Action = action
	if incPath != "" {
		r.changedPaths = append(r.changedPaths, incPath)
	}
	r.dispatchAlerts(p, res.OK, action, wasDown)
	return res
}

func (r *Runner) recordFailure(p config.Probe, res *ServiceResult) {
	action, _ := r.observeIncidents(p, false)
	res.Action = action
}

func (r *Runner) observeIncidents(p config.Probe, ok bool) (incident.Action, string) {
	action, path, err := r.mgr.Observe(p.ManagesIncidents, p.Name, ok)
	if err != nil {
		if r.stdout != nil {
			fmt.Fprintf(r.stdout, "warn: incident management: %v\n", err)
		}
		return incident.ActionNone, ""
	}
	return action, path
}

func latencyOf(vars probe.Vars) int64 {
	switch v := vars["RESPONSE_TIME"].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	}
	return 0
}

func defaultStatusCheck(vars probe.Vars) error {
	status, ok := vars["STATUS"].(int)
	if !ok {
		return nil
	}
	if status < 200 || status > 399 {
		return fmt.Errorf("unexpected status %d", status)
	}
	return nil
}

func (r *Runner) dispatchAlerts(p config.Probe, ok bool, action incident.Action, wasDown bool) {
	if ok && wasDown {
		r.sendAlerts(p, alert.Payload{
			Service:  p.Name,
			Title:    fmt.Sprintf("[RECOVERED] %s", p.Name),
			Body:     "Service checks are passing again.",
			Severity: alert.SeverityRecovered,
			At:       r.now(),
		})
		r.prevDown[p.Name] = false
		return
	}
	if !ok && !wasDown {
		r.sendAlerts(p, alert.Payload{
			Service:  p.Name,
			Title:    fmt.Sprintf("[DOWN] %s", p.Name),
			Body:     "Service checks are failing.",
			Severity: alert.SeverityDown,
			At:       r.now(),
		})
		r.prevDown[p.Name] = true
	}
}

func (r *Runner) isDown(service string) bool {
	if d, seen := r.prevDown[service]; seen {
		return d
	}
	open, err := incident.FindOpenByService(r.root, service)
	down := err == nil && open != nil
	r.prevDown[service] = down
	return down
}

func (r *Runner) sendAlerts(p config.Probe, payload alert.Payload) {
	for _, ref := range p.Alerts {
		cfg, ok := r.alertsByID[ref]
		if !ok {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		if err := alert.Send(ctx, cfg, payload); err != nil && r.stdout != nil {
			fmt.Fprintf(r.stdout, "warn: %v\n", err)
		}
		cancel()
	}
}

func (r *Runner) Commit(message string) error {
	if len(r.changedPaths) == 0 {
		return nil
	}
	if !r.git.IsRepo() {
		return fmt.Errorf("not a git repository: %s", r.root)
	}
	targets := map[string]bool{}
	for _, p := range r.changedPaths {
		rel, err := filepath.Rel(r.root, p)
		if err != nil {
			return fmt.Errorf("resolving changed path: %w", err)
		}
		top := strings.SplitN(rel, string(filepath.Separator), 2)[0]
		targets[filepath.Join(r.root, top)] = true
	}
	paths := make([]string, 0, len(targets))
	for dir := range targets {
		paths = append(paths, dir)
	}
	if err := r.git.Add(paths...); err != nil {
		return err
	}
	hash, err := r.git.Commit(message)
	if err != nil {
		return err
	}
	r.changedPaths = nil
	if hash != "" && r.stdout != nil {
		fmt.Fprintf(r.stdout, "committed %s — %s\n", hash, message)
	}
	return nil
}

func (r *Runner) Push(remote string) error {
	return r.git.Push(remote)
}
