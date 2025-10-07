// Package analysis provides core log analysis functionality.
// This package contains the main analysis engine separated from command logic.
package analysis

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"aap-insight/pkg/rules"
	"aap-insight/pkg/utils"
)

// Memory pools for performance optimization.
var (
	bufferPool = sync.Pool{
		New: func() interface{} {
			buf := make([]byte, defaultBufferSize)

			return &buf
		},
	}
)

// Global constants for the analysis engine.
const (
	bufferMultiplier    = 20               // Buffer size multiplier for rules
	minBufferSize       = 100              // Minimum buffer size for results channel
	defaultBufferSize   = 64 * 1024        // 64KB default buffer size
	maxBufferSize       = 10 * 1024 * 1024 // 10MB maximum buffer size to handle extremely long log lines
	maxLogSnippetLength = 500              // Maximum length for log snippets before truncation
	fileTasksBufferSize = 1000             // Buffer size for file tasks channel
	bytesPerKilobyte    = 1024             // Bytes per kilobyte for size calculations
	bytesPerMegabyte    = 1024 * 1024      // Bytes per megabyte for size calculations
	largeFileThreshold  = 10               // Threshold in megabytes for large file detection
)

// MatchResult represents a single log line match found by a rule.
// It contains all relevant information about where and what was matched.
type MatchResult struct {
	RuleName        string   // Name of the rule that matched
	RuleDescription string   // Description of what the rule detects
	RuleSeverity    string   // Severity level of the match
	RuleTags        []string // Tags associated with the rule
	RuleSolution    string   // Optional solution or root cause explanation
	FilePath        string   // Full path to the file containing the match
	LineNumber      int      // Line number where the match was found
	LogSnippet      string   // The actual log line that matched
}

// FileTask represents a file and the rules that should be applied to it.
type FileTask struct {
	FilePath     string
	Rules        []rules.Rule
	RelativePath string
}

// ProgressInfo tracks analysis progress for reporting.
type ProgressInfo struct {
	FilesProcessed int64
	MatchesFound   int64
	TotalFiles     int64
}

// Config holds configuration for the analysis engine.
type Config struct {
	Verbose    bool
	NumWorkers int
}

// Engine represents the core analysis engine.
type Engine struct {
	config Config
}

const (
	// WorkerMultiplier defines the multiplier for CPU count when calculating workers.
	// For I/O-bound log analysis, we use a higher multiplier than CPU-bound tasks.
	WorkerMultiplier = 6
	// MinWorkers defines the minimum number of workers to use.
	MinWorkers = 16
	// ChannelBufferMultiplier defines the multiplier for channel buffer size.
	ChannelBufferMultiplier = 2
)

// NewEngine creates a new analysis engine with the given configuration.
func NewEngine(config Config) *Engine {
	if config.NumWorkers <= 0 {
		// Match 676340c approach: more conservative but efficient worker count
		config.NumWorkers = runtime.NumCPU() * WorkerMultiplier
		if config.NumWorkers < MinWorkers {
			config.NumWorkers = MinWorkers // Ensure minimum parallelism
		}
	}

	return &Engine{config: config}
}

// GetConfig returns the engine's configuration (for testing).
func (e *Engine) GetConfig() Config {
	return e.config
}

// Analyze performs the log analysis based on the provided rules.
// It returns a channel of MatchResult where found matches are sent.
// The context can be used to cancel the operation.
func (e *Engine) Analyze(ctx context.Context, targetDir string, rulesConfig *rules.Config) chan MatchResult {
	// Use a very large buffer to prevent workers from blocking when sending results
	// We expect potentially thousands of matches across all files
	const resultsBufferSize = 50000
	resultsChan := make(chan MatchResult, resultsBufferSize)

	// Show file scanning progress
	if !e.config.Verbose {
		fmt.Printf("  📁 Scanning files in %s with %d workers...\n", targetDir, e.config.NumWorkers)
	}

	// Start the optimized worker pool analysis
	go func() {
		defer close(resultsChan)
		e.analyzeWithWorkerPool(ctx, targetDir, rulesConfig, resultsChan)
	}()

	return resultsChan
}

// analyzeWithWorkerPool implements the optimized worker pool pattern for file analysis.
func (e *Engine) analyzeWithWorkerPool(
	ctx context.Context,
	targetDir string,
	rulesConfig *rules.Config,
	resultsChan chan<- MatchResult,
) {
	// Create channels for task distribution with larger buffer to avoid blocking
	// Use a much larger buffer to ensure all file tasks can be queued without blocking
	fileTasks := make(chan FileTask, fileTasksBufferSize) // Large buffer to handle many files

	var wg sync.WaitGroup

	// Progress tracking
	var progress ProgressInfo

	// Start worker pool
	for i := 0; i < e.config.NumWorkers; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()
			e.processFileTasksWorker(ctx, fileTasks, resultsChan, &progress, workerID)
		}(i)
	}

	// Collect and distribute file tasks (synchronously to ensure all files are collected)
	e.collectFileTasks(ctx, targetDir, rulesConfig, fileTasks, &progress)
	close(fileTasks) // Close after all files are collected

	// Wait for all workers to complete
	wg.Wait()

	// Clear any remaining progress line for non-verbose mode
	if !e.config.Verbose {
		fmt.Print("\r                                                                      \r")
	}

	filesCollected := atomic.LoadInt64(&progress.TotalFiles)
	filesProcessed := atomic.LoadInt64(&progress.FilesProcessed)
	matchesFound := atomic.LoadInt64(&progress.MatchesFound)

	// Always log completion stats for debugging
	fmt.Printf("  ✅ Analysis complete: %d/%d files processed, %d matches found\n",
		filesProcessed, filesCollected, matchesFound)

	// Warn if not all files were processed (potential bug)
	if filesProcessed < filesCollected {
		fmt.Fprintf(os.Stderr, "⚠️  Warning: Only %d/%d files were processed!\n", filesProcessed, filesCollected)
	}
}

// collectFileTasks walks the directory once and creates tasks for each file with applicable rules.
func (e *Engine) collectFileTasks(
	ctx context.Context,
	targetDir string,
	rulesConfig *rules.Config,
	fileTasks chan<- FileTask,
	progress *ProgressInfo,
) {
	err := filepath.WalkDir(targetDir, func(path string, d fs.DirEntry, err error) error {
		return e.processFileEntry(ctx, targetDir, path, d, err, rulesConfig, fileTasks, progress)
	})

	e.logCollectionResult(err, progress)
}

// processFileEntry processes a single file entry during directory walking.
func (e *Engine) processFileEntry(
	ctx context.Context,
	targetDir string,
	path string,
	d fs.DirEntry,
	err error,
	rulesConfig *rules.Config,
	fileTasks chan<- FileTask,
	progress *ProgressInfo,
) error {
	if err != nil {
		return err
	}

	if d.IsDir() {
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	relPath, err := filepath.Rel(targetDir, path)
	if err != nil {
		return err
	}

	applicableRules := e.collectApplicableRules(path, relPath, rulesConfig)
	if len(applicableRules) == 0 {
		return nil
	}

	return e.queueFileTask(ctx, path, relPath, applicableRules, fileTasks, progress)
}

const (
	// estimatedRulesPerFile is the estimated fraction of rules that apply to each file.
	estimatedRulesPerFile = 4
)

// collectApplicableRules finds all rules that apply to the given file.
// Optimized to cache file pattern matches and avoid redundant regex checks.
func (e *Engine) collectApplicableRules(path, relPath string, rulesConfig *rules.Config) []rules.Rule {
	// Pre-allocate with estimated capacity
	applicableRules := make([]rules.Rule, 0, len(rulesConfig.Rules)/estimatedRulesPerFile)

	baseName := filepath.Base(path)
	dirPath := filepath.Dir(relPath)
	if dirPath == "." {
		dirPath = ""
	}

	// Quick extension check for common patterns (avoids regex in most cases)
	ext := filepath.Ext(baseName)

	for _, rule := range rulesConfig.Rules {
		// Fast path: if no patterns specified, include all files
		if rule.FileRegexp == nil && rule.DirectoryRegexp == nil {
			applicableRules = append(applicableRules, rule)

			continue
		}

		// Check if file matches the rule's file pattern
		if rule.FileRegexp != nil && !e.fileMatchesPattern(rule.Files, baseName, ext, rule.FileRegexp) {
			continue
		}

		// Check directory pattern second
		if rule.DirectoryRegexp != nil && !rule.DirectoryRegexp.MatchString(dirPath) {
			continue
		}

		applicableRules = append(applicableRules, rule)
	}

	return applicableRules
}

// fileMatchesPattern checks if a file matches a pattern with fast path optimization.
func (e *Engine) fileMatchesPattern(pattern, baseName, ext string, fileRegexp *regexp.Regexp) bool {
	// Quick checks for common patterns to avoid regex
	switch pattern {
	case `.*\.log`:
		return ext == ".log"
	case `.*\.yaml`:
		return ext == ".yaml" || ext == ".yml"
	case `pods\.yaml`:
		return baseName == "pods.yaml"
	case `previous\.log|current\.log`:
		return baseName == "previous.log" || baseName == "current.log"
	}

	// Fall back to regex for other patterns
	return fileRegexp.MatchString(baseName)
}

// queueFileTask creates and queues a file task with the applicable rules.
func (e *Engine) queueFileTask(
	ctx context.Context,
	path, relPath string,
	applicableRules []rules.Rule,
	fileTasks chan<- FileTask,
	progress *ProgressInfo,
) error {
	rulesCopy := make([]rules.Rule, len(applicableRules))
	copy(rulesCopy, applicableRules)

	select {
	case <-ctx.Done():
		return ctx.Err()
	case fileTasks <- FileTask{
		FilePath:     path,
		Rules:        rulesCopy,
		RelativePath: relPath,
	}:
		atomic.AddInt64(&progress.TotalFiles, 1)

		return nil
	}
}

// logCollectionResult logs the result of the file collection process.
func (e *Engine) logCollectionResult(err error, progress *ProgressInfo) {
	if err != nil {
		if e.config.Verbose {
			fmt.Printf("Warning: Error walking directory: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "Warning: Error walking directory: %v\n", err)
		}
	}

	if e.config.Verbose {
		fmt.Printf("  📊 Collected %d file tasks for processing\n", atomic.LoadInt64(&progress.TotalFiles))
	}
}

// processFileTasksWorker processes file tasks from the channel.
func (e *Engine) processFileTasksWorker(
	ctx context.Context,
	fileTasks <-chan FileTask,
	resultsChan chan<- MatchResult,
	progress *ProgressInfo,
	workerID int,
) {
	var workerMatches int64
	defer func() {
		if e.config.Verbose {
			fmt.Printf("  Worker %d finished: processed files, found %d matches\n", workerID, workerMatches)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case task, ok := <-fileTasks:
			if !ok {
				return
			}

			matches := e.ProcessFileWithMultipleRules(ctx, task)
			workerMatches += int64(len(matches))

			for _, match := range matches {
				select {
				case <-ctx.Done():
					return
				case resultsChan <- match:
					atomic.AddInt64(&progress.MatchesFound, 1)
				}
			}

			atomic.AddInt64(&progress.FilesProcessed, 1)
		}
	}
}

// ProcessFileWithMultipleRules processes a single file with multiple rules efficiently.
func (e *Engine) ProcessFileWithMultipleRules(ctx context.Context, task FileTask) []MatchResult {
	var results []MatchResult

	// DEBUG: Track rule count at entry
	ruleCountAtEntry := len(task.Rules)

	file, err := os.Open(task.FilePath)
	if err != nil {
		// Only log non-permission errors as warnings
		if !errors.Is(err, os.ErrPermission) {
			utils.Logger.Warn("Failed to open file",
				"path", task.FilePath,
				"operation", "open",
				"error", err)
		}

		return results
	}
	defer file.Close()

	results = e.scanFileWithRules(ctx, file, task)

	// DEBUG: Check if rule count changed (would indicate corruption)
	if len(task.Rules) != ruleCountAtEntry {
		fmt.Fprintf(os.Stderr, "⚠️  BUG: Rule count changed from %d to %d in file %s\n",
			ruleCountAtEntry, len(task.Rules), filepath.Base(task.FilePath))
	}

	return results
}

// scanFileWithRules scans a file and applies rules to each line.
func (e *Engine) scanFileWithRules(ctx context.Context, file *os.File, task FileTask) []MatchResult {
	var results []MatchResult

	fileSize, isLargeFile, err := e.getFileInfo(file, task)
	if err != nil {
		return results
	}

	scanner, bufPtr := e.createScanner(file)
	defer bufferPool.Put(bufPtr)

	e.logLargeFileStart(task, fileSize, isLargeFile)

	_, linesScanned := e.scanLines(ctx, scanner, task, &results, isLargeFile)

	e.handleScanErrors(scanner, task, linesScanned)
	e.logLargeFileCompletion(task, fileSize, isLargeFile, linesScanned, len(results))

	return results
}

// getFileInfo gets file information and determines if it's a large file.
func (e *Engine) getFileInfo(file *os.File, _ FileTask) (int64, bool, error) {
	fileInfo, err := file.Stat()
	if err != nil {
		return 0, false, err
	}

	fileSize := fileInfo.Size()
	isLargeFile := fileSize > largeFileThreshold*bytesPerMegabyte

	return fileSize, isLargeFile, nil
}

// createScanner creates a scanner with buffer from pool.
func (e *Engine) createScanner(file *os.File) (*bufio.Scanner, *[]byte) {
	bufPtr, ok := bufferPool.Get().(*[]byte)
	if !ok {
		buf := make([]byte, defaultBufferSize)
		bufPtr = &buf
	}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(*bufPtr, maxBufferSize)

	return scanner, bufPtr
}

// logLargeFileStart logs the start of processing a large file.
func (e *Engine) logLargeFileStart(task FileTask, fileSize int64, isLargeFile bool) {
	if isLargeFile && e.config.Verbose {
		fmt.Printf("  📂 Processing large file: %s (%.1f MB, %d rules)\n",
			filepath.Base(task.FilePath), float64(fileSize)/float64(bytesPerMegabyte), len(task.Rules))
	}
}

// scanLines scans all lines in the file and applies rules.
func (e *Engine) scanLines(
	ctx context.Context,
	scanner *bufio.Scanner,
	task FileTask,
	results *[]MatchResult,
	isLargeFile bool,
) (int, int) {
	const cancelCheckFreq = 1000
	lineNumber := 0
	linesScanned := 0

	for scanner.Scan() {
		if lineNumber%cancelCheckFreq == 0 {
			if e.shouldCancelScan(ctx, task, isLargeFile, lineNumber) {
				return lineNumber, linesScanned
			}
		}

		lineNumber++
		linesScanned++

		// scanner.Text() returns a string from the underlying bytes
		// This is already fairly optimized, but we only call it once
		line := scanner.Text()

		matches := e.applyRulesToLine(line, lineNumber, task)
		*results = append(*results, matches...)
	}

	return lineNumber, linesScanned
}

// shouldCancelScan checks if scanning should be canceled.
func (e *Engine) shouldCancelScan(ctx context.Context, task FileTask, isLargeFile bool, lineNumber int) bool {
	select {
	case <-ctx.Done():
		if isLargeFile {
			fmt.Fprintf(os.Stderr, "⚠️  Context canceled for %s after %d lines\n",
				filepath.Base(task.FilePath), lineNumber)
		}

		return true
	default:
		return false
	}
}

// handleScanErrors handles scanner errors.
func (e *Engine) handleScanErrors(scanner *bufio.Scanner, task FileTask, linesScanned int) {
	if scanErr := scanner.Err(); scanErr != nil {
		fmt.Fprintf(os.Stderr, "⚠️  Scanner error in %s after %d lines: %v\n",
			filepath.Base(task.FilePath), linesScanned, scanErr)
		utils.Logger.Warn("Failed to scan file",
			"path", task.FilePath,
			"lines_scanned", linesScanned,
			"operation", "scan",
			"error", scanErr)
	}
}

// logLargeFileCompletion logs completion stats for large files.
func (e *Engine) logLargeFileCompletion(task FileTask, fileSize int64, isLargeFile bool, linesScanned, matchCount int) {
	if !isLargeFile {
		return
	}

	if e.config.Verbose {
		fmt.Printf("  ✅ Completed large file: %s (%d lines, %d matches)\n",
			filepath.Base(task.FilePath), linesScanned, matchCount)
	}

	if matchCount == 0 && e.config.Verbose {
		fmt.Fprintf(os.Stderr, "⚠️  Large file %s (%.1fMB) produced 0 matches from %d lines\n",
			filepath.Base(task.FilePath), float64(fileSize)/float64(bytesPerMegabyte), linesScanned)
	}
}

const (
	// typicalMatchesPerLine is the typical number of rule matches per line.
	typicalMatchesPerLine = 2
)

// applyRulesToLine applies all rules to a single line and returns matches.
func (e *Engine) applyRulesToLine(line string, lineNumber int, task FileTask) []MatchResult {
	// Pre-allocate for common case (0-2 matches per line)
	results := make([]MatchResult, 0, typicalMatchesPerLine)

	// Lazy lowercase conversion - only compute if we have literal rules
	var lineLower string
	lowercaseComputed := false

	// Apply all rules to this line
	for _, rule := range task.Rules {
		var matched bool

		// Fast path: use literal string matching if possible (10-100x faster than regex)
		if rule.IsLiteralMatch {
			matched, lineLower, lowercaseComputed = e.checkLiteralMatch(&rule, line, lineLower, lowercaseComputed)
		} else {
			matched, lineLower, lowercaseComputed = e.checkRegexMatch(&rule, line, lineLower, lowercaseComputed)
		}

		if matched {
			results = append(results, e.createMatchResult(&rule, task.FilePath, lineNumber, line))
		}
	}

	return results
}

// checkLiteralMatch performs literal string matching for a rule.
func (e *Engine) checkLiteralMatch(
	rule *rules.Rule, line, lineLower string, lowercaseComputed bool,
) (bool, string, bool) {
	// Only compute lowercase once if needed by any literal rule
	if !lowercaseComputed {
		lineLower = strings.ToLower(line)
		lowercaseComputed = true
	}

	for _, literal := range rule.LiteralStrings {
		if strings.Contains(lineLower, literal) {
			return true, lineLower, lowercaseComputed
		}
	}

	return false, lineLower, lowercaseComputed
}

// checkRegexMatch performs regex matching with keyword pre-filtering.
func (e *Engine) checkRegexMatch(
	rule *rules.Rule, line, lineLower string, lowercaseComputed bool,
) (bool, string, bool) {
	// Pre-filter: check if at least ONE required keyword exists before expensive regex
	if len(rule.RequiredKeywords) > 0 {
		hasKeyword, updatedLineLower, updatedComputed := e.hasAnyKeyword(rule, line, lineLower, lowercaseComputed)
		lineLower = updatedLineLower
		lowercaseComputed = updatedComputed

		if !hasKeyword {
			return false, lineLower, lowercaseComputed
		}
	}

	// Slow path: use regex matching (only if keywords check passed)
	matched := rule.Regexp.MatchString(line)

	return matched, lineLower, lowercaseComputed
}

// hasAnyKeyword checks if the line contains at least one required keyword.
func (e *Engine) hasAnyKeyword(
	rule *rules.Rule, line, lineLower string, lowercaseComputed bool,
) (bool, string, bool) {
	if !lowercaseComputed {
		lineLower = strings.ToLower(line)
		lowercaseComputed = true
	}

	for _, keyword := range rule.RequiredKeywords {
		if strings.Contains(lineLower, keyword) {
			return true, lineLower, lowercaseComputed
		}
	}

	return false, lineLower, lowercaseComputed
}

// createMatchResult creates a MatchResult from a matched rule.
func (e *Engine) createMatchResult(rule *rules.Rule, filePath string, lineNumber int, line string) MatchResult {
	return MatchResult{
		RuleName:        rule.Name,
		RuleDescription: rule.Description,
		RuleSeverity:    rule.Severity,
		RuleTags:        rule.Tags,
		RuleSolution:    rule.Solution,
		FilePath:        filePath,
		LineNumber:      lineNumber,
		LogSnippet:      line, // Store original line, trim at display time
	}
}

// ShouldProcessFile determines if a file should be processed based on rule criteria.
func (e *Engine) ShouldProcessFile(filePath, relPath string, rule rules.Rule) bool {
	// If no file pattern is specified, process all files
	if rule.FileRegexp == nil && rule.DirectoryRegexp == nil {
		return true
	}

	// Check file pattern
	if rule.FileRegexp != nil {
		if !rule.FileRegexp.MatchString(filepath.Base(filePath)) {
			return false
		}
	}

	// Check directory pattern
	if rule.DirectoryRegexp != nil {
		dir := filepath.Dir(relPath)
		if dir == "." {
			dir = ""
		}

		if !rule.DirectoryRegexp.MatchString(dir) {
			return false
		}
	}

	return true
}
