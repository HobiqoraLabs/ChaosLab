// Package safety builds read-only experiment previews before the execution engine exists.
package safety

import (
	"fmt"
	"time"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/project"
)

// Plan is a validated, non-executable preview of one experiment and its target.
type Plan struct {
	ProjectName string
	ProjectRoot string
	Experiment  definition.Experiment
	Target      definition.Target
	Duration    time.Duration
	MaxDuration time.Duration
	Checks      []string
	NotChecked  []string
}

// BuildPlan loads and validates a project-local experiment and target without
// contacting the target or starting any fault action.
func BuildPlan(ctx project.Context, experimentName string) (Plan, error) {
	experiment, err := definition.ValidateExperimentFile(ctx, experimentName)
	if err != nil {
		return Plan{}, err
	}
	target, err := definition.LoadTarget(ctx, experiment.Target)
	if err != nil {
		return Plan{}, fmt.Errorf("load experiment target: %w", err)
	}
	duration, err := time.ParseDuration(experiment.Duration)
	if err != nil {
		return Plan{}, fmt.Errorf("parse validated experiment duration: %w", err)
	}

	return Plan{
		ProjectName: ctx.Config.Name,
		ProjectRoot: ctx.Root,
		Experiment:  experiment,
		Target:      target,
		Duration:    duration,
		MaxDuration: definition.MaxExperimentLength,
		Checks: []string{
			"project context was resolved from --project or a .chaos/config.yaml marker",
			"experiment schema and target reference are valid",
			"target is a loopback HTTP endpoint",
			fmt.Sprintf("duration is within the %s maximum", definition.MaxExperimentLength),
			"fault parameters are within configured limits",
		},
		NotChecked: []string{
			"target reachability and service health (no network request was made)",
			"fault execution and recovery (execution engine is not implemented)",
		},
	}, nil
}
