/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// experimentRunTestCmd represents the experimentRunTest command
var experimentRunTestCmd = &cobra.Command{
	Use:    "test",
	Short:  "Legacy scaffold command (disabled)",
	Hidden: true,
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("this legacy scaffold command is disabled")
	},
}

func init() {
	experimentRunCmd.AddCommand(experimentRunTestCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// experimentRunTestCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// experimentRunTestCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
