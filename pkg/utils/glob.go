// Package utils provides utility functions for various operations.
package utils

import (
	"regexp"
	"strings"
)

// GlobToRegex converts glob patterns to regex.
func GlobToRegex(pattern string) (string, error) {
	// Handle common glob patterns
	result := regexp.QuoteMeta(pattern)

	// Replace glob patterns with regex equivalents
	// IMPORTANT: Order matters! Process ** before * to avoid incorrect replacements
	replacements := []struct {
		glob  string
		regex string
	}{
		{`\*\*`, `.*`},  // ** matches any number of directories (must be first!)
		{`\*`, `[^/]*`}, // * matches any characters except directory separator
		{`\{`, `(`},     // { starts group
		{`\}`, `)`},     // } ends group
		{`\,`, `|`},     // , becomes OR in groups
	}

	for _, r := range replacements {
		result = strings.ReplaceAll(result, r.glob, r.regex)
	}

	// Anchor the pattern to match the full path
	if !strings.HasPrefix(result, "^") {
		result = "^" + result
	}

	if !strings.HasSuffix(result, "$") {
		result += "$"
	}

	return result, nil
}
