// Package extraction provides Python traceback extraction functionality.
// This package contains the core extraction algorithms separated from command logic.
package extraction

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"aap-insight/pkg/utils"
)

const (
	// Channel buffer sizes and constants.
	fileChannelBufferSize = 100 // Buffer size for file channel
	hoursInDay            = 24  // Hours in a day
)

// TracebackData represents extracted traceback information.
type TracebackData struct {
	Content    string
	Canonical  string
	FirstLine  string
	Count      int
	FilePaths  []string
	FileCounts map[string]int
	FirstSeen  time.Time
	LastSeen   time.Time
}

// TracebackSummary represents a summarized traceback with statistics.
type TracebackSummary struct {
	Content       string
	CanonicalForm string
	FirstLine     string
	Count         int
	Files         string
	Variants      []TracebackVariant
}

// TracebackVariant represents a variant of a traceback.
type TracebackVariant struct {
	Content    string
	Count      int
	FileCounts map[string]int
}

const (
	// defaultResultsChannelMultiplier is used to size the results channel.
	defaultResultsChannelMultiplier = 2
)

// Config holds configuration for the extraction engine.
type Config struct {
	Extensions  []string
	Filter      []string
	StartDate   string
	EndDate     string
	Output      string
	Concurrency int
	MinMatches  int
	Verbose     bool
}

// Engine represents the core extraction engine.
type Engine struct {
	config      Config
	filterCache *FilterCache
	regexCache  *RegexCache
}

// FilterCache provides cached filtering for performance.
type FilterCache struct {
	lowerFilters []string
	mu           sync.RWMutex
}

// RegexCache holds compiled regex patterns for performance.
type RegexCache struct {
	tracebackRegex  *regexp.Regexp
	dateRegex       *regexp.Regexp
	timestampRegex  *regexp.Regexp
	linePrefixRegex *regexp.Regexp
	once            sync.Once
}

// Memory pools removed - not currently used

// NewEngine creates a new extraction engine with the given configuration.
func NewEngine(config Config) *Engine {
	engine := &Engine{
		config:      config,
		filterCache: &FilterCache{},
		regexCache:  &RegexCache{},
	}

	// Initialize regex patterns
	engine.regexCache.initPatterns()

	// Update filter cache
	engine.filterCache.updateFilters(config.Filter)

	return engine
}

// Extract performs traceback extraction based on the provided configuration.
func (e *Engine) Extract(ctx context.Context, targetDir string) ([]TracebackSummary, error) {
	startDate, endDate := e.parseDateFilters()
	results := make(chan TracebackData, e.config.Concurrency*defaultResultsChannelMultiplier)

	spinner := e.startProgressReporting()
	files := e.findLogFiles(ctx, targetDir)
	e.processFilesConcurrently(ctx, files, e.config.Filter, startDate, endDate, results)
	tracebackMap := e.aggregateResults(results)
	e.stopProgressReporting(spinner)

	return e.createSortedSummaries(tracebackMap), nil
}

// parseDateFilters parses the start and end date configuration.
func (e *Engine) parseDateFilters() (time.Time, time.Time) {
	var startDate, endDate time.Time

	if e.config.StartDate != "" {
		if parsed, err := time.Parse("2006-01-02", e.config.StartDate); err == nil {
			startDate = parsed
		}
	}

	if e.config.EndDate != "" {
		if parsed, err := time.Parse("2006-01-02", e.config.EndDate); err == nil {
			endDate = parsed
		}
	}

	return startDate, endDate
}

// startProgressReporting starts the progress spinner if not in verbose mode.
func (e *Engine) startProgressReporting() *utils.Spinner {
	if !e.config.Verbose {
		spinner := utils.NewSpinner()
		spinner.Start("Extracting tracebacks...")

		return spinner
	}

	return nil
}

// stopProgressReporting stops the progress spinner.
func (e *Engine) stopProgressReporting(spinner *utils.Spinner) {
	if spinner != nil {
		spinner.Stop()
	}
}

// processFilesConcurrently processes files using worker goroutines.
func (e *Engine) processFilesConcurrently(ctx context.Context, files <-chan string, filter []string,
	startDate, endDate time.Time, results chan TracebackData,
) {
	var wg sync.WaitGroup

	for i := 0; i < e.config.Concurrency; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			e.processWorker(ctx, files, filter, startDate, endDate, results)
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()
}

// aggregateResults aggregates and deduplicates traceback data.
func (e *Engine) aggregateResults(results chan TracebackData) map[string]*TracebackData {
	tracebackMap := make(map[string]*TracebackData)

	for data := range results {
		canonical := e.getCanonicalTraceback(data.Content)
		if existing, found := tracebackMap[canonical]; found {
			e.mergeTracebackData(existing, &data)
		} else {
			tracebackMap[canonical] = &data
		}
	}

	return tracebackMap
}

// mergeTracebackData merges two traceback data instances.
func (e *Engine) mergeTracebackData(existing, incoming *TracebackData) {
	existing.Count += incoming.Count
	existing.FilePaths = append(existing.FilePaths, incoming.FilePaths...)

	for file, count := range incoming.FileCounts {
		existing.FileCounts[file] += count
	}

	if incoming.FirstSeen.Before(existing.FirstSeen) && !incoming.FirstSeen.IsZero() {
		existing.FirstSeen = incoming.FirstSeen
	}

	if incoming.LastSeen.After(existing.LastSeen) && !incoming.LastSeen.IsZero() {
		existing.LastSeen = incoming.LastSeen
	}
}

// initPatterns initializes compiled regex patterns.
func (rc *RegexCache) initPatterns() {
	rc.once.Do(func() {
		rc.tracebackRegex = regexp.MustCompile(`(?m)(^.*?Traceback \(most recent call last\):.*?\n` +
			`(?:^.*?\s\s+.*\n?)+^.*?[a-zA-Z_]\w*:.*)`)
		rc.dateRegex = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})`)
		rc.timestampRegex = regexp.MustCompile(`^.*?\s+Traceback \(most recent call last\):`)
		rc.linePrefixRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z? `)
	})
}

// updateFilters updates the cached lowercase filter strings.
func (fc *FilterCache) updateFilters(filters []string) {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	fc.lowerFilters = make([]string, len(filters))
	for i, filter := range filters {
		fc.lowerFilters[i] = strings.ToLower(filter)
	}
}

// containsAnyFilterFast performs fast case-insensitive filtering
// Returns true if the string should be filtered out (excluded).
func (fc *FilterCache) containsAnyFilterFast(s string) bool {
	if len(fc.lowerFilters) == 0 {
		return false // No filters means don't filter anything out
	}

	fc.mu.RLock()
	defer fc.mu.RUnlock()

	sLower := strings.ToLower(s)
	for _, filter := range fc.lowerFilters {
		if strings.Contains(sLower, filter) {
			return true // Found a filter match, so exclude this
		}
	}

	return false // No filter matches, so include this
}

// findLogFiles finds all log files in the target directory.
func (e *Engine) findLogFiles(ctx context.Context, targetDir string) <-chan string {
	files := make(chan string, fileChannelBufferSize)

	go func() {
		defer close(files)

		regex, err := e.compileFilePattern()
		if err != nil {
			return
		}

		e.walkDirectoryForFiles(ctx, targetDir, regex, files)
	}()

	return files
}

// compileFilePattern compiles regex pattern from configured file extensions.
func (e *Engine) compileFilePattern() (*regexp.Regexp, error) {
	escapedExts := make([]string, len(e.config.Extensions))
	for i, ext := range e.config.Extensions {
		escapedExts[i] = strings.ReplaceAll(ext, ".", "\\.")
	}

	filePattern := fmt.Sprintf("(?i)(%s)$", strings.Join(escapedExts, "|"))
	regex, err := regexp.Compile(filePattern)
	if err != nil {
		if e.config.Verbose {
			fmt.Printf("Error compiling file pattern: %v\n", err)
		}

		return nil, err
	}

	return regex, nil
}

// walkDirectoryForFiles walks directory and sends matching files to channel.
func (e *Engine) walkDirectoryForFiles(
	ctx context.Context, targetDir string, regex *regexp.Regexp, files chan<- string,
) {
	err := filepath.WalkDir(targetDir, func(path string, d fs.DirEntry, err error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err != nil {
			return e.handleWalkError(path, err)
		}

		if !d.IsDir() && regex.MatchString(d.Name()) {
			select {
			case files <- path:
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		return nil
	})

	if err != nil && e.config.Verbose {
		fmt.Printf("Error walking directory: %v\n", err)
	}
}

// handleWalkError handles errors encountered during directory walking.
func (e *Engine) handleWalkError(path string, err error) error {
	if os.IsPermission(err) {
		if e.config.Verbose {
			fmt.Printf("Warning: Permission denied accessing %s, skipping\n", path)
		}

		return filepath.SkipDir
	}

	if e.config.Verbose {
		fmt.Printf("Warning: Error accessing path %s: %v, skipping\n", path, err)
	}

	return nil
}

// processWorker processes files assigned to this worker.
func (e *Engine) processWorker(ctx context.Context, files <-chan string, filterKeywords []string,
	startDate, endDate time.Time, results chan<- TracebackData,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case filePath, ok := <-files:
			if !ok {
				return
			}

			e.processFileForTracebacks(ctx, filePath, filterKeywords, startDate, endDate, results)
		}
	}
}

// processFileForTracebacks processes a single file for tracebacks.
func (e *Engine) processFileForTracebacks(ctx context.Context, filePath string, _ []string,
	startDate, endDate time.Time, results chan<- TracebackData,
) {
	e.regexCache.initPatterns()

	if e.shouldCancelProcessing(ctx) {
		return
	}

	fileContent, err := e.readFileContent(filePath)
	if err != nil {
		return
	}

	if !e.hasTracebackIndicators(fileContent) {
		return
	}

	matches := e.regexCache.tracebackRegex.FindAllString(fileContent, -1)
	if len(matches) == 0 {
		return
	}

	e.processTracebackMatches(ctx, matches, filePath, startDate, endDate, results)
}

// shouldCancelProcessing checks if processing should be canceled.
func (e *Engine) shouldCancelProcessing(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}

// readFileContent reads and returns file content.
func (e *Engine) readFileContent(filePath string) (string, error) {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		if e.config.Verbose {
			fmt.Printf("Error reading file %s: %v\n", filePath, err)
		}

		return "", err
	}

	return string(fileData), nil
}

// hasTracebackIndicators checks if file contains traceback indicators.
func (e *Engine) hasTracebackIndicators(fileContent string) bool {
	return strings.Contains(fileContent, "Traceback") ||
		strings.Contains(fileContent, "Exception") ||
		strings.Contains(fileContent, "Error:")
}

// processTracebackMatches processes all traceback matches from a file.
func (e *Engine) processTracebackMatches(ctx context.Context, matches []string, filePath string,
	startDate, endDate time.Time, results chan<- TracebackData,
) {
	for _, tb := range matches {
		if e.shouldCancelProcessing(ctx) {
			return
		}

		if e.filterCache.containsAnyFilterFast(tb) {
			continue
		}

		if !e.passesDateFilter(tb, startDate, endDate) {
			continue
		}

		e.sendTracebackData(ctx, tb, filePath, results)
	}
}

// passesDateFilter checks if traceback passes date filtering.
func (e *Engine) passesDateFilter(tb string, startDate, endDate time.Time) bool {
	if startDate.IsZero() && endDate.IsZero() {
		return true
	}

	timestampMatch := e.regexCache.timestampRegex.FindString(tb)
	if timestampMatch == "" {
		return false
	}

	timestamp, _ := utils.ParseTimestampFromLogLine(timestampMatch)
	if timestamp.IsZero() {
		return false
	}

	if !startDate.IsZero() && timestamp.Before(startDate) {
		return false
	}

	if !endDate.IsZero() && timestamp.After(endDate.Add(hoursInDay*time.Hour)) {
		return false
	}

	return true
}

// sendTracebackData creates and sends traceback data to results channel.
func (e *Engine) sendTracebackData(ctx context.Context, tb, filePath string, results chan<- TracebackData) {
	canonical := e.getCanonicalTraceback(tb)
	firstLine := e.getFirstLineOfTraceback(tb)

	select {
	case <-ctx.Done():
		return
	case results <- TracebackData{
		Content:    tb,
		Canonical:  canonical,
		FirstLine:  firstLine,
		Count:      1,
		FilePaths:  []string{filePath},
		FileCounts: map[string]int{filePath: 1},
		FirstSeen:  time.Now(),
		LastSeen:   time.Now(),
	}:
	}
}

// getCanonicalTraceback converts a traceback to its canonical form for deduplication.
func (e *Engine) getCanonicalTraceback(traceback string) string {
	// Remove timestamps and normalize whitespace
	lines := strings.Split(traceback, "\n")

	var canonical []string

	for _, line := range lines {
		// Remove timestamp prefixes
		cleaned := e.regexCache.linePrefixRegex.ReplaceAllString(line, "")
		cleaned = strings.TrimSpace(cleaned)

		if cleaned != "" {
			canonical = append(canonical, cleaned)
		}
	}

	return strings.Join(canonical, "\n")
}

// getFirstLineOfTraceback extracts the first meaningful line of a traceback.
func (e *Engine) getFirstLineOfTraceback(canonicalContent string) string {
	lines := strings.Split(canonicalContent, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "Traceback") && strings.Contains(line, ":") {
			return line
		}
	}
	// Fallback to first non-empty, non-Traceback line
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "Traceback") {
			return line
		}
	}

	return "Traceback (most recent call last):"
}

// getFileOccurrencesString creates a formatted string of file occurrences.
func (e *Engine) getFileOccurrencesString(fileCounts map[string]int) string {
	if len(fileCounts) == 0 {
		return ""
	}

	// Sort files by count (descending) then by name
	type fileCount struct {
		file  string
		count int
	}

	files := make([]fileCount, 0, len(fileCounts))
	for file, count := range fileCounts {
		files = append(files, fileCount{file: file, count: count})
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].count != files[j].count {
			return files[i].count > files[j].count
		}

		return files[i].file < files[j].file
	})

	parts := make([]string, 0, len(files))
	for _, fc := range files {
		parts = append(parts, fmt.Sprintf("%s (%d times)", fc.file, fc.count))
	}

	return strings.Join(parts, ", ")
}

// createSortedSummaries converts traceback map to sorted summaries.
func (e *Engine) createSortedSummaries(tracebackMap map[string]*TracebackData) []TracebackSummary {
	summaries := make([]TracebackSummary, 0, len(tracebackMap))

	for canonical, data := range tracebackMap {
		if e.config.MinMatches > 0 && data.Count < e.config.MinMatches {
			continue
		}

		// Create variant for this traceback
		variant := TracebackVariant{
			Content:    data.Content,
			Count:      data.Count,
			FileCounts: data.FileCounts,
		}

		summary := TracebackSummary{
			Content:       data.Content,
			CanonicalForm: canonical,
			FirstLine:     e.getFirstLineOfTraceback(canonical),
			Count:         data.Count,
			Files:         e.getFileOccurrencesString(data.FileCounts),
			Variants:      []TracebackVariant{variant},
		}

		summaries = append(summaries, summary)
	}

	// Sort by count (descending)
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Count > summaries[j].Count
	})

	return summaries
}
