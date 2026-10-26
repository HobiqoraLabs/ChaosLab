package cmd

import (
	"fmt"
	"strconv"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/project"
	"github.com/amansinghnishad/ChaosLab/internal/safety"
)

func (ui *terminalUI) experimentMenu() {
	ctx, ok := ui.requireProject()
	if !ok {
		return
	}
	for {
		ui.showHeader("Experiments")
		fmt.Fprintln(ui.output, "  1  View experiment definitions")
		fmt.Fprintln(ui.output, "  2  Create an experiment definition")
		fmt.Fprintln(ui.output, "  3  Preview an experiment plan")
		fmt.Fprintln(ui.output, "  4  Validate an experiment")
		fmt.Fprintln(ui.output, "  0  Back")
		fmt.Fprintln(ui.output, "      Running faults is not available yet; previews are read-only.")
		choice, valid := ui.choose("Select an option: ", "1", "2", "3", "4", "0")
		if !valid || choice == "0" {
			return
		}
		switch choice {
		case "1":
			ui.listExperiments(ctx)
		case "2":
			ui.createExperiment(ctx)
		case "3":
			ui.previewExperiment(ctx)
		case "4":
			ui.validateExperiment(ctx)
		}
	}
}

func (ui *terminalUI) listExperiments(ctx project.Context) {
	ui.showHeader("Experiment definitions")
	experiments, err := definition.ListExperiments(ctx)
	if err != nil {
		fmt.Fprintf(ui.output, "Could not load experiments: %v\n", err)
	} else if len(experiments) == 0 {
		fmt.Fprintln(ui.output, "No experiment definitions yet. Add a target, then create an experiment.")
	} else {
		for _, experiment := range experiments {
			fmt.Fprintf(ui.output, "  • %s  → target %s  ·  %s  ·  %s\n", experiment.Name, experiment.Target, experiment.Duration, experiment.Fault.Type)
		}
	}
	ui.pause()
}

func (ui *terminalUI) createExperiment(ctx project.Context) {
	ui.showHeader("Create an experiment")
	targets, err := definition.ListTargets(ctx)
	if err != nil {
		fmt.Fprintf(ui.output, "Could not load targets: %v\n", err)
		ui.pause()
		return
	}
	if len(targets) == 0 {
		fmt.Fprintln(ui.output, "Add a target first. Targets are limited to localhost or loopback IP addresses.")
		ui.pause()
		return
	}
	fmt.Fprintln(ui.output, "Choose the target for this definition:")
	choices := []string{"0"}
	for i, target := range targets {
		choice := strconv.Itoa(i + 1)
		choices = append(choices, choice)
		fmt.Fprintf(ui.output, "  %s  %s  (%s)\n", choice, target.Name, target.URL)
	}
	fmt.Fprintln(ui.output, "  0  Cancel")
	choice, ok := ui.choose("Target number: ", choices...)
	if !ok || choice == "0" {
		return
	}
	index, _ := strconv.Atoi(choice)
	target := targets[index-1]

	name, ok := ui.ask("Experiment name (example: api-latency): ")
	if !ok {
		return
	}
	faultChoice, ok := ui.choose("Fault type — 1 latency, 2 error rate, 0 cancel: ", "1", "2", "0")
	if !ok || faultChoice == "0" {
		return
	}
	duration := ui.askDefault("Maximum duration [30s]: ", "30s")
	if duration == "" {
		return
	}
	fault := definition.Fault{Type: "latency"}
	if faultChoice == "1" {
		fault.Delay = ui.askDefault("Added delay [200ms]: ", "200ms")
		if fault.Delay == "" {
			return
		}
	} else {
		fault.Type = "error-rate"
		probabilityText := ui.askDefault("Error probability from >0 to 1 [0.1]: ", "0.1")
		if probabilityText == "" {
			return
		}
		fault.Probability, err = strconv.ParseFloat(probabilityText, 64)
		if err != nil {
			fmt.Fprintln(ui.output, "Enter a number such as 0.1.")
			ui.pause()
			return
		}
	}

	experiment := definition.Experiment{
		Version:  definition.SchemaVersion,
		Name:     name,
		Target:   target.Name,
		Duration: duration,
		Fault:    fault,
	}
	if err := definition.ValidateExperiment(experiment); err != nil {
		fmt.Fprintf(ui.output, "These settings need attention: %v\n", err)
		ui.pause()
		return
	}
	fmt.Fprintf(ui.output, "\nReview this definition:\n  Name: %s\n  Target: %s\n  Duration: %s\n  Fault: %s", name, target.Name, duration, fault.Type)
	if fault.Type == "latency" {
		fmt.Fprintf(ui.output, " (%s delay)", fault.Delay)
	} else {
		fmt.Fprintf(ui.output, " (probability %g)", fault.Probability)
	}
	fmt.Fprintln(ui.output)
	if !ui.confirm("Save this definition? [y/N]: ") {
		fmt.Fprintln(ui.output, "No files were changed.")
		ui.pause()
		return
	}
	path, err := definition.SaveExperiment(ctx, experiment)
	if err != nil {
		fmt.Fprintf(ui.output, "Could not save experiment: %v\n", err)
	} else {
		fmt.Fprintf(ui.output, "Experiment saved at %s. It is a definition only; no fault was applied.\n", path)
	}
	ui.pause()
}

func (ui *terminalUI) previewExperiment(ctx project.Context) {
	ui.showHeader("Preview an experiment")
	name, ok := ui.selectExperiment(ctx)
	if !ok {
		return
	}
	plan, err := safety.BuildPlan(ctx, name)
	if err != nil {
		fmt.Fprintf(ui.output, "Could not build plan: %v\n", err)
		ui.pause()
		return
	}
	fmt.Fprintf(ui.output, "Experiment: %s\nTarget: %s\nURL: %s\nDuration: %s (maximum %s)\nFault: %s\n", plan.Experiment.Name, plan.Target.Name, plan.Target.URL, plan.Duration, plan.MaxDuration, plan.Experiment.Fault.Type)
	if plan.Experiment.Fault.Type == "latency" {
		fmt.Fprintf(ui.output, "Delay: %s\n", plan.Experiment.Fault.Delay)
	} else {
		fmt.Fprintf(ui.output, "Probability: %g\n", plan.Experiment.Fault.Probability)
	}
	fmt.Fprintln(ui.output, "\nStatus: preview only. No network request or fault action was made.")
	ui.pause()
}

func (ui *terminalUI) validateExperiment(ctx project.Context) {
	ui.showHeader("Validate an experiment")
	name, ok := ui.selectExperiment(ctx)
	if !ok {
		return
	}
	experiment, err := definition.ValidateExperimentFile(ctx, name)
	if err != nil {
		fmt.Fprintf(ui.output, "This definition needs attention: %v\n", err)
	} else {
		fmt.Fprintf(ui.output, "Experiment %q is valid.\nTarget: %s\nDuration: %s\nFault: %s\nNo fault was applied.\n", experiment.Name, experiment.Target, experiment.Duration, experiment.Fault.Type)
	}
	ui.pause()
}

func (ui *terminalUI) selectExperiment(ctx project.Context) (string, bool) {
	experiments, err := definition.ListExperiments(ctx)
	if err != nil {
		fmt.Fprintf(ui.output, "Could not load experiments: %v\n", err)
		ui.pause()
		return "", false
	}
	if len(experiments) == 0 {
		fmt.Fprintln(ui.output, "There are no experiments to select yet.")
		ui.pause()
		return "", false
	}
	fmt.Fprintln(ui.output, "Choose an experiment:")
	choices := []string{"0"}
	for i, experiment := range experiments {
		choice := strconv.Itoa(i + 1)
		choices = append(choices, choice)
		fmt.Fprintf(ui.output, "  %s  %s  (target %s)\n", choice, experiment.Name, experiment.Target)
	}
	fmt.Fprintln(ui.output, "  0  Cancel")
	choice, ok := ui.choose("Experiment number: ", choices...)
	if !ok || choice == "0" {
		return "", false
	}
	index, _ := strconv.Atoi(choice)
	return experiments[index-1].Name, true
}
