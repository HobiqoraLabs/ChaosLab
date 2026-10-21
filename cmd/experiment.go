/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import "github.com/spf13/cobra"

// experimentCmd represents the experiment command
var experimentCmd = &cobra.Command{
	Use:   "experiment",
	Short: "Define and manage reproducible experiments",
	Long:  "Experiments are project-local definitions. Running fault actions is not available yet.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(experimentCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// experimentCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// experimentCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
