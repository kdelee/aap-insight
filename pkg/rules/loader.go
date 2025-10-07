// Package rules provides loading and compilation functionality for log analysis rules.
package rules

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"aap-insight/pkg/utils"

	yaml "gopkg.in/yaml.v2"
)

const (
	// HTTP request timeout in seconds.
	httpRequestTimeout = 30 * time.Second
)

// LoadRules loads rules from a given URL or local path.
func LoadRules(configPath string) (*Config, error) {
	var data []byte

	var err error

	if isURL(configPath) {
		data, err = downloadFile(configPath)
	} else {
		data, err = os.ReadFile(configPath)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return parseAndCompileRules(data)
}

// LoadRulesFromBytes loads rules from a byte slice.
func LoadRulesFromBytes(data []byte) (*Config, error) {
	return parseAndCompileRules(data)
}

func parseAndCompileRules(data []byte) (*Config, error) {
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	literalCount, regexCount, err := compileAllRulePatterns(&config)
	if err != nil {
		return nil, err
	}

	// Log optimization stats for debugging
	if literalCount > 0 || regexCount > 0 {
		fmt.Fprintf(os.Stderr, "🚀 Pattern optimization: %d literal (fast), %d regex (slow)\n", literalCount, regexCount)
	}

	return &config, nil
}

// compileAllRulePatterns compiles regex patterns for all rules and detects literal optimizations.
func compileAllRulePatterns(config *Config) (literalCount, regexCount int, err error) {
	for i := range config.Rules {
		r := &config.Rules[i]

		// Detect if pattern is a simple literal string or OR'd literals for fast path
		r.IsLiteralMatch, r.LiteralStrings = detectLiteralPattern(r.Pattern)

		// Extract required keywords for pre-filtering regex patterns
		if !r.IsLiteralMatch {
			r.RequiredKeywords = extractRequiredKeywords(r.Pattern)
		}

		if r.IsLiteralMatch {
			literalCount++
		} else {
			regexCount++
		}

		if err := compileRulePatterns(r); err != nil {
			return 0, 0, err
		}
	}

	return literalCount, regexCount, nil
}

// compileRulePatterns compiles all regex patterns for a single rule.
func compileRulePatterns(r *Rule) error {
	// Compile content pattern
	compiledPattern, err := regexp.Compile(r.Pattern)
	if err != nil {
		return fmt.Errorf("invalid regex pattern '%s' for rule '%s': %w", r.Pattern, r.Name, err)
	}
	r.Regexp = compiledPattern

	// Compile file pattern
	compiledFilePattern, err := regexp.Compile(r.Files)
	if err != nil {
		return fmt.Errorf("invalid file regex pattern '%s' for rule '%s': %w", r.Files, r.Name, err)
	}
	r.FileRegexp = compiledFilePattern

	// Compile directory pattern (handle glob conversion)
	directoryPattern := r.Directory
	if isGlobPattern(directoryPattern) {
		regexPattern, globErr := utils.GlobToRegex(directoryPattern)
		if globErr != nil {
			return fmt.Errorf("invalid glob directory pattern '%s' for rule '%s': %w",
				r.Directory, r.Name, globErr)
		}
		directoryPattern = regexPattern
	}

	compiledDirectoryPattern, err := regexp.Compile(directoryPattern)
	if err != nil {
		return fmt.Errorf("invalid directory pattern '%s' for rule '%s': %w", r.Directory, r.Name, err)
	}
	r.DirectoryRegexp = compiledDirectoryPattern

	return nil
}

// urlRegex is a compiled regex pattern for URL validation, reused to avoid recompilation.
var urlRegex = regexp.MustCompile(`^https?://`)

func isURL(path string) bool {
	return urlRegex.MatchString(path)
}

func downloadFile(url string) ([]byte, error) {
	// Create context with timeout for HTTP request
	ctx, cancel := context.WithTimeout(context.Background(), httpRequestTimeout)
	defer cancel()

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for %s: %w", url, err)
	}

	// #nosec G107 - URL is validated by caller and comes from user input
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download file from %s: %w", url, err)
	}

	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			// Log the error but don't override the main error
			fmt.Fprintf(os.Stderr, "Warning: failed to close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download file from %s, status code: %d", url, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read downloaded data: %w", err)
	}

	return data, nil
}

// isGlobPattern checks if pattern uses glob syntax.
func isGlobPattern(pattern string) bool {
	// Look for glob-specific characters that aren't regex
	return strings.Contains(pattern, "**") ||
		strings.Contains(pattern, "{") ||
		(strings.Contains(pattern, "*") && !strings.Contains(pattern, ".*"))
}

// detectLiteralPattern detects if a regex pattern is actually just literal strings
// that can be searched with fast string contains instead of regex matching.
// Returns (isLiteral, literalStrings) where literalStrings are lowercase for case-insensitive matching.
func detectLiteralPattern(pattern string) (bool, []string) {
	// Check for common regex metacharacters that indicate this is not a simple literal
	regexMetaChars := []string{
		".*", ".+", "\\s", "\\d", "\\w", "\\S", "\\D", "\\W",
		"[", "]", "(", ")", "^", "$", "?", "+", "*", "{", "}",
	}

	for _, meta := range regexMetaChars {
		if strings.Contains(pattern, meta) {
			// Contains regex metacharacters, must use regex
			return false, nil
		}
	}

	// Check for pipe (OR) operator - we can handle this with multiple literal strings
	if strings.Contains(pattern, "|") {
		parts := strings.Split(pattern, "|")
		var literals []string
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				// Convert to lowercase for case-insensitive matching
				literals = append(literals, strings.ToLower(trimmed))
			}
		}
		if len(literals) > 0 {
			return true, literals
		}

		return false, nil
	}

	// Single literal string (no regex metacharacters, no OR)
	if pattern != "" {
		return true, []string{strings.ToLower(pattern)}
	}

	return false, nil
}

// extractRequiredKeywords extracts required substrings from a regex pattern for pre-filtering.
// For patterns like "ERROR.*something", we can require "ERROR" to exist before running regex.
func extractRequiredKeywords(pattern string) []string {
	var keywords []string

	// Extract literal words that must appear (separated by .* or .*?)
	// Pattern: "word1.*word2" -> requires both "word1" and "word2"
	parts := strings.Split(pattern, ".*")
	for _, part := range parts {
		// Clean up the part - remove regex syntax
		cleaned := strings.TrimLeft(part, "^")
		cleaned = strings.TrimRight(cleaned, "$")

		// Extract words (alphanumeric + underscore sequences)
		words := regexp.MustCompile(`[a-zA-Z_]{3,}`).FindAllString(cleaned, -1)
		for _, word := range words {
			// Skip common regex keywords
			if word != "error" && word != "failed" && len(word) >= 4 {
				keywords = append(keywords, strings.ToLower(word))
			}
		}
	}

	// Remove duplicates
	seen := make(map[string]bool)
	var unique []string
	for _, k := range keywords {
		if !seen[k] && k != "" {
			seen[k] = true
			unique = append(unique, k)
		}
	}

	return unique
}
