package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/safety"
	"github.com/spf13/cobra"
)

var experimentPlanCmd = &cobra.Command{
	Use:   "plan NAME",
	Short: "Preview a validated experiment without running it",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := currentProject()
		if err != nil {
			return err
		}
		plan, err := safety.BuildPlan(ctx, args[0])
		if err != nil {
			return err
		}

		out := cmd.OutOrStdout()
		if _, err := fmt.Fprintf(out, "Experiment plan: %s\nProject: %s\nProject root: %s\nTarget: %s (%s)\nURL: %s\nFault: %s\n", plan.Experiment.Name, plan.ProjectName, plan.ProjectRoot, plan.Target.Name, plan.Target.Type, plan.Target.URL, plan.Experiment.Fault.Type); err != nil {
			return err
		}
		switch plan.Experiment.Fault.Type {
		case "latency":
			if _, err := fmt.Fprintf(out, "Delay: %s (maximum %s)\n", plan.Experiment.Fault.Delay, definition.MaxLatencyDelay); err != nil {
				return err
			}
		case "error-rate":
			if _, err := fmt.Fprintf(out, "Probability: %g (%.1f%%; allowed >0 and <=1)\n", plan.Experiment.Fault.Probability, plan.Experiment.Fault.Probability*100); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(out, "Planned duration: %s (maximum %s)\nRequest limits: %d total, %d in any rolling second, %d concurrent\n\nValidated:\n", plan.Duration, plan.MaxDuration, plan.MaxRequests, plan.MaxRequestsPerSecond, plan.MaxConcurrentRequests); err != nil {
			return err
		}
		for _, check := range plan.Checks {
			if _, err := fmt.Fprintf(out, "  ✓ %s\n", check); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(out, "\nNot checked:"); err != nil {
			return err
		}
		for _, check := range plan.NotChecked {
			if _, err := fmt.Fprintf(out, "  - %s\n", check); err != nil {
				return err
			}
		}
		_, err = fmt.Fprintln(out, "\nStatus: preview only; no network request or fault action was made.")
		return err
	},
}

func init() {
	experimentCmd.AddCommand(experimentPlanCmd)
}
