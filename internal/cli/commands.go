package cli

import (
	"github.com/spf13/cobra"
)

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
