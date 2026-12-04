/*
Copyright © 2026 ASN <hobiqora@gmail.com>
*/
package cmd

import "github.com/spf13/cobra"

var targetCmd = &cobra.Command{
	Use:   "target",
	Short: "Inspect project targets",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(targetCmd)
}
