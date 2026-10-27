package cmd

import "fmt"

func (ui *terminalUI) helpScreen() {
	ui.showHeader("Help and safety")
	fmt.Fprintln(ui.output, "• Choose Project to select or initialize a project folder.")
	fmt.Fprintln(ui.output, "• Targets must be local HTTP services using localhost or a loopback IP.")
	fmt.Fprintln(ui.output, "• Creating and planning experiments only saves or previews definitions.")
	fmt.Fprintln(ui.output, "• Each run is limited to 1,000 requests, 20 per rolling second, and 32 concurrent requests.")
	fmt.Fprintln(ui.output, "• Running an experiment requires confirmation and starts a bounded loopback proxy.")
	fmt.Fprintln(ui.output, "• Only GET/HEAD requests sent through the printed proxy URL are affected; other target traffic is not redirected.")
	fmt.Fprintln(ui.output, "• Each run writes a private local log under .chaos/logs. No telemetry is sent.")
	fmt.Fprintln(ui.output, "• Use `chaos experiment stop` from another terminal to stop a run early.")
	fmt.Fprintln(ui.output, "• You can also use commands such as: chaos target list, chaos experiment plan NAME.")
	ui.pause()
}
