package cli

import (
	"errors"
	"time"

	"github.com/spf13/cobra"
)

var (
	errMissingSlug  = errors.New("incident slug is required")
	errMissingBody  = errors.New("incident body is required")
	errMissingState = errors.New("status is required (investigating|identified|monitoring)")
)

func newIncidentOpenCmd() *cobra.Command {
	var title string
	cmd := &cobra.Command{
		Use:   "open <slug>",
		Args:  cobra.ExactArgs(1),
		Short: "Open a new incident file and commit it",
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" {
				return errMissingBody
			}
			return openIncident(args[0], title)
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "human-readable incident title")
	_ = cmd.MarkFlagRequired("title")
	return cmd
}

func newIncidentUpdateCmd() *cobra.Command {
	var (
		state string
		body  string
	)
	cmd := &cobra.Command{
		Use:   "update <slug>",
		Args:  cobra.ExactArgs(1),
		Short: "Append an update to an existing incident",
		RunE: func(cmd *cobra.Command, args []string) error {
			if body == "" {
				return errMissingBody
			}
			if state == "" {
				return errMissingState
			}
			if !isValidIncidentState(state) {
				return errors.New("invalid status: " + state)
			}
			return updateIncident(args[0], state, body)
		},
	}
	cmd.Flags().StringVarP(&state, "status", "s", "", "investigating|identified|monitoring")
	cmd.Flags().StringVarP(&body, "body", "b", "", "update text")
	_ = cmd.MarkFlagRequired("body")
	_ = cmd.MarkFlagRequired("status")
	return cmd
}

func newIncidentResolveCmd() *cobra.Command {
	var body string
	cmd := &cobra.Command{
		Use:   "resolve <slug>",
		Args:  cobra.ExactArgs(1),
		Short: "Mark an incident resolved and commit",
		RunE: func(cmd *cobra.Command, args []string) error {
			if body == "" {
				body = "Resolved"
			}
			return resolveIncident(args[0], body, time.Now().UTC())
		},
	}
	cmd.Flags().StringVarP(&body, "body", "b", "", "resolution note (default: Resolved)")
	return cmd
}
