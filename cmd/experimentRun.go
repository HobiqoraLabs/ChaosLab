/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/spf13/cobra"
)

// experimentRunCmd represents the experimentRun command
var experimentRunCmd = &cobra.Command{
	Use:   "run [experiment]",
	Short: "Run a named experiment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := currentProject()
		if err != nil {
			return err
		}
		experiment, err := definition.ValidateExperimentFile(ctx, args[0])
		if err != nil {
			return err
		}
		return fmt.Errorf("experiment %q is valid, but the execution engine is not implemented yet; no fault was applied", experiment.Name)
	},
}

func init() {
	experimentCmd.AddCommand(experimentRunCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// experimentRunCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// experimentRunCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
