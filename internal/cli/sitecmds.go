package cli

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
	"github.com/limjonathan/probekeeper/internal/repo"
	"github.com/limjonathan/probekeeper/internal/sitegen"
	"github.com/spf13/cobra"
)

const initTemplate = `site:
  title: My Status
probes:
  - name: example-web
    type: http
    target: https://example.com
    interval: 60s
    timeout: 10s
    conditions:
      - "STATUS == 200"
incident:
  failure_threshold: 3
  recovery_threshold: 2
`

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [dir]",
		Args:  cobra.MaximumNArgs(1),
		Short: "Scaffold a new probekeeper status repo",
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			path, err := scaffold(dir)
			if err != nil {
				return err
			}
			fmt.Printf("created %s\nnext: edit it, then run `probekeeper validate`\n", path)
			return nil
		},
	}
}

func scaffold(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("creating dir: %w", err)
	}
	path := dir + string(os.PathSeparator) + repo.ConfigFile
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s already exists", path)
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := os.WriteFile(path, []byte(initTemplate), 0o600); err != nil {
		return "", fmt.Errorf("writing %s: %w", repo.ConfigFile, err)
	}
	return path, nil
}

func newBuildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "build",
		Short: "Generate the static status site from the repo",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := repo.FindRoot(".")
			if err != nil {
				return err
			}
			cfg, err := config.Load(root+"/"+repo.ConfigFile, config.WithKnownProbeTypes(nil))
			if err != nil {
				return err
			}
			out := root + string(os.PathSeparator) + "site"
			if err := sitegen.Generate(root, cfg, out, time.Now()); err != nil {
				return err
			}
			fmt.Printf("site generated at %s\n", out)
			return nil
		},
	}
}

func newServeCmd() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Preview the generated site locally (run build first)",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := repo.FindRoot(".")
			if err != nil {
				return err
			}
			siteDir := root + string(os.PathSeparator) + "site"
			if _, err := os.Stat(siteDir + string(os.PathSeparator) + "index.html"); err != nil {
				return fmt.Errorf("no generated site found at %s — run `probekeeper build` first", siteDir)
			}
			fmt.Printf("serving %s at http://%s\n", siteDir, addr)
			srv := &http.Server{Addr: addr, Handler: siteHandler(siteDir), ReadHeaderTimeout: 10 * time.Second}
			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "listen address")
	return cmd
}

func siteHandler(dir string) http.Handler {
	return http.FileServer(http.Dir(dir))
}
