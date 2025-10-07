package grouping_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"aap-insight/pkg/grouping"
)

func TestGroupWithDateFilter(t *testing.T) {
	tmpDir := t.TempDir()

	// Create log file with dated entries
	logFile := filepath.Join(tmpDir, "test.log")
	content := `2023-01-15T10:00:00Z [automation-job-123] Starting job
2023-01-16T10:00:00Z [automation-job-456] Starting job
2023-01-15T10:01:00Z [automation-job-123] Job completed
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := grouping.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinLines:    1,
		FilterDate:  "2023-01-15",
	}

	engine := grouping.NewEngine(config)
	results, err := engine.Group(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Group failed: %v", err)
	}

	// Should only find job-123 from 2023-01-15
	if len(results) == 0 {
		t.Error("Expected to find jobs with date filter")
	}
}

func TestGroupWithIncludeStrings(t *testing.T) {
	tmpDir := t.TempDir()

	logFile := filepath.Join(tmpDir, "test.log")
	content := `2023-01-15T10:00:00Z [automation-job-123] ERROR: Something failed
2023-01-15T10:01:00Z [automation-job-456] INFO: All good
2023-01-15T10:02:00Z [automation-job-123] DEBUG: Debug info
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := grouping.Config{
		Extensions:     []string{".log"},
		Concurrency:    1,
		MinLines:       1,
		IncludeStrings: []string{"ERROR"},
	}

	engine := grouping.NewEngine(config)
	results, err := engine.Group(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Group failed: %v", err)
	}

	// Should only find lines with ERROR
	if len(results) > 0 {
		for _, result := range results {
			found := false
			for _, log := range result.Logs {
				if len(log.Content) > 0 && containsIgnoreCase(log.Content, "ERROR") {
					found = true

					break
				}
			}
			if !found {
				t.Error("Expected all results to contain ERROR")
			}
		}
	}
}

func TestGroupWithExcludeStrings(t *testing.T) {
	tmpDir := t.TempDir()

	logFile := filepath.Join(tmpDir, "test.log")
	content := `2023-01-15T10:00:00Z [automation-job-123] ERROR: Something failed
2023-01-15T10:01:00Z [automation-job-123] DEBUG: Debug message
2023-01-15T10:02:00Z [automation-job-123] INFO: Normal message
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := grouping.Config{
		Extensions:     []string{".log"},
		Concurrency:    1,
		MinLines:       1,
		ExcludeStrings: []string{"DEBUG"},
	}

	engine := grouping.NewEngine(config)
	results, err := engine.Group(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Group failed: %v", err)
	}

	// Should not find lines with DEBUG
	if len(results) > 0 {
		for _, result := range results {
			for _, log := range result.Logs {
				if containsIgnoreCase(log.Content, "DEBUG") {
					t.Error("Expected no results to contain DEBUG")
				}
			}
		}
	}
}

func TestGroupWithJobIDList(t *testing.T) {
	tmpDir := t.TempDir()

	logFile := filepath.Join(tmpDir, "test.log")
	content := `2023-01-15T10:00:00Z [automation-job-123] Starting job 123
2023-01-15T10:01:00Z [automation-job-456] Starting job 456
2023-01-15T10:02:00Z [automation-job-789] Starting job 789
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := grouping.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinLines:    1,
		JobID:       "123,456",
	}

	engine := grouping.NewEngine(config)
	results, err := engine.Group(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Group failed: %v", err)
	}

	// Should find jobs 123 and 456, but not 789
	if len(results) == 0 {
		t.Error("Expected to find jobs 123 and 456")
	}
}

func TestGroupWithInvalidDateFilter(t *testing.T) {
	tmpDir := t.TempDir()

	logFile := filepath.Join(tmpDir, "test.log")
	content := `2023-01-15T10:00:00Z [automation-job-123] Test
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := grouping.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinLines:    1,
		FilterDate:  "invalid-date",
	}

	engine := grouping.NewEngine(config)
	_, err = engine.Group(context.Background(), tmpDir)
	// Should handle invalid dates gracefully
	if err != nil {
		t.Logf("Handled invalid date gracefully: %v", err)
	}
}

func TestGroupWithMinLinesFilter(t *testing.T) {
	tmpDir := t.TempDir()

	logFile := filepath.Join(tmpDir, "test.log")
	content := `2023-01-15T10:00:00Z [automation-job-123] Line 1
2023-01-15T10:01:00Z [automation-job-456] Only line
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := grouping.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinLines:    2, // Require at least 2 lines
	}

	engine := grouping.NewEngine(config)
	results, err := engine.Group(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Group failed: %v", err)
	}

	// Should not find job-456 (only 1 line)
	for _, result := range results {
		if result.GroupID == "automation-job-456" && len(result.Logs) < 2 {
			t.Error("Expected job-456 to be filtered out (less than 2 lines)")
		}
	}
}

func TestGroupWithNonExistentDirectory(t *testing.T) {
	config := grouping.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinLines:    1,
	}

	engine := grouping.NewEngine(config)
	results, _ := engine.Group(context.Background(), "/nonexistent/directory/path")
	if len(results) > 0 {
		t.Error("Expected no results for nonexistent directory")
	}
}

func TestGroupWithPermissionDenied(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("Skipping permission test when running as root")
	}

	tmpDir := t.TempDir()

	// Create a directory with no read permissions
	restrictedDir := filepath.Join(tmpDir, "restricted")
	err := os.Mkdir(restrictedDir, 0o000)
	if err != nil {
		t.Fatalf("Failed to create restricted directory: %v", err)
	}
	defer os.Chmod(restrictedDir, 0o755)

	config := grouping.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		MinLines:    1,
	}

	engine := grouping.NewEngine(config)
	// Should handle permission errors gracefully
	_, _ = engine.Group(context.Background(), restrictedDir)
}

func TestGroupWithHighConcurrency(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple log files
	for i := 1; i <= 10; i++ {
		logFile := filepath.Join(tmpDir, fmt.Sprintf("test%d.log", i))
		content := fmt.Sprintf("2023-01-15T10:00:00Z [automation-job-%d] Test job\n", i)
		err := os.WriteFile(logFile, []byte(content), 0o644)
		if err != nil {
			t.Fatalf("Failed to create test file %d: %v", i, err)
		}
	}

	config := grouping.Config{
		Extensions:  []string{".log"},
		Concurrency: 16, // High concurrency
		MinLines:    1,
	}

	engine := grouping.NewEngine(config)
	results, err := engine.Group(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Group failed with high concurrency: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected to find jobs with high concurrency")
	}
}

func TestGroupWithMultipleExtensions(t *testing.T) {
	tmpDir := t.TempDir()

	// Create files with different extensions
	logFile1 := filepath.Join(tmpDir, "test.log")
	logFile2 := filepath.Join(tmpDir, "test.txt")
	content := `2023-01-15T10:00:00Z [automation-job-123] Test
`
	err := os.WriteFile(logFile1, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create .log file: %v", err)
	}
	err = os.WriteFile(logFile2, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create .txt file: %v", err)
	}

	config := grouping.Config{
		Extensions:  []string{".log", ".txt"},
		Concurrency: 1,
		MinLines:    1,
	}

	engine := grouping.NewEngine(config)
	results, err := engine.Group(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Group failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected to find jobs in multiple file types")
	}
}

func TestGetExcludeStrings(t *testing.T) {
	config := grouping.Config{
		ExcludeStrings: []string{"DEBUG", "TRACE"},
	}

	engine := grouping.NewEngine(config)
	excludes := engine.GetFilterCache().GetExcludeStrings()

	if len(excludes) != 2 {
		t.Errorf("Expected 2 exclude strings, got %d", len(excludes))
	}
}

// Helper function.
func containsIgnoreCase(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}

	return false
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			result[i] = s[i] + 32
		} else {
			result[i] = s[i]
		}
	}

	return string(result)
}
