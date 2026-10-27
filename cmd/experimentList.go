/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/spf13/cobra"
)

// experimentListCmd represents the experimentList command
var experimentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List experiment definitions",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := currentProject()
		if err != nil {
			return err
		}
		experiments, err := definition.ListExperiments(ctx)
		if err != nil {
			return err
		}
		if len(experiments) == 0 {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "No experiments defined yet. Create one with `chaos experiment create NAME --target TARGET`.")
			return err
		}
		for _, experiment := range experiments {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%-20s target=%-16s duration=%-6s fault=%s\n", experiment.Name, experiment.Target, experiment.Duration, describeFault(experiment.Fault)); err != nil {
				return err
			}
		}
		return nil
	},
}

func init() {
	experimentCmd.AddCommand(experimentListCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// experimentListCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// experimentListCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
