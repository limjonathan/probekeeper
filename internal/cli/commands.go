package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

func errNotImplemented(stage string) error {
	return errors.New(stage + ": not implemented yet")
}

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [dir]",
		Args:  cobra.MaximumNArgs(1),
		Short: "Scaffold a new probekeeper status repo",
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented("init")
		},
	}
}

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Lint status.yaml and incident files",
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented("validate")
		},
	}
}

func newRunCmd() *cobra.Command {
	var commitInterval string
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Execute all probes once and record results",
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented("run")
		},
	}
	cmd.Flags().StringVar(&commitInterval, "commit-interval", "", "batch commits every duration (e.g. 5m); empty disables committing")
	return cmd
}

func newBuildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "build",
		Short: "Generate the static status site from the repo",
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented("build")
		},
	}
}

func newServeCmd() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Preview the generated site locally",
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented("serve")
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "listen address")
	return cmd
}

func newIncidentCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "incident",
		Short: "Manage incidents manually",
	}
	root.AddCommand(
		newIncidentOpenCmd(),
		newIncidentUpdateCmd(),
		newIncidentResolveCmd(),
	)
	return root
}
