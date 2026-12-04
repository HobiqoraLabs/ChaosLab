package definition

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/HobiqoraLabs/ChaosLab/internal/project"
	"go.yaml.in/yaml/v3"
)

// SaveTarget writes a new target definition and refuses to replace an existing file.
func SaveTarget(ctx project.Context, target Target) (string, error) {
	if err := ValidateTarget(target); err != nil {
		return "", err
	}
	path := filepath.Join(ctx.Root, ".chaos", "targets", target.Name+".yaml")
	data, err := yaml.Marshal(target)
	if err != nil {
		return "", fmt.Errorf("encode target: %w", err)
	}
	if err := writeNewFile(path, data); err != nil {
		return "", fmt.Errorf("save target: %w", err)
	}
	return path, nil
}

// LoadTarget reads and validates a target definition by its project-local name.
func LoadTarget(ctx project.Context, name string) (Target, error) {
	if err := validateName(name); err != nil {
		return Target{}, fmt.Errorf("invalid target name: %w", err)
	}
	path := filepath.Join(ctx.Root, ".chaos", "targets", name+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return Target{}, fmt.Errorf("read target %q: %w", name, err)
	}
	var target Target
	if err := yaml.Unmarshal(data, &target); err != nil {
		return Target{}, fmt.Errorf("parse target %q: %w", name, err)
	}
	if target.Name != name {
		return Target{}, fmt.Errorf("target file %s declares name %q", path, target.Name)
	}
	if err := ValidateTarget(target); err != nil {
		return Target{}, fmt.Errorf("validate target %q: %w", name, err)
	}
	return target, nil
}

// ListTargets loads every YAML target in the project in stable name order.
func ListTargets(ctx project.Context) ([]Target, error) {
	paths, err := filepath.Glob(filepath.Join(ctx.Root, ".chaos", "targets", "*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("find target definitions: %w", err)
	}
	sort.Strings(paths)
	targets := make([]Target, 0, len(paths))
	for _, path := range paths {
		name := filepath.Base(path[:len(path)-len(filepath.Ext(path))])
		target, err := LoadTarget(ctx, name)
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}
	return targets, nil
}

// SaveExperiment writes a new experiment after checking its target reference.
func SaveExperiment(ctx project.Context, experiment Experiment) (string, error) {
	if err := ValidateExperiment(experiment); err != nil {
		return "", err
	}
	if _, err := LoadTarget(ctx, experiment.Target); err != nil {
		return "", fmt.Errorf("experiment target is unavailable: %w", err)
	}
	path := filepath.Join(ctx.Root, ".chaos", "experiments", experiment.Name+".yaml")
	data, err := yaml.Marshal(experiment)
	if err != nil {
		return "", fmt.Errorf("encode experiment: %w", err)
	}
	if err := writeNewFile(path, data); err != nil {
		return "", fmt.Errorf("save experiment: %w", err)
	}
	return path, nil
}

// ValidateExperimentFile loads an experiment and verifies its schema and target reference.
func ValidateExperimentFile(ctx project.Context, name string) (Experiment, error) {
	if err := validateName(name); err != nil {
		return Experiment{}, fmt.Errorf("invalid experiment name: %w", err)
	}
	path := filepath.Join(ctx.Root, ".chaos", "experiments", name+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return Experiment{}, fmt.Errorf("read experiment %q: %w", name, err)
	}
	var experiment Experiment
	if err := yaml.Unmarshal(data, &experiment); err != nil {
		return Experiment{}, fmt.Errorf("parse experiment %q: %w", name, err)
	}
	if experiment.Name != name {
		return Experiment{}, fmt.Errorf("experiment file %s declares name %q", path, experiment.Name)
	}
	if err := ValidateExperiment(experiment); err != nil {
		return Experiment{}, fmt.Errorf("validate experiment %q: %w", name, err)
	}
	if _, err := LoadTarget(ctx, experiment.Target); err != nil {
		return Experiment{}, fmt.Errorf("experiment target is unavailable: %w", err)
	}
	return experiment, nil
}

// ListExperiments loads and validates every YAML experiment in stable name order.
func ListExperiments(ctx project.Context) ([]Experiment, error) {
	paths, err := filepath.Glob(filepath.Join(ctx.Root, ".chaos", "experiments", "*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("find experiment definitions: %w", err)
	}
	sort.Strings(paths)
	experiments := make([]Experiment, 0, len(paths))
	for _, path := range paths {
		name := filepath.Base(path[:len(path)-len(filepath.Ext(path))])
		experiment, err := ValidateExperimentFile(ctx, name)
		if err != nil {
			return nil, err
		}
		experiments = append(experiments, experiment)
	}
	return experiments, nil
}

func writeNewFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("file already exists: %s", path)
		}
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}
