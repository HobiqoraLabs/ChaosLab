package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/amansinghnishad/ChaosLab/internal/project"
)

func (ui *terminalUI) projectMenu() {
	for {
		ui.showHeader("Project")
		fmt.Fprintln(ui.output, "  1  Show project details")
		fmt.Fprintln(ui.output, "  2  Choose a project folder")
		fmt.Fprintln(ui.output, "  3  Initialize the selected folder")
		fmt.Fprintln(ui.output, "  0  Back")
		choice, ok := ui.choose("Select an option: ", "1", "2", "3", "0")
		if !ok || choice == "0" {
			return
		}
		switch choice {
		case "1":
			ui.showProjectDetails()
		case "2":
			ui.selectProjectFolder()
		case "3":
			ui.initializeProject()
		}
	}
}

func (ui *terminalUI) showProjectDetails() {
	ui.showHeader("Project details")
	ctx, err := ui.resolveProject()
	if err != nil {
		fmt.Fprintf(ui.output, "This folder is not initialized yet.\nChoose “Initialize the selected folder” to create its local config.\nDetails: %v\n", err)
	} else {
		fmt.Fprintf(ui.output, "Name:   %s\nRoot:   %s\nConfig: %s\n", ctx.Config.Name, ctx.Root, ctx.ConfigPath)
	}
	ui.pause()
}

func (ui *terminalUI) selectProjectFolder() {
	ui.showHeader("Choose a project")
	path, ok := ui.ask("Folder path [current folder]: ")
	if !ok {
		return
	}
	if path == "" {
		ui.pause()
		return
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		ui.reportError("choose project folder", "Could not resolve folder", err)
		ui.pause()
		return
	}
	info, err := os.Stat(absPath)
	if err != nil {
		ui.reportError("choose project folder", "Could not open folder", err)
		ui.pause()
		return
	}
	if !info.IsDir() {
		fmt.Fprintln(ui.output, "Choose a folder, not a file.")
		ui.pause()
		return
	}
	ui.projectDir = absPath
	if ctx, err := ui.resolveProject(); err == nil {
		fmt.Fprintf(ui.output, "Selected project %q at %s.\n", ctx.Config.Name, ctx.Root)
	} else {
		fmt.Fprintf(ui.output, "Selected folder %s. It needs a Chaos Lab config before targets or experiments can be managed.\n", ui.projectDir)
	}
	ui.pause()
}

func (ui *terminalUI) initializeProject() {
	ui.showHeader("Initialize project")
	if ctx, err := ui.resolveProject(); err == nil {
		fmt.Fprintf(ui.output, "This project is already initialized.\nName: %s\nConfig: %s\n", ctx.Config.Name, ctx.ConfigPath)
		ui.pause()
		return
	}
	fmt.Fprintf(ui.output, "This creates .chaos/config.yaml in:\n%s\n", ui.projectDir)
	if !ui.confirm("Initialize this folder? [y/N]: ") {
		fmt.Fprintln(ui.output, "No files were changed.")
		ui.pause()
		return
	}
	configPath, err := project.Init(ui.projectDir)
	if err != nil {
		ui.reportError("initialize project", "Could not initialize project", err)
	} else {
		fmt.Fprintf(ui.output, "Project initialized. Config: %s\n", configPath)
	}
	ui.pause()
}
