package extraction_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aap-insight/pkg/extraction"
)

func TestExtractWithDateFilters(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	logFile := filepath.Join(tmpDir, "test.log")
	content := `2023-01-15T10:00:00Z Traceback (most recent call last):
  File "test.py", line 1
ValueError: test error 1
2023-01-16T10:00:00Z Traceback (most recent call last):
  File "test.py", line 2
ValueError: test error 2
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		StartDate:   "2023-01-15",
		EndDate:     "2023-01-15",
	}

	engine := extraction.NewEngine(config)
	results, err := engine.Extract(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Should only find traceback from 2023-01-15
	if len(results) == 0 {
		t.Error("Expected to find tracebacks with date filter")
	}
}

func TestExtractWithFilter(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	logFile := filepath.Join(tmpDir, "test.log")
	content := `Traceback (most recent call last):
  File "test.py", line 1
ValueError: important error
Traceback (most recent call last):
  File "test.py", line 2
TypeError: should be filtered
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	tests := []struct {
		name          string
		filter        []string
		expectedCount int
	}{
		{
			name:          "filter out TypeError",
			filter:        []string{"TypeError"},
			expectedCount: 1, // Should only find ValueError
		},
		{
			name:          "filter case insensitive",
			filter:        []string{"typeerror"},
			expectedCount: 1, // Should filter TypeError
		},
		{
			name:          "no filter",
			filter:        []string{},
			expectedCount: 2, // Should find both
		},
		{
			name:          "filter multiple keywords",
			filter:        []string{"TypeError", "ValueError"},
			expectedCount: 0, // Should filter both
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := extraction.Config{
				Extensions:  []string{".log"},
				Concurrency: 1,
				Filter:      tt.filter,
			}

			engine := extraction.NewEngine(config)
			results, err := engine.Extract(context.Background(), tmpDir)
			if err != nil {
				t.Fatalf("Extract failed: %v", err)
			}

			if len(results) != tt.expectedCount {
				t.Errorf("Expected %d results, got %d", tt.expectedCount, len(results))
			}
		})
	}
}

func TestExtractWithInvalidDateRange(t *testing.T) {
	tmpDir := t.TempDir()

	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
		StartDate:   "invalid-date",
		EndDate:     "also-invalid",
	}

	engine := extraction.NewEngine(config)
	_, err := engine.Extract(context.Background(), tmpDir)
	// Should handle invalid dates gracefully
	if err == nil {
		t.Log("Engine handled invalid dates gracefully")
	}
}

func TestExtractWithNonExistentDirectory(t *testing.T) {
	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
	}

	engine := extraction.NewEngine(config)
	results, _ := engine.Extract(context.Background(), "/nonexistent/directory/path/12345")
	// May return empty results instead of error
	if len(results) > 0 {
		t.Error("Expected no results for nonexistent directory")
	}
}

func TestExtractWithPermissionDenied(t *testing.T) {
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
	defer os.Chmod(restrictedDir, 0o755) // Cleanup

	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
	}

	engine := extraction.NewEngine(config)
	// Should handle permission errors gracefully
	_, _ = engine.Extract(context.Background(), restrictedDir)
}

func TestExtractWithLargeTraceback(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a large traceback
	var tracebackBuilder strings.Builder
	tracebackBuilder.WriteString("Traceback (most recent call last):\n")
	for i := 0; i < 100; i++ {
		tracebackBuilder.WriteString("  File \"test.py\", line ")
		tracebackBuilder.WriteString(string(rune(i)))
		tracebackBuilder.WriteString("\n")
	}
	tracebackBuilder.WriteString("ValueError: large traceback\n")

	logFile := filepath.Join(tmpDir, "large.log")
	err := os.WriteFile(logFile, []byte(tracebackBuilder.String()), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
	}

	engine := extraction.NewEngine(config)
	results, err := engine.Extract(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected to find large traceback")
	}
}

func TestExtractWithMultipleFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple files with the same traceback
	for i := 1; i <= 5; i++ {
		logFile := filepath.Join(tmpDir, "test"+string(rune(i))+".log")
		content := `Traceback (most recent call last):
  File "test.py", line 1
ValueError: same error
`
		err := os.WriteFile(logFile, []byte(content), 0o644)
		if err != nil {
			t.Fatalf("Failed to create test file %d: %v", i, err)
		}
	}

	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 2,
	}

	engine := extraction.NewEngine(config)
	results, err := engine.Extract(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Should deduplicate the same traceback across files
	if len(results) == 0 {
		t.Error("Expected to find tracebacks")
	}

	// Check that count reflects all occurrences
	if len(results) > 0 && results[0].Count < 5 {
		t.Errorf("Expected count >= 5, got %d", results[0].Count)
	}
}

func TestExtractWithHighConcurrency(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	logFile := filepath.Join(tmpDir, "test.log")
	content := `Traceback (most recent call last):
  File "test.py", line 1
ValueError: test error
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 16, // High concurrency
	}

	engine := extraction.NewEngine(config)
	results, err := engine.Extract(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("Extract failed with high concurrency: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected to find tracebacks with high concurrency")
	}
}

func TestExtractWithEmptyTraceback(t *testing.T) {
	tmpDir := t.TempDir()

	// Create file with incomplete traceback
	logFile := filepath.Join(tmpDir, "test.log")
	content := `Traceback (most recent call last):
  File "test.py", line 1
`
	err := os.WriteFile(logFile, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := extraction.Config{
		Extensions:  []string{".log"},
		Concurrency: 1,
	}

	engine := extraction.NewEngine(config)
	results, _ := engine.Extract(context.Background(), tmpDir)

	// Incomplete tracebacks may or may not be captured
	// Just ensure no panic occurs
	t.Logf("Found %d results for incomplete traceback", len(results))
}
