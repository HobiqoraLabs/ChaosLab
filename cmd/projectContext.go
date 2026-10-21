package cmd

import (
	"os"

	"github.com/amansinghnishad/ChaosLab/internal/project"
)

// currentProject resolves the selected project using the global --project flag or cwd.
func currentProject() (project.Context, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return project.Context{}, err
	}
	return project.Resolve(cwd, projectPath)
}
