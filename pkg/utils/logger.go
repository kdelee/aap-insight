// Package utils provides utility functions for aap-insight.
package utils

import (
	"io"
	"log/slog"
	"os"
)

// Logger is the global structured logger instance used throughout the application.
// It defaults to warning level and outputs to stderr.
var Logger *slog.Logger

func init() {
	// Initialize default logger with text handler for CLI-friendly output
	opts := &slog.HandlerOptions{
		Level: slog.LevelWarn, // Default to warnings and above
	}
	Logger = slog.New(slog.NewTextHandler(os.Stderr, opts))
}

// SetLogLevel configures the minimum logging level for the global logger.
// Messages below this level will not be logged.
//
// Example:
//
//	SetLogLevel(slog.LevelInfo) // Log info and above
func SetLogLevel(level slog.Level) {
	opts := &slog.HandlerOptions{
		Level: level,
	}
	Logger = slog.New(slog.NewTextHandler(os.Stderr, opts))
}

// SetLogOutput configures the output destination for log messages.
// By default, logs are written to os.Stderr.
//
// Example:
//
//	SetLogOutput(os.Stdout) // Send logs to stdout instead
func SetLogOutput(w io.Writer) {
	opts := &slog.HandlerOptions{
		Level: slog.LevelWarn,
	}
	Logger = slog.New(slog.NewTextHandler(w, opts))
}

// SetVerboseLogging enables or disables verbose logging.
// When enabled, sets log level to Info. When disabled, sets to Warn.
//
// Example:
//
//	SetVerboseLogging(true) // Enable verbose output
func SetVerboseLogging(verbose bool) {
	level := slog.LevelWarn
	if verbose {
		level = slog.LevelInfo
	}
	SetLogLevel(level)
}
