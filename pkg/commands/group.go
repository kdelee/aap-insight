// Package commands provides command handlers for the group-logs command.
package commands

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"aap-insight/pkg/grouping"

	"github.com/spf13/cobra"
)

// GroupConfig holds configuration for the group command.
type GroupConfig struct {
	Directory      string
	Extensions     []string
	MinLines       int
	FilterDate     string
	Concurrency    int
	IncludeAll     bool
	ExcludeStrings []string
	IncludeStrings []string
	JobID          string
	Verbose        bool
}

// GroupHandler handles the group-logs command.
type GroupHandler struct {
	config GroupConfig
}

// NewGroupHandler creates a new group command handler.
func NewGroupHandler(config GroupConfig) *GroupHandler {
	return &GroupHandler{config: config}
}

// GetConfig returns the handler's configuration (for testing).
func (h *GroupHandler) GetConfig() GroupConfig {
	return h.config
}

// Execute runs the group-logs command.
func (h *GroupHandler) Execute(_ *cobra.Command, _ []string) error {
	fmt.Printf("🔍 Searching directory: %s\n", h.config.Directory)

	// Determine pattern description
	pattern := "automation-job"
	if h.config.IncludeAll {
		pattern = "job"
	}

	fmt.Printf("🔎 Pattern: %s\n", pattern)

	// Show configuration
	fmt.Printf("📁 File extensions: %v\n", h.config.Extensions)
	fmt.Printf("⚙️  Workers: %d | Min lines: %d\n", h.config.Concurrency, h.config.MinLines)

	// Create grouping engine
	groupingConfig := grouping.Config{
		Extensions:     h.config.Extensions,
		MinLines:       h.config.MinLines,
		FilterDate:     h.config.FilterDate,
		Concurrency:    h.config.Concurrency,
		IncludeAll:     h.config.IncludeAll,
		ExcludeStrings: h.config.ExcludeStrings,
		IncludeStrings: h.config.IncludeStrings,
		JobID:          h.config.JobID,
		Verbose:        h.config.Verbose,
	}

	engine := grouping.NewEngine(groupingConfig)

	fmt.Printf("🚀 Starting analysis...\n")

	// Execute grouping
	ctx := context.Background()
	results, err := engine.Group(ctx, h.config.Directory)
	if err != nil {
		return fmt.Errorf("failed to group logs: %w", err)
	}

	fmt.Printf("✅ Analysis complete.\n")

	// Display results
	return h.DisplayResults(results)
}

// DisplayResults formats and displays the grouping results.
func (h *GroupHandler) DisplayResults(results []grouping.GroupResult) error {
	if len(results) == 0 {
		fmt.Println("🔍 No matching log groups found.")

		return nil
	}

	fmt.Println("================================================================================")
	fmt.Println("GROUPED LOGS RESULTS")
	fmt.Println("================================================================================")

	for _, result := range results {
		fmt.Printf("📝 %s (%d entries)\n", result.GroupID, result.Count)

		if !result.FirstTime.IsZero() && !result.LastTime.IsZero() {
			fmt.Printf("  🕐 First: %s\n", result.FirstTime.Format("2006-01-02T15:04:05Z"))
			fmt.Printf("  🕑 Last:  %s\n", result.LastTime.Format("2006-01-02T15:04:05Z"))
		}

		if len(result.Logs) > 0 {
			fmt.Printf("  📄 Sample: %s\n", result.Logs[0].Content)
		}

		fmt.Printf("\n--- Full Logs for Job: %s ---\n", result.GroupID)

		for _, log := range result.Logs {
			fmt.Println(log.Content)
		}

		fmt.Println()
	}

	// Add summary statistics like 676340c
	h.displaySummary(results)

	return nil
}

// displaySummary shows summary statistics like 676340c version.
func (h *GroupHandler) displaySummary(results []grouping.GroupResult) {
	// Calculate summary statistics
	totalJobs := len(results)
	totalLogEntries := 0
	jobsByDate := make(map[string]int)

	var firstTime, lastTime *time.Time

	for _, result := range results {
		totalLogEntries += result.Count
		// Group jobs by date (using first occurrence date)
		if !result.FirstTime.IsZero() {
			dateStr := result.FirstTime.Format("2006-01-02")
			jobsByDate[dateStr]++

			if firstTime == nil || result.FirstTime.Before(*firstTime) {
				firstTime = &result.FirstTime
			}
		}

		if !result.LastTime.IsZero() {
			if lastTime == nil || result.LastTime.After(*lastTime) {
				lastTime = &result.LastTime
			}
		}
	}

	// Display summary with new format
	fmt.Println("--- Job Count Summary ---")
	fmt.Printf("Total Job Groups Found: %d\n", totalJobs)
	fmt.Printf("Total Log Entries:      %d\n", totalLogEntries)

	if firstTime != nil {
		fmt.Printf("First Log Timestamp:    %s\n", firstTime.Format("2006-01-02T15:04:05Z"))
	}

	if lastTime != nil {
		fmt.Printf("Last Log Timestamp:     %s\n", lastTime.Format("2006-01-02T15:04:05Z"))
	}

	if len(jobsByDate) > 0 {
		fmt.Println("\n--- Breakdown by Day (Job Count) ---")
		// Sort dates for consistent output
		var dates []string
		for date := range jobsByDate {
			dates = append(dates, date)
		}

		sort.Strings(dates)

		for _, date := range dates {
			fmt.Printf("%s: %d jobs\n", date, jobsByDate[date])
		}
	}

	// Add daily breakdown if date filter is requested
	if h.config.FilterDate != "" {
		h.displayMinuteBreakdown(results)
	}

	fmt.Println("\n========================================")
}

// displayMinuteBreakdown shows minute-by-minute breakdown integrated into the summary.
func (h *GroupHandler) displayMinuteBreakdown(results []grouping.GroupResult) {
	// Parse the filter date to validate format
	_, err := time.Parse("2006-01-02", h.config.FilterDate)
	if err != nil {
		fmt.Printf("\n⚠️  Invalid date filter format. Use YYYY-MM-DD: %v", err)

		return
	}

	// Build minute-by-minute breakdown tracking unique job IDs per minute
	jobsByMinute := make(map[string]map[string]bool)

	for _, result := range results {
		for _, log := range result.Logs {
			if !log.Timestamp.IsZero() {
				logDate := log.Timestamp.Format("2006-01-02")
				if logDate == h.config.FilterDate {
					minute := log.Timestamp.Format("15:04")
					// Initialize map for this minute if needed
					if jobsByMinute[minute] == nil {
						jobsByMinute[minute] = make(map[string]bool)
					}
					// Track unique job ID for this minute
					jobsByMinute[minute][result.GroupID] = true
				}
			}
		}
	}

	if len(jobsByMinute) == 0 {
		fmt.Printf("\n--- Breakdown by Minute (Job Count) for %s ---\n"+
			"No logs found for date %s", h.config.FilterDate, h.config.FilterDate)

		return
	}

	fmt.Printf("\n--- Breakdown by Minute (Job Count) for %s ---\n", h.config.FilterDate)

	// Sort minutes for consistent output
	minutes := make([]string, 0, len(jobsByMinute))
	for minute := range jobsByMinute {
		minutes = append(minutes, minute)
	}

	sort.Strings(minutes)

	for _, minute := range minutes {
		// Count unique jobs for this minute
		uniqueJobCount := len(jobsByMinute[minute])
		fmt.Printf("%s: %d jobs\n", minute, uniqueJobCount)
	}
}

// ShouldIncludeJobID determines if a job ID should be included based on filters.
func (h *GroupHandler) ShouldIncludeJobID(jobID string) bool {
	if h.config.JobID != "" {
		expectedJobID := "automation-job-" + h.config.JobID
		if h.config.IncludeAll {
			expectedJobID = "job-" + h.config.JobID
		}

		return jobID == expectedJobID
	}

	// Check include strings
	if len(h.config.IncludeStrings) > 0 {
		for _, include := range h.config.IncludeStrings {
			if strings.Contains(strings.ToLower(jobID), strings.ToLower(include)) {
				return true
			}
		}

		return false
	}

	return true
}
