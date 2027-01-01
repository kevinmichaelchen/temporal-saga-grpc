// Package logging provides an FX module for logging.
package logging

import (
	"log/slog"
	"os"

	"charm.land/log/v2"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

// Module - An FX module for logging. List it before any other module, so that
// the default logger is configured before anything else gets a chance to log.
//
// This uses fx.Options instead of fx.Module, because a logger that is provided
// inside of an fx.Module only applies to that module.
var Module = fx.Options(
	fx.Provide(NewLogger),
	fx.WithLogger(NewFxLogger),
	fx.Invoke(slog.SetDefault),
)

// NewLogger - Creates a structured logger. It logs in color if stderr is a TTY,
// otherwise without colors.
func NewLogger() *slog.Logger {
	return slog.New(log.NewWithOptions(os.Stderr, log.Options{
		ReportTimestamp: true,
	}))
}

// NewFxLogger - Creates a logger for FX's own lifecycle events. Apart from
// errors, they're only of interest when debugging.
func NewFxLogger(logger *slog.Logger) fxevent.Logger {
	fxLogger := &fxevent.SlogLogger{Logger: logger}
	fxLogger.UseLogLevel(slog.LevelDebug)

	return fxLogger
}
