// Package testutil provides testing utilities and helpers for aap-insight.
package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	dirPerm  = 0o750 // Directory permission for test fixtures.
	filePerm = 0o600 // File permission for test fixtures.
)

// CreateMustGatherFixture creates a minimal must-gather directory structure for testing.
// Returns the path to the created must-gather directory.
func CreateMustGatherFixture(t *testing.T, tmpDir string) string {
	t.Helper()

	mgDir := filepath.Join(tmpDir, "must-gather.local.123456")
	namespacesDir := filepath.Join(mgDir, "namespaces", "test-namespace")

	err := os.MkdirAll(namespacesDir, dirPerm)
	if err != nil {
		t.Fatalf("Failed to create must-gather directories: %v", err)
	}

	// Create required files
	timestampFile := filepath.Join(mgDir, "timestamp")
	err = os.WriteFile(timestampFile, []byte("2025-01-01T00:00:00Z"), filePerm)
	if err != nil {
		t.Fatalf("Failed to create timestamp file: %v", err)
	}

	eventFilterFile := filepath.Join(mgDir, "event-filter.html")
	err = os.WriteFile(eventFilterFile, []byte("<html></html>"), filePerm)
	if err != nil {
		t.Fatalf("Failed to create event-filter.html: %v", err)
	}

	return mgDir
}

// CreateLogFile creates a log file with the given content in the specified directory.
func CreateLogFile(t *testing.T, dir, filename, content string) string {
	t.Helper()

	logPath := filepath.Join(dir, filename)
	err := os.WriteFile(logPath, []byte(content), filePerm)
	if err != nil {
		t.Fatalf("Failed to create log file %s: %v", filename, err)
	}

	return logPath
}

// CreateMockTraceback returns a mock Python traceback string for testing.
func CreateMockTraceback(errorType, errorMessage string) string {
	return `Traceback (most recent call last):
  File "test.py", line 1, in <module>
    raise ` + errorType + `("` + errorMessage + `")
` + errorType + `: ` + errorMessage + `
`
}

// CreateMockLogEntry creates a mock log entry with timestamp and message.
func CreateMockLogEntry(timestamp, level, message string) string {
	return timestamp + " " + level + " " + message + "\n"
}

// CreateMockJobLog creates a mock job log with job ID and log lines.
func CreateMockJobLog(jobID string, lines []string) string {
	result := ""
	for _, line := range lines {
		result += "2025-01-01T10:00:00Z [automation-" + jobID + "] " + line + "\n"
	}

	return result
}

// CreateMockWebLog creates a mock nginx access log entry.
func CreateMockWebLog(timestamp, method, path, status, size, userAgent string) string {
	return timestamp + ` 192.168.1.1 - admin [01/Jan/2025:10:00:00 +0000] "` +
		method + ` ` + path + ` HTTP/1.1" ` + status + ` ` + size +
		` "-" "` + userAgent + `"` + "\n"
}

// AssertFileExists checks if a file exists at the given path.
func AssertFileExists(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("Expected file to exist at %s, but it doesn't", path)
	}
}

// AssertFileNotExists checks if a file does not exist at the given path.
func AssertFileNotExists(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); err == nil {
		t.Errorf("Expected file not to exist at %s, but it does", path)
	}
}

// AssertDirExists checks if a directory exists at the given path.
func AssertDirExists(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		t.Errorf("Expected directory to exist at %s, but it doesn't", path)

		return
	}
	if !info.IsDir() {
		t.Errorf("Expected %s to be a directory, but it's a file", path)
	}
}

// CountLines counts the number of lines in a string.
func CountLines(s string) int {
	if s == "" {
		return 0
	}
	count := 0
	for _, c := range s {
		if c == '\n' {
			count++
		}
	}
	// Add 1 if the string doesn't end with a newline
	if s[len(s)-1] != '\n' {
		count++
	}

	return count
}

// ContainsString checks if a string contains a substring (case-sensitive).
func ContainsString(s, substr string) bool {
	return len(s) >= len(substr) && containsSubstring(s, substr)
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}

	return false
}
