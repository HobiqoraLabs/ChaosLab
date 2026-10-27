package cmd

import (
	"fmt"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/project"
)

func (ui *terminalUI) targetMenu() {
	ctx, ok := ui.requireProject()
	if !ok {
		return
	}
	for {
		ui.showHeader("Targets")
		fmt.Fprintln(ui.output, "  1  View registered targets")
		fmt.Fprintln(ui.output, "  2  Add a target")
		fmt.Fprintln(ui.output, "  0  Back")
		choice, valid := ui.choose("Select an option: ", "1", "2", "0")
		if !valid || choice == "0" {
			return
		}
		switch choice {
		case "1":
			ui.listTargets(ctx)
		case "2":
			ui.addTarget(ctx)
		}
	}
}

func (ui *terminalUI) listTargets(ctx project.Context) {
	ui.showHeader("Registered targets")
	targets, err := definition.ListTargets(ctx)
	if err != nil {
		ui.reportError("list targets", "Could not load targets", err)
	} else if len(targets) == 0 {
		fmt.Fprintln(ui.output, "No targets yet. Add a loopback HTTP target to continue.")
	} else {
		for _, target := range targets {
			fmt.Fprintf(ui.output, "  • %s  (%s)\n    %s\n", target.Name, target.Type, target.URL)
		}
	}
	ui.pause()
}

func (ui *terminalUI) addTarget(ctx project.Context) {
	ui.showHeader("Add a target")
	fmt.Fprintln(ui.output, "Target URLs must use localhost or a loopback IP. Saving a target does not contact it.")
	name, ok := ui.ask("Target name (example: local-api): ")
	if !ok {
		return
	}
	url, ok := ui.ask("Local service URL (example: http://localhost:8080/health): ")
	if !ok {
		return
	}
	path, err := definition.SaveTarget(ctx, definition.Target{
		Version: definition.SchemaVersion,
		Name:    name,
		Type:    "http",
		URL:     url,
	})
	if err != nil {
		ui.reportError("add target", "Could not add target", err)
	} else {
		fmt.Fprintf(ui.output, "Target %q saved at %s.\n", name, path)
	}
	ui.pause()
}
