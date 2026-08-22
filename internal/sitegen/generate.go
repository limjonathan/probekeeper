package sitegen

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

func Generate(root string, cfg *config.Config, outDir string, now time.Time) error {
	data, err := BuildPageData(root, cfg, now)
	if err != nil {
		return fmt.Errorf("building page data: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("creating site dir: %w", err)
	}
	tmpl, err := template.ParseFS(templateFS, "templates/*.tmpl")
	if err != nil {
		return fmt.Errorf("parsing templates: %w", err)
	}
	if err := renderToFile(tmpl, "index.html.tmpl", filepath.Join(outDir, "index.html"), data); err != nil {
		return err
	}
	if err := writeStatusJSON(filepath.Join(outDir, "api", "status.json"), data); err != nil {
		return err
	}
	badgesDir := filepath.Join(outDir, "badges")
	if err := os.MkdirAll(badgesDir, 0o755); err != nil {
		return fmt.Errorf("creating badges dir: %w", err)
	}
	overall := data.Overall()
	if err := writeBadge(filepath.Join(badgesDir, "status.svg"), cfg.Site.Title, overall); err != nil {
		return err
	}
	for _, sv := range data.Services {
		if err := writeBadge(filepath.Join(badgesDir, sv.Name+".svg"), sv.Name, sv.Status); err != nil {
			return err
		}
	}
	return nil
}

func renderToFile(tmpl *template.Template, name, path string, data any) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Base(path), err)
	}
	defer func() { _ = f.Close() }()
	if err := tmpl.ExecuteTemplate(f, name, data); err != nil {
		return fmt.Errorf("rendering %s: %w", name, err)
	}
	return nil
}

type StatusAPI struct {
	Generated string         `json:"generated"`
	Site      string         `json:"site"`
	Overall   string         `json:"overall"`
	Services  []ServiceView  `json:"services"`
	Incidents []IncidentView `json:"incidents"`
}

func writeStatusJSON(path string, data *PageData) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	api := StatusAPI{
		Generated: data.Generated.Format(time.RFC3339),
		Site:      data.Site.Title,
		Overall:   data.Overall(),
		Services:  data.Services,
		Incidents: data.Incidents,
	}
	payload, err := json.MarshalIndent(api, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(payload, '\n'), 0o644)
}

func writeBadge(path, label, status string) error {
	svg := renderBadge(label, statusValue(ServiceView{Status: status, UptimePct: 100}), badgeColor(status))
	return os.WriteFile(path, []byte(svg), 0o644)
}
