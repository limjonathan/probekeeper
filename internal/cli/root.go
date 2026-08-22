package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const version = "0.1.0"

func Execute() error {
	root := newRootCmd()
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return err
	}
	return nil
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "probekeeper",
		Short:         "Git-as-config status page",
		Long:          "probekeeper runs probes defined in a YAML status repo, commits results back to git, manages incidents as commits, and generates a static status site.",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		newInitCmd(),
		newValidateCmd(),
		newRunCmd(),
		newBuildCmd(),
		newServeCmd(),
		newIncidentCmd(),
	)
	return root
}
