// Package grouping provides log grouping functionality.
// This package contains the core grouping algorithms separated from command logic.
package grouping

import (
	"bufio"
	"context"
	"fmt"
	"io/fs"
	"log"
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
	// MinJobIDMatches defines the minimum number of regex matches needed for job ID extraction.
	MinJobIDMatches = 2
)

// Global constants for performance optimization.
const (
	defaultBufferSize     = 64 * 1024        // 64KB default buffer size
	maxBufferSize         = 10 * 1024 * 1024 // 10MB maximum buffer size
	cancelCheckFreq       = 1000             // Check for cancellation every N lines
	defaultFileChannelCap = 100              // Channel capacity for file discovery
)

// Memory pools for performance optimization.
var (
	bufferPool = sync.Pool{
		New: func() interface{} {
			return make([]byte, defaultBufferSize)
		},
	}
)

// LogEntry represents a single log entry with metadata.
type LogEntry struct {
	Content   string
	Timestamp time.Time
	FilePath  string
}

// GroupResult represents the result of grouping operations.
type GroupResult struct {
	GroupID   string
	Logs      []LogEntry
	FirstTime time.Time
	LastTime  time.Time
	Count     int
}

// Config holds configuration for the grouping engine.
type Config struct {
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

// Engine represents the core grouping engine.
type Engine struct {
	config      Config
	filterCache *FilterCache
}

// FilterCache provides cached filtering for performance.
type FilterCache struct {
	LowerExcludeStrings []string
	LowerIncludeStrings []string
	mu                  sync.RWMutex
}

// NewEngine creates a new grouping engine with the given configuration.
func NewEngine(config Config) *Engine {
	engine := &Engine{
		config:      config,
		filterCache: &FilterCache{},
	}

	// Build include strings from job ID and existing include strings
	includeStrings := append([]string{}, config.IncludeStrings...)

	if config.JobID != "" {
		// Split comma-separated job IDs and add patterns for each
		jobIDs := strings.Split(config.JobID, ",")
		for _, jobID := range jobIDs {
			jobID = strings.TrimSpace(jobID)
			if jobID != "" {
				if config.IncludeAll {
					includeStrings = append(includeStrings, "job-"+jobID)
				} else {
					includeStrings = append(includeStrings, "automation-job-"+jobID)
				}
			}
		}
	}

	// Update filter cache
	engine.filterCache.UpdateFilters(config.ExcludeStrings, includeStrings)

	return engine
}

// GetConfig returns the engine's configuration (for testing).
func (e *Engine) GetConfig() Config {
	return e.config
}

// GetFilterCache returns the engine's filter cache (for testing).
func (e *Engine) GetFilterCache() *FilterCache {
	return e.filterCache
}

// GetIncludeStrings returns a copy of the cached include strings (for testing).
func (fc *FilterCache) GetIncludeStrings() []string {
	fc.mu.RLock()
	defer fc.mu.RUnlock()
	result := make([]string, len(fc.LowerIncludeStrings))
	copy(result, fc.LowerIncludeStrings)

	return result
}

// GetExcludeStrings returns a copy of the cached exclude strings (for testing).
func (fc *FilterCache) GetExcludeStrings() []string {
	fc.mu.RLock()
	defer fc.mu.RUnlock()
	result := make([]string, len(fc.LowerExcludeStrings))
	copy(result, fc.LowerExcludeStrings)

	return result
}

// Group performs log grouping based on the provided configuration.
func (e *Engine) Group(ctx context.Context, targetDir string) ([]GroupResult, error) {
	results := make(chan map[string][]LogEntry, e.config.Concurrency)
	filterDate := e.parseFilterDate()
	groupPattern := e.determineGroupPattern()
	jobIDRegex := e.BuildJobIDRegex(groupPattern)

	files := e.findLogFiles(ctx, targetDir)
	e.startWorkers(ctx, files, jobIDRegex, groupPattern, filterDate, results)
	allGroups := e.aggregateGroupResults(results)

	return e.ConvertToSortedResults(allGroups), nil
}

// parseFilterDate parses the filter date from configuration.
func (e *Engine) parseFilterDate() time.Time {
	var filterDate time.Time

	if e.config.FilterDate != "" {
		if parsed, err := time.Parse("2006-01-02", e.config.FilterDate); err == nil {
			filterDate = parsed
		}
	}

	return filterDate
}

// determineGroupPattern determines the grouping pattern based on configuration.
func (e *Engine) determineGroupPattern() string {
	if e.config.IncludeAll {
		return "job"
	}

	return "automation-job"
}

// startWorkers starts worker goroutines for concurrent processing.
func (e *Engine) startWorkers(
	ctx context.Context,
	files <-chan string,
	jobIDRegex *regexp.Regexp,
	groupPattern string,
	filterDate time.Time,
	results chan map[string][]LogEntry,
) {
	var wg sync.WaitGroup

	for i := 0; i < e.config.Concurrency; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()
			e.processWorker(ctx, files, workerID, jobIDRegex, groupPattern, filterDate, results)
		}(i)
	}

	go func() {
		wg.Wait()
		close(results)
	}()
}

// aggregateGroupResults aggregates results from all workers.
func (e *Engine) aggregateGroupResults(results chan map[string][]LogEntry) map[string][]LogEntry {
	allGroups := make(map[string][]LogEntry)

	for groupResult := range results {
		for groupID, logs := range groupResult {
			allGroups[groupID] = append(allGroups[groupID], logs...)
		}
	}

	return allGroups
}

// UpdateFilters updates the cached lowercase filter strings.
func (fc *FilterCache) UpdateFilters(excludeStrings, includeStrings []string) {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	fc.LowerExcludeStrings = make([]string, len(excludeStrings))
	for i, str := range excludeStrings {
		fc.LowerExcludeStrings[i] = strings.ToLower(str)
	}

	fc.LowerIncludeStrings = make([]string, len(includeStrings))
	for i, str := range includeStrings {
		fc.LowerIncludeStrings[i] = strings.ToLower(str)
	}
}

// ContainsAnyExcludeFast performs fast case-insensitive exclude filtering.
func (fc *FilterCache) ContainsAnyExcludeFast(line string) bool {
	if len(fc.LowerExcludeStrings) == 0 {
		return false
	}

	fc.mu.RLock()
	defer fc.mu.RUnlock()

	lineLower := strings.ToLower(line)
	for _, excludeStr := range fc.LowerExcludeStrings {
		if strings.Contains(lineLower, excludeStr) {
			return true
		}
	}

	return false
}

// ContainsAnyIncludeFast performs fast case-insensitive include filtering.
func (fc *FilterCache) ContainsAnyIncludeFast(line string) bool {
	if len(fc.LowerIncludeStrings) == 0 {
		return true // No include filters means include everything
	}

	fc.mu.RLock()
	defer fc.mu.RUnlock()

	lineLower := strings.ToLower(line)
	for _, includeStr := range fc.LowerIncludeStrings {
		if strings.Contains(lineLower, includeStr) {
			return true
		}
	}

	return false
}

// BuildJobIDRegex creates a regex for extracting job IDs.
func (e *Engine) BuildJobIDRegex(groupPattern string) *regexp.Regexp {
	pattern := fmt.Sprintf(`%s-(\w+(?:-\w+)*)`, groupPattern)

	regex, err := regexp.Compile(pattern)
	if err != nil {
		// Fallback to a simpler pattern
		return regexp.MustCompile(`automation-job-(\w+(?:-\w+)*)`)
	}

	return regex
}

// findLogFiles finds all log files in the target directory.
func (e *Engine) findLogFiles(ctx context.Context, targetDir string) <-chan string {
	files := make(chan string, defaultFileChannelCap)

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
func (e *Engine) processWorker(
	ctx context.Context,
	files <-chan string,
	_ int,
	jobIDRegex *regexp.Regexp,
	groupPattern string,
	filterDate time.Time,
	results chan<- map[string][]LogEntry,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case filePath, ok := <-files:
			if !ok {
				return
			}

			// Use optimized processing if we have a single specific job ID
			if e.config.JobID != "" && !strings.Contains(e.config.JobID, ",") {
				e.processFileForGroupsFast(ctx, filePath, e.config.JobID, filterDate, results)
			} else {
				e.processFileForGroups(ctx, filePath, jobIDRegex, groupPattern, filterDate, results)
			}
		}
	}
}

// processFileForGroups processes a file for general grouping.
func (e *Engine) processFileForGroups(
	ctx context.Context,
	filePath string,
	jobIDRegex *regexp.Regexp,
	groupPattern string,
	filterDate time.Time,
	results chan<- map[string][]LogEntry,
) {
	file, err := os.Open(filePath)
	if err != nil {
		if !strings.Contains(err.Error(), "permission denied") {
			log.Printf("Warning: Error opening file %s: %v", filePath, err)
		}

		return
	}
	defer file.Close()

	buf := e.getBufferFromPool()
	defer bufferPool.Put(&buf)

	groups := e.scanFileForGroups(ctx, file, buf, filePath, jobIDRegex, groupPattern, filterDate)
	e.sendGroupResults(ctx, groups, results)
}

// getBufferFromPool gets a buffer from the memory pool.
func (e *Engine) getBufferFromPool() []byte {
	buf, ok := bufferPool.Get().([]byte)
	if !ok {
		buf = make([]byte, defaultBufferSize)
	}

	return buf
}

// scanFileForGroups scans a file and groups log entries.
func (e *Engine) scanFileForGroups(
	ctx context.Context,
	file *os.File,
	buf []byte,
	filePath string,
	jobIDRegex *regexp.Regexp,
	groupPattern string,
	filterDate time.Time,
) map[string][]LogEntry {
	groups := make(map[string][]LogEntry)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(buf, maxBufferSize)

	lineNumber := 0
	for scanner.Scan() {
		if lineNumber%cancelCheckFreq == 0 {
			select {
			case <-ctx.Done():
				return groups
			default:
			}
		}

		lineNumber++
		line := scanner.Text()

		if !e.passesLineFilters(line) {
			continue
		}

		entry := e.processLogLine(line, filePath, jobIDRegex, groupPattern, filterDate)
		if entry.JobID != "" {
			groups[entry.JobID] = append(groups[entry.JobID], entry.LogEntry)
		}
	}

	e.handleScanErrors(scanner, filePath)

	return groups
}

// passesLineFilters checks if a line passes include/exclude filters.
func (e *Engine) passesLineFilters(line string) bool {
	return !e.filterCache.ContainsAnyExcludeFast(line) &&
		e.filterCache.ContainsAnyIncludeFast(line)
}

// ExtractBaseJobID extracts the base job ID from a captured job string.
// For example: "53784172-9gs7g" -> "53784172", "53784172" -> "53784172".
func (e *Engine) ExtractBaseJobID(capturedJobID string) string {
	// Split on hyphen and take the first part (should be the numeric job ID)
	parts := strings.Split(capturedJobID, "-")
	if len(parts) > 0 {
		return parts[0]
	}

	return capturedJobID
}

// IsRequestedJobID checks if a captured job ID matches one of the requested job IDs.
func (e *Engine) IsRequestedJobID(capturedJobID, _ string) bool {
	if e.config.JobID == "" {
		return true // No specific job IDs requested, include all
	}

	// Split the requested job IDs
	requestedIDs := strings.Split(e.config.JobID, ",")
	for _, requestedID := range requestedIDs {
		requestedID = strings.TrimSpace(requestedID)

		// Check for exact match
		if requestedID == capturedJobID {
			return true
		}

		// Check if captured job ID starts with requested base job ID followed by hyphen
		// This matches variations like: requested "12345" matches captured "12345-abc123"
		if strings.HasPrefix(capturedJobID, requestedID+"-") {
			return true
		}
	}

	return false
}

// ProcessedLogEntry represents a processed log line with job ID.
type ProcessedLogEntry struct {
	JobID    string
	LogEntry LogEntry
}

// processLogLine processes a single log line and extracts job information.
func (e *Engine) processLogLine(
	line, filePath string,
	jobIDRegex *regexp.Regexp,
	groupPattern string,
	filterDate time.Time,
) ProcessedLogEntry {
	matches := jobIDRegex.FindStringSubmatch(line)

	if len(matches) < MinJobIDMatches {
		return ProcessedLogEntry{}
	}

	// When specific job IDs are requested via -j flag, validate and group by base job ID
	var jobIDToUse string

	if e.config.JobID != "" {
		// Additional check: ensure this job ID was actually requested
		if !e.IsRequestedJobID(matches[1], groupPattern) {
			return ProcessedLogEntry{}
		}

		// Use base job ID for grouping even when specific job IDs are requested
		// This ensures related job variations are grouped together
		jobIDToUse = e.ExtractBaseJobID(matches[1])
	} else {
		// Extract base job ID (numeric part only) to group related jobs together for general grouping
		jobIDToUse = e.ExtractBaseJobID(matches[1])
	}

	jobID := fmt.Sprintf("%s-%s", groupPattern, jobIDToUse)
	timestamp, _ := utils.ParseTimestampFromLogLine(line)

	if !filterDate.IsZero() && !timestamp.IsZero() {
		if !e.IsSameDay(timestamp, filterDate) {
			return ProcessedLogEntry{}
		}
	}

	return ProcessedLogEntry{
		JobID: jobID,
		LogEntry: LogEntry{
			Content:   line,
			Timestamp: timestamp,
			FilePath:  filePath,
		},
	}
}

// handleScanErrors handles scanner errors appropriately.
func (e *Engine) handleScanErrors(scanner *bufio.Scanner, filePath string) {
	if scanErr := scanner.Err(); scanErr != nil {
		if !strings.Contains(scanErr.Error(), "token too long") {
			log.Printf("Warning: Error reading file %s: %v", filePath, scanErr)
		}
	}
}

// sendGroupResults sends group results to the results channel.
func (e *Engine) sendGroupResults(
	ctx context.Context,
	groups map[string][]LogEntry,
	results chan<- map[string][]LogEntry,
) {
	if len(groups) > 0 {
		select {
		case <-ctx.Done():
		case results <- groups:
		}
	}
}

// processFileForGroupsFast processes a file for a specific job ID (optimized).
func (e *Engine) processFileForGroupsFast(
	ctx context.Context,
	filePath, jobID string,
	filterDate time.Time,
	results chan<- map[string][]LogEntry,
) {
	file, err := os.Open(filePath)
	if err != nil {
		if !strings.Contains(err.Error(), "permission denied") {
			log.Printf("Warning: Error opening file %s: %v", filePath, err)
		}

		return
	}
	defer file.Close()

	buf := e.getBufferFromPool()
	defer bufferPool.Put(&buf)

	searchPattern := e.buildSearchPattern(jobID)
	logs := e.scanFileForJobLogs(ctx, file, buf, filePath, searchPattern, filterDate)
	e.sendJobResults(ctx, logs, searchPattern, results)
}

// buildSearchPattern builds the search pattern for a specific job ID.
func (e *Engine) buildSearchPattern(jobID string) string {
	if e.config.IncludeAll {
		return "job-" + jobID
	}

	return "automation-job-" + jobID
}

// scanFileForJobLogs scans a file for logs matching a specific job pattern.
func (e *Engine) scanFileForJobLogs(
	ctx context.Context,
	file *os.File,
	buf []byte,
	filePath, searchPattern string,
	filterDate time.Time,
) []LogEntry {
	var logs []LogEntry

	scanner := bufio.NewScanner(file)
	scanner.Buffer(buf, maxBufferSize)

	lineNumber := 0
	for scanner.Scan() {
		if lineNumber%cancelCheckFreq == 0 {
			select {
			case <-ctx.Done():
				return logs
			default:
			}
		}

		lineNumber++
		line := scanner.Text()

		if e.shouldProcessJobLine(line, searchPattern, filterDate) {
			timestamp, _ := utils.ParseTimestampFromLogLine(line)
			logs = append(logs, LogEntry{
				Content:   line,
				Timestamp: timestamp,
				FilePath:  filePath,
			})
		}
	}

	e.handleScanErrors(scanner, filePath)

	return logs
}

// shouldProcessJobLine determines if a line should be processed for job matching.
func (e *Engine) shouldProcessJobLine(line, searchPattern string, filterDate time.Time) bool {
	// For fast path, we want to match both exact pattern and variations (e.g., job-12345 and job-12345-9gs7g)
	if !e.matchesJobPattern(line, searchPattern) {
		return false
	}

	if !e.passesLineFilters(line) {
		return false
	}

	if !filterDate.IsZero() {
		timestamp, _ := utils.ParseTimestampFromLogLine(line)
		if !timestamp.IsZero() && !e.IsSameDay(timestamp, filterDate) {
			return false
		}
	}

	return true
}

// matchesJobPattern checks if a line matches the job pattern or its variations.
func (e *Engine) matchesJobPattern(line, searchPattern string) bool {
	// Check for exact match first
	if strings.Contains(line, searchPattern) {
		return true
	}

	// Check for pattern variations (e.g., job-12345-suffix)
	// This handles cases like job-53784172-9gs7g matching job-53784172
	if strings.Contains(line, searchPattern+"-") {
		return true
	}

	return false
}

// sendJobResults sends job results to the results channel.
func (e *Engine) sendJobResults(
	ctx context.Context,
	logs []LogEntry,
	searchPattern string,
	results chan<- map[string][]LogEntry,
) {
	if len(logs) > 0 {
		groups := map[string][]LogEntry{searchPattern: logs}
		select {
		case <-ctx.Done():
		case results <- groups:
		}
	}
}

// ConvertToSortedResults converts grouped logs to sorted results.
func (e *Engine) ConvertToSortedResults(allGroups map[string][]LogEntry) []GroupResult {
	results := make([]GroupResult, 0, len(allGroups))

	for groupID, logs := range allGroups {
		if len(logs) < e.config.MinLines {
			continue
		}

		// Sort logs by timestamp
		sort.Slice(logs, func(i, j int) bool {
			return logs[i].Timestamp.Before(logs[j].Timestamp)
		})

		// Create result
		result := GroupResult{
			GroupID: groupID,
			Logs:    logs,
			Count:   len(logs),
		}

		// Set time range
		if len(logs) > 0 {
			result.FirstTime = logs[0].Timestamp
			result.LastTime = logs[len(logs)-1].Timestamp
		}

		results = append(results, result)
	}

	// Sort results by first timestamp
	sort.Slice(results, func(i, j int) bool {
		return results[i].FirstTime.Before(results[j].FirstTime)
	})

	return results
}

// IsSameDay checks if two times are on the same day.
func (e *Engine) IsSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()

	return y1 == y2 && m1 == m2 && d1 == d2
}
