/*
Copyright © 2026 ASN <hobiqora@gmail.com>
*/
package cmd

import "github.com/spf13/cobra"

var experimentCmd = &cobra.Command{
	Use:   "experiment",
	Short: "Define and manage reproducible experiments",
	Long:  "Experiments are project-local definitions. Bounded runs use a local HTTP proxy and affect only requests deliberately sent through it.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(experimentCmd)
}
