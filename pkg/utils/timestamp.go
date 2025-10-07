package utils

import (
	"fmt"
	"regexp"
	"sync"
	"time"
)

// Pre-compiled timestamp patterns for performance.
type timestampPattern struct {
	regex   *regexp.Regexp
	layouts []string
}

var (
	timestampPatterns []timestampPattern
	timestampOnce     sync.Once
)

// initTimestampPatterns initializes the pre-compiled patterns.
func initTimestampPatterns() {
	timestampPatterns = []timestampPattern{
		// ISO 8601 format: 2023-10-15T14:30:45.123456Z
		{
			regex: regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z?)`),
			layouts: []string{
				"2006-01-02T15:04:05.000000Z",
				"2006-01-02T15:04:05.000Z",
				"2006-01-02T15:04:05Z",
			},
		},
		// ISO 8601 with timezone: 2023-10-15T14:30:45+00:00
		{
			regex: regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?[+-]\d{2}:\d{2})`),
			layouts: []string{
				"2006-01-02T15:04:05.000000-07:00",
				"2006-01-02T15:04:05.000-07:00",
				"2006-01-02T15:04:05-07:00",
			},
		},
		// RFC3339 format: 2023-10-15 14:30:45
		{
			regex:   regexp.MustCompile(`(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})`),
			layouts: []string{"2006-01-02 15:04:05"},
		},
		// Syslog format: Oct 15 14:30:45
		{
			regex:   regexp.MustCompile(`([A-Za-z]{3} \d{1,2} \d{2}:\d{2}:\d{2})`),
			layouts: []string{"Jan _2 15:04:05"},
		},
		// Simple date format: 2023-10-15
		{
			regex:   regexp.MustCompile(`(\d{4}-\d{2}-\d{2})`),
			layouts: []string{"2006-01-02"},
		},
	}
}

// ParseTimestampFromLogLine extracts and parses timestamp from a log line
// Returns the parsed time and the original timestamp string.
func ParseTimestampFromLogLine(logLine string) (time.Time, string) {
	// Initialize patterns once
	timestampOnce.Do(initTimestampPatterns)

	for _, pattern := range timestampPatterns {
		if matches := pattern.regex.FindStringSubmatch(logLine); len(matches) > 1 {
			timestampStr := matches[1]

			for _, layout := range pattern.layouts {
				if parsedTime, err := time.Parse(layout, timestampStr); err == nil {
					// For syslog format without year, assume current year
					if layout == "Jan _2 15:04:05" {
						now := time.Now()
						parsedTime = parsedTime.AddDate(now.Year(), 0, 0)
					}

					return parsedTime, timestampStr
				}
			}
		}
	}

	// Return zero time if no timestamp found
	return time.Time{}, ""
}

// ParseTimestamp parses a timestamp string using common formats
// Returns the parsed time and error.
func ParseTimestamp(ts string) (time.Time, error) {
	// Combined layouts from both implementations
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999Z", // nanosecond precision with 'Z'
		"2006-01-02T15:04:05.999999",
		"2006-01-02T15:04:05.000000Z", // microsecond precision with 'Z'
		"2006-01-02T15:04:05.000000",
		"2006-01-02T15:04:05.000Z", // millisecond precision with 'Z'
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05Z", // second precision with 'Z'
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05", // space separated
		"2006-01-02",          // date only
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, ts); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("could not parse timestamp: %s", ts)
}
