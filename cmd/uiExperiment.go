package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/engine"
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
		fmt.Fprintln(ui.output, "  5  Run an experiment through a local proxy")
		fmt.Fprintln(ui.output, "  6  Stop the active experiment")
		fmt.Fprintln(ui.output, "  0  Back")
		fmt.Fprintln(ui.output, "      Runs require confirmation, affect only GET/HEAD requests sent through the proxy, and have fixed request limits.")
		choice, valid := ui.choose("Select an option: ", "1", "2", "3", "4", "5", "6", "0")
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
		case "5":
			ui.runExperiment(ctx)
		case "6":
			ui.stopExperiment(ctx)
		}
	}
}

func (ui *terminalUI) listExperiments(ctx project.Context) {
	ui.showHeader("Experiment definitions")
	experiments, err := definition.ListExperiments(ctx)
	if err != nil {
		ui.reportError("list experiments", "Could not load experiments", err)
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
		ui.reportError("create experiment", "Could not load targets", err)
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
		ui.reportError("create experiment", "These settings need attention", err)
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
		ui.reportError("create experiment", "Could not save experiment", err)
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
		ui.reportError("preview experiment", "Could not build plan", err)
		ui.pause()
		return
	}
	fmt.Fprintf(ui.output, "Experiment: %s\nTarget: %s\nURL: %s\nDuration: %s (maximum %s)\nRequest limits: %d total, %d in any rolling second, %d concurrent\nFault: %s\n", plan.Experiment.Name, plan.Target.Name, plan.Target.URL, plan.Duration, plan.MaxDuration, plan.MaxRequests, plan.MaxRequestsPerSecond, plan.MaxConcurrentRequests, plan.Experiment.Fault.Type)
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
		ui.reportError("validate experiment", "This definition needs attention", err)
	} else {
		fmt.Fprintf(ui.output, "Experiment %q is valid.\nTarget: %s\nDuration: %s\nFault: %s\nNo fault was applied.\n", experiment.Name, experiment.Target, experiment.Duration, experiment.Fault.Type)
	}
	ui.pause()
}

func (ui *terminalUI) runExperiment(ctx project.Context) {
	ui.showHeader("Run an experiment")
	name, ok := ui.selectExperiment(ctx)
	if !ok {
		return
	}
	plan, err := safety.BuildPlan(ctx, name)
	if err != nil {
		ui.reportError("run experiment", "Could not build a safe run plan", err)
		ui.pause()
		return
	}
	fault := describeFault(plan.Experiment.Fault)
	fmt.Fprintf(ui.output, "\nReview before starting:\n  Target: %s\n  Fault: %s\n  Maximum duration: %s\n  Request limits: %d total, %d in any rolling second, %d concurrent\n\nOnly GET/HEAD requests sent through a loopback proxy are affected. The target's normal traffic is not redirected.\n", plan.Target.URL, fault, plan.Duration, plan.MaxRequests, plan.MaxRequestsPerSecond, plan.MaxConcurrentRequests)
	if !ui.confirm("Start this experiment? [y/N]: ") {
		fmt.Fprintln(ui.output, "Canceled. No fault was applied.")
		ui.pause()
		return
	}

	runContext, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignal()
	run, err := engine.Start(runContext, ctx, plan.Experiment, plan.Target)
	if err != nil {
		ui.reportError("run experiment", "Could not start experiment", err)
		ui.pause()
		return
	}
	fmt.Fprintf(ui.output, "\nExperiment %q is running.\nProxy URL: %s\nForwarding to: %s\nFault: %s\nDuration: %s\nRun log: %s\nUse another terminal to send GET or HEAD requests to the proxy URL. Press Ctrl+C here or run `chaos experiment stop` to stop early.\n", name, run.ProxyURL(), run.TargetURL(), run.FaultDescription(), run.Duration(), run.LogPath())
	result, err := run.Wait(runContext)
	fmt.Fprintf(ui.output, "\nRun finished: %s\nRequests: %d\nFaults applied: %d\nUpstream errors: %d\nRequests rejected by proxy safeguards: %d\nLog: %s\n", result.Reason, result.Requests, result.InjectedFaults, result.UpstreamErrors, result.Rejected, result.LogPath)
	if err != nil {
		ui.reportError("run experiment", "Run ended with an error", err)
	}
	ui.pause()
}

func (ui *terminalUI) stopExperiment(ctx project.Context) {
	ui.showHeader("Stop an experiment")
	result, err := engine.Stop(ctx)
	if err != nil {
		ui.reportError("stop experiment", "Could not stop an active experiment", err)
	} else if result.StaleStateRemoved {
		fmt.Fprintf(ui.output, "Removed stale state for an exited experiment.\nRun log: %s\n", result.LogPath)
	} else {
		fmt.Fprintf(ui.output, "Stop request sent to the active experiment.\nRun log: %s\n", result.LogPath)
	}
	ui.pause()
}

func (ui *terminalUI) selectExperiment(ctx project.Context) (string, bool) {
	experiments, err := definition.ListExperiments(ctx)
	if err != nil {
		ui.reportError("select experiment", "Could not load experiments", err)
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
