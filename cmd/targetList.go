/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/spf13/cobra"
)

// targetListCmd represents the targetList command
var targetListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured targets",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := currentProject()
		if err != nil {
			return err
		}
		targets, err := definition.ListTargets(ctx)
		if err != nil {
			return err
		}
		if len(targets) == 0 {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "No targets configured. Add one with `chaos target add NAME --url http://localhost:PORT`.")
			return err
		}
		for _, target := range targets {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%-20s %-6s %s\n", target.Name, target.Type, target.URL); err != nil {
				return err
			}
		}
		return nil
	},
}

func init() {
	targetCmd.AddCommand(targetListCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// targetListCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// targetListCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
