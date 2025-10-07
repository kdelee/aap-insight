package utils_test

import (
	"regexp"
	"testing"

	"aap-insight/pkg/utils"
)

func TestGlobToRegex(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		input       string
		shouldMatch bool
	}{
		{
			name:        "simple star pattern matches file",
			pattern:     "*.log",
			input:       "test.log",
			shouldMatch: true,
		},
		{
			name:        "simple star pattern doesn't match different extension",
			pattern:     "*.log",
			input:       "test.txt",
			shouldMatch: false,
		},
		{
			name:        "double star matches any directories",
			pattern:     "**",
			input:       "pkg/utils/glob.go",
			shouldMatch: true,
		},
		{
			name:        "complex pattern with path and star",
			pattern:     "logs/*.log",
			input:       "logs/app.log",
			shouldMatch: true,
		},
		{
			name:        "star doesn't match path separator",
			pattern:     "*.log",
			input:       "dir/test.log",
			shouldMatch: false,
		},
		{
			name:        "pattern with specific prefix",
			pattern:     "automation-*.log",
			input:       "automation-job-12345.log",
			shouldMatch: true,
		},
		{
			name:        "empty pattern matches empty string",
			pattern:     "",
			input:       "",
			shouldMatch: true,
		},
		{
			name:        "literal path matches exactly",
			pattern:     "exact/path/file.txt",
			input:       "exact/path/file.txt",
			shouldMatch: true,
		},
		{
			name:        "literal path doesn't match partial",
			pattern:     "exact/path/file.txt",
			input:       "exact/path/other.txt",
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regexStr, err := utils.GlobToRegex(tt.pattern)
			if err != nil {
				t.Fatalf("GlobToRegex(%q) returned error: %v", tt.pattern, err)
			}

			re, err := regexp.Compile(regexStr)
			if err != nil {
				t.Fatalf("Failed to compile regex %q from pattern %q: %v", regexStr, tt.pattern, err)
			}

			matched := re.MatchString(tt.input)
			if matched != tt.shouldMatch {
				t.Errorf("Pattern %q against input %q: expected match=%v, got match=%v (regex: %q)",
					tt.pattern, tt.input, tt.shouldMatch, matched, regexStr)
			}
		})
	}
}

func TestGlobToRegexSpecialCharacters(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
	}{
		{
			name:    "pattern with dots",
			pattern: "file.with.dots.txt",
		},
		{
			name:    "pattern with brackets",
			pattern: "file[1].txt",
		},
		{
			name:    "pattern with parentheses",
			pattern: "file(1).txt",
		},
		{
			name:    "pattern with plus",
			pattern: "file+test.txt",
		},
		{
			name:    "pattern with question mark",
			pattern: "file?.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regexStr, err := utils.GlobToRegex(tt.pattern)
			if err != nil {
				t.Fatalf("GlobToRegex(%q) returned error: %v", tt.pattern, err)
			}

			// Should be able to compile the regex
			_, err = regexp.Compile(regexStr)
			if err != nil {
				t.Errorf("Failed to compile regex for pattern %q: %v", tt.pattern, err)
			}
		})
	}
}

func TestGlobToRegexAnchoring(t *testing.T) {
	pattern := "test.log"
	regexStr, err := utils.GlobToRegex(pattern)
	if err != nil {
		t.Fatalf("GlobToRegex returned error: %v", err)
	}

	// Should be anchored at start and end
	re := regexp.MustCompile(regexStr)

	// Should match exact
	if !re.MatchString("test.log") {
		t.Error("Should match exact pattern")
	}

	// Should not match with prefix
	if re.MatchString("prefix_test.log") {
		t.Error("Should not match with prefix due to anchoring")
	}

	// Should not match with suffix
	if re.MatchString("test.log_suffix") {
		t.Error("Should not match with suffix due to anchoring")
	}
}
