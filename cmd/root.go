/*
Copyright © 2026
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var projectPath string

var rootCmd = &cobra.Command{
	Use:          "chaos",
	Short:        "Local-first chaos engineering laboratory",
	Long:         "Chaos Lab is a private, local-first CLI for defining and safely running reproducible chaos experiments. Run `chaos` in a terminal for the guided menu, or use a subcommand directly.",
	SilenceUsage: true,
	RunE:         runRoot,
}

// Execute runs the root command and exits with a non-zero status on failure.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&projectPath, "project", "", "project directory (defaults to the current directory and its parents)")
}
