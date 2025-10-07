package rules_test

import (
	"strings"
	"testing"

	"aap-insight/internal/rules"
)

func TestDefaultRulesContentExists(t *testing.T) {
	if len(rules.DefaultRulesContent) == 0 {
		t.Error("DefaultRulesContent should not be empty")
	}
}

func TestDefaultRulesContentIsValidYAML(t *testing.T) {
	content := string(rules.DefaultRulesContent)

	// Basic YAML structure checks
	if !strings.Contains(content, "rules:") {
		t.Error("DefaultRulesContent should contain 'rules:' section")
	}
}

func TestDefaultRulesContentFormat(t *testing.T) {
	content := string(rules.DefaultRulesContent)

	// Check for basic rule structure elements
	expectedElements := []string{
		"name:",
		"pattern:",
		"files:",
		"directory:",
		"severity:",
		"description:",
	}

	for _, element := range expectedElements {
		if !strings.Contains(content, element) {
			t.Errorf("DefaultRulesContent should contain '%s'", element)
		}
	}
}

func TestDefaultRulesContentSize(t *testing.T) {
	// Rules content should be substantial (at least 1KB)
	if len(rules.DefaultRulesContent) < 1024 {
		t.Errorf("DefaultRulesContent seems too small: %d bytes", len(rules.DefaultRulesContent))
	}
}
