// Package commands provides command handlers for the extract-logs command.
package commands

import (
	"context"
	"fmt"
	"os"
	"sort"

	"aap-insight/pkg/analysis"
	"aap-insight/pkg/extraction"

	"github.com/spf13/cobra"
)

const (
	// maxDisplayFiles limits the number of files shown in summary output.
	maxDisplayFiles = 5
)

// ExtractConfig holds configuration for the extract command.
type ExtractConfig struct {
	Directory   string
	Extensions  []string
	Filter      []string
	StartDate   string
	EndDate     string
	Output      string
	Concurrency int
	MinMatches  int
	Verbose     bool
}

// ExtractHandler handles the extract-logs command.
type ExtractHandler struct {
	config ExtractConfig
}

// NewExtractHandler creates a new extract command handler.
func NewExtractHandler(config ExtractConfig) *ExtractHandler {
	return &ExtractHandler{config: config}
}

// GetConfig returns the handler's configuration (for testing).
func (h *ExtractHandler) GetConfig() ExtractConfig {
	return h.config
}

// Execute runs the extract-logs command.
func (h *ExtractHandler) Execute(_ *cobra.Command, _ []string) error {
	if err := h.validateDirectory(); err != nil {
		return err
	}

	mustGatherPaths, err := h.resolveMustGatherPaths()
	if err != nil {
		return err
	}

	engine := h.createExtractionEngine()
	allSummaries, err := h.extractFromPaths(engine, mustGatherPaths)
	if err != nil {
		return err
	}

	// Display or write results
	if h.config.Output != "" {
		return h.WriteResultsToFile(allSummaries)
	}

	return h.DisplayResults(allSummaries)
}

// validateDirectory validates the directory configuration.
func (h *ExtractHandler) validateDirectory() error {
	if h.config.Directory == "" {
		return fmt.Errorf("directory flag is required")
	}

	if _, err := os.Stat(h.config.Directory); os.IsNotExist(err) {
		return fmt.Errorf("directory not found at '%s'", h.config.Directory)
	}

	return nil
}

// resolveMustGatherPaths resolves must-gather directory paths.
func (h *ExtractHandler) resolveMustGatherPaths() ([]string, error) {
	mustGatherResolver := analysis.NewMustGatherResolver()
	mustGatherPaths, err := mustGatherResolver.ResolvePaths(h.config.Directory)
	if err != nil {
		return nil, fmt.Errorf("error resolving must-gather paths: %w", err)
	}

	if len(mustGatherPaths) > 1 {
		fmt.Printf("📁 Found %d must-gather directories to extract from\n", len(mustGatherPaths))
	}

	fmt.Printf("🔍 Searching for files matching extensions %v...\n", h.config.Extensions)

	return mustGatherPaths, nil
}

// createExtractionEngine creates and configures the extraction engine.
func (h *ExtractHandler) createExtractionEngine() *extraction.Engine {
	extractionConfig := extraction.Config{
		Extensions:  h.config.Extensions,
		Filter:      h.config.Filter,
		StartDate:   h.config.StartDate,
		EndDate:     h.config.EndDate,
		Output:      h.config.Output,
		Concurrency: h.config.Concurrency,
		MinMatches:  h.config.MinMatches,
		Verbose:     h.config.Verbose,
	}

	return extraction.NewEngine(extractionConfig)
}

// extractFromPaths extracts tracebacks from all must-gather paths.
func (h *ExtractHandler) extractFromPaths(
	engine *extraction.Engine,
	mustGatherPaths []string,
) ([]extraction.TracebackSummary, error) {
	ctx := context.Background()

	var allSummaries []extraction.TracebackSummary

	for i, mgPath := range mustGatherPaths {
		if len(mustGatherPaths) > 1 {
			fmt.Printf("  📂 [%d/%d] Extracting from: %s\n", i+1, len(mustGatherPaths), mgPath)
		}

		summaries, err := engine.Extract(ctx, mgPath)
		if err != nil {
			return nil, fmt.Errorf("failed to extract tracebacks from %s: %w", mgPath, err)
		}

		allSummaries = append(allSummaries, summaries...)
	}

	return allSummaries, nil
}

// DisplayResults formats and displays the extraction results.
func (h *ExtractHandler) DisplayResults(summaries []extraction.TracebackSummary) error {
	if len(summaries) == 0 {
		fmt.Println("🔍 No tracebacks found.")

		return nil
	}

	// Calculate totals
	totalTracebacks := 0
	for _, summary := range summaries {
		totalTracebacks += summary.Count
	}

	fmt.Println("================================================================================")
	fmt.Println("TRACEBACK SUMMARY")
	fmt.Println("================================================================================")
	fmt.Printf("Found %d total tracebacks (%d unique).\n\n", totalTracebacks, len(summaries))

	// Display each traceback summary
	for i, summary := range summaries {
		if h.config.MinMatches > 0 && summary.Count < h.config.MinMatches {
			continue
		}

		fmt.Printf("[%d occurrences] %s\n", summary.Count, summary.FirstLine)
		fmt.Printf("  (Note: This exception appeared with %d different stack traces)\n\n", len(summary.Variants))

		// Show variant details like the original version
		for j, variant := range summary.Variants {
			fmt.Printf("  Variant %d (occurred %d times in files: %s)\n",
				j+1, variant.Count, h.FormatFileCounts(variant.FileCounts))
			fmt.Printf("  --------------------\n")
			fmt.Println(variant.Content)
			fmt.Printf("  --------------------\n")
		}

		// Add spacing between entries
		if i < len(summaries)-1 {
			fmt.Println()
		}
	}

	return nil
}

// WriteResultsToFile writes the extraction results to a file.
func (h *ExtractHandler) WriteResultsToFile(summaries []extraction.TracebackSummary) error {
	file, err := os.Create(h.config.Output)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	// Calculate totals
	totalTracebacks := 0
	for _, summary := range summaries {
		totalTracebacks += summary.Count
	}

	// Write header
	fmt.Fprintf(file, "TRACEBACK SUMMARY\n")
	fmt.Fprintf(file, "================================================================================\n")
	fmt.Fprintf(file, "Found %d total tracebacks (%d unique).\n\n", totalTracebacks, len(summaries))

	// Write each traceback summary
	for i, summary := range summaries {
		if h.config.MinMatches > 0 && summary.Count < h.config.MinMatches {
			continue
		}

		fmt.Fprintf(file, "[%d occurrences] %s\n", summary.Count, summary.FirstLine)
		fmt.Fprintf(file, "  (Note: This exception appeared with %d different stack traces)\n\n", len(summary.Variants))

		// Write variant details like the original version
		for j, variant := range summary.Variants {
			fmt.Fprintf(file, "  Variant %d (occurred %d times in files: %s)\n",
				j+1, variant.Count, h.FormatFileCounts(variant.FileCounts))
			fmt.Fprintf(file, "  --------------------\n")
			fmt.Fprintf(file, "%s\n", variant.Content)
			fmt.Fprintf(file, "  --------------------\n")
		}

		// Add spacing between entries
		if i < len(summaries)-1 {
			fmt.Fprintf(file, "\n")
		}
	}

	fmt.Printf("✅ Results written to: %s\n", h.config.Output)

	return nil
}

// FormatFileCounts formats file counts for display.
func (h *ExtractHandler) FormatFileCounts(fileCounts map[string]int) string {
	if len(fileCounts) == 0 {
		return ""
	}

	// Sort files: first by count (ascending), then by name (alphabetical)
	type fileCount struct {
		file  string
		count int
	}

	files := make([]fileCount, 0, len(fileCounts))
	for file, count := range fileCounts {
		files = append(files, fileCount{file: file, count: count})
	}

	// Sort by count (ascending), then by filename
	sort.Slice(files, func(i, j int) bool {
		if files[i].count != files[j].count {
			return files[i].count < files[j].count
		}

		return files[i].file < files[j].file
	})

	var parts []string

	for i, fc := range files {
		if i < maxDisplayFiles { // Limit display to first 5 files
			if fc.count == 1 {
				parts = append(parts, fc.file)
			} else {
				parts = append(parts, fmt.Sprintf("%s (%d times)", fc.file, fc.count))
			}
		}
	}

	if len(parts) == 0 {
		return ""
	}

	result := parts[0]

	const maxDisplayFiles = 5
	if len(fileCounts) > 1 {
		if len(fileCounts) > maxDisplayFiles {
			result += fmt.Sprintf(" and %d other files", len(fileCounts)-1)
		} else {
			for i := 1; i < len(parts); i++ {
				result += ", " + parts[i]
			}
		}
	}

	return result
}
