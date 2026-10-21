/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// experimentStopCmd represents the experimentStop command
var experimentStopCmd = &cobra.Command{
	Use:   "stop [experiment]",
	Short: "Stop an active experiment",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("experiment stopping is not implemented yet; there is no active Chaos Lab run")
	},
}

func init() {
	experimentCmd.AddCommand(experimentStopCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// experimentStopCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// experimentStopCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
