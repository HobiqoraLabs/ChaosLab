package cmd

import (
	"fmt"
	"os"

	"github.com/amansinghnishad/ChaosLab/internal/project"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a project in the current or specified directory",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		directory := projectPath
		if directory == "" {
			var err error
			directory, err = os.Getwd()
			if err != nil {
				return fmt.Errorf("get current directory: %w", err)
			}
		}
		configPath, err := project.Init(directory)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Initialized Chaos Lab project at %s\n", configPath)
		return err
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
