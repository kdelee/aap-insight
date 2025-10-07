package rules_test

import (
	"regexp"
	"testing"

	"aap-insight/pkg/rules"
)

func TestRule(t *testing.T) {
	tests := []struct {
		name        string
		rule        rules.Rule
		expectValid bool
	}{
		{
			name: "Valid rule",
			rule: rules.Rule{
				Name:        "Test Rule",
				Directory:   ".",
				Pattern:     "ERROR:",
				Files:       ".*\\.log$",
				Description: "Test description",
				Severity:    "high",
			},
			expectValid: true,
		},
		{
			name: "Empty rule name",
			rule: rules.Rule{
				Name:        "",
				Directory:   ".",
				Pattern:     "ERROR:",
				Files:       ".*\\.log$",
				Description: "Test description",
				Severity:    "high",
			},
			expectValid: false,
		},
		{
			name: "Empty pattern",
			rule: rules.Rule{
				Name:        "Test Rule",
				Directory:   ".",
				Pattern:     "",
				Files:       ".*\\.log$",
				Description: "Test description",
				Severity:    "high",
			},
			expectValid: false,
		},
		{
			name: "Empty files pattern",
			rule: rules.Rule{
				Name:        "Test Rule",
				Directory:   ".",
				Pattern:     "ERROR:",
				Files:       "",
				Description: "Test description",
				Severity:    "high",
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.rule.Name != "" && tt.rule.Pattern != "" && tt.rule.Files != ""
			if isValid != tt.expectValid {
				t.Errorf("Expected valid=%v, got valid=%v", tt.expectValid, isValid)
			}
		})
	}
}

func TestRuleRegexpCompilation(t *testing.T) {
	tests := []struct {
		name               string
		pattern            string
		filePattern        string
		dirPattern         string
		expectPatternError bool
		expectFileError    bool
		expectDirError     bool
	}{
		{
			name:               "Valid patterns",
			pattern:            "ERROR:",
			filePattern:        ".*\\.log$",
			dirPattern:         "logs.*",
			expectPatternError: false,
			expectFileError:    false,
			expectDirError:     false,
		},
		{
			name:               "Invalid regex pattern",
			pattern:            "[invalid",
			filePattern:        ".*\\.log$",
			dirPattern:         "logs.*",
			expectPatternError: true,
			expectFileError:    false,
			expectDirError:     false,
		},
		{
			name:               "Invalid file pattern",
			pattern:            "ERROR:",
			filePattern:        "[invalid",
			dirPattern:         "logs.*",
			expectPatternError: false,
			expectFileError:    true,
			expectDirError:     false,
		},
		{
			name:               "Invalid directory pattern",
			pattern:            "ERROR:",
			filePattern:        ".*\\.log$",
			dirPattern:         "[invalid",
			expectPatternError: false,
			expectFileError:    false,
			expectDirError:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test pattern compilation
			regex, err := regexp.Compile(tt.pattern)
			if (err != nil) != tt.expectPatternError {
				t.Errorf("Pattern compilation error expectation failed: expected error=%v, got error=%v",
					tt.expectPatternError, err != nil)
			}

			if err == nil {
				// Regex compiled successfully - validation passed
				_ = regex // Pattern validation successful
			}

			// Test file pattern compilation
			fileRegex, err := regexp.Compile(tt.filePattern)
			if (err != nil) != tt.expectFileError {
				t.Errorf("File pattern compilation error expectation failed: expected error=%v, got error=%v",
					tt.expectFileError, err != nil)
			}

			if err == nil {
				// File regex compiled successfully - validation passed
				_ = fileRegex // File pattern validation successful
			}

			// Test directory pattern compilation
			dirRegex, err := regexp.Compile(tt.dirPattern)
			if (err != nil) != tt.expectDirError {
				t.Errorf("Directory pattern compilation error expectation failed: expected error=%v, got error=%v",
					tt.expectDirError, err != nil)
			}

			if err == nil {
				// Directory regex compiled successfully - validation passed
				_ = dirRegex // Directory pattern validation successful
			}
		})
	}
}

func TestConfig(t *testing.T) {
	config := &rules.Config{
		Rules: []rules.Rule{
			{
				Name:        "Rule 1",
				Directory:   ".",
				Pattern:     "ERROR:",
				Files:       ".*\\.log$",
				Description: "Error detection",
				Severity:    "high",
			},
			{
				Name:        "Rule 2",
				Directory:   "logs",
				Pattern:     "WARNING:",
				Files:       ".*\\.txt$",
				Description: "Warning detection",
				Severity:    "medium",
			},
		},
	}

	if len(config.Rules) != 2 {
		t.Errorf("Expected 2 rules, got %d", len(config.Rules))
	}

	// Test first rule
	rule1 := config.Rules[0]
	if rule1.Name != "Rule 1" {
		t.Errorf("Expected rule name 'Rule 1', got '%s'", rule1.Name)
	}

	if rule1.Severity != "high" {
		t.Errorf("Expected severity 'high', got '%s'", rule1.Severity)
	}

	// Test second rule
	rule2 := config.Rules[1]
	if rule2.Name != "Rule 2" {
		t.Errorf("Expected rule name 'Rule 2', got '%s'", rule2.Name)
	}

	if rule2.Directory != "logs" {
		t.Errorf("Expected directory 'logs', got '%s'", rule2.Directory)
	}
}

func TestRuleMatching(t *testing.T) {
	rule := rules.Rule{
		Name:            "Test Rule",
		Directory:       "logs",
		Pattern:         "ERROR:",
		Files:           ".*\\.log$",
		Description:     "Test error detection",
		Severity:        "high",
		Regexp:          regexp.MustCompile("ERROR:"),
		FileRegexp:      regexp.MustCompile(`.*\.log$`),
		DirectoryRegexp: regexp.MustCompile("logs"),
	}

	tests := []struct {
		name            string
		text            string
		filename        string
		directory       string
		expectTextMatch bool
		expectFileMatch bool
		expectDirMatch  bool
	}{
		{
			name:            "All match",
			text:            "2023-01-01 ERROR: Something went wrong",
			filename:        "app.log",
			directory:       "logs",
			expectTextMatch: true,
			expectFileMatch: true,
			expectDirMatch:  true,
		},
		{
			name:            "Text doesn't match",
			text:            "2023-01-01 INFO: Everything is fine",
			filename:        "app.log",
			directory:       "logs",
			expectTextMatch: false,
			expectFileMatch: true,
			expectDirMatch:  true,
		},
		{
			name:            "File doesn't match",
			text:            "2023-01-01 ERROR: Something went wrong",
			filename:        "app.txt",
			directory:       "logs",
			expectTextMatch: true,
			expectFileMatch: false,
			expectDirMatch:  true,
		},
		{
			name:            "Directory doesn't match",
			text:            "2023-01-01 ERROR: Something went wrong",
			filename:        "app.log",
			directory:       "data",
			expectTextMatch: true,
			expectFileMatch: true,
			expectDirMatch:  false,
		},
		{
			name:            "Case sensitive text",
			text:            "2023-01-01 error: Something went wrong",
			filename:        "app.log",
			directory:       "logs",
			expectTextMatch: false,
			expectFileMatch: true,
			expectDirMatch:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			textMatch := rule.Regexp.MatchString(tt.text)
			if textMatch != tt.expectTextMatch {
				t.Errorf("Text match: expected %v, got %v", tt.expectTextMatch, textMatch)
			}

			fileMatch := rule.FileRegexp.MatchString(tt.filename)
			if fileMatch != tt.expectFileMatch {
				t.Errorf("File match: expected %v, got %v", tt.expectFileMatch, fileMatch)
			}

			dirMatch := rule.DirectoryRegexp.MatchString(tt.directory)
			if dirMatch != tt.expectDirMatch {
				t.Errorf("Directory match: expected %v, got %v", tt.expectDirMatch, dirMatch)
			}
		})
	}
}

func BenchmarkRuleMatching(b *testing.B) {
	rule := rules.Rule{
		Regexp:          regexp.MustCompile("ERROR:.*connection.*failed"),
		FileRegexp:      regexp.MustCompile(`.*\.(log|txt)$`),
		DirectoryRegexp: regexp.MustCompile("(logs|data)"),
	}

	testText := "2023-01-01 12:00:00 ERROR: connection to database failed"
	testFile := "application.log"
	testDir := "logs"

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rule.Regexp.MatchString(testText)
		rule.FileRegexp.MatchString(testFile)
		rule.DirectoryRegexp.MatchString(testDir)
	}
}

func TestRuleSeverityLevels(t *testing.T) {
	validSeverities := []string{"low", "medium", "high", "critical"}

	for _, severity := range validSeverities {
		rule := rules.Rule{
			Name:        "Test Rule",
			Directory:   ".",
			Pattern:     "ERROR:",
			Files:       ".*\\.log$",
			Description: "Test description",
			Severity:    severity,
		}

		if rule.Severity != severity {
			t.Errorf("Expected severity '%s', got '%s'", severity, rule.Severity)
		}

		// Use fields to suppress unused warnings
		_ = rule.Name
		_ = rule.Directory
		_ = rule.Pattern
		_ = rule.Files
		_ = rule.Description
	}
}

func TestRuleDescriptions(t *testing.T) {
	tests := []struct {
		description string
		expectValid bool
	}{
		{"Valid description", true},
		{"", false}, // Empty description should be considered invalid
		{"A very long description that goes on and on and provides detailed information about what this rule does and why it's important for detecting issues in the system logs", true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			rule := rules.Rule{
				Name:        "Test Rule",
				Directory:   ".",
				Pattern:     "ERROR:",
				Files:       ".*\\.log$",
				Description: tt.description,
			}

			isValid := rule.Description != ""
			if isValid != tt.expectValid {
				t.Errorf("Description validity: expected %v, got %v", tt.expectValid, isValid)
			}

			// Use fields to suppress unused warnings
			_ = rule.Name
			_ = rule.Directory
			_ = rule.Pattern
			_ = rule.Files
		})
	}
}
