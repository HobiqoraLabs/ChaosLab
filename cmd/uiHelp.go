package cmd

import "fmt"

func (ui *terminalUI) helpScreen() {
	ui.showHeader("Help and safety")
	fmt.Fprintln(ui.output, "• Choose Project to select or initialize a project folder.")
	fmt.Fprintln(ui.output, "• Targets must be local HTTP services using localhost or a loopback IP.")
	fmt.Fprintln(ui.output, "• Creating and planning experiments only saves or previews definitions.")
	fmt.Fprintln(ui.output, "• Fault execution is not available yet. This menu will not inject faults.")
	fmt.Fprintln(ui.output, "• You can still use commands such as: chaos target list, chaos experiment plan NAME.")
	ui.pause()
}
