/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import "github.com/spf13/cobra"

// projectCmd represents the project command
var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Inspect the current project",
	Long: `Project context is read from .chaos/config.yaml. Use --project to select a directory explicitly.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(projectCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// projectCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// projectCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
