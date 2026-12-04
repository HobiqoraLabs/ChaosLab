/*
Copyright © 2026 ASN <hobiqora@gmail.com>
*/
package cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/HobiqoraLabs/ChaosLab/internal/definition"
	"github.com/HobiqoraLabs/ChaosLab/internal/engine"
	"github.com/HobiqoraLabs/ChaosLab/internal/safety"
	"github.com/spf13/cobra"
)

var runConfirmed bool

var experimentRunCmd = &cobra.Command{
	Use:   "run [experiment]",
	Short: "Run a bounded fault through a local HTTP proxy",
	Long: `Starts a loopback-only proxy for the experiment's registered endpoint.
Only GET and HEAD requests deliberately sent through the printed proxy URL are
affected. The target's normal traffic is not redirected. Runs are bounded by
the experiment duration, a total request budget, and a rolling request-rate
limit. Reaching either request limit automatically stops the run.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectCtx, err := currentProject()
		if err != nil {
			return err
		}
		plan, err := safety.BuildPlan(projectCtx, args[0])
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Experiment: %s\nTarget endpoint: %s\nFault: %s\nDuration: %s\nRequest limits: %d total, %d in any rolling second, %d concurrent\n\nChaos Lab will start a loopback-only proxy. Only GET and HEAD requests sent through that proxy are affected.\n", plan.Experiment.Name, plan.Target.URL, describeFault(plan.Experiment.Fault), plan.Duration, plan.MaxRequests, plan.MaxRequestsPerSecond, plan.MaxConcurrentRequests); err != nil {
			return err
		}
		confirmed, err := confirmRun(cmd)
		if err != nil {
			return err
		}
		if !confirmed {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "Canceled. No fault was applied.")
			return err
		}

		runContext, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stopSignal()
		run, err := engine.Start(runContext, projectCtx, plan.Experiment, plan.Target)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "\nExperiment %q is running.\nProxy URL: %s\nForwarding to: %s\nFault: %s\nDuration: %s\nRun log: %s\nUse another terminal to send GET or HEAD requests to the proxy URL. Press Ctrl+C here or run `chaos experiment stop` to stop early.\n", plan.Experiment.Name, run.ProxyURL(), run.TargetURL(), run.FaultDescription(), run.Duration(), run.LogPath()); err != nil {
			stopSignal()
			_, _ = run.Wait(runContext)
			return err
		}
		result, err := run.Wait(runContext)
		if _, writeErr := fmt.Fprintf(cmd.OutOrStdout(), "\nRun finished: %s\nRequests: %d\nFaults applied: %d\nUpstream errors: %d\nRequests rejected by proxy safeguards: %d\nLog: %s\n", result.Reason, result.Requests, result.InjectedFaults, result.UpstreamErrors, result.Rejected, result.LogPath); writeErr != nil {
			return writeErr
		}
		return err
	},
}

func describeFault(fault definition.Fault) string {
	switch fault.Type {
	case "latency":
		return "latency delay=" + fault.Delay
	case "error-rate":
		return fmt.Sprintf("error-rate probability=%g (returns HTTP 503)", fault.Probability)
	default:
		return fault.Type
	}
}

func confirmRun(cmd *cobra.Command) (bool, error) {
	if runConfirmed {
		return true, nil
	}
	if !terminalAttached(cmd.InOrStdin(), cmd.OutOrStdout()) {
		return false, fmt.Errorf("running a fault requires an interactive confirmation; use --yes to explicitly confirm in a script")
	}
	if _, err := fmt.Fprint(cmd.OutOrStdout(), "Continue? [y/N]: "); err != nil {
		return false, err
	}
	answer, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("read run confirmation: %w", err)
	}
	answer = strings.TrimSpace(strings.ToLower(answer))
	return answer == "y" || answer == "yes", nil
}

func init() {
	experimentRunCmd.Flags().BoolVarP(&runConfirmed, "yes", "y", false, "confirm running the bounded local fault proxy without an interactive prompt")
	experimentCmd.AddCommand(experimentRunCmd)
}
