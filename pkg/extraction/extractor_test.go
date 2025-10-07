package extraction_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aap-insight/pkg/extraction"
)

func TestNewEngine(t *testing.T) {
	tests := []struct {
		name   string
		config extraction.Config
	}{
		{
			name: "default config",
			config: extraction.Config{
				Extensions:  []string{".log", ".txt"},
				Concurrency: 4,
				MinMatches:  1,
			},
		},
		{
			name: "custom config",
			config: extraction.Config{
				Extensions:  []string{".log"},
				Concurrency: 2,
				MinMatches:  5,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := extraction.NewEngine(tt.config)
			if engine == nil {
				t.Fatal("extraction.NewEngine returned nil")
			}
		})
	}
}

func TestExtractBasicFunctionality(t *testing.T) {
	// Create a temporary directory with test log files
	tempDir, err := os.MkdirTemp("", "extraction_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a test log file with a simple traceback
	logContent := `2023-01-15T10:30:45Z Starting application
2023-01-15T10:30:45Z Traceback (most recent call last):
2023-01-15T10:30:45Z   File "test.py", line 10, in main
2023-01-15T10:30:45Z     result = divide(10, 0)
2023-01-15T10:30:45Z ZeroDivisionError: division by zero
2023-01-15T10:30:45Z Application terminated
`

	logFile := filepath.Join(tempDir, "test.log")
	err = os.WriteFile(logFile, []byte(logContent), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test log file: %v", err)
	}

	// Test extraction
	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinMatches:  1,
	}
	engine := extraction.NewEngine(config)

	ctx := context.Background()
	tracebacks, err := engine.Extract(ctx, tempDir)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Verify we found at least one traceback
	if len(tracebacks) == 0 {
		t.Error("Expected to find at least one traceback")
	}

	// Verify the traceback contains expected content
	if len(tracebacks) > 0 {
		traceback := tracebacks[0]
		if !strings.Contains(traceback.Content, "ZeroDivisionError") {
			t.Error("Expected traceback to contain 'ZeroDivisionError'")
		}

		if !strings.Contains(traceback.Content, "test.py") {
			t.Error("Expected traceback to contain 'test.py'")
		}
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name   string
		config extraction.Config
		valid  bool
	}{
		{
			name: "valid config",
			config: extraction.Config{
				Extensions:  []string{".log"},
				Concurrency: 1,
				MinMatches:  1,
			},
			valid: true,
		},
		{
			name: "zero concurrency",
			config: extraction.Config{
				Extensions:  []string{".log"},
				Concurrency: 0,
				MinMatches:  1,
			},
			valid: true, // Engine should handle this gracefully
		},
		{
			name: "negative MinMatches",
			config: extraction.Config{
				Extensions:  []string{".log"},
				Concurrency: 1,
				MinMatches:  -1,
			},
			valid: true, // Engine should handle this gracefully
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := extraction.NewEngine(tt.config)
			if (engine != nil) != tt.valid {
				t.Errorf("NewEngine validity = %v, expected %v", engine != nil, tt.valid)
			}
		})
	}
}
