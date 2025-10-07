package rules_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aap-insight/pkg/rules"
)

func TestLoadRulesFromBytes(t *testing.T) {
	validYAML := `
rules:
  - name: "Error Rule"
    directory: "."
    pattern: "ERROR:"
    files: ".*\\.log$"
    description: "Detect error messages"
    severity: "high"
`

	config, err := rules.LoadRulesFromBytes([]byte(validYAML))
	if err != nil {
		t.Fatalf("Failed to load rules from valid YAML: %v", err)
	}

	if len(config.Rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(config.Rules))
	}

	rule := config.Rules[0]
	if rule.Name != "Error Rule" {
		t.Errorf("Expected rule name 'Error Rule', got '%s'", rule.Name)
	}

	if rule.Directory != "." {
		t.Errorf("Expected directory '.', got '%s'", rule.Directory)
	}

	if rule.Pattern != "ERROR:" {
		t.Errorf("Expected pattern 'ERROR:', got '%s'", rule.Pattern)
	}

	if rule.Files != ".*\\.log$" {
		t.Errorf("Expected files pattern '.*\\.log$', got '%s'", rule.Files)
	}

	if rule.Description != "Detect error messages" {
		t.Errorf("Expected description 'Detect error messages', got '%s'", rule.Description)
	}

	if rule.Severity != "high" {
		t.Errorf("Expected severity 'high', got '%s'", rule.Severity)
	}

	// Test compiled regex works
	if rule.Regexp == nil {
		t.Error("Expected compiled regex to be non-nil")
	}

	if rule.FileRegexp == nil {
		t.Error("Expected compiled file regex to be non-nil")
	}

	if rule.DirectoryRegexp == nil {
		t.Error("Expected compiled directory regex to be non-nil")
	}
}

func TestLoadRulesFromBytesInvalidYAML(t *testing.T) {
	invalidYAML := `
invalid yaml: [
  - unclosed bracket
  missing quote"
`

	_, err := rules.LoadRulesFromBytes([]byte(invalidYAML))
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}
}

func TestLoadRulesFromBytesInvalidRegex(t *testing.T) {
	invalidRegexYAML := `
rules:
  - name: "Invalid Regex Rule"
    directory: "."
    pattern: "[invalid-regex"
    files: ".*\\.log$"
    description: "Rule with invalid regex"
`

	_, err := rules.LoadRulesFromBytes([]byte(invalidRegexYAML))
	if err == nil {
		t.Error("Expected error for invalid regex pattern, got nil")
	}

	if !strings.Contains(err.Error(), "invalid regex") {
		t.Errorf("Expected error about invalid regex pattern, got: %v", err)
	}
}

func TestLoadRulesFromBytesInvalidFileRegex(t *testing.T) {
	invalidFileRegexYAML := `
rules:
  - name: "Invalid File Regex Rule"
    directory: "."
    pattern: "ERROR:"
    files: "[invalid-file-regex"
    description: "Rule with invalid file regex"
`

	_, err := rules.LoadRulesFromBytes([]byte(invalidFileRegexYAML))
	if err == nil {
		t.Error("Expected error for invalid file regex pattern, got nil")
	}

	if !strings.Contains(err.Error(), "invalid file regex") {
		t.Errorf("Expected error about invalid file regex pattern, got: %v", err)
	}
}

func TestLoadRulesFromBytesInvalidDirectoryRegex(t *testing.T) {
	invalidDirRegexYAML := `
rules:
  - name: "Invalid Directory Regex Rule"
    directory: "[invalid-dir-regex"
    pattern: "ERROR:"
    files: ".*\\.log$"
    description: "Rule with invalid directory regex"
`

	_, err := rules.LoadRulesFromBytes([]byte(invalidDirRegexYAML))
	if err == nil {
		t.Error("Expected error for invalid directory regex pattern, got nil")
	}

	if !strings.Contains(err.Error(), "invalid directory pattern") {
		t.Errorf("Expected error about invalid directory pattern, got: %v", err)
	}
}

func TestLoadRulesFromFile(t *testing.T) {
	// Create a temporary file with valid YAML
	tempDir, err := os.MkdirTemp("", "rules_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configFile := filepath.Join(tempDir, "test_config.yaml")
	validYAML := `
rules:
  - name: "File Test Rule"
    directory: "."
    pattern: "ERROR:"
    files: ".*\\.log$"
    description: "Test rule from file"
`

	err = os.WriteFile(configFile, []byte(validYAML), 0o644)
	if err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}

	// Load rules from file
	config, err := rules.LoadRules(configFile)
	if err != nil {
		t.Fatalf("Failed to load rules from file: %v", err)
	}

	if len(config.Rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(config.Rules))
	}

	if config.Rules[0].Name != "File Test Rule" {
		t.Errorf("Expected rule name 'File Test Rule', got '%s'", config.Rules[0].Name)
	}
}

func TestLoadRulesFromNonExistentFile(t *testing.T) {
	_, err := rules.LoadRules("/non/existent/file.yaml")
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}

func TestLoadRulesFromURL(t *testing.T) {
	// Create a test server
	validYAML := `
rules:
  - name: "URL Test Rule"
    directory: "."
    pattern: "ERROR:"
    files: ".*\\.log$"
    description: "Test rule from URL"
`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(validYAML))
	}))
	defer server.Close()

	// Load rules from URL
	config, err := rules.LoadRules(server.URL)
	if err != nil {
		t.Fatalf("Failed to load rules from URL: %v", err)
	}

	if len(config.Rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(config.Rules))
	}

	if config.Rules[0].Name != "URL Test Rule" {
		t.Errorf("Expected rule name 'URL Test Rule', got '%s'", config.Rules[0].Name)
	}
}

func TestLoadRulesFromURLNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := rules.LoadRules(server.URL)
	if err == nil {
		t.Error("Expected error for URL not found, got nil")
	}
}

func TestLoadRulesFromInvalidURL(t *testing.T) {
	_, err := rules.LoadRules("http://non-existent-domain-12345.com/rules.yaml")
	if err == nil {
		t.Error("Expected error for invalid URL, got nil")
	}
}

func BenchmarkLoadRulesFromBytes(b *testing.B) {
	validYAML := `
rules:
  - name: "Error Rule"
    directory: "."
    pattern: "ERROR:"
    files: ".*\\.log$"
    description: "Detect error messages"
    severity: "high"
  - name: "Warning Rule"
    directory: "logs"
    pattern: "WARNING:"
    files: ".*\\.log$"
    description: "Detect warning messages"
    severity: "medium"
  - name: "Info Rule"
    directory: "."
    pattern: "INFO:"
    files: ".*\\.log$"
    description: "Detect info messages"
    severity: "low"
`

	yamlBytes := []byte(validYAML)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := rules.LoadRulesFromBytes(yamlBytes)
		if err != nil {
			b.Fatalf("Benchmark failed: %v", err)
		}
	}
}
