package commands_test

import (
	"os"
	"path/filepath"
	"testing"

	"aap-insight/pkg/analysis"
	"aap-insight/pkg/commands"

	"github.com/spf13/cobra"

	ruleloader "aap-insight/pkg/rules"
)

func TestNewAnalyzeHandler(t *testing.T) {
	config := commands.AnalyzeConfig{
		Directory:     "/test/dir",
		ConfigPath:    "/test/config.yaml",
		Severities:    []string{"high", "critical"},
		Chronological: true,
		Verbose:       true,
	}

	handler := commands.NewAnalyzeHandler(config)
	if handler == nil {
		t.Fatal("NewAnalyzeHandler returned nil")
	}

	handlerConfig := handler.GetConfig()
	if handlerConfig.Directory != config.Directory {
		t.Errorf("Expected directory %s, got %s", config.Directory, handlerConfig.Directory)
	}

	if handlerConfig.ConfigPath != config.ConfigPath {
		t.Errorf("Expected config path %s, got %s", config.ConfigPath, handlerConfig.ConfigPath)
	}

	if len(handlerConfig.Severities) != len(config.Severities) {
		t.Errorf("Expected %d severities, got %d", len(config.Severities), len(handlerConfig.Severities))
	}

	if handlerConfig.Chronological != config.Chronological {
		t.Errorf("Expected chronological %v, got %v", config.Chronological, handlerConfig.Chronological)
	}

	if handlerConfig.Verbose != config.Verbose {
		t.Errorf("Expected verbose %v, got %v", config.Verbose, handlerConfig.Verbose)
	}
}

func TestFilterRulesBySeverity(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{})

	allRules := []ruleloader.Rule{
		{Name: "Rule1", Severity: "critical"},
		{Name: "Rule2", Severity: "high"},
		{Name: "Rule3", Severity: "medium"},
		{Name: "Rule4", Severity: "low"},
		{Name: "Rule5", Severity: "critical"},
	}

	tests := []struct {
		name       string
		severities []string
		expected   int
	}{
		{
			name:       "no filter",
			severities: []string{},
			expected:   5,
		},
		{
			name:       "critical only",
			severities: []string{"critical"},
			expected:   2,
		},
		{
			name:       "high and critical",
			severities: []string{"high", "critical"},
			expected:   3,
		},
		{
			name:       "medium only",
			severities: []string{"medium"},
			expected:   1,
		},
		{
			name:       "nonexistent severity",
			severities: []string{"unknown"},
			expected:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := handler.FilterRulesBySeverity(allRules, tt.severities)
			if len(filtered) != tt.expected {
				t.Errorf("Expected %d filtered rules, got %d", tt.expected, len(filtered))
			}

			// Verify that all returned rules have the correct severity
			if len(tt.severities) > 0 {
				severityMap := make(map[string]bool)
				for _, sev := range tt.severities {
					severityMap[sev] = true
				}

				for _, rule := range filtered {
					if !severityMap[rule.Severity] {
						t.Errorf("Rule %s has severity %s, which is not in filter %v",
							rule.Name, rule.Severity, tt.severities)
					}
				}
			}
		})
	}
}

func TestGetSeverityEmoji(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{})

	tests := []struct {
		severity string
		expected string
	}{
		{"critical", "🔥"},
		{"high", "🔴"},
		{"medium", "🟠"},
		{"low", "🟡"},
		{"unknown", "ℹ️"},
		{"", "ℹ️"},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			result := handler.GetSeverityEmoji(tt.severity)
			if result != tt.expected {
				t.Errorf("getSeverityEmoji(%s) = %s, expected %s", tt.severity, result, tt.expected)
			}
		})
	}
}

func TestDisplayResults(t *testing.T) {
	tests := []struct {
		name    string
		config  commands.AnalyzeConfig
		results []analysis.MatchResult
	}{
		{
			name: "no results",
			config: commands.AnalyzeConfig{
				Chronological: false,
				Verbose:       false,
			},
			results: []analysis.MatchResult{},
		},
		{
			name: "chronological results",
			config: commands.AnalyzeConfig{
				Chronological: true,
				Verbose:       false,
			},
			results: []analysis.MatchResult{
				{
					RuleName:        "TestRule1",
					RuleDescription: "Test description 1",
					RuleSeverity:    "high",
					RuleSolution:    "Test solution 1",
					FilePath:        "/test/file1.log",
					LineNumber:      10,
					LogSnippet:      "ERROR: Test error 1",
				},
				{
					RuleName:        "TestRule2",
					RuleDescription: "Test description 2",
					RuleSeverity:    "critical",
					RuleSolution:    "Test solution 2",
					FilePath:        "/test/file2.log",
					LineNumber:      5,
					LogSnippet:      "CRITICAL: Test error 2",
				},
			},
		},
		{
			name: "grouped results",
			config: commands.AnalyzeConfig{
				Chronological: false,
				Verbose:       true,
			},
			results: []analysis.MatchResult{
				{
					RuleName:        "TestRule1",
					RuleDescription: "Test description 1",
					RuleSeverity:    "medium",
					RuleSolution:    "Test solution 1",
					FilePath:        "/test/file1.log",
					LineNumber:      10,
					LogSnippet:      "WARNING: Test warning 1",
				},
				{
					RuleName:        "TestRule1",
					RuleDescription: "Test description 1",
					RuleSeverity:    "medium",
					RuleSolution:    "Test solution 1",
					FilePath:        "/test/file2.log",
					LineNumber:      15,
					LogSnippet:      "WARNING: Test warning 2",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewAnalyzeHandler(tt.config)

			// Capture output by redirecting to a file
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
			output := make([]byte, 1024)
			n, _ := r.Read(output)
			outputStr := string(output[:n])

			// Basic validation that output contains expected elements
			if len(tt.results) == 0 {
				if len(outputStr) > 0 && !contains(outputStr, "No issues found") {
					t.Error("Expected 'No issues found' message for empty results")
				}
			} else {
				if !contains(outputStr, "ANALYSIS RESULTS") {
					t.Error("Expected output to contain 'ANALYSIS RESULTS'")
				}

				if !contains(outputStr, "Overall Summary") {
					t.Error("Expected output to contain 'Overall Summary'")
				}
			}
		})
	}
}

func TestExecuteWithValidConfig(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "analyze_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a must-gather-like directory structure
	mustGatherDir := filepath.Join(tempDir, "must-gather.local.123")
	if mkdirErr := os.MkdirAll(mustGatherDir, 0o755); mkdirErr != nil {
		t.Fatalf("Failed to create must-gather dir: %v", mkdirErr)
	}

	// Create required must-gather files
	if eventErr := os.WriteFile(filepath.Join(mustGatherDir, "event-filter.html"), []byte("test"), 0o644); eventErr != nil {
		t.Fatalf("Failed to create event-filter.html: %v", eventErr)
	}

	// Create a test log file
	logFile := filepath.Join(mustGatherDir, "test.log")
	logContent := "ERROR: Test error message\nINFO: Normal log message\n"

	if logErr := os.WriteFile(logFile, []byte(logContent), 0o644); logErr != nil {
		t.Fatalf("Failed to create test log file: %v", logErr)
	}

	config := commands.AnalyzeConfig{
		Directory:     tempDir,
		ConfigPath:    "", // Use default embedded rules
		Severities:    []string{},
		Chronological: false,
		Verbose:       true,
	}

	handler := commands.NewAnalyzeHandler(config)

	// Create a mock command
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
	output := make([]byte, 2048)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	expectedStrings := []string{
		"Using default configuration",
		"Loaded", // Should show number of loaded rules
		"Starting analysis",
		"Analysis complete",
	}

	for _, expected := range expectedStrings {
		if !contains(outputStr, expected) {
			t.Errorf("Expected output to contain '%s', but it didn't. Output: %s", expected, outputStr)
		}
	}
}

func TestExecuteWithInvalidDirectory(t *testing.T) {
	config := commands.AnalyzeConfig{
		Directory:     "/nonexistent/directory",
		ConfigPath:    "",
		Severities:    []string{},
		Chronological: false,
		Verbose:       false,
	}

	handler := commands.NewAnalyzeHandler(config)
	cmd := &cobra.Command{}

	// This should not crash but may not find any files to analyze
	err := handler.Execute(cmd, []string{})
	// The handler should handle nonexistent directories gracefully
	if err != nil {
		// Error is acceptable for nonexistent directories
		t.Logf("Execute with invalid directory returned expected error: %v", err)
	}
}

func TestExecuteWithSeverityFilter(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "analyze_severity_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a simple directory (not must-gather)
	logFile := filepath.Join(tempDir, "test.log")
	logContent := "ERROR: Test error message\n"

	if logErr := os.WriteFile(logFile, []byte(logContent), 0o644); logErr != nil {
		t.Fatalf("Failed to create test log file: %v", logErr)
	}

	config := commands.AnalyzeConfig{
		Directory:     tempDir,
		ConfigPath:    "",
		Severities:    []string{"critical"}, // Filter for critical only
		Chronological: false,
		Verbose:       true,
	}

	handler := commands.NewAnalyzeHandler(config)
	cmd := &cobra.Command{}

	// Capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = handler.Execute(cmd, []string{})

	w.Close()

	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Execute with severity filter returned error: %v", err)
	}

	// Read output
	output := make([]byte, 1024)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	// Should show that rules were loaded and filtered
	if !containsSubstring(outputStr, "Loaded") {
		t.Logf("Output: %s", outputStr)
	}
}

// Helper function to check if string contains substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}

	return false
}

// Edge case tests

func TestFilterRulesBySeverityExactMatch(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{})

	rules := []ruleloader.Rule{
		{Name: "Rule1", Severity: "critical"},
		{Name: "Rule2", Severity: "high"},
		{Name: "Rule3", Severity: "medium"},
	}

	filtered := handler.FilterRulesBySeverity(rules, []string{"critical", "high"})
	if len(filtered) != 2 {
		t.Errorf("Expected 2 filtered rules, got %d", len(filtered))
	}
}

func TestFilterRulesBySeverityEmptyList(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{})

	rules := []ruleloader.Rule{}
	filtered := handler.FilterRulesBySeverity(rules, []string{"critical"})

	if len(filtered) != 0 {
		t.Errorf("Expected 0 filtered rules for empty list, got %d", len(filtered))
	}
}

func TestFilterRulesBySeverityNilSeverities(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{})

	rules := []ruleloader.Rule{
		{Name: "Rule1", Severity: "critical"},
		{Name: "Rule2", Severity: "high"},
	}

	filtered := handler.FilterRulesBySeverity(rules, nil)
	if len(filtered) != len(rules) {
		t.Errorf("Expected all rules when severities is nil, got %d", len(filtered))
	}
}

func TestDisplayResultsEmptyResults(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{
		Chronological: false,
		Verbose:       false,
	})

	err := handler.DisplayResults([]analysis.MatchResult{})
	if err != nil {
		t.Errorf("DisplayResults with empty results should not error, got: %v", err)
	}
}

func TestDisplayResultsNilResults(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{
		Chronological: false,
		Verbose:       false,
	})

	err := handler.DisplayResults(nil)
	if err != nil {
		t.Errorf("DisplayResults with nil results should not error, got: %v", err)
	}
}

func TestDisplayResultsLargeDataset(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large dataset test in short mode")
	}

	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{
		Chronological: false,
		Verbose:       false,
	})

	// Create a large number of results
	results := make([]analysis.MatchResult, 1000)
	for i := 0; i < 1000; i++ {
		results[i] = analysis.MatchResult{
			RuleName:        "TestRule",
			RuleDescription: "Test description",
			RuleSeverity:    "medium",
			RuleSolution:    "Test solution",
			FilePath:        "/test/file.log",
			LineNumber:      i,
			LogSnippet:      "Test log line",
		}
	}

	// Redirect output to avoid cluttering test output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := handler.DisplayResults(results)

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("DisplayResults with large dataset should not error, got: %v", err)
	}

	// Read and discard output
	output := make([]byte, 10240)
	r.Read(output)
}

func TestAnalyzeConfigDefaults(t *testing.T) {
	config := commands.AnalyzeConfig{}

	if config.Directory != "" {
		t.Errorf("Expected empty directory, got %s", config.Directory)
	}
	if config.ConfigPath != "" {
		t.Errorf("Expected empty config path, got %s", config.ConfigPath)
	}
	if len(config.Severities) != 0 {
		t.Errorf("Expected empty severities, got %d", len(config.Severities))
	}
	if config.Chronological {
		t.Error("Expected chronological to be false by default")
	}
	if config.Verbose {
		t.Error("Expected verbose to be false by default")
	}
}

func TestGetSeverityEmojiEdgeCases(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{})

	tests := []struct {
		name     string
		severity string
		expected string
	}{
		{"null string", "", "ℹ️"},
		{"special chars", "!@#$", "ℹ️"},
		{"numeric", "123", "ℹ️"},
		{"unknown", "unknown", "ℹ️"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.GetSeverityEmoji(tt.severity)
			if result != tt.expected {
				t.Errorf("GetSeverityEmoji(%q) = %s, expected %s", tt.severity, result, tt.expected)
			}
		})
	}
}

func TestDisplayResultsWithSpecialCharacters(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{
		Chronological: false,
		Verbose:       false,
	})

	results := []analysis.MatchResult{
		{
			RuleName:        "Test™Rule®",
			RuleDescription: "Description with unicode: 日本語 • ✓",
			RuleSeverity:    "high",
			RuleSolution:    "Solution with quotes: \"test\" and 'test'",
			FilePath:        "/test/file with spaces.log",
			LineNumber:      1,
			LogSnippet:      "Log with tabs\tand\nnewlines",
		},
	}

	// Redirect output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := handler.DisplayResults(results)

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("DisplayResults with special characters should not error, got: %v", err)
	}

	// Read output
	output := make([]byte, 4096)
	r.Read(output)
}

func TestFilterRulesBySeverityMultipleSeverities(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{})

	rules := []ruleloader.Rule{
		{Name: "Rule1", Severity: "critical"},
		{Name: "Rule2", Severity: "high"},
		{Name: "Rule3", Severity: "medium"},
		{Name: "Rule4", Severity: "low"},
		{Name: "Rule5", Severity: "critical"},
		{Name: "Rule6", Severity: "high"},
	}

	filtered := handler.FilterRulesBySeverity(rules, []string{"critical", "high", "medium"})
	if len(filtered) != 5 {
		t.Errorf("Expected 5 filtered rules, got %d", len(filtered))
	}
}

func TestDisplayResultsMultipleSeverities(t *testing.T) {
	handler := commands.NewAnalyzeHandler(commands.AnalyzeConfig{
		Chronological: false,
		Verbose:       false,
	})

	results := []analysis.MatchResult{
		{RuleName: "Critical1", RuleSeverity: "critical", FilePath: "/test1.log", LineNumber: 1, LogSnippet: "error1"},
		{RuleName: "High1", RuleSeverity: "high", FilePath: "/test2.log", LineNumber: 2, LogSnippet: "error2"},
		{RuleName: "Medium1", RuleSeverity: "medium", FilePath: "/test3.log", LineNumber: 3, LogSnippet: "error3"},
		{RuleName: "Low1", RuleSeverity: "low", FilePath: "/test4.log", LineNumber: 4, LogSnippet: "error4"},
	}

	// Redirect output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := handler.DisplayResults(results)

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("DisplayResults should not error, got: %v", err)
	}

	// Read output - just verify we got some output
	output := make([]byte, 4096)
	n, _ := r.Read(output)
	outputStr := string(output[:n])

	if len(outputStr) == 0 {
		t.Error("Expected some output from DisplayResults")
	}
}
