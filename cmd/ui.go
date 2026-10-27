package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/amansinghnishad/ChaosLab/internal/project"
	"github.com/spf13/cobra"
)

var uiCmd = &cobra.Command{
	Use:   "ui",
	Short: "Open the guided terminal menu",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		input, output := cmd.InOrStdin(), cmd.OutOrStdout()
		if !terminalAttached(input, output) {
			return fmt.Errorf("the guided menu needs an interactive terminal; run `chaos --help` to see commands")
		}
		return runTerminalUI(input, output)
	},
}

type terminalUI struct {
	input      *bufio.Reader
	output     io.Writer
	projectDir string
}

func init() {
	rootCmd.AddCommand(uiCmd)
}

// runRoot opens the guided menu for an interactive, argument-free invocation.
// Piped and redirected invocations keep the standard Cobra help behavior.
func runRoot(cmd *cobra.Command, args []string) error {
	input, output := cmd.InOrStdin(), cmd.OutOrStdout()
	if !terminalAttached(input, output) {
		return cmd.Help()
	}
	return runTerminalUI(input, output)
}

func terminalAttached(input io.Reader, output io.Writer) bool {
	inFile, inputIsFile := input.(*os.File)
	outFile, outputIsFile := output.(*os.File)
	if !inputIsFile || !outputIsFile {
		return false
	}
	inInfo, inErr := inFile.Stat()
	outInfo, outErr := outFile.Stat()
	return inErr == nil && outErr == nil &&
		inInfo.Mode()&os.ModeCharDevice != 0 && outInfo.Mode()&os.ModeCharDevice != 0
}

func runTerminalUI(input io.Reader, output io.Writer) error {
	start := projectPath
	if start == "" {
		var err error
		start, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("get current directory: %w", err)
		}
	}
	projectDir, err := filepath.Abs(start)
	if err != nil {
		return fmt.Errorf("resolve project directory: %w", err)
	}

	ui := &terminalUI{
		input:      bufio.NewReader(input),
		output:     output,
		projectDir: projectDir,
	}
	return ui.mainMenu()
}

func (ui *terminalUI) mainMenu() error {
	for {
		ui.showHeader("Welcome")
		fmt.Fprintln(ui.output, "Choose what you would like to do:")
		fmt.Fprintln(ui.output, "  1  Project setup and details")
		fmt.Fprintln(ui.output, "  2  Targets")
		fmt.Fprintln(ui.output, "  3  Experiments")
		fmt.Fprintln(ui.output, "  4  Help and safety")
		fmt.Fprintln(ui.output, "  0  Exit")
		choice, ok := ui.choose("Select an option: ", "1", "2", "3", "4", "0")
		if !ok || choice == "0" {
			fmt.Fprintln(ui.output, "Goodbye.")
			return nil
		}
		switch choice {
		case "1":
			ui.projectMenu()
		case "2":
			ui.targetMenu()
		case "3":
			ui.experimentMenu()
		case "4":
			ui.helpScreen()
		}
	}
}

func (ui *terminalUI) showHeader(section string) {
	fmt.Fprintln(ui.output)
	fmt.Fprintln(ui.output, "╭────────────────────────────────────────────╮")
	fmt.Fprintln(ui.output, "│ Chaos Lab · guided terminal menu           │")
	fmt.Fprintln(ui.output, "╰────────────────────────────────────────────╯")
	fmt.Fprintf(ui.output, "Screen: %s\n", section)
	if ctx, err := ui.resolveProject(); err == nil {
		fmt.Fprintf(ui.output, "Project: %s\nFolder:  %s\n", ctx.Config.Name, ctx.Root)
	} else {
		fmt.Fprintf(ui.output, "Project: Not initialized\nFolder:  %s\n", ui.projectDir)
	}
	fmt.Fprintln(ui.output)
}

func (ui *terminalUI) resolveProject() (project.Context, error) {
	return project.Resolve(ui.projectDir, ui.projectDir)
}

func (ui *terminalUI) requireProject() (project.Context, bool) {
	ctx, err := ui.resolveProject()
	if err == nil {
		return ctx, true
	}
	ui.showHeader("Project needed")
	fmt.Fprintln(ui.output, "Select or initialize a project folder before managing targets or experiments.")
	fmt.Fprintf(ui.output, "Details: %v\n", err)
	ui.pause()
	return project.Context{}, false
}

func (ui *terminalUI) ask(prompt string) (string, bool) {
	fmt.Fprint(ui.output, prompt)
	line, err := ui.input.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		ui.reportError("read input", "Could not read input", err)
		return "", false
	}
	if errors.Is(err, io.EOF) && len(line) == 0 {
		return "", false
	}
	return strings.TrimSpace(line), true
}

func (ui *terminalUI) reportError(action, message string, err error) {
	fmt.Fprintf(ui.output, "%s: %v\n", message, err)
	logInteractiveError(action, err)
}

func (ui *terminalUI) askDefault(prompt, defaultValue string) string {
	value, ok := ui.ask(prompt)
	if !ok {
		return ""
	}
	if value == "" {
		return defaultValue
	}
	return value
}

func (ui *terminalUI) choose(prompt string, options ...string) (string, bool) {
	for {
		choice, ok := ui.ask(prompt)
		if !ok {
			return "", false
		}
		for _, option := range options {
			if choice == option {
				return choice, true
			}
		}
		fmt.Fprintf(ui.output, "Choose one of: %s.\n", strings.Join(options, ", "))
	}
}

func (ui *terminalUI) confirm(prompt string) bool {
	answer, ok := ui.ask(prompt)
	if !ok {
		return false
	}
	switch strings.ToLower(answer) {
	case "y", "yes":
		return true
	default:
		return false
	}
}

func (ui *terminalUI) pause() {
	_, _ = ui.ask("\nPress Enter to return to the menu...")
}
