/*
Copyright © 2026 ASN <hobiqora@gmail.com>
*/
package cmd

import "github.com/spf13/cobra"

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Inspect the current project",
	Long:  "Project context is read from .chaos/config.yaml. Use --project to select a directory explicitly.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(projectCmd)
}
