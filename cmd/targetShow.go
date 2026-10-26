package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/spf13/cobra"
)

var targetShowCmd = &cobra.Command{
	Use:   "show NAME",
	Short: "Show a registered target without contacting it",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := currentProject()
		if err != nil {
			return err
		}
		target, err := definition.LoadTarget(ctx, args[0])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Target:  %s\nType:    %s\nURL:     %s\nProject: %s\n", target.Name, target.Type, target.URL, ctx.Config.Name)
		return err
	},
}

func init() {
	targetCmd.AddCommand(targetShowCmd)
}
