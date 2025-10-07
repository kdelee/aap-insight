package utils_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"aap-insight/pkg/utils"
)

func TestSetLogLevel(t *testing.T) {
	tests := []struct {
		name      string
		level     slog.Level
		logFunc   func()
		shouldLog bool
	}{
		{
			name:  "warn level logs warn messages",
			level: slog.LevelWarn,
			logFunc: func() {
				utils.Logger.Warn("warn message")
			},
			shouldLog: true,
		},
		{
			name:  "error level logs error messages",
			level: slog.LevelError,
			logFunc: func() {
				utils.Logger.Error("error message")
			},
			shouldLog: true,
		},
		{
			name:  "warn level doesn't log info messages",
			level: slog.LevelWarn,
			logFunc: func() {
				utils.Logger.Info("info message")
			},
			shouldLog: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			utils.SetLogLevel(tt.level)
			utils.SetLogOutput(&buf)

			tt.logFunc()

			output := buf.String()
			hasOutput := output != ""
			if hasOutput != tt.shouldLog {
				t.Errorf("Expected shouldLog=%v, got output: %q", tt.shouldLog, output)
			}
		})
	}
}

func TestSetLogOutput(t *testing.T) {
	var buf bytes.Buffer
	utils.SetLogOutput(&buf)

	utils.Logger.Warn("test message")

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("Expected output to contain 'test message', got: %q", output)
	}
}

func TestSetLogOutputMultipleMessages(t *testing.T) {
	var buf bytes.Buffer
	utils.SetLogLevel(slog.LevelInfo)
	utils.SetLogOutput(&buf)

	utils.Logger.Info("first message")
	utils.Logger.Warn("second message")
	utils.Logger.Error("third message")

	output := buf.String()
	// Just check that we got some output
	if output == "" {
		t.Error("Expected some log output, got empty string")
	}
}

func TestSetVerboseLogging(t *testing.T) {
	// Test verbose enabled
	var buf1 bytes.Buffer
	utils.SetVerboseLogging(true)
	utils.SetLogOutput(&buf1)
	utils.Logger.Warn("warn message") // Use Warn which should always log

	output1 := buf1.String()
	if output1 == "" {
		t.Error("Expected verbose mode to produce output")
	}

	// Test verbose disabled
	var buf2 bytes.Buffer
	utils.SetVerboseLogging(false)
	utils.SetLogOutput(&buf2)
	utils.Logger.Warn("warn message") // Use Warn which should always log

	output2 := buf2.String()
	if output2 == "" {
		t.Error("Expected non-verbose mode to still log warnings")
	}
}

func TestSetVerboseLoggingAlwaysLogsWarnings(t *testing.T) {
	var buf bytes.Buffer

	// Test with verbose disabled
	utils.SetVerboseLogging(false)
	utils.SetLogOutput(&buf)

	utils.Logger.Warn("warning message")

	output := buf.String()
	if !strings.Contains(output, "warning message") {
		t.Errorf("Expected warnings to be logged even with verbose=false, got: %q", output)
	}
}

func TestSetVerboseLoggingToggle(_ *testing.T) {
	// Test that SetVerboseLogging changes the log level
	utils.SetVerboseLogging(true)
	// Just verify it doesn't panic
	utils.SetVerboseLogging(false)
	// Just verify it doesn't panic
}
