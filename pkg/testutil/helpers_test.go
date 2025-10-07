package testutil_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aap-insight/pkg/testutil"
)

func TestCreateMustGatherFixture(t *testing.T) {
	tmpDir := t.TempDir()

	mgDir := testutil.CreateMustGatherFixture(t, tmpDir)

	// Check that the directory was created
	testutil.AssertDirExists(t, mgDir)

	// Check that required files exist
	testutil.AssertFileExists(t, filepath.Join(mgDir, "timestamp"))
	testutil.AssertFileExists(t, filepath.Join(mgDir, "event-filter.html"))

	// Check that namespaces directory exists
	testutil.AssertDirExists(t, filepath.Join(mgDir, "namespaces", "test-namespace"))
}

func TestCreateLogFile(t *testing.T) {
	tmpDir := t.TempDir()

	content := "test log content"
	logPath := testutil.CreateLogFile(t, tmpDir, "test.log", content)

	testutil.AssertFileExists(t, logPath)

	// Verify content
	readContent, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	if string(readContent) != content {
		t.Errorf("Expected content %q, got %q", content, string(readContent))
	}
}

func TestCreateMockTraceback(t *testing.T) {
	traceback := testutil.CreateMockTraceback("ValueError", "test error message")

	if !strings.Contains(traceback, "Traceback") {
		t.Error("Expected traceback to contain 'Traceback'")
	}
	if !strings.Contains(traceback, "ValueError") {
		t.Error("Expected traceback to contain 'ValueError'")
	}
	if !strings.Contains(traceback, "test error message") {
		t.Error("Expected traceback to contain error message")
	}
}

func TestCreateMockLogEntry(t *testing.T) {
	entry := testutil.CreateMockLogEntry("2025-01-01T10:00:00Z", "ERROR", "test error")

	if !strings.Contains(entry, "2025-01-01T10:00:00Z") {
		t.Error("Expected log entry to contain timestamp")
	}
	if !strings.Contains(entry, "ERROR") {
		t.Error("Expected log entry to contain level")
	}
	if !strings.Contains(entry, "test error") {
		t.Error("Expected log entry to contain message")
	}
}

func TestCreateMockJobLog(t *testing.T) {
	lines := []string{"Starting job", "Running task", "Job completed"}
	log := testutil.CreateMockJobLog("job-12345", lines)

	if !strings.Contains(log, "automation-job-12345") {
		t.Error("Expected log to contain job ID")
	}
	if !strings.Contains(log, "Starting job") {
		t.Error("Expected log to contain first line")
	}
	if !strings.Contains(log, "Job completed") {
		t.Error("Expected log to contain last line")
	}
}

func TestCreateMockWebLog(t *testing.T) {
	log := testutil.CreateMockWebLog(
		"2025-01-01T10:00:00Z",
		"GET",
		"/api/v2/jobs",
		"200",
		"1024",
		"curl/7.0",
	)

	if !strings.Contains(log, "GET") {
		t.Error("Expected log to contain method")
	}
	if !strings.Contains(log, "/api/v2/jobs") {
		t.Error("Expected log to contain path")
	}
	if !strings.Contains(log, "200") {
		t.Error("Expected log to contain status code")
	}
	if !strings.Contains(log, "curl/7.0") {
		t.Error("Expected log to contain user agent")
	}
}

func TestAssertFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	// Create the file
	err := os.WriteFile(testFile, []byte("test"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Should not fail
	testutil.AssertFileExists(t, testFile)
}

func TestAssertFileNotExists(t *testing.T) {
	tmpDir := t.TempDir()
	nonexistent := filepath.Join(tmpDir, "nonexistent.txt")

	// Should not fail
	testutil.AssertFileNotExists(t, nonexistent)
}

func TestAssertDirExists(t *testing.T) {
	tmpDir := t.TempDir()

	// Should not fail
	testutil.AssertDirExists(t, tmpDir)
}

func TestCountLines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"empty string", "", 0},
		{"single line with newline", "line1\n", 1},
		{"single line without newline", "line1", 1},
		{"multiple lines with newline", "line1\nline2\nline3\n", 3},
		{"multiple lines without final newline", "line1\nline2\nline3", 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := testutil.CountLines(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %d lines, got %d", tt.expected, result)
			}
		})
	}
}

func TestContainsString(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		substr   string
		expected bool
	}{
		{"contains at start", "hello world", "hello", true},
		{"contains at end", "hello world", "world", true},
		{"contains in middle", "hello world", " ", true},
		{"does not contain", "hello world", "goodbye", false},
		{"empty substring", "hello", "", true},
		{"empty string", "", "hello", false},
		{"exact match", "hello", "hello", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := testutil.ContainsString(tt.s, tt.substr)
			if result != tt.expected {
				t.Errorf("ContainsString(%q, %q) = %v, expected %v",
					tt.s, tt.substr, result, tt.expected)
			}
		})
	}
}
