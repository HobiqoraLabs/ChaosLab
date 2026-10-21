package cmd

import (
	"fmt"
	"os"

	projectctx "github.com/amansinghnishad/ChaosLab/internal/project"
	"github.com/spf13/cobra"
)

var projectShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the resolved project context",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get current directory: %w", err)
		}
		ctx, err := projectctx.Resolve(cwd, projectPath)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Name:   %s\nRoot:   %s\nConfig: %s\n", ctx.Config.Name, ctx.Root, ctx.ConfigPath)
		return err
	},
}

func init() {
	projectCmd.AddCommand(projectShowCmd)
}
