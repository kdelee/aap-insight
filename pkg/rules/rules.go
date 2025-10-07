// Package rules provides types and functions for managing log analysis rules.
package rules

import (
	"regexp"
)

// Rule defines a single rule for searching logs.
// It contains patterns for matching files, directories, and log content,
// along with metadata about the rule's purpose and severity.
type Rule struct {
	Name            string         `yaml:"name"`        // Human-readable name for the rule
	Directory       string         `yaml:"directory"`   // Directory pattern to match (regex)
	Pattern         string         `yaml:"pattern"`     // Log content pattern to match (regex)
	Files           string         `yaml:"files"`       // File name pattern to match (regex)
	Description     string         `yaml:"description"` // Description of what the rule detects
	Severity        string         `yaml:"severity"`    // Severity level (low, medium, high, critical)
	Tags            []string       `yaml:"tags"`        // Categorization tags for filtering rules
	Solution        string         `yaml:"solution"`    // Optional solution or root cause explanation
	Regexp          *regexp.Regexp `yaml:"-"`           // Compiled regex pattern, not part of YAML
	FileRegexp      *regexp.Regexp `yaml:"-"`           // Compiled file regex pattern
	DirectoryRegexp *regexp.Regexp `yaml:"-"`           // Compiled directory regex pattern

	// Performance optimization fields
	IsLiteralMatch   bool     `yaml:"-"` // True if pattern is a simple literal string (no regex)
	LiteralStrings   []string `yaml:"-"` // Lowercase literal strings to search for (fast path)
	RequiredKeywords []string `yaml:"-"` // Keywords that MUST exist before running regex (pre-filter)
}

// Config defines the structure of the rules configuration file.
// It contains a collection of rules that will be applied during log analysis.
type Config struct {
	Rules []Rule `yaml:"rules"` // Collection of rules to apply
}
