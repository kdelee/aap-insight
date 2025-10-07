// Package commands provides command handlers separated from business logic.
// This package handles CLI interactions and delegates to core business logic packages.
package commands

import (
	"context"
	"fmt"
	"sort"

	"aap-insight/pkg/analysis"
	"aap-insight/pkg/utils"

	"github.com/spf13/cobra"

	"aap-insight/internal/rules" // For DefaultRulesContent

	ruleloader "aap-insight/pkg/rules" // For LoadRules functions
)

const (
	// Severity level constants.
	severityCritical = "critical"
	severityHigh     = "high"
	severityMedium   = "medium"
	severityLow      = "low"
)

// AnalyzeConfig holds configuration for the analyze command.
type AnalyzeConfig struct {
	Directory     string
	ConfigPath    string
	Severities    []string
	Chronological bool
	Verbose       bool
}

// AnalyzeHandler handles the analyze-logs command.
type AnalyzeHandler struct {
	config AnalyzeConfig
}

// NewAnalyzeHandler creates a new analyze command handler.
func NewAnalyzeHandler(config AnalyzeConfig) *AnalyzeHandler {
	return &AnalyzeHandler{config: config}
}

// GetConfig returns the handler's configuration (for testing).
func (h *AnalyzeHandler) GetConfig() AnalyzeConfig {
	return h.config
}

// Execute runs the analyze-logs command.
func (h *AnalyzeHandler) Execute(_ *cobra.Command, _ []string) error {
	rulesConfig, err := h.loadRulesConfiguration()
	if err != nil {
		return err
	}

	mustGatherPaths, err := h.resolveMustGatherPaths()
	if err != nil {
		return err
	}

	allResults, err := h.processDirectories(mustGatherPaths, rulesConfig)
	if err != nil {
		return err
	}

	fmt.Printf("✅ Analysis complete.\n")

	return h.DisplayResults(allResults)
}

// loadRulesConfiguration loads and filters the rules configuration.
func (h *AnalyzeHandler) loadRulesConfiguration() (*ruleloader.Config, error) {
	var (
		rulesConfig *ruleloader.Config
		err         error
	)

	if h.config.ConfigPath != "" {
		rulesConfig, err = ruleloader.LoadRules(h.config.ConfigPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load rules from %s: %w", h.config.ConfigPath, err)
		}

		fmt.Printf("📋 Using configuration from: %s\n", h.config.ConfigPath)
	} else {
		rulesConfig, err = ruleloader.LoadRulesFromBytes(rules.DefaultRulesContent)
		if err != nil {
			return nil, fmt.Errorf("failed to load default rules: %w", err)
		}

		fmt.Printf("📋 Using default configuration from embedded rules.\n")
	}

	// Filter rules by severity if specified
	if len(h.config.Severities) > 0 {
		rulesConfig.Rules = h.FilterRulesBySeverity(rulesConfig.Rules, h.config.Severities)
		if len(rulesConfig.Rules) == 0 {
			fmt.Printf("❌ No rules match the selected severities: %v\n", h.config.Severities)

			return rulesConfig, nil
		}
	}

	fmt.Printf("📏 Loaded %d rules.\n", len(rulesConfig.Rules))

	return rulesConfig, nil
}

// resolveMustGatherPaths resolves and displays must-gather directory paths.
func (h *AnalyzeHandler) resolveMustGatherPaths() ([]string, error) {
	mustGatherResolver := analysis.NewMustGatherResolver()
	mustGatherPaths, err := mustGatherResolver.ResolvePaths(h.config.Directory)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve must-gather paths: %w", err)
	}

	if len(mustGatherPaths) > 1 {
		fmt.Printf("🔎 Scanning for must-gather directories...\n")

		for _, path := range mustGatherPaths {
			fmt.Printf("📁 Found must-gather directory: %s\n", path)
		}
	}

	return mustGatherPaths, nil
}

// processDirectories processes each must-gather directory and collects results.
func (h *AnalyzeHandler) processDirectories(
	mustGatherPaths []string,
	rulesConfig *ruleloader.Config,
) ([]analysis.MatchResult, error) {
	var allResults []analysis.MatchResult

	for _, targetDir := range mustGatherPaths {
		if len(mustGatherPaths) > 1 {
			fmt.Printf("📁 Analyzing directory: %s\n", targetDir)
		}

		results, err := h.analyzeDirectory(targetDir, rulesConfig)
		if err != nil {
			return nil, err
		}

		allResults = append(allResults, results...)
	}

	return allResults, nil
}

// analyzeDirectory performs analysis on a single directory.
func (h *AnalyzeHandler) analyzeDirectory(
	targetDir string,
	rulesConfig *ruleloader.Config,
) ([]analysis.MatchResult, error) {
	fmt.Printf("🚀 Starting analysis...\n")

	// Create analysis engine
	analysisConfig := analysis.Config{
		Verbose: h.config.Verbose,
	}
	engine := analysis.NewEngine(analysisConfig)

	// Start analysis
	ctx := context.Background()
	resultsChan := engine.Analyze(ctx, targetDir, rulesConfig)

	// Collect results with spinner
	return h.collectResults(resultsChan)
}

// collectResults collects analysis results with progress indication.
func (h *AnalyzeHandler) collectResults(resultsChan <-chan analysis.MatchResult) ([]analysis.MatchResult, error) {
	const initialCapacity = 100
	results := make([]analysis.MatchResult, 0, initialCapacity) // Pre-allocate with reasonable initial capacity
	spinner := utils.NewSpinner()

	if !h.config.Verbose {
		spinner.Start("Analyzing logs...")
	}

	for result := range resultsChan {
		results = append(results, result)
	}

	if !h.config.Verbose {
		spinner.Stop()
	}

	return results, nil
}

// FilterRulesBySeverity filters rules by the specified severity levels.
func (h *AnalyzeHandler) FilterRulesBySeverity(allRules []ruleloader.Rule, severities []string) []ruleloader.Rule {
	if len(severities) == 0 {
		return allRules
	}

	// Create map for fast lookup
	severityMap := make(map[string]bool)
	for _, severity := range severities {
		severityMap[severity] = true
	}

	var filteredRules []ruleloader.Rule

	for _, rule := range allRules {
		if severityMap[rule.Severity] {
			filteredRules = append(filteredRules, rule)
		}
	}

	return filteredRules
}

// DisplayResults formats and displays the analysis results.
func (h *AnalyzeHandler) DisplayResults(results []analysis.MatchResult) error {
	if len(results) == 0 {
		fmt.Println("🔍 No issues found. Your logs look clean!")

		return nil
	}

	fmt.Println("================================================================================")
	fmt.Println("ANALYSIS RESULTS")
	fmt.Println("================================================================================")

	if h.config.Chronological {
		h.displayChronologicalResults(results)
	} else {
		h.displayGroupedResults(results)
	}

	// Display summary
	h.displaySummary(results)

	return nil
}

// displayChronologicalResults displays results in chronological order.
func (h *AnalyzeHandler) displayChronologicalResults(results []analysis.MatchResult) {
	// Sort by file path and line number for chronological order
	sort.Slice(results, func(i, j int) bool {
		if results[i].FilePath != results[j].FilePath {
			return results[i].FilePath < results[j].FilePath
		}

		return results[i].LineNumber < results[j].LineNumber
	})

	for _, result := range results {
		severity := h.GetSeverityEmoji(result.RuleSeverity)
		fmt.Printf("%s %s\n", severity, result.RuleName)

		if result.RuleSolution != "" {
			fmt.Printf("  💡 Solution: %s\n", result.RuleSolution)
		}

		fmt.Printf("  📄 Snippet: %s\n", result.LogSnippet)
		fmt.Printf("  📍 File: %s:%d\n\n", result.FilePath, result.LineNumber)
	}
}

// displayGroupedResults displays results grouped by rule.
func (h *AnalyzeHandler) displayGroupedResults(results []analysis.MatchResult) {
	// Group results by rule name
	groupedResults := make(map[string][]analysis.MatchResult)
	for _, result := range results {
		groupedResults[result.RuleName] = append(groupedResults[result.RuleName], result)
	}

	// Sort rule names for consistent output
	ruleNames := make([]string, 0, len(groupedResults))
	for ruleName := range groupedResults {
		ruleNames = append(ruleNames, ruleName)
	}

	sort.Strings(ruleNames)

	// Display each rule group
	for _, ruleName := range ruleNames {
		ruleResults := groupedResults[ruleName]
		severity := h.GetSeverityEmoji(ruleResults[0].RuleSeverity)

		fmt.Printf("%s %s (%d matches)\n", severity, ruleName, len(ruleResults))

		if ruleResults[0].RuleSolution != "" {
			fmt.Printf("  💡 Solution: %s\n", ruleResults[0].RuleSolution)
		}

		fmt.Printf("  📄 Snippet: %s\n", ruleResults[0].LogSnippet)
		fmt.Printf("  📍 File: %s:%d\n\n", ruleResults[0].FilePath, ruleResults[0].LineNumber)
	}
}

// displaySummary displays a summary of the analysis results.
func (h *AnalyzeHandler) displaySummary(results []analysis.MatchResult) {
	// Count unique rules triggered
	uniqueRules := make(map[string]bool)
	for _, result := range results {
		uniqueRules[result.RuleName] = true
	}

	fmt.Println("========================================")
	fmt.Println("--- Overall Summary ---")
	fmt.Printf("Total Rules Triggered: %d\n", len(uniqueRules))
	fmt.Printf("Total Matches Found:   %d\n", len(results))
	fmt.Println("========================================")
}

// GetSeverityEmoji returns an emoji for the given severity level.
func (h *AnalyzeHandler) GetSeverityEmoji(severity string) string {
	switch severity {
	case severityCritical:
		return "🔥"
	case severityHigh:
		return "🔴"
	case severityMedium:
		return "🟠"
	case "low":
		return "🟡"
	default:
		return "ℹ️"
	}
}
