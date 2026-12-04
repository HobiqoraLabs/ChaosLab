/*
Copyright © 2026 ASN <hobiqora@gmail.com>
*/
package cmd

import (
	"fmt"

	"github.com/HobiqoraLabs/ChaosLab/internal/engine"
	"github.com/spf13/cobra"
)

var experimentStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the active experiment in this project",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectCtx, err := currentProject()
		if err != nil {
			return err
		}
		result, err := engine.Stop(projectCtx)
		if err != nil {
			return err
		}
		if result.StaleStateRemoved {
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Removed stale state for an exited experiment.\nRun log: %s\n", result.LogPath)
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Stop request sent to the active experiment.\nRun log: %s\n", result.LogPath)
		return err
	},
}

func init() {
	experimentCmd.AddCommand(experimentStopCmd)
}
