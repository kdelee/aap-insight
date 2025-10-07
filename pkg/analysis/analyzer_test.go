package analysis_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"aap-insight/pkg/analysis"
	"aap-insight/pkg/rules"
)

func TestNewEngine(t *testing.T) {
	// Calculate expected workers based on actual runtime CPU count
	// Formula: max(runtime.NumCPU() * 6, 16)
	expectedDefaultWorkers := 16 // minimum workers
	calculatedWorkers := runtime.NumCPU() * 6
	if calculatedWorkers > expectedDefaultWorkers {
		expectedDefaultWorkers = calculatedWorkers
	}

	tests := []struct {
		name            string
		config          analysis.Config
		expectedWorkers int
	}{
		{
			name:            "default config",
			config:          analysis.Config{},
			expectedWorkers: expectedDefaultWorkers,
		},
		{
			name:            "verbose config",
			config:          analysis.Config{Verbose: true},
			expectedWorkers: expectedDefaultWorkers,
		},
		{
			name:            "custom workers",
			config:          analysis.Config{NumWorkers: 4},
			expectedWorkers: 4,
		},
		{
			name:            "zero workers defaults",
			config:          analysis.Config{NumWorkers: 0},
			expectedWorkers: expectedDefaultWorkers,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := analysis.NewEngine(tt.config)
			if engine == nil {
				t.Fatal("NewEngine returned nil")
			}

			config := engine.GetConfig()

			if config.NumWorkers != tt.expectedWorkers {
				t.Errorf("Expected %d workers, got %d", tt.expectedWorkers, config.NumWorkers)
			}
		})
	}
}

func TestEngineAnalyze(t *testing.T) {
	// Create temporary directory with test files
	tempDir, err := os.MkdirTemp("", "analysis_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test file with content that should match our test rule
	testFile := filepath.Join(tempDir, "test.log")
	testContent := "ERROR: Something went wrong\nINFO: Normal message\nERROR: Another error\n"

	if writeErr := os.WriteFile(testFile, []byte(testContent), 0o644); writeErr != nil {
		t.Fatalf("Failed to write test file: %v", writeErr)
	}

	// Create test rules config
	rulesConfig := &rules.Config{
		Rules: []rules.Rule{
			{
				Name:        "TestErrorRule",
				Pattern:     "ERROR:",
				Files:       "*.log",
				Directory:   "",
				Description: "Test error detection",
				Severity:    "high",
				Solution:    "Fix the error",
			},
		},
	}

	// Compile the rule regex patterns (simulating what LoadRules does)
	for i := range rulesConfig.Rules {
		if rulesConfig.Rules[i].Pattern != "" {
			rulesConfig.Rules[i].Regexp, err = regexp.Compile(rulesConfig.Rules[i].Pattern)
			if err != nil {
				t.Fatalf("Failed to compile pattern: %v", err)
			}
		}

		if rulesConfig.Rules[i].Files != "" {
			// Simple file pattern - in real code this would be more sophisticated
			rulesConfig.Rules[i].FileRegexp = regexp.MustCompile(`.*\.log`)

			if err != nil {
				t.Fatalf("Failed to compile file pattern: %v", err)
			}
		}
	}

	engine := analysis.NewEngine(analysis.Config{Verbose: true, NumWorkers: 2})
	ctx := context.Background()

	resultsChan := engine.Analyze(ctx, tempDir, rulesConfig)

	results := make([]analysis.MatchResult, 0, 10)
	for result := range resultsChan {
		results = append(results, result)
	}

	// We should have 2 matches (2 ERROR lines)
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Check first result
	if len(results) > 0 {
		result := results[0]

		if result.RuleName != "TestErrorRule" {
			t.Errorf("Expected rule name 'TestErrorRule', got '%s'", result.RuleName)
		}

		if result.RuleSeverity != "high" {
			t.Errorf("Expected severity 'high', got '%s'", result.RuleSeverity)
		}

		if result.LineNumber != 1 && result.LineNumber != 3 {
			t.Errorf("Expected line number 1 or 3, got %d", result.LineNumber)
		}
	}
}

func TestEngineAnalyzeWithCancellation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "analysis_cancel_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a large test file to ensure processing takes some time
	testFile := filepath.Join(tempDir, "large.log")

	var content string

	for i := 0; i < 1000; i++ {
		content += "ERROR: Test error message\n"
	}

	if writeErr := os.WriteFile(testFile, []byte(content), 0o644); writeErr != nil {
		t.Fatalf("Failed to write test file: %v", writeErr)
	}

	rulesConfig := &rules.Config{
		Rules: []rules.Rule{
			{
				Name:        "TestRule",
				Pattern:     "ERROR:",
				Description: "Test rule",
				Severity:    "high",
			},
		},
	}

	// Compile regex
	rulesConfig.Rules[0].Regexp, _ = regexp.Compile(rulesConfig.Rules[0].Pattern)

	engine := analysis.NewEngine(analysis.Config{NumWorkers: 1})

	// Create context with immediate cancellation
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	resultsChan := engine.Analyze(ctx, tempDir, rulesConfig)

	results := make([]analysis.MatchResult, 0, 10)
	for result := range resultsChan {
		results = append(results, result)
	}

	// With immediate cancellation, we should get very few or no results
	if len(results) > 100 {
		t.Errorf("Expected few results due to cancellation, got %d", len(results))
	}
}

func TestShouldProcessFile(t *testing.T) {
	engine := analysis.NewEngine(analysis.Config{})

	tests := []struct {
		name     string
		rule     rules.Rule
		filePath string
		relPath  string
		expected bool
	}{
		{
			name: "no file pattern matches all",
			rule: rules.Rule{
				Name: "TestRule",
			},
			filePath: "/path/to/test.log",
			relPath:  "test.log",
			expected: true,
		},
		{
			name: "file pattern matches",
			rule: func() rules.Rule {
				r := rules.Rule{Name: "TestRule"}
				r.FileRegexp = regexp.MustCompile(`.*\.log`)

				return r
			}(),
			filePath: "/path/to/test.log",
			relPath:  "test.log",
			expected: true,
		},
		{
			name: "file pattern doesn't match",
			rule: func() rules.Rule {
				r := rules.Rule{Name: "TestRule"}
				r.FileRegexp = regexp.MustCompile(`.*\.txt`)

				return r
			}(),
			filePath: "/path/to/test.log",
			relPath:  "test.log",
			expected: false,
		},
		{
			name: "directory pattern matches",
			rule: func() rules.Rule {
				r := rules.Rule{Name: "TestRule"}
				r.DirectoryRegexp = regexp.MustCompile(`logs`)

				return r
			}(),
			filePath: "/path/logs/test.log",
			relPath:  "logs/test.log",
			expected: true,
		},
		{
			name: "directory pattern doesn't match",
			rule: func() rules.Rule {
				r := rules.Rule{Name: "TestRule"}
				r.DirectoryRegexp = regexp.MustCompile(`configs`)

				return r
			}(),
			filePath: "/path/logs/test.log",
			relPath:  "logs/test.log",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.ShouldProcessFile(tt.filePath, tt.relPath, tt.rule)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestProcessFileWithMultipleRules(t *testing.T) {
	engine := analysis.NewEngine(analysis.Config{})

	// Create temporary file
	tempDir, err := os.MkdirTemp("", "process_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	defer os.RemoveAll(tempDir)

	testFile := filepath.Join(tempDir, "test.log")
	testContent := "ERROR: Database connection failed\nWARNING: High memory usage\nINFO: Process started\n"

	if writeErr := os.WriteFile(testFile, []byte(testContent), 0o644); writeErr != nil {
		t.Fatalf("Failed to write test file: %v", writeErr)
	}

	// Create rules
	rules := []rules.Rule{
		{
			Name:        "ErrorRule",
			Pattern:     "ERROR:",
			Description: "Error detection",
			Severity:    "high",
			Solution:    "Check logs",
		},
		{
			Name:        "WarningRule",
			Pattern:     "WARNING:",
			Description: "Warning detection",
			Severity:    "medium",
			Solution:    "Monitor",
		},
	}

	// Compile patterns
	for i := range rules {
		rules[i].Regexp, _ = regexp.Compile(rules[i].Pattern)
	}

	ctx := context.Background()
	task := analysis.FileTask{
		FilePath:     testFile,
		Rules:        rules,
		RelativePath: "test.log",
	}
	results := engine.ProcessFileWithMultipleRules(ctx, task)

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Check that we got both error and warning
	foundError := false
	foundWarning := false

	for _, result := range results {
		if result.RuleName == "ErrorRule" {
			foundError = true
		}

		if result.RuleName == "WarningRule" {
			foundWarning = true
		}
	}

	if !foundError {
		t.Error("Expected to find ErrorRule match")
	}

	if !foundWarning {
		t.Error("Expected to find WarningRule match")
	}
}

func TestProcessFileWithMultipleRulesEmptyFile(t *testing.T) {
	engine := analysis.NewEngine(analysis.Config{})

	// Create temporary empty file
	tempDir, err := os.MkdirTemp("", "empty_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testFile := filepath.Join(tempDir, "empty.log")
	if writeErr := os.WriteFile(testFile, []byte(""), 0o644); writeErr != nil {
		t.Fatalf("Failed to write test file: %v", writeErr)
	}

	rules := []rules.Rule{
		{
			Name:    "TestRule",
			Pattern: "ERROR:",
		},
	}
	rules[0].Regexp, _ = regexp.Compile(rules[0].Pattern)

	ctx := context.Background()
	task := analysis.FileTask{
		FilePath:     testFile,
		Rules:        rules,
		RelativePath: "test.log",
	}
	results := engine.ProcessFileWithMultipleRules(ctx, task)

	if len(results) != 0 {
		t.Errorf("Expected 0 results for empty file, got %d", len(results))
	}
}

func TestProcessFileWithMultipleRulesNonExistentFile(t *testing.T) {
	engine := analysis.NewEngine(analysis.Config{})

	rules := []rules.Rule{
		{
			Name:    "TestRule",
			Pattern: "ERROR:",
		},
	}

	ctx := context.Background()
	task := analysis.FileTask{
		FilePath:     "/nonexistent/file.log",
		Rules:        rules,
		RelativePath: "nonexistent.log",
	}
	results := engine.ProcessFileWithMultipleRules(ctx, task)

	if results != nil {
		t.Errorf("Expected nil results for nonexistent file, got %v", results)
	}
}

func TestRelPath(t *testing.T) {
	tests := []struct {
		name       string
		basePath   string
		targetPath string
		expected   string
	}{
		{
			name:       "simple relative path",
			basePath:   "/base",
			targetPath: "/base/sub/file.log",
			expected:   "sub/file.log",
		},
		{
			name:       "same path",
			basePath:   "/base/file.log",
			targetPath: "/base/file.log",
			expected:   ".",
		},
		{
			name:       "complex path",
			basePath:   "/home/user/project",
			targetPath: "/home/user/project/src/main.go",
			expected:   "src/main.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := filepath.Rel(tt.basePath, tt.targetPath)
			if err != nil {
				result = tt.targetPath
			}

			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}
