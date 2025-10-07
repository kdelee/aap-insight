package commands_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aap-insight/pkg/commands"
	"aap-insight/pkg/grouping"

	"github.com/spf13/cobra"
)

func TestNewGroupHandler(t *testing.T) {
	config := commands.GroupConfig{
		Directory:      "/test/dir",
		Extensions:     []string{".log", ".txt"},
		MinLines:       5,
		FilterDate:     "2023-01-15",
		Concurrency:    8,
		IncludeAll:     true,
		ExcludeStrings: []string{"debug", "trace"},
		IncludeStrings: []string{"error", "warning"},
		JobID:          "12345",
		Verbose:        true,
	}

	handler := commands.NewGroupHandler(config)
	if handler == nil {
		t.Fatal("NewGroupHandler returned nil")
	}

	handlerConfig := handler.GetConfig()
	if handlerConfig.Directory != config.Directory {
		t.Errorf("Expected directory %s, got %s", config.Directory, handlerConfig.Directory)
	}

	if len(handlerConfig.Extensions) != len(config.Extensions) {
		t.Errorf("Expected %d extensions, got %d", len(config.Extensions), len(handlerConfig.Extensions))
	}

	if handlerConfig.MinLines != config.MinLines {
		t.Errorf("Expected MinLines %d, got %d", config.MinLines, handlerConfig.MinLines)
	}

	if handlerConfig.JobID != config.JobID {
		t.Errorf("Expected JobID %s, got %s", config.JobID, handlerConfig.JobID)
	}

	if handlerConfig.IncludeAll != config.IncludeAll {
		t.Errorf("Expected IncludeAll %v, got %v", config.IncludeAll, handlerConfig.IncludeAll)
	}
}

func TestShouldIncludeJobID(t *testing.T) {
	tests := []struct {
		name     string
		config   commands.GroupConfig
		jobID    string
		expected bool
	}{
		{
			name: "specific job ID matches",
			config: commands.GroupConfig{
				JobID:      "12345",
				IncludeAll: false,
			},
			jobID:    "automation-job-12345",
			expected: true,
		},
		{
			name: "specific job ID doesn't match",
			config: commands.GroupConfig{
				JobID:      "12345",
				IncludeAll: false,
			},
			jobID:    "automation-job-67890",
			expected: false,
		},
		{
			name: "include all jobs matches",
			config: commands.GroupConfig{
				JobID:      "12345",
				IncludeAll: true,
			},
			jobID:    "job-12345",
			expected: true,
		},
		{
			name: "include all jobs doesn't match",
			config: commands.GroupConfig{
				JobID:      "12345",
				IncludeAll: true,
			},
			jobID:    "job-67890",
			expected: false,
		},
		{
			name: "no job ID filter includes all",
			config: commands.GroupConfig{
				JobID:      "",
				IncludeAll: false,
			},
			jobID:    "automation-job-12345",
			expected: true,
		},
		{
			name: "include strings filter matches",
			config: commands.GroupConfig{
				JobID:          "",
				IncludeStrings: []string{"automation", "job"},
			},
			jobID:    "automation-job-12345",
			expected: true,
		},
		{
			name: "include strings filter doesn't match",
			config: commands.GroupConfig{
				JobID:          "",
				IncludeStrings: []string{"task", "process"},
			},
			jobID:    "automation-job-12345",
			expected: false,
		},
		{
			name: "no filters includes all",
			config: commands.GroupConfig{
				JobID:          "",
				IncludeStrings: []string{},
			},
			jobID:    "automation-job-12345",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewGroupHandler(tt.config)
			result := handler.ShouldIncludeJobID(tt.jobID)

			if result != tt.expected {
				t.Errorf("shouldIncludeJobID(%s) = %v, expected %v", tt.jobID, result, tt.expected)
			}
		})
	}
}

func TestGroupDisplayResults(t *testing.T) {
	tests := []struct {
		name    string
		results []grouping.GroupResult
	}{
		{
			name:    "no results",
			results: []grouping.GroupResult{},
		},
		{
			name: "single group",
			results: []grouping.GroupResult{
				{
					GroupID:   "automation-job-12345",
					Count:     3,
					FirstTime: parseTime("2023-01-15T10:00:00Z"),
					LastTime:  parseTime("2023-01-15T10:05:00Z"),
					Logs: []grouping.LogEntry{
						{
							Content:   "2023-01-15T10:00:00Z INFO Starting automation-job-12345",
							Timestamp: parseTime("2023-01-15T10:00:00Z"),
							FilePath:  "/test/log1.log",
						},
						{
							Content:   "2023-01-15T10:03:00Z ERROR automation-job-12345 failed",
							Timestamp: parseTime("2023-01-15T10:03:00Z"),
							FilePath:  "/test/log1.log",
						},
						{
							Content:   "2023-01-15T10:05:00Z INFO automation-job-12345 recovered",
							Timestamp: parseTime("2023-01-15T10:05:00Z"),
							FilePath:  "/test/log1.log",
						},
					},
				},
			},
		},
		{
			name: "multiple groups",
			results: []grouping.GroupResult{
				{
					GroupID:   "automation-job-12345",
					Count:     2,
					FirstTime: parseTime("2023-01-15T10:00:00Z"),
					LastTime:  parseTime("2023-01-15T10:02:00Z"),
					Logs: []grouping.LogEntry{
						{
							Content:   "2023-01-15T10:00:00Z INFO Starting automation-job-12345",
							Timestamp: parseTime("2023-01-15T10:00:00Z"),
							FilePath:  "/test/log1.log",
						},
						{
							Content:   "2023-01-15T10:02:00Z INFO automation-job-12345 completed",
							Timestamp: parseTime("2023-01-15T10:02:00Z"),
							FilePath:  "/test/log1.log",
						},
					},
				},
				{
					GroupID:   "automation-job-67890",
					Count:     1,
					FirstTime: parseTime("2023-01-15T11:00:00Z"),
					LastTime:  parseTime("2023-01-15T11:00:00Z"),
					Logs: []grouping.LogEntry{
						{
							Content:   "2023-01-15T11:00:00Z INFO Starting automation-job-67890",
							Timestamp: parseTime("2023-01-15T11:00:00Z"),
							FilePath:  "/test/log2.log",
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewGroupHandler(commands.GroupConfig{})

			// Capture output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := handler.DisplayResults(tt.results)

			w.Close()

			os.Stdout = oldStdout

			if err != nil {
				t.Errorf("displayResults returned error: %v", err)
			}

			// Read output
			output := make([]byte, 2048)
			n, _ := r.Read(output)
			outputStr := string(output[:n])

			if len(tt.results) == 0 {
				if !strings.Contains(outputStr, "No matching log groups found") {
					t.Error("Expected 'No matching log groups found' for empty results")
				}
			} else {
				if !strings.Contains(outputStr, "GROUPED LOGS RESULTS") {
					t.Error("Expected output to contain 'GROUPED LOGS RESULTS'")
				}

				// Check that each group is represented in output
				for _, result := range tt.results {
					if !strings.Contains(outputStr, result.GroupID) {
						t.Errorf("Expected output to contain group ID '%s'", result.GroupID)
					}
				}
			}
		})
	}
}

func TestGroupExecuteWithValidConfig(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "group_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test log file with job entries
	logFile := filepath.Join(tempDir, "test.log")
	logContent := `2023-01-15T10:00:00Z INFO Starting automation-job-12345-abc
2023-01-15T10:01:00Z ERROR automation-job-12345-abc failed to connect
2023-01-15T10:02:00Z INFO automation-job-67890-def starting
2023-01-15T10:03:00Z INFO automation-job-12345-abc completed
`

	if logErr := os.WriteFile(logFile, []byte(logContent), 0o644); logErr != nil {
		t.Fatalf("Failed to write test file: %v", logErr)
	}

	config := commands.GroupConfig{
		Directory:   tempDir,
		Extensions:  []string{".log"},
		MinLines:    1,
		Concurrency: 2,
		Verbose:     true,
	}

	handler := commands.NewGroupHandler(config)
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
		"Searching directory:",
		"Pattern:",
		"File extensions:",
		"Workers:",
		"Starting analysis",
		"Analysis complete",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(outputStr, expected) {
			t.Errorf("Expected output to contain '%s', got: %s", expected, outputStr)
		}
	}
}

func TestExecuteWithJobIDFilter(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "group_jobid_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	config := commands.GroupConfig{
		Directory:   tempDir,
		Extensions:  []string{".log"},
		MinLines:    1,
		Concurrency: 1,
		JobID:       "12345",
		IncludeAll:  false,
		Verbose:     true,
	}

	handler := commands.NewGroupHandler(config)
	cmd := &cobra.Command{}

	// Capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = handler.Execute(cmd, []string{})

	w.Close()

	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Execute with JobID filter returned error: %v", err)
	}

	// Read output
	output := make([]byte, 1024)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Should show automation-job pattern when IncludeAll is false
	if !strings.Contains(outputStr, "automation-job") {
		t.Error("Expected output to show 'automation-job' pattern")
	}
}

func TestExecuteWithIncludeAllJobs(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "group_includeall_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	config := commands.GroupConfig{
		Directory:   tempDir,
		Extensions:  []string{".log"},
		MinLines:    1,
		Concurrency: 1,
		JobID:       "67890",
		IncludeAll:  true,
		Verbose:     true,
	}

	handler := commands.NewGroupHandler(config)
	cmd := &cobra.Command{}

	// Capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = handler.Execute(cmd, []string{})

	w.Close()

	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Execute with IncludeAll returned error: %v", err)
	}

	// Read output
	output := make([]byte, 1024)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Should show job pattern when IncludeAll is true
	if !strings.Contains(outputStr, "job") {
		t.Error("Expected output to show 'job' pattern when IncludeAll is true")
	}
}

func TestGroupExecuteWithInvalidDirectory(t *testing.T) {
	config := commands.GroupConfig{
		Directory:   "/nonexistent/directory",
		Extensions:  []string{".log"},
		MinLines:    1,
		Concurrency: 1,
		Verbose:     false,
	}

	handler := commands.NewGroupHandler(config)
	cmd := &cobra.Command{}

	// This should handle the error gracefully
	err := handler.Execute(cmd, []string{})
	// The handler should handle nonexistent directories without crashing
	if err != nil {
		t.Logf("Execute with invalid directory returned expected error: %v", err)
	}
}

func TestGroupCaseInsensitiveFiltering(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "group_case_insensitive_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test files with different case job patterns
	testLogs := map[string]string{
		"uppercase.log": `2024-01-15 10:00:00 automation-job-12345 ERROR: uppercase error message
2024-01-15 10:01:00 automation-job-12345 Job processing`,

		"lowercase.log": `2024-01-15 10:00:00 automation-job-67890 error: lowercase error message
2024-01-15 10:01:00 automation-job-67890 Job processing`,

		"mixedcase.log": `2024-01-15 10:00:00 automation-job-11111 Error: mixed case error message
2024-01-15 10:01:00 automation-job-11111 Job processing`,

		"normal.log": `2024-01-15 10:00:00 automation-job-22222 normal message without filter keyword
2024-01-15 10:01:00 automation-job-22222 Job processing`,
	}

	// Write test files
	for filename, content := range testLogs {
		err := os.WriteFile(filepath.Join(tempDir, filename), []byte(content), 0o644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", filename, err)
		}
	}

	tests := []struct {
		name                  string
		includeStrings        []string
		excludeStrings        []string
		expectedJobGroupCount int
		description           string
	}{
		{
			name:                  "include lowercase error matches all cases",
			includeStrings:        []string{"error"},
			excludeStrings:        []string{},
			expectedJobGroupCount: 3, // Should match ERROR, error, and Error
			description:           "Using lowercase 'error' include filter should match all files containing 'ERROR', 'error', or 'Error'",
		},
		{
			name:                  "exclude uppercase error matches all cases",
			includeStrings:        []string{},
			excludeStrings:        []string{"ERROR"},
			expectedJobGroupCount: 4, // Job groups remain, but individual error lines are filtered out
			description:           "Using uppercase 'ERROR' exclude filter should exclude individual lines containing 'ERROR', 'error', or 'Error' but keep job groups",
		},
		{
			name:                  "include mixed case error matches all cases",
			includeStrings:        []string{"Error"},
			excludeStrings:        []string{},
			expectedJobGroupCount: 3, // Should match ERROR, error, and Error
			description:           "Using mixed case 'Error' include filter should match all files containing 'ERROR', 'error', or 'Error'",
		},
		{
			name:                  "non-matching include filter",
			includeStrings:        []string{"warning"},
			excludeStrings:        []string{},
			expectedJobGroupCount: 0, // None contain "warning"
			description:           "Using 'warning' include filter should match no jobs since none contain 'warning'",
		},
		{
			name:                  "include and exclude filters combined",
			includeStrings:        []string{"job"},
			excludeStrings:        []string{"error"},
			expectedJobGroupCount: 4, // Include lines with "job", exclude lines with "error", but job groups remain
			description:           "Using include 'job' and exclude 'error' should include lines with 'job' but exclude lines with 'error'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := commands.GroupConfig{
				Directory:      tempDir,
				Extensions:     []string{".log"},
				MinLines:       1, // Allow single line groups for testing
				IncludeStrings: tt.includeStrings,
				ExcludeStrings: tt.excludeStrings,
				Concurrency:    1,
				Verbose:        false,
			}

			handler := commands.NewGroupHandler(config)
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

			// Read output and count job groups
			output := make([]byte, 4096)
			n, _ := r.Read(output)
			outputStr := string(output[:n])

			// Count actual number of job groups by counting "automation-job-" lines
			actualCount := 0
			lines := strings.Split(outputStr, "\n")

			for _, line := range lines {
				if strings.Contains(line, "📝 automation-job-") {
					actualCount++
				}
			}

			if actualCount != tt.expectedJobGroupCount {
				t.Errorf("%s: expected %d job groups, got %d. %s\nOutput: %s",
					tt.name, tt.expectedJobGroupCount, actualCount, tt.description, outputStr)
			}
		})
	}
}

// TestMinuteBreakdownBug demonstrates the bug where minute breakdown counts
// log entries instead of unique jobs per minute.
func TestMinuteBreakdownBug(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "minute_breakdown_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test log file with specific scenario:
	// - 2 unique jobs (automation-job-12345 and automation-job-67890)
	// - automation-job-12345 has 5 log entries at 10:00
	// - automation-job-67890 has 3 log entries at 10:00
	// - Total: 8 log entries but only 2 unique jobs at 10:00
	logFile := filepath.Join(tempDir, "test.log")
	logContent := `2025-01-15T10:00:00Z INFO Starting automation-job-12345
2025-01-15T10:00:10Z DEBUG automation-job-12345 initializing
2025-01-15T10:00:20Z INFO automation-job-12345 processing
2025-01-15T10:00:30Z DEBUG automation-job-12345 working
2025-01-15T10:00:45Z INFO automation-job-12345 completed
2025-01-15T10:00:05Z INFO Starting automation-job-67890
2025-01-15T10:00:25Z DEBUG automation-job-67890 processing
2025-01-15T10:00:50Z INFO automation-job-67890 completed
`

	if logErr := os.WriteFile(logFile, []byte(logContent), 0o644); logErr != nil {
		t.Fatalf("Failed to write test file: %v", logErr)
	}

	config := commands.GroupConfig{
		Directory:   tempDir,
		Extensions:  []string{".log"},
		MinLines:    1,
		Concurrency: 1,
		FilterDate:  "2025-01-15", // Enable date filter to trigger minute breakdown
		Verbose:     false,
	}

	handler := commands.NewGroupHandler(config)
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

	// Read output
	output := make([]byte, 8192)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Parse the minute breakdown output
	// The bug will show "10:00: 8 jobs" (counting log entries)
	// The correct output should be "10:00: 2 jobs" (counting unique jobs)

	// Expected output pattern: "10:00: X jobs"
	lines := strings.Split(outputStr, "\n")
	var minuteBreakdownLine string
	foundBreakdown := false

	for _, line := range lines {
		if strings.Contains(line, "10:00:") && strings.Contains(line, "jobs") {
			minuteBreakdownLine = line
			foundBreakdown = true

			break
		}
	}

	if !foundBreakdown {
		t.Error("Expected to find minute breakdown line in output")
		t.Logf("Full output:\n%s", outputStr)

		return
	}

	t.Logf("Minute breakdown line: %s", minuteBreakdownLine)

	// Extract the job count from the line (format: "10:00: X jobs")
	parts := strings.Split(minuteBreakdownLine, ":")
	if len(parts) < 3 {
		t.Errorf("Unexpected format for minute breakdown line: %s", minuteBreakdownLine)

		return
	}

	// Get the part after the second colon (should be " X jobs")
	jobCountPart := strings.TrimSpace(parts[2])
	jobCountStr := strings.Split(jobCountPart, " ")[0]

	t.Logf("Extracted job count: %s", jobCountStr)

	// Verify the fix: should count unique jobs (2), not log entries (8)
	if jobCountStr != "2" {
		t.Errorf("Expected minute breakdown to show 2 unique jobs, but got: %s", jobCountStr)
		t.Log("BUG STILL PRESENT:")
		t.Log("  Expected: 10:00: 2 jobs (2 unique job IDs)")
		t.Logf("  Actual:   10:00: %s jobs", jobCountStr)
		t.Log("  Issue:    Counting log entries instead of unique jobs")
	} else {
		t.Log("✅ Fix verified: Minute breakdown correctly counts unique jobs")
	}

	// Check for the summary as well
	if !strings.Contains(outputStr, "Total Job Groups Found: 2") {
		t.Error("Expected 'Total Job Groups Found: 2' in summary")
	}
}

// Helper function to parse time strings for testing.
func parseTime(timeStr string) time.Time {
	t, err := time.Parse("2006-01-02T15:04:05Z", timeStr)
	if err != nil {
		panic(err)
	}

	return t
}
