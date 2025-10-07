package commands_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aap-insight/pkg/commands"
	"aap-insight/pkg/extraction"

	"github.com/spf13/cobra"
)

func TestNewExtractHandler(t *testing.T) {
	config := commands.ExtractConfig{
		Directory:   "/test/dir",
		Extensions:  []string{".log", ".txt"},
		Filter:      []string{"error", "exception"},
		StartDate:   "2023-01-01",
		EndDate:     "2023-12-31",
		Output:      "/tmp/output.txt",
		Concurrency: 8,
		MinMatches:  5,
		Verbose:     true,
	}

	handler := commands.NewExtractHandler(config)
	if handler == nil {
		t.Fatal("NewExtractHandler returned nil")
	}

	handlerConfig := handler.GetConfig()
	if handlerConfig.Directory != config.Directory {
		t.Errorf("Expected directory %s, got %s", config.Directory, handlerConfig.Directory)
	}

	if len(handlerConfig.Extensions) != len(config.Extensions) {
		t.Errorf("Expected %d extensions, got %d", len(config.Extensions), len(handlerConfig.Extensions))
	}

	if len(handlerConfig.Filter) != len(config.Filter) {
		t.Errorf("Expected %d filters, got %d", len(config.Filter), len(handlerConfig.Filter))
	}

	if handlerConfig.StartDate != config.StartDate {
		t.Errorf("Expected StartDate %s, got %s", config.StartDate, handlerConfig.StartDate)
	}

	if handlerConfig.EndDate != config.EndDate {
		t.Errorf("Expected EndDate %s, got %s", config.EndDate, handlerConfig.EndDate)
	}

	if handlerConfig.Output != config.Output {
		t.Errorf("Expected Output %s, got %s", config.Output, handlerConfig.Output)
	}

	if handlerConfig.Concurrency != config.Concurrency {
		t.Errorf("Expected Concurrency %d, got %d", config.Concurrency, handlerConfig.Concurrency)
	}

	if handlerConfig.MinMatches != config.MinMatches {
		t.Errorf("Expected MinMatches %d, got %d", config.MinMatches, handlerConfig.MinMatches)
	}

	if handlerConfig.Verbose != config.Verbose {
		t.Errorf("Expected Verbose %v, got %v", config.Verbose, handlerConfig.Verbose)
	}
}

func TestExtractDisplayResults(t *testing.T) {
	tests := []struct {
		name      string
		summaries []extraction.TracebackSummary
		config    commands.ExtractConfig
	}{
		{
			name:      "no summaries",
			summaries: []extraction.TracebackSummary{},
			config:    commands.ExtractConfig{MinMatches: 1},
		},
		{
			name: "single summary",
			summaries: []extraction.TracebackSummary{
				{
					Content:       "Full traceback content",
					CanonicalForm: "canonical form",
					FirstLine:     "ValueError: invalid input",
					Count:         5,
					Files:         "app.log (3 times), error.log (2 times)",
					Variants: []extraction.TracebackVariant{
						{
							Content: "Traceback variant 1",
							Count:   5,
							FileCounts: map[string]int{
								"app.log":   3,
								"error.log": 2,
							},
						},
					},
				},
			},
			config: commands.ExtractConfig{MinMatches: 1},
		},
		{
			name: "multiple summaries with variants",
			summaries: []extraction.TracebackSummary{
				{
					Content:       "Traceback 1",
					CanonicalForm: "canonical1",
					FirstLine:     "ValueError: error 1",
					Count:         10,
					Files:         "file1.log (10 times)",
					Variants: []extraction.TracebackVariant{
						{
							Content: "Variant 1a",
							Count:   6,
							FileCounts: map[string]int{
								"file1.log": 6,
							},
						},
						{
							Content: "Variant 1b",
							Count:   4,
							FileCounts: map[string]int{
								"file1.log": 4,
							},
						},
					},
				},
				{
					Content:       "Traceback 2",
					CanonicalForm: "canonical2",
					FirstLine:     "KeyError: missing key",
					Count:         3,
					Files:         "file2.log (3 times)",
					Variants: []extraction.TracebackVariant{
						{
							Content: "Variant 2",
							Count:   3,
							FileCounts: map[string]int{
								"file2.log": 3,
							},
						},
					},
				},
			},
			config: commands.ExtractConfig{MinMatches: 1},
		},
		{
			name: "summaries filtered by MinMatches",
			summaries: []extraction.TracebackSummary{
				{
					Content:   "High count traceback",
					FirstLine: "ValueError: error",
					Count:     10,
					Variants:  []extraction.TracebackVariant{{Content: "content", Count: 10}},
				},
				{
					Content:   "Low count traceback",
					FirstLine: "TypeError: error",
					Count:     2,
					Variants:  []extraction.TracebackVariant{{Content: "content", Count: 2}},
				},
			},
			config: commands.ExtractConfig{MinMatches: 5}, // Should filter out the second one
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewExtractHandler(tt.config)

			// Capture output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := handler.DisplayResults(tt.summaries)

			w.Close()

			os.Stdout = oldStdout

			if err != nil {
				t.Errorf("displayResults returned error: %v", err)
			}

			// Read output
			output := make([]byte, 4096)
			n, _ := r.Read(output)
			outputStr := string(output[:n])

			if len(tt.summaries) == 0 {
				validateEmptySummariesOutput(t, outputStr)
			} else {
				validateNonEmptySummariesOutput(t, outputStr, tt.summaries, tt.config.MinMatches)
			}
		})
	}
}

// validateEmptySummariesOutput validates output when no summaries are expected.
func validateEmptySummariesOutput(t *testing.T, outputStr string) {
	t.Helper()

	if !strings.Contains(outputStr, "No tracebacks found") {
		t.Error("Expected 'No tracebacks found' for empty summaries")
	}
}

// validateNonEmptySummariesOutput validates output when summaries are expected.
func validateNonEmptySummariesOutput(t *testing.T, outputStr string, summaries []extraction.TracebackSummary, minMatches int) {
	t.Helper()

	if !strings.Contains(outputStr, "TRACEBACK SUMMARY") {
		t.Error("Expected output to contain 'TRACEBACK SUMMARY'")
	}

	// Check that summaries meeting MinMatches threshold appear in output
	for _, summary := range summaries {
		if summary.Count >= minMatches {
			if !strings.Contains(outputStr, summary.FirstLine) {
				t.Errorf("Expected output to contain first line '%s'", summary.FirstLine)
			}
		}
	}
}

func TestWriteResultsToFile(t *testing.T) {
	// Create temporary directory for test output
	tempDir, err := os.MkdirTemp("", "extract_output_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	outputFile := filepath.Join(tempDir, "output.txt")

	config := commands.ExtractConfig{
		Output:     outputFile,
		MinMatches: 1,
	}

	summaries := []extraction.TracebackSummary{
		{
			Content:       "Test traceback content",
			CanonicalForm: "canonical",
			FirstLine:     "ValueError: test error",
			Count:         3,
			Files:         "test.log (3 times)",
			Variants: []extraction.TracebackVariant{
				{
					Content: "Traceback variant",
					Count:   3,
					FileCounts: map[string]int{
						"test.log": 3,
					},
				},
			},
		},
	}

	handler := commands.NewExtractHandler(config)

	// Capture stdout to check success message
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = handler.WriteResultsToFile(summaries)

	w.Close()

	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("writeResultsToFile returned error: %v", err)
	}

	// Check that file was created
	if _, statErr := os.Stat(outputFile); os.IsNotExist(statErr) {
		t.Error("Output file was not created")
	}

	// Read and validate file content
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "TRACEBACK SUMMARY") {
		t.Error("Output file should contain 'TRACEBACK SUMMARY'")
	}

	if !strings.Contains(contentStr, "ValueError: test error") {
		t.Error("Output file should contain the traceback first line")
	}

	// Check stdout for success message
	output := make([]byte, 256)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	if !strings.Contains(outputStr, "Results written to:") {
		t.Error("Expected success message about file output")
	}
}

func TestWriteResultsToFileError(t *testing.T) {
	// Try to write to an invalid path
	config := commands.ExtractConfig{
		Output:     "/invalid/path/output.txt",
		MinMatches: 1,
	}

	summaries := []extraction.TracebackSummary{
		{
			Content:   "Test content",
			FirstLine: "Test error",
			Count:     1,
			Variants:  []extraction.TracebackVariant{{Content: "variant", Count: 1}},
		},
	}

	handler := commands.NewExtractHandler(config)

	err := handler.WriteResultsToFile(summaries)
	if err == nil {
		t.Error("Expected error when writing to invalid path")
	}
}

func TestFormatFileCounts(t *testing.T) {
	handler := commands.NewExtractHandler(commands.ExtractConfig{})

	tests := []struct {
		name     string
		counts   map[string]int
		expected string
	}{
		{
			name:     "empty map",
			counts:   map[string]int{},
			expected: "",
		},
		{
			name: "single file",
			counts: map[string]int{
				"app.log": 1,
			},
			expected: "app.log",
		},
		{
			name: "single file multiple times",
			counts: map[string]int{
				"app.log": 5,
			},
			expected: "app.log (5 times)",
		},
		{
			name: "multiple files",
			counts: map[string]int{
				"app.log":   1,
				"error.log": 3,
			},
			expected: "app.log, error.log (3 times)",
		},
		{
			name: "many files (over limit)",
			counts: map[string]int{
				"file1.log": 1,
				"file2.log": 2,
				"file3.log": 3,
				"file4.log": 4,
				"file5.log": 5,
				"file6.log": 6,
			},
			expected: "and 5 other files", // Pattern check - first file varies due to map iteration
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.FormatFileCounts(tt.counts)
			if tt.name == "many files (over limit)" {
				// For many files, check that it contains the expected pattern since first file is random
				if !strings.Contains(result, tt.expected) {
					t.Errorf("formatFileCounts() = %q, expected to contain %q", result, tt.expected)
				}
			} else {
				if result != tt.expected {
					t.Errorf("formatFileCounts() = %q, expected %q", result, tt.expected)
				}
			}
		})
	}
}

func TestExtractExecuteWithValidConfig(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "extract_execute_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test log file with traceback-like content
	logFile := filepath.Join(tempDir, "test.log")
	logContent := `2023-01-15T10:00:00Z INFO Application started
2023-01-15T10:01:00Z ERROR Exception occurred
2023-01-15T10:01:01Z Traceback (most recent call last):
2023-01-15T10:01:01Z   File "app.py", line 10, in main
2023-01-15T10:01:01Z ValueError: Invalid input
`

	if logErr := os.WriteFile(logFile, []byte(logContent), 0o644); logErr != nil {
		t.Fatalf("Failed to write test file: %v", logErr)
	}

	config := commands.ExtractConfig{
		Directory:   tempDir,
		Extensions:  []string{".log"},
		Filter:      []string{"error"},
		Concurrency: 2,
		MinMatches:  1,
		Verbose:     true,
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	// Capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = handler.Execute(cmd, []string{})

	w.Close()

	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Execute returned error: %v", err)
	}

	// Read and validate output
	output := make([]byte, 1024)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	expectedStrings := []string{
		"Searching for files matching extensions",
		".log",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(outputStr, expected) {
			t.Errorf("Expected output to contain '%s', got: %s", expected, outputStr)
		}
	}
}

func TestExecuteWithOutputFile(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "extract_output_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	outputFile := filepath.Join(tempDir, "results.txt")

	config := commands.ExtractConfig{
		Directory:   tempDir,
		Extensions:  []string{".log"},
		Output:      outputFile,
		Concurrency: 1,
		MinMatches:  1,
		Verbose:     false,
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	err = handler.Execute(cmd, []string{})
	if err != nil {
		t.Errorf("Execute with output file returned error: %v", err)
	}

	// Check that output file exists (even if empty due to no tracebacks)
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Error("Expected output file to be created")
	}
}

func TestExtractExecuteWithInvalidDirectory(t *testing.T) {
	config := commands.ExtractConfig{
		Directory:   "/nonexistent/directory",
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinMatches:  1,
		Verbose:     false,
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	// This should handle the error gracefully
	err := handler.Execute(cmd, []string{})
	// The handler should handle nonexistent directories without crashing
	if err != nil {
		t.Logf("Execute with invalid directory returned expected error: %v", err)
	}
}

func TestExtractCaseInsensitiveFiltering(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "case_insensitive_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test files with different case tracebacks
	testLogs := map[string]string{
		"uppercase.log": `2024-01-15 10:00:00 Traceback (most recent call last):
  File "test.py", line 1, in <module>
    raise ValueError("ERROR: uppercase error message")
ValueError: ERROR: uppercase error message`,

		"lowercase.log": `2024-01-15 10:00:00 Traceback (most recent call last):
  File "test.py", line 1, in <module>
    raise ValueError("error: lowercase error message")
ValueError: error: lowercase error message`,

		"mixedcase.log": `2024-01-15 10:00:00 Traceback (most recent call last):
  File "test.py", line 1, in <module>
    raise ValueError("Error: mixed case error message")
ValueError: Error: mixed case error message`,

		"normal.log": `2024-01-15 10:00:00 Traceback (most recent call last):
  File "test.py", line 1, in <module>
    raise ValueError("normal message without filter keyword")
ValueError: normal message without filter keyword`,
	}

	// Write test files
	for filename, content := range testLogs {
		err := os.WriteFile(filepath.Join(tempDir, filename), []byte(content), 0o644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", filename, err)
		}
	}

	tests := []struct {
		name              string
		filterKeywords    []string
		expectedFileCount int
		description       string
	}{
		{
			name:              "lowercase filter matches all cases",
			filterKeywords:    []string{"error"},
			expectedFileCount: 0, // All files should be filtered OUT (contain "error" in various cases)
			description:       "Using lowercase 'error' filter should exclude all files containing 'ERROR', 'error', or 'Error'",
		},
		{
			name:              "uppercase filter matches all cases",
			filterKeywords:    []string{"ERROR"},
			expectedFileCount: 0, // All files should be filtered OUT
			description:       "Using uppercase 'ERROR' filter should exclude all files containing 'ERROR', 'error', or 'Error'",
		},
		{
			name:              "mixed case filter matches all cases",
			filterKeywords:    []string{"Error"},
			expectedFileCount: 0, // All files should be filtered OUT
			description:       "Using mixed case 'Error' filter should exclude all files containing 'ERROR', 'error', or 'Error'",
		},
		{
			name:              "non-matching filter",
			filterKeywords:    []string{"warning"},
			expectedFileCount: 4, // All files should be included (none contain "warning")
			description:       "Using 'warning' filter should include all files since none contain 'warning'",
		},
		{
			name:              "multiple filters",
			filterKeywords:    []string{"error", "normal"},
			expectedFileCount: 0, // All files should be filtered OUT (all contain either "error" or "normal")
			description:       "Using multiple filters should exclude any file containing any of the filter words",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := commands.ExtractConfig{
				Directory:   tempDir,
				Extensions:  []string{".log"},
				Filter:      tt.filterKeywords,
				Concurrency: 1,
				MinMatches:  0,
			}

			handler := commands.NewExtractHandler(config)
			cmd := &cobra.Command{}

			// Capture output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := handler.Execute(cmd, []string{})

			w.Close()

			os.Stdout = oldStdout

			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			// Read output and count summaries
			output := make([]byte, 4096)
			n, _ := r.Read(output)
			outputStr := string(output[:n])

			// Count actual number of traceback summaries by counting "occurrences]" lines
			actualCount := 0
			lines := strings.Split(outputStr, "\n")

			for _, line := range lines {
				if strings.Contains(line, "occurrences]") {
					actualCount++
				}
			}

			if actualCount != tt.expectedFileCount {
				t.Errorf("%s: expected %d tracebacks, got %d. %s\nOutput: %s",
					tt.name, tt.expectedFileCount, actualCount, tt.description, outputStr)
			}
		})
	}
}

// Edge case tests

func TestExtractConfigDefaults(t *testing.T) {
	config := commands.ExtractConfig{}

	if config.Directory != "" {
		t.Errorf("Expected empty directory, got %s", config.Directory)
	}
	if len(config.Extensions) != 0 {
		t.Errorf("Expected empty extensions, got %d", len(config.Extensions))
	}
	if config.MinMatches != 0 {
		t.Errorf("Expected MinMatches to be 0, got %d", config.MinMatches)
	}
	if config.Verbose {
		t.Error("Expected verbose to be false by default")
	}
}

func TestNewExtractHandlerWithEmptyConfig(t *testing.T) {
	handler := commands.NewExtractHandler(commands.ExtractConfig{})
	if handler == nil {
		t.Fatal("NewExtractHandler returned nil")
	}

	config := handler.GetConfig()
	if config.Directory != "" {
		t.Error("Expected empty directory in config")
	}
}

func TestExtractHandlerWithNonexistentDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	nonexistent := filepath.Join(tmpDir, "does-not-exist")

	config := commands.ExtractConfig{
		Directory:   nonexistent,
		Extensions:  []string{".log"},
		Concurrency: 1,
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	err := handler.Execute(cmd, []string{})
	if err == nil {
		t.Error("Expected error for nonexistent directory, got nil")
	}
}

func TestExtractHandlerWithEmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	config := commands.ExtractConfig{
		Directory:   tmpDir,
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinMatches:  0,
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	// Redirect output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	_ = handler.Execute(cmd, []string{})

	w.Close()
	os.Stdout = oldStdout

	// Read output
	output := make([]byte, 1024)
	r.Read(output)

	// Empty directory may or may not error depending on must-gather detection
	// Just verify it doesn't panic
}

func TestExtractHandlerWithHighMinMatches(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a log file with traceback
	logFile := filepath.Join(tmpDir, "test.log")
	content := `
Traceback (most recent call last):
  File "test.py", line 1
    error
ValueError: test error
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := commands.ExtractConfig{
		Directory:   tmpDir,
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinMatches:  100, // Very high threshold
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	// Redirect output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = handler.Execute(cmd, []string{})

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Execute should not error with high MinMatches: %v", err)
	}

	// Read output - should show no tracebacks due to high threshold
	output := make([]byte, 2048)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Count actual tracebacks
	actualCount := 0
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		if strings.Contains(line, "occurrences]") {
			actualCount++
		}
	}

	if actualCount > 0 {
		t.Errorf("Expected 0 tracebacks with MinMatches=100, got %d", actualCount)
	}
}

func TestExtractHandlerWithMultipleExtensions(t *testing.T) {
	tmpDir := t.TempDir()

	// Create files with different extensions
	for _, ext := range []string{".log", ".txt", ".out"} {
		logFile := filepath.Join(tmpDir, "test"+ext)
		content := `
Traceback (most recent call last):
  File "test.py", line 1
ValueError: test error
`
		err := os.WriteFile(logFile, []byte(content), 0o644)
		if err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	config := commands.ExtractConfig{
		Directory:   tmpDir,
		Extensions:  []string{".log", ".txt", ".out"},
		Concurrency: 1,
		MinMatches:  0,
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	// Redirect output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := handler.Execute(cmd, []string{})

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	// Read output
	output := make([]byte, 4096)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Should find traceback (deduplicated across all extensions)
	if !strings.Contains(outputStr, "Traceback") && !strings.Contains(outputStr, "occurrences]") {
		t.Error("Expected to find traceback in output")
	}
}

func TestExtractHandlerWithConcurrency(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple log files
	for i := 0; i < 5; i++ {
		logFile := filepath.Join(tmpDir, fmt.Sprintf("test%d.log", i))
		content := fmt.Sprintf(`
Traceback (most recent call last):
  File "test%d.py", line 1
ValueError: test error %d
`, i, i)
		err := os.WriteFile(logFile, []byte(content), 0o644)
		if err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	config := commands.ExtractConfig{
		Directory:   tmpDir,
		Extensions:  []string{".log"},
		Concurrency: 4, // Use multiple workers
		MinMatches:  0,
	}

	handler := commands.NewExtractHandler(config)
	cmd := &cobra.Command{}

	// Redirect output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := handler.Execute(cmd, []string{})

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	// Read output
	output := make([]byte, 8192)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Should find tracebacks
	if !strings.Contains(outputStr, "Traceback") && !strings.Contains(outputStr, "occurrences]") {
		t.Error("Expected to find tracebacks in output")
	}
}

func TestExtractHandlerDisplayResults(t *testing.T) {
	tmpDir := t.TempDir()

	config := commands.ExtractConfig{
		Directory:   tmpDir,
		Extensions:  []string{".log"},
		Concurrency: 1,
	}

	handler := commands.NewExtractHandler(config)

	// Test with empty results
	err := handler.DisplayResults(nil)
	if err != nil {
		t.Errorf("DisplayResults with nil should not error: %v", err)
	}

	// Test with results
	results := []extraction.TracebackSummary{
		{Content: "Traceback1", Count: 5},
		{Content: "Traceback2", Count: 10},
		{Content: "Traceback3", Count: 1},
	}

	// Redirect output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = handler.DisplayResults(results)

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("DisplayResults should not error: %v", err)
	}

	// Read output
	output := make([]byte, 4096)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Should contain traceback summaries
	if !strings.Contains(outputStr, "occurrences]") {
		t.Error("Expected output to contain occurrence count")
	}
}
