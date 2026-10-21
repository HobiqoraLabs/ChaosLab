package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/spf13/cobra"
)

var targetURL string

var targetAddCmd = &cobra.Command{
	Use:   "add NAME",
	Short: "Register a loopback HTTP target in this project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := currentProject()
		if err != nil {
			return err
		}
		path, err := definition.SaveTarget(ctx, definition.Target{
			Version: definition.SchemaVersion,
			Name:    args[0],
			Type:    "http",
			URL:     targetURL,
		})
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Added target %q at %s\n", args[0], path)
		return err
	},
}

func init() {
	targetAddCmd.Flags().StringVar(&targetURL, "url", "", "loopback HTTP service URL (required)")
	_ = targetAddCmd.MarkFlagRequired("url")
	targetCmd.AddCommand(targetAddCmd)
}
