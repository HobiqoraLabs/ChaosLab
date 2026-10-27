package cmd

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// logCommandEvent writes timestamped command lifecycle information to stderr.
// Arguments are intentionally omitted so values such as URLs are not copied to logs.
func logCommandEvent(command *cobra.Command, message string, err error) {
	logger := slog.New(slog.NewTextHandler(command.ErrOrStderr(), nil))
	attributes := []any{"command", command.CommandPath()}
	if err != nil {
		attributes = append(attributes, "error", err)
		logger.Error(message, attributes...)
		return
	}
	logger.Info(message, attributes...)
}

// logInteractiveError records failures handled inside the guided menu, which
// cannot be returned to Cobra's top-level command error handler.
func logInteractiveError(action string, err error) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	logger.Error("guided menu action failed", "command", "chaos ui", "action", action, "error", err)
}
