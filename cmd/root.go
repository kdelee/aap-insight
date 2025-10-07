// Package cmd provides command-line interface functionality for aap-insight.
package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"aap-insight/pkg/analysis"
	"aap-insight/pkg/commands"
	"aap-insight/pkg/utils"

	"github.com/spf13/cobra"

	rules "aap-insight/internal/rules" // Alias for the embedded rules

	ruleloader "aap-insight/pkg/rules" // Alias for the rule loading logic
)

const (
	// CriticalSeverityPriority defines the priority level for critical severity issues.
	CriticalSeverityPriority = 4
	// HighSeverityPriority defines the priority level for high severity issues.
	HighSeverityPriority = 3
	// MediumSeverityPriority defines the priority level for medium severity issues.
	MediumSeverityPriority = 2
	// LowSeverityPriority defines the priority level for low severity issues.
	LowSeverityPriority = 1
	// DefaultSeverityPriority defines the default priority level.
	DefaultSeverityPriority = 0

	// FullHeaderSeparatorLength defines the length of full header separators.
	FullHeaderSeparatorLength = 80
	// SummaryHeaderSeparatorLength defines the length of summary header separators.
	SummaryHeaderSeparatorLength = 40

	// DefaultConcurrency defines the default number of concurrent workers.
	DefaultConcurrency = 4
	// DefaultMinimumLines defines the default minimum number of lines.
	DefaultMinimumLines = 2
)

var (
	targetDirectory    string
	configURL          string
	verboseOutput      bool
	chronologicalOrder bool
	severityFilter     []string
	tagFilter          []string
	listTags           bool
	outputFile         string

	// Extract command variables.
	extractExts        []string
	extractFilter      []string
	extractStartDate   string
	extractEndDate     string
	extractOutput      string
	extractConcurrency int
	extractMinMatches  int

	// Group command variables.
	groupExts           []string
	groupVerbose        bool
	groupMinLines       int
	groupFilterDate     string
	groupConcurrency    int
	groupAll            bool
	groupExcludeStrings []string
	groupIncludeStrings []string
	groupJobID          string

	// ExitFunc allows overriding the exit function for testing purposes.
	ExitFunc = os.Exit // Default to os.Exit
)

// ChronologicalMatch represents a match with parsed timestamp for chronological sorting.
type ChronologicalMatch struct {
	analysis.MatchResult
	Timestamp    time.Time
	TimestampStr string
}

// RuleResult struct to hold rule name and its matches for sorting.
type RuleResult struct {
	RuleName string
	Matches  []analysis.MatchResult
}

// formatLogSnippet trims and truncates a log snippet for display.
func formatLogSnippet(snippet string) string {
	const maxSnippetLength = 500
	trimmed := strings.TrimSpace(snippet)
	if len(trimmed) > maxSnippetLength {
		return trimmed[:maxSnippetLength] + "..."
	}

	return trimmed
}

// getSeverityEmoji returns an emoji based on the severity level.
func getSeverityEmoji(severity string) string {
	switch strings.ToLower(severity) {
	case "critical":
		return "🔥" // Fire for critical
	case "high":
		return "🔴" // Red circle for high
	case "medium":
		return "🟠" // Orange circle for medium
	case "low":
		return "🟡" // Yellow circle for low
	default:
		return "⚪" // White circle for unknown
	}
}

// getSeverityPriority returns a numeric priority for sorting (higher number = higher priority).
func getSeverityPriority(severity string) int {
	switch strings.ToLower(severity) {
	case "critical":
		return CriticalSeverityPriority
	case "high":
		return HighSeverityPriority
	case "medium":
		return MediumSeverityPriority
	case "low":
		return LowSeverityPriority
	default:
		return DefaultSeverityPriority
	}
}

// shouldIncludeSeverity returns true if the severity should be included based on the filter.
func shouldIncludeSeverity(severity string, filter []string) bool {
	// If no filter is specified, include all severities
	if len(filter) == 0 {
		return true
	}

	// Check if the severity matches any of the filter values (case-insensitive)
	severityLower := strings.ToLower(severity)
	for _, filterSeverity := range filter {
		if strings.ToLower(filterSeverity) == severityLower {
			return true
		}
	}

	return false
}

// shouldIncludeTags returns true if at least one of the rule's tags matches the filter.
func shouldIncludeTags(ruleTags []string, filter []string) bool {
	// If no filter is specified, include all tags
	if len(filter) == 0 {
		return true
	}

	// Check if any of the rule's tags match any of the filter values (case-insensitive)
	for _, ruleTag := range ruleTags {
		ruleTagLower := strings.ToLower(ruleTag)
		for _, filterTag := range filter {
			if strings.ToLower(filterTag) == ruleTagLower {
				return true
			}
		}
	}

	return false
}

// RootCmd represents the base command when called without any subcommands.
var RootCmd = &cobra.Command{
	Use:   "aap-insight",
	Short: "A troubleshooting tool for Ansible Automation Platform on Red Hat OpenShift.",
	Long: `aap-insight is a highly performant troubleshooting tool for the Ansible Automation Platform
running on Red Hat OpenShift. It analyzes logs collected from a Red Hat OpenShift must-gather
to efficiently identify and resolve issues within your Red Hat OpenShift environment.
It also provides functionalities to extract and group logs.`,
	Run: func(cmd *cobra.Command, _ []string) {
		// Show help by default when no subcommand is provided
		err := cmd.Help()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error showing help: %v\n", err)
		}
	},
}

// runExtractLogs is a wrapper function for the extract-logs command.
func runExtractLogs(cmd *cobra.Command, args []string) {
	config := commands.ExtractConfig{
		Directory:   targetDirectory,
		Extensions:  extractExts,
		Filter:      extractFilter,
		StartDate:   extractStartDate,
		EndDate:     extractEndDate,
		Output:      extractOutput,
		Concurrency: extractConcurrency,
		MinMatches:  extractMinMatches,
		Verbose:     verboseOutput,
	}

	handler := commands.NewExtractHandler(config)
	if err := handler.Execute(cmd, args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		ExitFunc(1)
	}
}

// runGroupLogs is a wrapper function for the group-logs command.
func runGroupLogs(cmd *cobra.Command, args []string) {
	config := commands.GroupConfig{
		Directory:      targetDirectory,
		Extensions:     groupExts,
		Verbose:        groupVerbose,
		MinLines:       groupMinLines,
		FilterDate:     groupFilterDate,
		Concurrency:    groupConcurrency,
		IncludeAll:     groupAll,
		ExcludeStrings: groupExcludeStrings,
		IncludeStrings: groupIncludeStrings,
		JobID:          groupJobID,
	}

	handler := commands.NewGroupHandler(config)
	if err := handler.Execute(cmd, args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		ExitFunc(1)
	}
}

// extractCmd represents the extract-logs subcommand.
var extractCmd = &cobra.Command{
	Use:   "extract-logs",
	Short: "Extracts and filters Python tracebacks from log files.",
	Long: `Recursively searches a directory for files matching a pattern,
extracts full Python traceback blocks, and filters them based on keywords
and a date range.`,
	Run: runExtractLogs,
}

// groupCmd represents the group-logs subcommand.
var groupCmd = &cobra.Command{
	Use:   "group-logs",
	Short: "Groups log entries by job ID and sorts them by timestamp.",
	Long: `Recursively searches log files for lines containing automation job patterns,
extracts job IDs, and groups the lines by that ID. The groups are then sorted
by timestamp. Always shows full logs without sampling.

By default, searches for 'automation-job' patterns. Use --include-all-jobs flag to search
for 'job' patterns instead.`,
	Run: runGroupLogs,
}

// exportRulesCmd represents the export-rules subcommand.
var exportRulesCmd = &cobra.Command{
	Use:   "export-rules",
	Short: "Exports the embedded rules to stdout or a file.",
	Long: `Exports the embedded troubleshooting rules in YAML format.
By default, outputs to stdout. Use -o flag to save to a file.`,
	Run: func(cmd *cobra.Command, _ []string) {
		outputFileFlag := cmd.Flags().Lookup("output").Value.String()

		if outputFileFlag == "" {
			// Output to stdout
			fmt.Print(string(rules.DefaultRulesContent))
		} else {
			// Save to file
			const filePermissions = 0o600
			err := os.WriteFile(outputFileFlag, rules.DefaultRulesContent, filePermissions)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error writing to file %s: %v\n", outputFileFlag, err)
				ExitFunc(1)

				return
			}
			fmt.Printf("Rules exported to %s\n", outputFileFlag)
		}
	},
}

// listRuleTagsCmd represents the list-rule-tags subcommand.
var listRuleTagsCmd = &cobra.Command{
	Use:   "list-rule-tags",
	Short: "Lists all available rule tags for filtering.",
	Long: `Lists all unique tags from the embedded troubleshooting rules.
Use these tags with the --tags flag on analyze-logs command to filter which rules to run.`,
	Run: func(_ *cobra.Command, _ []string) {
		// Load and parse the embedded rules
		rulesConfig, err := ruleloader.LoadRulesFromBytes(rules.DefaultRulesContent)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading rules: %v\n", err)
			ExitFunc(1)

			return
		}

		// Collect all unique tags
		tagSet := make(map[string]bool)
		for _, rule := range rulesConfig.Rules {
			for _, tag := range rule.Tags {
				tagSet[tag] = true
			}
		}

		// Convert to sorted slice
		var tags []string
		for tag := range tagSet {
			tags = append(tags, tag)
		}
		sort.Strings(tags)

		// Display tags
		fmt.Println("Available rule tags:")
		fmt.Println()
		for _, tag := range tags {
			// Count how many rules have this tag
			count := 0
			for _, rule := range rulesConfig.Rules {
				for _, ruleTag := range rule.Tags {
					if ruleTag == tag {
						count++

						break
					}
				}
			}
			fmt.Printf("  • %s (%d rules)\n", tag, count)
		}
		fmt.Println()
		fmt.Printf("Total: %d unique tags\n", len(tags))
		fmt.Println()
		fmt.Println("Example usage:")
		fmt.Println("  ./aap-insight analyze-logs -d /path/to/logs --tags database,connectivity")
	},
}

// inspectClusterCmd represents the inspect-cluster subcommand.
var inspectClusterCmd = &cobra.Command{
	Use:   "inspect-cluster",
	Short: "Provides comprehensive cluster inspection for troubleshooting.",
	Long: `Analyzes must-gather data to provide insights into who, what, how many, and other
data points useful for troubleshooting. Examines user activity, job execution, resource status,
and component health to identify potential issues and provide actionable recommendations.`,
	Run: runInspectCluster,
}

// analyzeWebCmd represents the analyze-web subcommand.
var analyzeWebCmd = &cobra.Command{
	Use:   "analyze-web",
	Short: "Analyzes HTTP traffic from AAP web container logs for troubleshooting.",
	Long: `Analyzes nginx access logs from AAP web containers to provide detailed insights into
HTTP traffic patterns, API usage, user activity, and potential issues. Provides WHO, WHAT,
HOW MANY analysis with timeline-based reporting for effective troubleshooting.

Examines:
• User activity patterns and API endpoint usage
• HTTP methods, status codes, and response times
• Request frequency and timeline analysis
• Error patterns and potential security issues
• Performance insights and recommendations`,
	Run: runAnalyzeWeb,
}

// AnalyzeCmd represents the analyze-logs subcommand.
var AnalyzeCmd = &cobra.Command{
	Use:   "analyze-logs",
	Short: "Analyzes logs using predefined rules to identify issues.",
	Long: `Analyzes logs collected from a Red Hat OpenShift must-gather
to efficiently identify and resolve issues within your Red Hat OpenShift environment
using predefined rules.

By default, uses embedded troubleshooting rules. Use --config/-c to specify
a custom rules configuration file URL.`,
	Run: func(cmd *cobra.Command, _ []string) {
		// Handle --list-tags flag first
		listTagsFlag, listTagsErr := cmd.Flags().GetBool("list-tags")
		if listTagsErr != nil {
			fmt.Fprintf(os.Stderr, "Error getting list-tags flag: %v\n", listTagsErr)
			ExitFunc(1)
		}

		if listTagsFlag {
			// Load rules to extract tags
			configFile := cmd.Flags().Lookup("config").Value.String()
			var rulesConfig *ruleloader.Config
			var loadErr error

			if configFile != "" {
				rulesConfig, loadErr = ruleloader.LoadRules(configFile)
			} else {
				rulesConfig, loadErr = ruleloader.LoadRulesFromBytes(rules.DefaultRulesContent)
			}

			if loadErr != nil {
				fmt.Fprintf(os.Stderr, "Error loading rules: %v\n", loadErr)
				ExitFunc(1)
			}

			// Collect all unique tags
			tagSet := make(map[string]bool)
			for _, rule := range rulesConfig.Rules {
				for _, tag := range rule.Tags {
					tagSet[tag] = true
				}
			}

			// Convert to sorted slice
			var tags []string
			for tag := range tagSet {
				tags = append(tags, tag)
			}
			sort.Strings(tags)

			// Display tags
			fmt.Println("Available rule tags:")
			fmt.Println()
			for _, tag := range tags {
				// Count how many rules have this tag
				count := 0
				for _, rule := range rulesConfig.Rules {
					for _, ruleTag := range rule.Tags {
						if ruleTag == tag {
							count++

							break
						}
					}
				}
				fmt.Printf("  • %s (%d rules)\n", tag, count)
			}
			fmt.Println()
			fmt.Printf("Total: %d unique tags\n", len(tags))
			fmt.Println()
			fmt.Println("Example usage:")
			fmt.Println("  ./aap-insight analyze-logs -d /path/to/logs --tags database,connectivity")

			return
		}

		// Get the directory flag from the command
		directory := cmd.Flags().Lookup("directory").Value.String()
		if directory == "" {
			fmt.Fprintf(os.Stderr, "Error: required flag \"directory\" not set\n")
			ExitFunc(1)
		}
		config := cmd.Flags().Lookup("config").Value.String()
		verbose, verboseErr := cmd.Flags().GetBool("verbose")
		if verboseErr != nil {
			fmt.Fprintf(os.Stderr, "Error getting verbose flag: %v\n", verboseErr)
			ExitFunc(1)
		}

		fmt.Printf("🔍 Searching directory: %s\n", directory)

		var rulesConfig *ruleloader.Config
		var err error

		if config != "" {
			fmt.Printf("🌐 Using configuration from URL: %s\n", config)
			rulesConfig, err = ruleloader.LoadRules(config)
		} else {
			fmt.Println("📋 Using default configuration from embedded rules.")
			rulesConfig, err = ruleloader.LoadRulesFromBytes(rules.DefaultRulesContent)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading rules: %v\n", err)
			ExitFunc(1)
		}

		if rulesConfig == nil || len(rulesConfig.Rules) == 0 {
			fmt.Println("No rules loaded. Exiting.")
			ExitFunc(0)
		}

		fmt.Printf("📏 Loaded %d rules.\n", len(rulesConfig.Rules))

		// Filter rules based on severity and tags BEFORE running analysis
		var filteredRules []ruleloader.Rule
		for _, rule := range rulesConfig.Rules {
			if shouldIncludeSeverity(rule.Severity, severityFilter) &&
				shouldIncludeTags(rule.Tags, tagFilter) {
				filteredRules = append(filteredRules, rule)
				if verbose {
					fmt.Printf("  ✓ Including rule: %s (tags: %v)\n", rule.Name, rule.Tags)
				}
			} else if verbose {
				fmt.Printf("  ✗ Excluding rule: %s (tags: %v, severity: %s)\n", rule.Name, rule.Tags, rule.Severity)
			}
		}

		// Check if we have any rules after filtering
		if len(filteredRules) == 0 {
			if len(severityFilter) > 0 || len(tagFilter) > 0 {
				var filters []string
				if len(severityFilter) > 0 {
					filters = append(filters, fmt.Sprintf("severity levels: %s", strings.Join(severityFilter, ", ")))
				}
				if len(tagFilter) > 0 {
					filters = append(filters, fmt.Sprintf("tags: %s", strings.Join(tagFilter, ", ")))
				}
				fmt.Printf("🤷 No rules match the specified filters: %s\n", strings.Join(filters, " and "))
			} else {
				fmt.Println("No rules available. Exiting.")
			}
			ExitFunc(0)
		}

		// Update rulesConfig to only contain filtered rules
		rulesConfig.Rules = filteredRules
		if len(severityFilter) > 0 || len(tagFilter) > 0 {
			fmt.Printf("🔍 Applying %d rules after filtering.\n", len(filteredRules))
		}

		// Show rules in verbose mode
		if verbose {
			fmt.Println("📋 Rules being applied:")
			for _, rule := range rulesConfig.Rules {
				fmt.Printf("  • %s [%s]\n", rule.Name, rule.Severity)
			}
			fmt.Println()
		}

		// Resolve targetDirectory to an absolute path
		absTargetDirectory, err := filepath.Abs(directory)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error resolving target directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("🔎 Scanning for must-gather directories...")
		// Resolve must-gather paths
		mustGatherResolver := analysis.NewMustGatherResolver()
		mustGatherPaths, err := mustGatherResolver.ResolvePaths(absTargetDirectory)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error resolving must-gather paths: %v\n", err)
			ExitFunc(1)
		}

		if len(mustGatherPaths) > 1 {
			fmt.Printf("📁 Found %d must-gather directories to analyze\n", len(mustGatherPaths))
		} else {
			fmt.Printf("📁 Analyzing directory: %s\n", mustGatherPaths[0])
		}

		fmt.Println("🚀 Starting analysis...")

		// Aggregate results from all must-gather paths
		aggregatedResults := make(map[string][]analysis.MatchResult)
		ctx := context.Background()

		for i, mgPath := range mustGatherPaths {
			if len(mustGatherPaths) > 1 {
				fmt.Printf("  📂 [%d/%d] Analyzing: %s\n", i+1, len(mustGatherPaths), mgPath)
			}

			// Start spinner for analysis progress
			var analysisSpinner *utils.Spinner
			if !verbose {
				analysisSpinner = utils.NewSpinner()
				analysisSpinner.Start("Analyzing logs...")
			}

			// Create analysis engine
			analysisConfig := analysis.Config{
				Verbose: verbose,
			}
			engine := analysis.NewEngine(analysisConfig)
			matchResultsChan := engine.Analyze(ctx, mgPath, rulesConfig)

			// Collect results from this must-gather
			ruleCount := 0
			for res := range matchResultsChan {
				aggregatedResults[res.RuleName] = append(aggregatedResults[res.RuleName], res)
				ruleCount++
			}

			// Stop spinner and show completion
			if !verbose {
				analysisSpinner.Stop()
				fmt.Printf("  ✅ Analysis complete\n")
			}

			if len(mustGatherPaths) > 1 {
				fmt.Printf("  📂 Completed analysis of %s\n", mgPath)
			}
		}

		fmt.Println("✅ Analysis complete.")

		// Check if we have any results at all
		totalMatchCount := 0
		for _, matches := range aggregatedResults {
			totalMatchCount += len(matches)
		}

		if totalMatchCount == 0 {
			fmt.Println("🤷 No issues found based on the defined rules.")

			return
		}

		// Handle chronological vs. grouped display
		if chronologicalOrder {
			// Convert all matches to chronological matches and group by rule
			ruleChronoMatches := make(map[string][]ChronologicalMatch)

			for ruleName, matches := range aggregatedResults {
				var chronoMatches []ChronologicalMatch
				for _, match := range matches {
					timestamp, timestampStr := utils.ParseTimestampFromLogLine(match.LogSnippet)
					chronoMatches = append(chronoMatches, ChronologicalMatch{
						MatchResult:  match,
						Timestamp:    timestamp,
						TimestampStr: timestampStr,
					})
				}

				// Sort matches within this rule chronologically
				sort.Slice(chronoMatches, func(i, j int) bool {
					// If both have valid timestamps, sort by timestamp
					if !chronoMatches[i].Timestamp.IsZero() && !chronoMatches[j].Timestamp.IsZero() {
						return chronoMatches[i].Timestamp.Before(chronoMatches[j].Timestamp)
					}
					// If only one has a valid timestamp, prioritize it
					if !chronoMatches[i].Timestamp.IsZero() {
						return true
					}
					if !chronoMatches[j].Timestamp.IsZero() {
						return false
					}
					// If neither has a timestamp, sort by file path and line number
					if chronoMatches[i].MatchResult.FilePath != chronoMatches[j].MatchResult.FilePath {
						return chronoMatches[i].MatchResult.FilePath < chronoMatches[j].MatchResult.FilePath
					}

					return chronoMatches[i].MatchResult.LineNumber < chronoMatches[j].MatchResult.LineNumber
				})

				ruleChronoMatches[ruleName] = chronoMatches
			}

			// Create sorted results by severity (same as original logic)
			var sortedResults []RuleResult
			for ruleName, chronoMatches := range ruleChronoMatches {
				// Convert ChronologicalMatch back to MatchResult for compatibility
				var matches []analysis.MatchResult
				for _, chronoMatch := range chronoMatches {
					matches = append(matches, chronoMatch.MatchResult)
				}
				sortedResults = append(sortedResults, RuleResult{RuleName: ruleName, Matches: matches})
			}

			// Sort rules by severity first (highest priority first), then by number of matches
			sort.Slice(sortedResults, func(i, j int) bool {
				severityI := ""
				severityJ := ""
				if len(sortedResults[i].Matches) > 0 {
					severityI = sortedResults[i].Matches[0].RuleSeverity
				}
				if len(sortedResults[j].Matches) > 0 {
					severityJ = sortedResults[j].Matches[0].RuleSeverity
				}

				priorityI := getSeverityPriority(severityI)
				priorityJ := getSeverityPriority(severityJ)

				if priorityI != priorityJ {
					return priorityI > priorityJ // Higher priority first
				}
				// If same priority, sort by number of matches
				return len(sortedResults[i].Matches) > len(sortedResults[j].Matches)
			})

			// Display chronological results grouped by rule
			fmt.Println(strings.Repeat("=", FullHeaderSeparatorLength))
			fmt.Println("CHRONOLOGICAL ANALYSIS RESULTS")
			fmt.Println(strings.Repeat("=", FullHeaderSeparatorLength))

			totalMatches := 0
			for _, result := range sortedResults {
				ruleName := result.RuleName
				chronoMatches := ruleChronoMatches[ruleName]
				totalMatches += len(chronoMatches)

				severity := ""
				if len(chronoMatches) > 0 {
					severity = chronoMatches[0].MatchResult.RuleSeverity
				}
				emoji := getSeverityEmoji(severity)

				// Print rule header
				fmt.Printf("%s %s (%d matches)\n", emoji, ruleName, len(chronoMatches))

				// Print solution if available
				if len(chronoMatches) > 0 && chronoMatches[0].MatchResult.RuleSolution != "" {
					fmt.Printf("  💡 Solution: %s\n", chronoMatches[0].MatchResult.RuleSolution)
					fmt.Fprintln(os.Stdout, "")
				}

				// Print all matches for this rule in chronological order
				for _, chronoMatch := range chronoMatches {
					fmt.Printf("  📅 %s\n", formatLogSnippet(chronoMatch.MatchResult.LogSnippet))
					fmt.Printf("  📍 %s:%d\n", chronoMatch.MatchResult.FilePath, chronoMatch.MatchResult.LineNumber)
					fmt.Fprintln(os.Stdout, "")
				}
			}

			// Add summary section for chronological view
			fmt.Println(strings.Repeat("=", SummaryHeaderSeparatorLength))
			fmt.Println("--- Overall Summary ---")
			fmt.Printf("Total Rules Triggered: %d\n", len(sortedResults))
			fmt.Printf("Total Matches Found:   %d\n", totalMatches)
			fmt.Println(strings.Repeat("=", SummaryHeaderSeparatorLength))

		} else {
			// Original grouped display logic
			// Prepare results for sorting
			var sortedResults []RuleResult
			for ruleName, matches := range aggregatedResults {
				sortedResults = append(sortedResults, RuleResult{RuleName: ruleName, Matches: matches})
			}

			// Sort results by severity first (highest priority first), then by number of matches
			sort.Slice(sortedResults, func(i, j int) bool {
				severityI := ""
				severityJ := ""
				if len(sortedResults[i].Matches) > 0 {
					severityI = sortedResults[i].Matches[0].RuleSeverity
				}
				if len(sortedResults[j].Matches) > 0 {
					severityJ = sortedResults[j].Matches[0].RuleSeverity
				}

				priorityI := getSeverityPriority(severityI)
				priorityJ := getSeverityPriority(severityJ)

				if priorityI != priorityJ {
					return priorityI > priorityJ // Higher priority first
				}
				// If same priority, sort by number of matches
				return len(sortedResults[i].Matches) > len(sortedResults[j].Matches)
			})

			// Print aggregated results
			fmt.Println(strings.Repeat("=", FullHeaderSeparatorLength))
			fmt.Println("ANALYSIS RESULTS")
			fmt.Println(strings.Repeat("=", FullHeaderSeparatorLength))

			totalMatches := 0
			for _, result := range sortedResults {
				totalMatches += len(result.Matches)
				severity := ""
				if len(result.Matches) > 0 {
					severity = result.Matches[0].RuleSeverity
				}
				emoji := getSeverityEmoji(severity)
				fmt.Printf("%s %s (%d matches)\n", emoji, result.RuleName, len(result.Matches))
				if len(result.Matches) > 0 {
					// Print solution if available
					if result.Matches[0].RuleSolution != "" {
						fmt.Printf("  💡 Solution: %s\n", result.Matches[0].RuleSolution)
					}
					// Print snippet of the first match
					fmt.Printf("  📄 Snippet: %s\n", formatLogSnippet(result.Matches[0].LogSnippet))
					fmt.Printf("  📍 File: %s:%d\n", result.Matches[0].FilePath, result.Matches[0].LineNumber)
				}
				fmt.Fprintln(os.Stdout, "")
			}

			// Add summary section
			fmt.Println(strings.Repeat("=", SummaryHeaderSeparatorLength))
			fmt.Println("--- Overall Summary ---")
			fmt.Printf("Total Rules Triggered: %d\n", len(sortedResults))
			fmt.Printf("Total Matches Found:   %d\n", totalMatches)
			fmt.Println(strings.Repeat("=", SummaryHeaderSeparatorLength))
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		ExitFunc(1)
	}
}

// ResetExitFunc resets the exit function to os.Exit for testing.
func ResetExitFunc() {
	ExitFunc = os.Exit
}

func init() {
	setupRootFlags()
	setupCommands()
	setupExtractFlags()
	setupGroupFlags()
	setupInspectClusterFlags()
	setupAnalyzeWebFlags()
	setupAnalyzeFlags()
	setupExportRulesFlags()
}

func setupRootFlags() {
	RootCmd.PersistentFlags().StringVarP(
		&targetDirectory, "directory", "d", "",
		"Target directory for the recursive search (required)",
	)
}

func setupCommands() {
	completionCmd := createCompletionCommand()

	RootCmd.AddCommand(extractCmd)
	RootCmd.AddCommand(groupCmd)
	RootCmd.AddCommand(exportRulesCmd)
	RootCmd.AddCommand(listRuleTagsCmd)
	RootCmd.AddCommand(inspectClusterCmd)
	RootCmd.AddCommand(analyzeWebCmd)
	RootCmd.AddCommand(AnalyzeCmd)
	RootCmd.AddCommand(completionCmd)
}

const completionLongHelp = `To load completions:

Bash:

  $ source <(aap-insight completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ aap-insight completion bash > /etc/bash_completion.d/aap-insight
  # macOS:
  $ aap-insight completion bash > /usr/local/etc/bash_completion.d/aap-insight

Zsh:

  # If shell completion is not already enabled in your environment,
  # you will need to enable it.  You can execute the following once:

  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ aap-insight completion zsh > "${fpath[1]}/_aap-insight"

  # You will need to start a new shell for this setup to take effect.

fish:

  $ aap-insight completion fish | source

  # To load completions for each session, execute once:
  $ aap-insight completion fish > ~/.config/fish/completions/aap-insight.fish

PowerShell:

  PS> aap-insight completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> aap-insight completion powershell > aap-insight.ps1
  # and source this file from your PowerShell profile.
`

func createCompletionCommand() *cobra.Command {
	return &cobra.Command{
		Use:                   "completion [bash|zsh|fish|powershell]",
		Short:                 "Generate completion script",
		Long:                  completionLongHelp,
		DisableFlagsInUseLine: true,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		Run:                   runCompletionCommand,
	}
}

func runCompletionCommand(_ *cobra.Command, args []string) {
	switch args[0] {
	case "bash":
		if err := RootCmd.GenBashCompletion(os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating bash completion: %v\n", err)
			ExitFunc(1)
		}
	case "zsh":
		if err := RootCmd.GenZshCompletion(os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating zsh completion: %v\n", err)
			ExitFunc(1)
		}
	case "fish":
		if err := RootCmd.GenFishCompletion(os.Stdout, true); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating fish completion: %v\n", err)
			ExitFunc(1)
		}
	case "powershell":
		if err := RootCmd.GenPowerShellCompletionWithDesc(os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating powershell completion: %v\n", err)
			ExitFunc(1)
		}
	}
}

func setupExtractFlags() {
	extractCmd.Flags().StringSliceVarP(
		&extractExts, "extensions", "e", []string{`.log`, `.txt`},
		"File extensions to search (e.g., .log, .txt).",
	)
	extractCmd.Flags().StringSliceVarP(
		&extractFilter, "exclude-strings", "f", []string{},
		"List of strings to filter out. Case-insensitive.",
	)
	extractCmd.Flags().StringVarP(
		&extractStartDate, "start-date", "s", "",
		"Start date for filtering (YYYY-MM-DD).",
	)
	extractCmd.Flags().StringVarP(&extractEndDate, "end-date", "n", "", "End date for filtering (YYYY-MM-DD).")
	extractCmd.Flags().StringVarP(
		&extractOutput, "output-file", "o", "",
		"Path to an output file to save the results.",
	)
	extractCmd.Flags().IntVarP(
		&extractConcurrency, "concurrency", "c", DefaultConcurrency,
		"Number of concurrent file processors.",
	)
	extractCmd.Flags().IntVarP(
		&extractMinMatches, "min-matches", "m", 0,
		"Show only tracebacks that occur at least this many times.",
	)
}

func setupGroupFlags() {
	groupCmd.Flags().StringSliceVarP(
		&groupExts, "extensions", "e", []string{`.log`},
		"File extensions to search.",
	)
	groupCmd.Flags().BoolVarP(
		&groupVerbose, "verbose", "v", false,
		"Enable detailed output during processing.",
	)
	groupCmd.Flags().IntVarP(
		&groupMinLines, "minimum-lines", "m", DefaultMinimumLines,
		"Minimum number of log lines a group must have.",
	)
	groupCmd.Flags().StringVarP(
		&groupFilterDate, "date-filter", "D", "",
		"Only show results from a specific date (YYYY-MM-DD). Also shows minute-by-minute breakdown for that date.",
	)
	groupCmd.Flags().IntVarP(&groupConcurrency, "concurrency", "c", DefaultConcurrency,
		"Number of concurrent file processors.")
	groupCmd.Flags().BoolVarP(
		&groupAll, "include-all-jobs", "a", false,
		"Use 'job' pattern instead of default 'automation-job' pattern.",
	)
	groupCmd.Flags().StringSliceVarP(
		&groupExcludeStrings, "exclude-strings", "f", []string{},
		"List of strings to filter out from log lines. Case-insensitive.",
	)
	groupCmd.Flags().StringSliceVarP(
		&groupIncludeStrings, "include-strings", "i", []string{},
		"List of strings that must be present in log lines. Case-insensitive.",
	)
	groupCmd.Flags().StringVarP(
		&groupJobID, "job-id", "j", "",
		"Filter logs for specific job IDs (comma-separated list, "+
			"automatically adds automation-job-{id} or job-{id} patterns).",
	)
}

func setupAnalyzeFlags() {
	AnalyzeCmd.Flags().BoolVarP(
		&verboseOutput, "verbose", "v", false,
		"Enable verbose output showing rules, search patterns, and detailed statistics.",
	)
	AnalyzeCmd.Flags().BoolVarP(&chronologicalOrder, "chronological", "t", false,
		"Display all matched logs in chronological order instead of grouping by rule.")
	AnalyzeCmd.Flags().StringSliceVarP(&severityFilter, "severities", "s", []string{},
		"Filter rules by severity levels (critical, high, medium, low). Comma-separated list.")
	AnalyzeCmd.Flags().StringSliceVarP(&tagFilter, "tags", "", []string{},
		"Filter rules by tags (database, connectivity, pod, etc.). Comma-separated list.")
	AnalyzeCmd.Flags().BoolVarP(&listTags, "list-tags", "l", false,
		"List all available tags from the rules and exit (does not require --directory).")
	AnalyzeCmd.Flags().StringVarP(&configURL, "config", "c", "", "URL to a custom configuration file (optional)")
}

func setupExportRulesFlags() {
	exportRulesCmd.Flags().StringVarP(
		&outputFile, "output", "o", "",
		"Output file path. If not specified, outputs to stdout.",
	)

	exportRulesCmd.Flags().StringP("directory", "d", "", "Not required for export-rules")

	if err := exportRulesCmd.Flags().MarkHidden("directory"); err != nil {
		panic(fmt.Sprintf("Failed to hide directory flag: %v", err))
	}
}

// runInspectCluster handles the inspect-cluster command execution.
func runInspectCluster(cmd *cobra.Command, _ []string) {
	directory := cmd.Flags().Lookup("directory").Value.String()
	if directory == "" {
		fmt.Fprintf(os.Stderr, "Error: required flag \"directory\" not set\n")
		ExitFunc(1)
	}

	// Get optional flags
	showJobs, err := cmd.Flags().GetBool("jobs")
	if err != nil {
		showJobs = false
	}

	options := commands.InspectOptions{
		Directory:   directory,
		ShowJobs:    showJobs,
		ShowSummary: true, // Always show summary
	}

	fmt.Printf("🔍 Inspecting cluster data in: %s\n", directory)

	if err := commands.RunInspectCluster(options); err != nil {
		fmt.Fprintf(os.Stderr, "Error inspecting cluster: %v\n", err)
		ExitFunc(1)
	}
}

// runAnalyzeWeb handles the analyze-web command execution.
func runAnalyzeWeb(cmd *cobra.Command, _ []string) {
	directory := cmd.Flags().Lookup("directory").Value.String()
	if directory == "" {
		fmt.Fprintf(os.Stderr, "Error: required flag \"directory\" not set\n")
		ExitFunc(1)
	}

	// Get optional flags
	showUsers, err := cmd.Flags().GetBool("users")
	if err != nil {
		showUsers = false
	}

	showEndpoints, err := cmd.Flags().GetBool("endpoints")
	if err != nil {
		showEndpoints = false
	}

	showTimeline, err := cmd.Flags().GetBool("timeline")
	if err != nil {
		showTimeline = false
	}

	showErrors, err := cmd.Flags().GetBool("errors")
	if err != nil {
		showErrors = false
	}

	showAll, err := cmd.Flags().GetBool("all")
	if err != nil {
		showAll = false
	}

	outputFormat, err := cmd.Flags().GetString("format")
	if err != nil {
		outputFormat = "text"
	}

	timeRange, err := cmd.Flags().GetString("time-range")
	if err != nil {
		timeRange = ""
	}

	options := commands.WebAnalysisOptions{
		Directory:     directory,
		OutputFormat:  outputFormat,
		ShowUsers:     showUsers,
		ShowEndpoints: showEndpoints,
		ShowTimeline:  showTimeline,
		ShowErrors:    showErrors,
		ShowAll:       showAll,
		TimeRange:     timeRange,
	}

	fmt.Printf("🌐 Analyzing web traffic in: %s\n", directory)

	if err := commands.RunAnalyzeWeb(options); err != nil {
		fmt.Fprintf(os.Stderr, "Error analyzing web traffic: %v\n", err)
		ExitFunc(1)
	}
}

func setupInspectClusterFlags() {
	inspectClusterCmd.Flags().StringVarP(&targetDirectory, "directory", "d", "",
		"Target directory containing must-gather data (required)")

	if err := inspectClusterCmd.MarkFlagRequired("directory"); err != nil {
		panic(fmt.Sprintf("Failed to mark directory flag as required: %v", err))
	}

	inspectClusterCmd.Flags().BoolP("jobs", "j", false,
		"Show job execution analysis")
}

func setupAnalyzeWebFlags() {
	analyzeWebCmd.Flags().StringVarP(&targetDirectory, "directory", "d", "",
		"Target directory containing must-gather data (required)")

	if err := analyzeWebCmd.MarkFlagRequired("directory"); err != nil {
		panic(fmt.Sprintf("Failed to mark directory flag as required: %v", err))
	}

	analyzeWebCmd.Flags().BoolP("users", "u", false,
		"Show detailed user activity analysis with usernames, IPs, and user agents")
	analyzeWebCmd.Flags().BoolP("endpoints", "e", false,
		"Show API endpoint usage analysis")
	analyzeWebCmd.Flags().BoolP("timeline", "t", false,
		"Show timeline-based traffic analysis")
	analyzeWebCmd.Flags().BoolP("errors", "r", false,
		"Show error analysis (4xx, 5xx responses)")
	analyzeWebCmd.Flags().BoolP("all", "a", false,
		"Show all available analysis (users, endpoints, timeline, errors)")
	analyzeWebCmd.Flags().StringP("format", "f", "text",
		"Output format (text, json)")
	analyzeWebCmd.Flags().StringP("time-range", "T", "",
		"Time range filter (YYYY-MM-DD or YYYY-MM-DD:HH:MM)")
}
