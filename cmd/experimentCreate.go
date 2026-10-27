package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/spf13/cobra"
)

var experimentTarget string
var experimentDuration string
var experimentFaultType string
var experimentDelay string
var experimentProbability float64

var experimentCreateCmd = &cobra.Command{
	Use:   "create NAME",
	Short: "Create a project-local experiment definition",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if experimentFaultType == "latency" && cmd.Flags().Changed("probability") {
			return fmt.Errorf("--probability can only be used with --fault=error-rate")
		}
		if experimentFaultType == "error-rate" && cmd.Flags().Changed("delay") {
			return fmt.Errorf("--delay can only be used with --fault=latency")
		}
		ctx, err := currentProject()
		if err != nil {
			return err
		}
		fault := definition.Fault{Type: experimentFaultType}
		switch experimentFaultType {
		case "latency":
			fault.Delay = experimentDelay
		case "error-rate":
			fault.Probability = experimentProbability
		}
		path, err := definition.SaveExperiment(ctx, definition.Experiment{
			Version:  definition.SchemaVersion,
			Name:     args[0],
			Target:   experimentTarget,
			Duration: experimentDuration,
			Fault:    fault,
		})
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created experiment %q at %s\nPreview it with `chaos experiment plan %s`; run it with `chaos experiment run %s`.\n", args[0], path, args[0], args[0])
		return err
	},
}

func init() {
	experimentCreateCmd.Flags().StringVar(&experimentTarget, "target", "", "registered target name (required)")
	experimentCreateCmd.Flags().StringVar(&experimentDuration, "duration", "30s", "maximum experiment duration (up to 5m)")
	experimentCreateCmd.Flags().StringVar(&experimentFaultType, "fault", "latency", "fault shape: latency or error-rate")
	experimentCreateCmd.Flags().StringVar(&experimentDelay, "delay", "200ms", "latency delay when --fault=latency (up to 10s)")
	experimentCreateCmd.Flags().Float64Var(&experimentProbability, "probability", 0, "error probability from 0 to 1 when --fault=error-rate")
	_ = experimentCreateCmd.MarkFlagRequired("target")
	experimentCmd.AddCommand(experimentCreateCmd)
}
