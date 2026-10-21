package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/spf13/cobra"
)

var experimentValidateCmd = &cobra.Command{
	Use:   "validate NAME",
	Short: "Validate an experiment definition and its target reference",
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
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Experiment %q is valid.\nTarget: %s\nDuration: %s\nFault: %s\nThis command did not apply a fault.\n", experiment.Name, experiment.Target, experiment.Duration, experiment.Fault.Type)
		return err
	},
}

func init() {
	experimentCmd.AddCommand(experimentValidateCmd)
}
