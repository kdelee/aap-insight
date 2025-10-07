// Package commands provides command implementations for aap-insight.
package commands

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"aap-insight/pkg/analysis"
	"aap-insight/pkg/utils"
)

const (
	// Buffer and memory constants.
	scannerBufferSize     = 64 * 1024        // 64KB buffer
	maxLineLength         = 10 * 1024 * 1024 // 10MB max line length
	regexGroupCount       = 11               // Expected number of regex groups
	hoursPerDay           = 24               // Hours in a day
	minutesPerHour        = 60               // Minutes in an hour
	percentMultiplier     = 100              // For percentage calculations
	defaultTopN           = 5                // Default number of top items to show
	minUserAgentsToShow   = 2                // Minimum user agents to show section
	maxUserDisplayCount   = 10               // Maximum users to display
	userAgentDisplayWidth = 80               // Width for user agent display
	maxEndpointsToShow    = 15               // Maximum endpoints to show
	expectedParts         = 2                // Expected number of parts in split strings
)

// WebAnalysisOptions holds configuration for web traffic analysis.
type WebAnalysisOptions struct {
	Directory     string
	OutputFormat  string
	ShowUsers     bool
	ShowEndpoints bool
	ShowTimeline  bool
	ShowErrors    bool
	ShowAll       bool
	TimeRange     string
}

// WebAnalysisResult holds the results of web traffic analysis.
type WebAnalysisResult struct {
	Summary     WebTrafficSummary  `json:"summary"`
	Users       []UserTraffic      `json:"users,omitempty"`
	Endpoints   []EndpointUsage    `json:"endpoints,omitempty"`
	Timeline    []TimelineEntry    `json:"timeline,omitempty"`
	Errors      []ErrorAnalysis    `json:"errors,omitempty"`
	HTTPMethods []MethodUsage      `json:"http_methods,omitempty"`
	StatusCodes []StatusCodeUsage  `json:"status_codes,omitempty"`
	Performance PerformanceMetrics `json:"performance,omitempty"`
}

// WebTrafficSummary provides high-level web traffic information.
type WebTrafficSummary struct {
	TotalRequests   int            `json:"total_requests"`
	UniqueUsers     int            `json:"unique_users"`
	UniqueEndpoints int            `json:"unique_endpoints"`
	UniqueSourceIPs int            `json:"unique_source_ips"`
	TimeSpan        string         `json:"time_span"`
	StartDate       string         `json:"start_date"`
	EndDate         string         `json:"end_date"`
	TopUserAgents   []string       `json:"top_user_agents"`
	TopReferers     []string       `json:"top_referers"`
	RequestsPerHour map[string]int `json:"requests_per_hour"`
	MostActiveHour  string         `json:"most_active_hour"`
}

// UserTraffic represents detailed user traffic analysis.
type UserTraffic struct {
	Username         string         `json:"username,omitempty"`
	SourceIP         string         `json:"source_ip"`
	UserAgent        string         `json:"user_agent"`
	RequestCount     int            `json:"request_count"`
	UniqueEndpoints  int            `json:"unique_endpoints"`
	FirstRequest     time.Time      `json:"first_request"`
	LastRequest      time.Time      `json:"last_request"`
	Endpoints        []string       `json:"endpoints"`
	Methods          map[string]int `json:"methods"`
	StatusCodes      map[string]int `json:"status_codes"`
	ErrorCount       int            `json:"error_count"`
	BytesTransferred int64          `json:"bytes_transferred"`
}

// EndpointUsage represents API endpoint usage statistics.
type EndpointUsage struct {
	Endpoint     string         `json:"endpoint"`
	RequestCount int            `json:"request_count"`
	UniqueUsers  int            `json:"unique_users"`
	Methods      map[string]int `json:"methods"`
	StatusCodes  map[string]int `json:"status_codes"`
	AverageSize  float64        `json:"average_size"`
	ErrorRate    float64        `json:"error_rate"`
	FirstSeen    time.Time      `json:"first_seen"`
	LastSeen     time.Time      `json:"last_seen"`
}

// TimelineEntry represents traffic activity at a specific time.
type TimelineEntry struct {
	Timestamp    time.Time      `json:"timestamp"`
	Hour         string         `json:"hour"`
	RequestCount int            `json:"request_count"`
	UniqueUsers  int            `json:"unique_users"`
	Errors       int            `json:"errors"`
	TopMethods   map[string]int `json:"top_methods"`
}

// ErrorAnalysis represents error pattern analysis.
type ErrorAnalysis struct {
	StatusCode    string   `json:"status_code"`
	Count         int      `json:"count"`
	Percentage    float64  `json:"percentage"`
	TopEndpoints  []string `json:"top_endpoints"`
	TopUserAgents []string `json:"top_user_agents"`
	Pattern       string   `json:"pattern,omitempty"`
}

// MethodUsage represents HTTP method usage statistics.
type MethodUsage struct {
	Method     string  `json:"method"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// StatusCodeUsage represents HTTP status code usage statistics.
type StatusCodeUsage struct {
	StatusCode string  `json:"status_code"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
	Category   string  `json:"category"`
}

// PerformanceMetrics represents performance-related metrics.
type PerformanceMetrics struct {
	AverageResponseSize   float64 `json:"average_response_size"`
	LargestResponse       int64   `json:"largest_response"`
	SmallestResponse      int64   `json:"smallest_response"`
	TotalBytesTransferred int64   `json:"total_bytes_transferred"`
	RequestsPerSecond     float64 `json:"requests_per_second"`
	PeakRequestsPerMinute int     `json:"peak_requests_per_minute"`
}

// HTTPLogEntry represents a parsed nginx access log entry.
type HTTPLogEntry struct {
	SourceIP     string
	Timestamp    time.Time
	Method       string
	Endpoint     string
	HTTPVersion  string
	StatusCode   string
	ResponseSize int64
	Referer      string
	UserAgent    string
	ClientIP     string
	RawLine      string
}

// RunAnalyzeWeb performs comprehensive web traffic analysis.
func RunAnalyzeWeb(options WebAnalysisOptions) error {
	// Start spinner for directory resolution
	spinner := utils.NewSpinner()
	spinner.Start("Resolving must-gather directories...")

	// Resolve must-gather paths
	resolver := analysis.NewMustGatherResolver()
	mustGatherPaths, err := resolver.ResolvePaths(options.Directory)
	if err != nil {
		spinner.Stop()

		return fmt.Errorf("error resolving must-gather paths: %w", err)
	}

	if len(mustGatherPaths) == 0 {
		spinner.Stop()

		return fmt.Errorf("no must-gather directories found in %s", options.Directory)
	}

	spinner.Stop()

	// Process each must-gather directory
	allResults := make([]WebAnalysisResult, 0, len(mustGatherPaths))

	for i, mgPath := range mustGatherPaths {
		spinner = utils.NewSpinner()
		spinner.Start(fmt.Sprintf("Analyzing web traffic %d/%d...", i+1, len(mustGatherPaths)))

		result, err := analyzeWebTraffic(mgPath, options)
		if err != nil {
			spinner.Stop()
			fmt.Fprintf(os.Stderr, "Warning: Failed to analyze %s: %v\n", mgPath, err)

			continue
		}

		allResults = append(allResults, *result)

		spinner.Stop()
	}

	if len(allResults) == 0 {
		return fmt.Errorf("no valid web traffic data found")
	}

	// Display results
	return displayWebAnalysisResults(allResults, options)
}

// analyzeWebTraffic analyzes web traffic for a single must-gather directory.
func analyzeWebTraffic(mgPath string, options WebAnalysisOptions) (*WebAnalysisResult, error) {
	result := &WebAnalysisResult{}

	// Find web container logs
	logEntries, err := parseWebContainerLogs(mgPath, options.TimeRange)
	if err != nil {
		return nil, fmt.Errorf("error parsing web container logs: %w", err)
	}

	if len(logEntries) == 0 {
		return nil, fmt.Errorf("no HTTP log entries found")
	}

	// Generate summary
	result.Summary = generateWebTrafficSummary(logEntries)

	// Generate analysis based on options
	if options.ShowUsers || options.ShowAll {
		result.Users = analyzeUserTraffic(logEntries, nil)
	}

	if options.ShowEndpoints || options.ShowAll {
		result.Endpoints = analyzeEndpointUsage(logEntries)
	}

	if options.ShowTimeline || options.ShowAll {
		result.Timeline = analyzeTimeline(logEntries)
	}

	if options.ShowErrors || options.ShowAll {
		result.Errors = analyzeErrors(logEntries)
	}

	// Always generate method and status code analysis
	result.HTTPMethods = analyzeHTTPMethods(logEntries)
	result.StatusCodes = analyzeStatusCodes(logEntries)
	result.Performance = analyzePerformance(logEntries)

	return result, nil
}

// parseTimeRangeFilter parses the time range filter if provided.
func parseTimeRangeFilter(timeRange string) (startTime, endTime time.Time, err error) {
	if timeRange == "" {
		return time.Time{}, time.Time{}, nil
	}

	startTime, endTime, err = parseTimeRange(timeRange)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid time range format: %w", err)
	}

	return startTime, endTime, nil
}

// isWebContainerLogPath checks if the given path is a valid web container log path.
func isWebContainerLogPath(path string) bool {
	// Look for all log files in web container log directories
	// Support patterns like: */pods/*-web-*/*-web/*-web/logs/*.log
	if !strings.Contains(path, "-web-") || !strings.Contains(path, "/logs/") || !strings.HasSuffix(path, ".log") {
		return false
	}

	// Additional check to ensure this is actually a web container log directory
	// We want paths like .../pods/example-web-*/example-web/example-web/logs/*.log
	// but not .../pods/example-web-*/redis/redis/logs/*.log
	if !strings.Contains(path, "/pods/") {
		return false
	}

	// Check if this is a web container log by looking for pattern: *-web/*-web/logs/
	pathParts := strings.Split(path, "/")
	for i, part := range pathParts {
		if strings.Contains(part, "-web") && !strings.Contains(part, "-web-") && i+2 < len(pathParts) {
			// Check if next part is also same container name and followed by logs
			if pathParts[i+1] == part && pathParts[i+2] == "logs" {
				return true
			}
		}
	}

	return false
}

// processWebLogFile processes a single web log file and adds entries to the slice.
func processWebLogFile(path string, startTime, endTime time.Time, logEntries *[]HTTPLogEntry) {
	entries, parseErr := parseNginxAccessLog(path, startTime, endTime)
	if parseErr == nil && len(entries) > 0 {
		*logEntries = append(*logEntries, entries...)
	}
}

// parseWebContainerLogs finds and parses nginx access logs from web containers.
func parseWebContainerLogs(mgPath, timeRange string) ([]HTTPLogEntry, error) {
	var logEntries []HTTPLogEntry

	// Parse time range filter if provided
	startTime, endTime, err := parseTimeRangeFilter(timeRange)
	if err != nil {
		return nil, err
	}

	// Find web container logs - support multiple naming patterns
	namespacePath := filepath.Join(mgPath, "namespaces")
	err = filepath.WalkDir(namespacePath, func(path string, _ fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if isWebContainerLogPath(path) {
			processWebLogFile(path, startTime, endTime, &logEntries)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Sort entries by timestamp
	sort.Slice(logEntries, func(i, j int) bool {
		return logEntries[i].Timestamp.Before(logEntries[j].Timestamp)
	})

	return logEntries, nil
}

// parseNginxAccessLog parses nginx access log format.
func parseNginxAccessLog(logPath string, startTime, endTime time.Time) ([]HTTPLogEntry, error) {
	scanner, file, err := setupLogFileScanner(logPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	accessLogRegex := compileAccessLogRegex()

	var entries []HTTPLogEntry

	for scanner.Scan() {
		line := scanner.Text()

		if !isValidAccessLogLine(line) {
			continue
		}

		entry, valid := parseAccessLogLine(line, accessLogRegex, startTime, endTime)
		if valid {
			entries = append(entries, entry)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

// setupLogFileScanner opens the log file and configures the scanner.
func setupLogFileScanner(logPath string) (*bufio.Scanner, *os.File, error) {
	file, err := os.Open(logPath)
	if err != nil {
		return nil, nil, err
	}

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, scannerBufferSize)
	scanner.Buffer(buf, maxLineLength)

	return scanner, file, nil
}

// compileAccessLogRegex compiles the regex for nginx access log format.
func compileAccessLogRegex() *regexp.Regexp {
	return regexp.MustCompile(`^\S+\s+(\S+) - - \[([^\]]+)\] ` +
		`"(\S+) ([^"]*) ([^"]*)" (\d+) (\d+) "([^"]*)" "([^"]*)" "([^"]*)"`)
}

// isValidAccessLogLine checks if a line is a valid HTTP access log entry.
func isValidAccessLogLine(line string) bool {
	return strings.Contains(line, " - - [") && strings.Contains(line, "] \"")
}

// parseAccessLogLine parses a single access log line into an HTTPLogEntry.
func parseAccessLogLine(line string, regex *regexp.Regexp, startTime, endTime time.Time) (HTTPLogEntry, bool) {
	matches := regex.FindStringSubmatch(line)
	if len(matches) != regexGroupCount {
		return HTTPLogEntry{}, false
	}

	timestamp, err := time.Parse("02/Jan/2006:15:04:05 -0700", matches[2])
	if err != nil {
		return HTTPLogEntry{}, false
	}

	if !isTimeInRange(timestamp, startTime, endTime) {
		return HTTPLogEntry{}, false
	}

	responseSize, err := strconv.ParseInt(matches[7], 10, 64)
	if err != nil {
		responseSize = 0
	}

	entry := HTTPLogEntry{
		SourceIP:     matches[1],
		Timestamp:    timestamp,
		Method:       matches[3],
		Endpoint:     matches[4],
		HTTPVersion:  matches[5],
		StatusCode:   matches[6],
		ResponseSize: responseSize,
		Referer:      matches[8],
		UserAgent:    matches[9],
		ClientIP:     matches[10],
		RawLine:      line,
	}

	return entry, true
}

// isTimeInRange checks if timestamp falls within the specified time range.
func isTimeInRange(timestamp, startTime, endTime time.Time) bool {
	if !startTime.IsZero() && timestamp.Before(startTime) {
		return false
	}

	if !endTime.IsZero() && timestamp.After(endTime) {
		return false
	}

	return true
}

// parseTimeRange parses time range string into start and end times.
func parseTimeRange(timeRange string) (time.Time, time.Time, error) {
	// Support formats: YYYY-MM-DD or YYYY-MM-DD:HH:MM
	if strings.Contains(timeRange, ":") {
		// Full datetime format
		t, err := time.Parse("2006-01-02:15:04", timeRange)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}

		return t, t.Add(time.Minute), nil
	}
	// Date only - entire day
	t, err := time.Parse("2006-01-02", timeRange)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	startTime := t
	endTime := t.Add(hoursPerDay * time.Hour)

	return startTime, endTime, nil
}

// generateWebTrafficSummary generates high-level traffic summary.
func generateWebTrafficSummary(entries []HTTPLogEntry) WebTrafficSummary {
	summary := initializeWebTrafficSummary(entries)
	trackers := initializeTrackers()

	firstTime, lastTime := processEntries(entries, &summary, trackers)
	finalizeSummary(&summary, trackers, firstTime, lastTime)

	return summary
}

// initializeWebTrafficSummary creates and initializes the summary struct.
func initializeWebTrafficSummary(entries []HTTPLogEntry) WebTrafficSummary {
	return WebTrafficSummary{
		TotalRequests:   len(entries),
		RequestsPerHour: make(map[string]int),
	}
}

// trackerMaps holds all tracking maps for web traffic analysis.
type trackerMaps struct {
	uniqueUsers       map[string]bool
	uniqueEndpoints   map[string]bool
	uniqueSourceIPs   map[string]bool
	userAgentCounts   map[string]int
	refererCounts     map[string]int
	maxHourlyRequests int
	mostActiveHour    string
}

// initializeTrackers creates and initializes tracking maps.
func initializeTrackers() *trackerMaps {
	return &trackerMaps{
		uniqueUsers:     make(map[string]bool),
		uniqueEndpoints: make(map[string]bool),
		uniqueSourceIPs: make(map[string]bool),
		userAgentCounts: make(map[string]int),
		refererCounts:   make(map[string]int),
	}
}

// processEntries processes all log entries and updates tracking data.
func processEntries(entries []HTTPLogEntry, summary *WebTrafficSummary, trackers *trackerMaps) (time.Time, time.Time) {
	var firstTime, lastTime time.Time

	for i, entry := range entries {
		if i == 0 {
			firstTime = entry.Timestamp
		}

		lastTime = entry.Timestamp

		trackUniqueValues(entry, trackers)
		trackUserAgentAndReferer(entry, trackers)
		trackHourlyRequests(entry, summary, trackers)
	}

	return firstTime, lastTime
}

// trackUniqueValues tracks unique users, endpoints, and source IPs.
func trackUniqueValues(entry HTTPLogEntry, trackers *trackerMaps) {
	userKey := fmt.Sprintf("%s|%s", entry.SourceIP, entry.UserAgent)
	trackers.uniqueUsers[userKey] = true
	trackers.uniqueEndpoints[entry.Endpoint] = true
	trackers.uniqueSourceIPs[entry.SourceIP] = true
}

// trackUserAgentAndReferer tracks user agents and referers.
func trackUserAgentAndReferer(entry HTTPLogEntry, trackers *trackerMaps) {
	if entry.UserAgent != "" && entry.UserAgent != "-" {
		trackers.userAgentCounts[entry.UserAgent]++
	}

	if entry.Referer != "" && entry.Referer != "-" {
		trackers.refererCounts[entry.Referer]++
	}
}

// trackHourlyRequests tracks requests per hour and finds most active hour.
func trackHourlyRequests(entry HTTPLogEntry, summary *WebTrafficSummary, trackers *trackerMaps) {
	hourKey := entry.Timestamp.Format("2006-01-02 15:00")
	summary.RequestsPerHour[hourKey]++

	if summary.RequestsPerHour[hourKey] > trackers.maxHourlyRequests {
		trackers.maxHourlyRequests = summary.RequestsPerHour[hourKey]
		trackers.mostActiveHour = hourKey
	}
}

// finalizeSummary sets final values in the summary from tracking data.
func finalizeSummary(summary *WebTrafficSummary, trackers *trackerMaps, firstTime, lastTime time.Time) {
	summary.UniqueUsers = len(trackers.uniqueUsers)
	summary.UniqueEndpoints = len(trackers.uniqueEndpoints)
	summary.UniqueSourceIPs = len(trackers.uniqueSourceIPs)
	summary.MostActiveHour = trackers.mostActiveHour

	if !firstTime.IsZero() && !lastTime.IsZero() {
		duration := lastTime.Sub(firstTime)
		summary.TimeSpan = fmt.Sprintf("%.1f hours", duration.Hours())
		summary.StartDate = firstTime.Format("2006-01-02 15:04:05 MST")
		summary.EndDate = lastTime.Format("2006-01-02 15:04:05 MST")
	}

	summary.TopUserAgents = getTopItems(trackers.userAgentCounts, defaultTopN)
	summary.TopReferers = getTopItems(trackers.refererCounts, defaultTopN)
}

// getTopItems returns the top N items from a count map.
func getTopItems(counts map[string]int, n int) []string {
	type item struct {
		key   string
		count int
	}

	items := make([]item, 0, len(counts))
	for key, count := range counts {
		items = append(items, item{key, count})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].count > items[j].count
	})

	result := make([]string, 0, n)

	for i, item := range items {
		if i >= n {
			break
		}
		// Include count in the format "key|count"
		result = append(result, fmt.Sprintf("%s|%d", item.key, item.count))
	}

	return result
}

// addEndpointToUser adds an endpoint to the user's endpoint list if not already present.
func addEndpointToUser(user *UserTraffic, endpoint string) {
	for _, existingEndpoint := range user.Endpoints {
		if existingEndpoint == endpoint {
			return
		}
	}

	user.Endpoints = append(user.Endpoints, endpoint)
	user.UniqueEndpoints++
}

// analyzeUserTraffic analyzes traffic patterns by user.
func analyzeUserTraffic(entries []HTTPLogEntry, usernameMap map[string]string) []UserTraffic {
	userMap := make(map[string]*UserTraffic)

	for _, entry := range entries {
		userKey := fmt.Sprintf("%s|%s", entry.SourceIP, entry.UserAgent)

		if user, exists := userMap[userKey]; exists {
			user.RequestCount++
			user.LastRequest = entry.Timestamp

			// Track endpoints using helper method
			addEndpointToUser(user, entry.Endpoint)

			// Track methods and status codes
			user.Methods[entry.Method]++
			user.StatusCodes[entry.StatusCode]++
			user.BytesTransferred += entry.ResponseSize

			// Track errors
			if strings.HasPrefix(entry.StatusCode, "4") || strings.HasPrefix(entry.StatusCode, "5") {
				user.ErrorCount++
			}
		} else {
			// Look up username from IP
			username := ""
			if name, found := usernameMap[entry.SourceIP]; found {
				username = name
			}

			userMap[userKey] = &UserTraffic{
				Username:         username,
				SourceIP:         entry.SourceIP,
				UserAgent:        entry.UserAgent,
				RequestCount:     1,
				UniqueEndpoints:  1,
				FirstRequest:     entry.Timestamp,
				LastRequest:      entry.Timestamp,
				Endpoints:        []string{entry.Endpoint},
				Methods:          map[string]int{entry.Method: 1},
				StatusCodes:      map[string]int{entry.StatusCode: 1},
				BytesTransferred: entry.ResponseSize,
			}

			// Track errors
			if strings.HasPrefix(entry.StatusCode, "4") || strings.HasPrefix(entry.StatusCode, "5") {
				userMap[userKey].ErrorCount = 1
			}
		}
	}

	// Convert map to slice and sort by request count
	users := make([]UserTraffic, 0, len(userMap))
	for _, user := range userMap {
		users = append(users, *user)
	}

	sort.Slice(users, func(i, j int) bool {
		return users[i].RequestCount > users[j].RequestCount
	})

	return users
}

// analyzeEndpointUsage analyzes API endpoint usage patterns.
func analyzeEndpointUsage(entries []HTTPLogEntry) []EndpointUsage {
	endpointMap := make(map[string]*EndpointUsage)

	for _, entry := range entries {
		if endpoint, exists := endpointMap[entry.Endpoint]; exists {
			endpoint.RequestCount++
			endpoint.LastSeen = entry.Timestamp
			endpoint.Methods[entry.Method]++
			endpoint.StatusCodes[entry.StatusCode]++
		} else {
			endpointMap[entry.Endpoint] = &EndpointUsage{
				Endpoint:     entry.Endpoint,
				RequestCount: 1,
				UniqueUsers:  1, // Simplified - would need proper tracking
				Methods:      map[string]int{entry.Method: 1},
				StatusCodes:  map[string]int{entry.StatusCode: 1},
				FirstSeen:    entry.Timestamp,
				LastSeen:     entry.Timestamp,
			}
		}
	}

	// Convert map to slice and calculate additional metrics
	endpoints := make([]EndpointUsage, 0, len(endpointMap))

	for _, endpoint := range endpointMap {
		// Calculate error rate
		errorCount := 0

		for status, count := range endpoint.StatusCodes {
			if strings.HasPrefix(status, "4") || strings.HasPrefix(status, "5") {
				errorCount += count
			}
		}

		endpoint.ErrorRate = float64(errorCount) / float64(endpoint.RequestCount) * percentMultiplier

		endpoints = append(endpoints, *endpoint)
	}

	// Sort by request count
	sort.Slice(endpoints, func(i, j int) bool {
		return endpoints[i].RequestCount > endpoints[j].RequestCount
	})

	return endpoints
}

// analyzeTimeline analyzes traffic timeline patterns.
func analyzeTimeline(entries []HTTPLogEntry) []TimelineEntry {
	timelineMap := make(map[string]*TimelineEntry)

	for _, entry := range entries {
		hourKey := entry.Timestamp.Format("2006-01-02 15:00")

		if timeline, exists := timelineMap[hourKey]; exists {
			timeline.RequestCount++

			// Track unique users (simplified)
			timeline.UniqueUsers++ // This is oversimplified

			// Track errors
			if strings.HasPrefix(entry.StatusCode, "4") || strings.HasPrefix(entry.StatusCode, "5") {
				timeline.Errors++
			}

			// Track methods
			timeline.TopMethods[entry.Method]++
		} else {
			timestamp, err := time.Parse("2006-01-02 15:00", hourKey)
			if err != nil {
				continue // Skip invalid timestamps
			}

			errors := 0
			if strings.HasPrefix(entry.StatusCode, "4") || strings.HasPrefix(entry.StatusCode, "5") {
				errors = 1
			}

			timelineMap[hourKey] = &TimelineEntry{
				Timestamp:    timestamp,
				Hour:         hourKey,
				RequestCount: 1,
				UniqueUsers:  1,
				Errors:       errors,
				TopMethods:   map[string]int{entry.Method: 1},
			}
		}
	}

	// Convert map to slice and sort by timestamp
	timeline := make([]TimelineEntry, 0, hoursPerDay*minutesPerHour)
	for _, entry := range timelineMap {
		timeline = append(timeline, *entry)
	}

	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].Timestamp.Before(timeline[j].Timestamp)
	})

	return timeline
}

// analyzeErrors analyzes error patterns in HTTP responses.
func analyzeErrors(entries []HTTPLogEntry) []ErrorAnalysis {
	errorMap := make(map[string]*ErrorAnalysis)
	totalRequests := len(entries)

	for _, entry := range entries {
		if strings.HasPrefix(entry.StatusCode, "4") || strings.HasPrefix(entry.StatusCode, "5") {
			if analysis, exists := errorMap[entry.StatusCode]; exists {
				analysis.Count++
			} else {
				errorMap[entry.StatusCode] = &ErrorAnalysis{
					StatusCode:    entry.StatusCode,
					Count:         1,
					TopEndpoints:  []string{},
					TopUserAgents: []string{},
				}
			}
		}
	}

	// Convert map to slice and calculate percentages
	errors := make([]ErrorAnalysis, 0, len(errorMap))

	for _, analysis := range errorMap {
		analysis.Percentage = float64(analysis.Count) / float64(totalRequests) * percentMultiplier
		errors = append(errors, *analysis)
	}

	// Sort by count
	sort.Slice(errors, func(i, j int) bool {
		return errors[i].Count > errors[j].Count
	})

	return errors
}

// analyzeHTTPMethods analyzes HTTP method usage.
func analyzeHTTPMethods(entries []HTTPLogEntry) []MethodUsage {
	methodCounts := make(map[string]int)

	for _, entry := range entries {
		methodCounts[entry.Method]++
	}

	methods := make([]MethodUsage, 0, len(methodCounts))
	totalRequests := len(entries)

	for method, count := range methodCounts {
		percentage := float64(count) / float64(totalRequests) * percentMultiplier
		methods = append(methods, MethodUsage{
			Method:     method,
			Count:      count,
			Percentage: percentage,
		})
	}

	// Sort by count
	sort.Slice(methods, func(i, j int) bool {
		return methods[i].Count > methods[j].Count
	})

	return methods
}

// analyzeStatusCodes analyzes HTTP status code usage.
func analyzeStatusCodes(entries []HTTPLogEntry) []StatusCodeUsage {
	statusCounts := make(map[string]int)

	for _, entry := range entries {
		statusCounts[entry.StatusCode]++
	}

	statusCodes := make([]StatusCodeUsage, 0, len(statusCounts))
	totalRequests := len(entries)

	for status, count := range statusCounts {
		percentage := float64(count) / float64(totalRequests) * percentMultiplier
		category := getStatusCodeCategory(status)

		statusCodes = append(statusCodes, StatusCodeUsage{
			StatusCode: status,
			Count:      count,
			Percentage: percentage,
			Category:   category,
		})
	}

	// Sort by count
	sort.Slice(statusCodes, func(i, j int) bool {
		return statusCodes[i].Count > statusCodes[j].Count
	})

	return statusCodes
}

// getStatusCodeCategory returns the category for a status code.
func getStatusCodeCategory(statusCode string) string {
	if len(statusCode) == 0 {
		return "Unknown"
	}

	switch statusCode[0] {
	case '2':
		return "Success"
	case '3':
		return "Redirection"
	case '4':
		return "Client Error"
	case '5':
		return "Server Error"
	default:
		return "Unknown"
	}
}

// analyzePerformance analyzes performance metrics.
func analyzePerformance(entries []HTTPLogEntry) PerformanceMetrics {
	var totalBytes int64

	var minSize, maxSize int64

	var firstTime, lastTime time.Time

	if len(entries) > 0 {
		minSize = entries[0].ResponseSize
		maxSize = entries[0].ResponseSize
		firstTime = entries[0].Timestamp
		lastTime = entries[len(entries)-1].Timestamp
	}

	for _, entry := range entries {
		totalBytes += entry.ResponseSize

		if entry.ResponseSize < minSize {
			minSize = entry.ResponseSize
		}

		if entry.ResponseSize > maxSize {
			maxSize = entry.ResponseSize
		}
	}

	avgSize := float64(totalBytes) / float64(len(entries))

	// Calculate requests per second
	duration := lastTime.Sub(firstTime)

	var requestsPerSecond float64
	if duration.Seconds() > 0 {
		requestsPerSecond = float64(len(entries)) / duration.Seconds()
	}

	return PerformanceMetrics{
		AverageResponseSize:   avgSize,
		LargestResponse:       maxSize,
		SmallestResponse:      minSize,
		TotalBytesTransferred: totalBytes,
		RequestsPerSecond:     requestsPerSecond,
		// Peak requests per minute calculation not yet implemented
	}
}

// displayWebAnalysisResults displays the web analysis results.
func displayWebAnalysisResults(results []WebAnalysisResult, options WebAnalysisOptions) error {
	if options.OutputFormat == "json" {
		// JSON output not yet implemented
		return fmt.Errorf("JSON output not yet implemented")
	}

	// Display results for each analysis
	for i, result := range results {
		if len(results) > 1 {
			fmt.Printf("\n=== Must-Gather Directory %d ===\n", i+1)
		}

		displaySingleWebAnalysisResult(result, options)
	}

	return nil
}

// displaySingleWebAnalysisResult displays the results for a single web analysis.
func displaySingleWebAnalysisResult(result WebAnalysisResult, options WebAnalysisOptions) {
	// Always show summary
	displayWebTrafficSummary(result.Summary)

	// Show HTTP methods and status codes
	displayHTTPMethods(result.HTTPMethods)
	displayStatusCodes(result.StatusCodes)

	// Show detailed analysis based on options
	if shouldShowUsers(options) && len(result.Users) > 0 {
		displayUserTraffic(result.Users)
	}

	if shouldShowEndpoints(options) && len(result.Endpoints) > 0 {
		displayEndpointUsage(result.Endpoints)
	}

	if shouldShowTimeline(options) && len(result.Timeline) > 0 {
		displayTimeline(result.Timeline)
	}

	if shouldShowErrors(options) && len(result.Errors) > 0 {
		displayErrorAnalysis(result.Errors)
	}

	// Show performance metrics
	displayPerformanceMetrics(result.Performance)
}

// shouldShowUsers determines if user traffic should be displayed.
func shouldShowUsers(options WebAnalysisOptions) bool {
	return options.ShowUsers || options.ShowAll
}

// shouldShowEndpoints determines if endpoint usage should be displayed.
func shouldShowEndpoints(options WebAnalysisOptions) bool {
	return options.ShowEndpoints || options.ShowAll
}

// shouldShowTimeline determines if timeline should be displayed.
func shouldShowTimeline(options WebAnalysisOptions) bool {
	return options.ShowTimeline || options.ShowAll
}

// shouldShowErrors determines if error analysis should be displayed.
func shouldShowErrors(options WebAnalysisOptions) bool {
	return options.ShowErrors || options.ShowAll
}

// displayWebTrafficSummary displays web traffic summary.
func displayWebTrafficSummary(summary WebTrafficSummary) {
	fmt.Println("\n🌐 Web Traffic Summary")
	fmt.Println("=====================")
	fmt.Printf("Total Requests:      %d\n", summary.TotalRequests)
	fmt.Printf("Unique Users:        %d\n", summary.UniqueUsers)
	fmt.Printf("Unique Endpoints:    %d\n", summary.UniqueEndpoints)
	fmt.Printf("Unique Source IPs:   %d\n", summary.UniqueSourceIPs)
	fmt.Printf("Time Span:           %s\n", summary.TimeSpan)

	if summary.StartDate != "" && summary.EndDate != "" {
		fmt.Printf("Start Date:          %s\n", summary.StartDate)
		fmt.Printf("End Date:            %s\n", summary.EndDate)
	}

	fmt.Printf("Most Active Hour:    %s (%d requests)\n", summary.MostActiveHour,
		summary.RequestsPerHour[summary.MostActiveHour])

	if len(summary.TopUserAgents) > 0 {
		fmt.Println("\nTop User Agents:")

		for i, ua := range summary.TopUserAgents {
			// Extract count from stored format "UserAgent|Count"
			parts := strings.Split(ua, "|")
			if len(parts) == expectedParts {
				fmt.Printf("  %d. %s (%s requests)\n", i+1, parts[0], parts[1])
			} else {
				fmt.Printf("  %d. %s\n", i+1, ua)
			}
		}
	}
}

// displayHTTPMethods displays HTTP method usage.
func displayHTTPMethods(methods []MethodUsage) {
	fmt.Println("\n📊 HTTP Methods")
	fmt.Println("===============")

	for _, method := range methods {
		fmt.Printf("%-8s: %6d requests (%.1f%%)\n", method.Method, method.Count, method.Percentage)
	}
}

// displayStatusCodes displays HTTP status code usage.
func displayStatusCodes(statusCodes []StatusCodeUsage) {
	fmt.Println("\n📈 Status Codes")
	fmt.Println("===============")

	for _, status := range statusCodes {
		emoji := "✅"
		if status.Category == "Client Error" {
			emoji = "⚠️ "
		} else if status.Category == "Server Error" {
			emoji = "❌"
		}

		fmt.Printf("%s %-3s (%s): %6d requests (%.1f%%)\n",
			emoji, status.StatusCode, status.Category, status.Count, status.Percentage)
	}
}

// displayUserTraffic displays user traffic analysis.
func displayUserTraffic(users []UserTraffic) {
	fmt.Println("\n👥 User Traffic Analysis")
	fmt.Println("========================")

	for i, user := range users {
		if i >= maxUserDisplayCount { // Limit to top users
			break
		}

		// Display IP-based traffic analysis
		fmt.Printf("\n%d. %s\n", i+1, user.SourceIP)

		fmt.Printf("   User Agent: %s\n", truncateString(user.UserAgent, userAgentDisplayWidth))
		fmt.Printf("   Requests: %d\n", user.RequestCount)
		fmt.Printf("   Unique Endpoints: %d\n", user.UniqueEndpoints)
		fmt.Printf("   Errors: %d\n", user.ErrorCount)
		fmt.Printf("   Duration: %s - %s\n",
			user.FirstRequest.Format("15:04:05"),
			user.LastRequest.Format("15:04:05"))
		fmt.Printf("   Bytes Transferred: %s\n", formatBytes(user.BytesTransferred))

		// Show top methods
		if len(user.Methods) > 0 {
			fmt.Print("   Methods: ")

			methodStrs := make([]string, 0, len(user.Methods))

			for method, count := range user.Methods {
				methodStrs = append(methodStrs, fmt.Sprintf("%s(%d)", method, count))
			}

			fmt.Println(strings.Join(methodStrs, ", "))
		}
	}
}

// displayEndpointUsage displays endpoint usage analysis.
func displayEndpointUsage(endpoints []EndpointUsage) {
	fmt.Println("\n🔗 Endpoint Usage Analysis")
	fmt.Println("==========================")

	for i, endpoint := range endpoints {
		if i >= maxEndpointsToShow { // Limit to top endpoints
			break
		}

		fmt.Printf("\n%d. %s\n", i+1, endpoint.Endpoint)
		fmt.Printf("   Requests: %d\n", endpoint.RequestCount)
		fmt.Printf("   Error Rate: %.1f%%\n", endpoint.ErrorRate)

		// Show top methods
		if len(endpoint.Methods) > 0 {
			fmt.Print("   Methods: ")

			methodStrs := make([]string, 0, len(endpoint.Methods))
			for method, count := range endpoint.Methods {
				methodStrs = append(methodStrs, fmt.Sprintf("%s(%d)", method, count))
			}

			fmt.Println(strings.Join(methodStrs, ", "))
		}
	}
}

// displayTimeline displays timeline analysis.
func displayTimeline(timeline []TimelineEntry) {
	fmt.Println("\n📅 Traffic Timeline")
	fmt.Println("===================")

	for _, entry := range timeline {
		errorRate := float64(entry.Errors) / float64(entry.RequestCount) * percentMultiplier
		fmt.Printf("%s: %d requests, %d errors (%.1f%%)\n",
			entry.Hour, entry.RequestCount, entry.Errors, errorRate)
	}
}

// displayErrorAnalysis displays error analysis.
func displayErrorAnalysis(errors []ErrorAnalysis) {
	fmt.Println("\n❌ Error Analysis")
	fmt.Println("=================")

	for _, error := range errors {
		fmt.Printf("Status %s: %d occurrences (%.1f%% of all requests)\n",
			error.StatusCode, error.Count, error.Percentage)
	}
}

// displayPerformanceMetrics displays performance metrics.
func displayPerformanceMetrics(metrics PerformanceMetrics) {
	fmt.Println("\n⚡ Performance Metrics")
	fmt.Println("=====================")
	fmt.Printf("Average Response Size: %s\n", formatBytes(int64(metrics.AverageResponseSize)))
	fmt.Printf("Largest Response:      %s\n", formatBytes(metrics.LargestResponse))
	fmt.Printf("Smallest Response:     %s\n", formatBytes(metrics.SmallestResponse))
	fmt.Printf("Total Bytes:           %s\n", formatBytes(metrics.TotalBytesTransferred))
	fmt.Printf("Requests/Second:       %.2f\n", metrics.RequestsPerSecond)
}

// truncateString truncates a string to a maximum length.
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return s[:maxLen-3] + "..."
}

// formatBytes formats bytes into human-readable format.
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0

	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
