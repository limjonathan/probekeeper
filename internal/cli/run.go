package cli

import (
	"fmt"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
	"github.com/limjonathan/probekeeper/internal/incident"
	"github.com/limjonathan/probekeeper/internal/probe"
	"github.com/limjonathan/probekeeper/internal/repo"
	"github.com/limjonathan/probekeeper/internal/runner"
	"github.com/spf13/cobra"
)

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Lint status.yaml against registries and compile conditions",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := repo.FindRoot(".")
			if err != nil {
				return err
			}
			cfg, err := config.Load(
				root+"/"+repo.ConfigFile,
				config.WithKnownProbeTypes(probe.IDs()),
			)
			if err != nil {
				return err
			}
			if _, err := runner.New(root, cfg, nil); err != nil {
				return err
			}
			if _, err := incident.List(root); err != nil {
				return err
			}
			fmt.Printf("OK: %d probes, %d alerts — config valid\n", len(cfg.Probes), len(cfg.Alerts))
			return nil
		},
	}
}

func newRunCmd() *cobra.Command {
	var (
		commit bool
		push   bool
	)
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Execute all probes once, record history, manage incidents, fire alerts",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := repo.FindRoot(".")
			if err != nil {
				return err
			}
			cfg, err := config.Load(
				root+"/"+repo.ConfigFile,
				config.WithKnownProbeTypes(probe.IDs()),
			)
			if err != nil {
				return err
			}
			r, err := runner.New(root, cfg, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			results, err := r.Cycle(cmd.Context())
			if err != nil {
				return err
			}
			for _, res := range results {
				status := "UP  "
				detail := fmt.Sprintf("%dms", res.LatencyMS)
				if !res.OK {
					status = "DOWN"
				}
				fmt.Printf("%s  %-20s %s", status, res.Service, detail)
				if res.Action != incident.ActionNone {
					fmt.Printf("  [incident %s]", res.Action)
				}
				fmt.Println()
			}
			if commit || push {
				msg := fmt.Sprintf("probe: cycle at %s", time.Now().UTC().Format(time.RFC3339))
				if err := r.Commit(msg); err != nil {
					return err
				}
			}
			if push {
				if err := r.Push("origin"); err != nil {
					return err
				}
				fmt.Println("pushed to origin")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&commit, "commit", false, "commit history and incident changes after the cycle")
	cmd.Flags().BoolVar(&push, "push", false, "commit and push to origin (implies --commit)")
	return cmd
}
