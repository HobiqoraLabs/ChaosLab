/*
Copyright © 2026 ASN <hobiqora@gmail.com>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var projectPath string
var verbose bool

var rootCmd = &cobra.Command{
	Use:           "chaos",
	Short:         "Local-first chaos engineering laboratory",
	Long:          "Chaos Lab is a private, local-first CLI for defining and safely running reproducible chaos experiments. Run `chaos` in a terminal for the guided menu, or use a subcommand directly. Pass --verbose to log command start and completion events to stderr.",
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runRoot,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			logCommandEvent(cmd, "command started", nil)
		}
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			logCommandEvent(cmd, "command completed", nil)
		}
	},
}

// Execute runs the root command and exits with a non-zero status on failure.
func Execute() {
	command, err := rootCmd.ExecuteC()
	if err != nil {
		if command == nil {
			command = rootCmd
		}
		logCommandEvent(command, "command failed", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = buildVersion()
	rootCmd.PersistentFlags().StringVar(&projectPath, "project", "", "project directory (defaults to the current directory and its parents)")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "log command start and completion events to stderr")
}
