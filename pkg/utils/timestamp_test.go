package utils_test

import (
	"testing"
	"time"

	"aap-insight/pkg/utils"
)

// validateValidTime validates the results when a valid time is expected.
func validateValidTime(t *testing.T, parsedTime time.Time, timestampStr, expectedTimestamp string) {
	t.Helper()

	if parsedTime.IsZero() {
		t.Errorf("Expected valid time, but got zero time")
	}

	if timestampStr != expectedTimestamp {
		t.Errorf("Expected timestamp string %q, got %q", expectedTimestamp, timestampStr)
	}
}

// validateInvalidTime validates the results when an invalid time is expected.
func validateInvalidTime(t *testing.T, parsedTime time.Time, timestampStr, expectedTimestamp string) {
	t.Helper()

	if !parsedTime.IsZero() {
		t.Errorf("Expected zero time, but got %v", parsedTime)
	}

	if timestampStr != expectedTimestamp {
		t.Errorf("Expected empty timestamp string, got %q", timestampStr)
	}
}

func TestParseTimestampFromLogLine(t *testing.T) {
	tests := []struct {
		name              string
		logLine           string
		expectValidTime   bool
		expectedTimestamp string
	}{
		{
			name:              "ISO 8601 with nanoseconds and Z",
			logLine:           "2023-01-15T10:30:45.123456789Z INFO Application started",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15T10:30:45.123456789Z",
		},
		{
			name:              "ISO 8601 with milliseconds",
			logLine:           "2023-01-15T10:30:45.123Z ERROR Something went wrong",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15T10:30:45.123Z",
		},
		{
			name:              "ISO 8601 without fractional seconds",
			logLine:           "2023-01-15T10:30:45Z WARNING High memory usage",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15T10:30:45Z",
		},
		{
			name:              "RFC 3339 with timezone offset",
			logLine:           "2023-01-15T10:30:45+00:00 INFO Process started",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15T10:30:45+00:00",
		},
		{
			name:              "RFC 3339 with different timezone",
			logLine:           "2023-01-15T10:30:45-05:00 DEBUG Debug message",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15T10:30:45-05:00",
		},
		{
			name:              "Date only",
			logLine:           "2023-01-15 Some log message",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15",
		},
		{
			name:              "Time only without date",
			logLine:           "10:30:45 Log message without date",
			expectValidTime:   false,
			expectedTimestamp: "",
		},
		{
			name:              "No timestamp",
			logLine:           "Just a plain log message",
			expectValidTime:   false,
			expectedTimestamp: "",
		},
		{
			name:              "Multiple timestamps - should get first",
			logLine:           "2023-01-15T10:30:45Z First 2023-01-15T11:30:45Z Second",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15T10:30:45Z",
		},
		{
			name:              "Timestamp at end of line",
			logLine:           "Log message at 2023-01-15T10:30:45Z",
			expectValidTime:   true,
			expectedTimestamp: "2023-01-15T10:30:45Z",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsedTime, timestampStr := utils.ParseTimestampFromLogLine(tt.logLine)

			if tt.expectValidTime {
				validateValidTime(t, parsedTime, timestampStr, tt.expectedTimestamp)
			} else {
				validateInvalidTime(t, parsedTime, timestampStr, tt.expectedTimestamp)
			}
		})
	}
}

// validateExpectedError validates that an error was returned when expected.
func validateExpectedError(t *testing.T, err error, timestamp string) {
	t.Helper()

	if err == nil {
		t.Errorf("Expected error for timestamp %q, but parsing succeeded", timestamp)
	}
}

// validateSuccessfulParse validates a successful parse result.
func validateSuccessfulParse(t *testing.T, err error, parsedTime time.Time, timestamp, expectedTime string) {
	t.Helper()

	if err != nil {
		t.Errorf("Unexpected error for timestamp %q: %v", timestamp, err)

		return
	}

	// For successful parses, compare with expected time
	if expectedTime != "" {
		validateParsedTimeMatches(t, parsedTime, expectedTime)
	}
}

// validateParsedTimeMatches validates that the parsed time matches the expected time.
func validateParsedTimeMatches(t *testing.T, parsedTime time.Time, expectedTimeStr string) {
	t.Helper()

	expectedTime, parseErr := time.Parse(time.RFC3339Nano, expectedTimeStr)
	if parseErr != nil {
		// Try parsing as RFC3339 without nano
		expectedTime, parseErr = time.Parse(time.RFC3339, expectedTimeStr)
		if parseErr != nil {
			t.Fatalf("Failed to parse expected time %q: %v", expectedTimeStr, parseErr)
		}
	}

	if !parsedTime.Equal(expectedTime) {
		t.Errorf("Expected time %v, got %v", expectedTime, parsedTime)
	}
}

func TestParseTimestamp(t *testing.T) {
	tests := []struct {
		name         string
		timestamp    string
		expectError  bool
		expectedTime string // Expected time in RFC3339 format for comparison
	}{
		{
			name:         "ISO 8601 with nanoseconds",
			timestamp:    "2023-01-15T10:30:45.123456789Z",
			expectError:  false,
			expectedTime: "2023-01-15T10:30:45.123456789Z",
		},
		{
			name:         "ISO 8601 with milliseconds",
			timestamp:    "2023-01-15T10:30:45.123Z",
			expectError:  false,
			expectedTime: "2023-01-15T10:30:45.123Z",
		},
		{
			name:         "ISO 8601 without fractional seconds",
			timestamp:    "2023-01-15T10:30:45Z",
			expectError:  false,
			expectedTime: "2023-01-15T10:30:45Z",
		},
		{
			name:         "RFC 3339 with timezone",
			timestamp:    "2023-01-15T10:30:45+05:30",
			expectError:  false,
			expectedTime: "2023-01-15T10:30:45+05:30",
		},
		{
			name:         "Date only YYYY-MM-DD",
			timestamp:    "2023-01-15",
			expectError:  false,
			expectedTime: "2023-01-15T00:00:00Z",
		},
		{
			name:         "Date with different format",
			timestamp:    "2023/01/15",
			expectError:  true, // This format is not currently supported
			expectedTime: "",
		},
		{
			name:         "Date with dots",
			timestamp:    "2023.01.15",
			expectError:  true, // This format is not currently supported
			expectedTime: "",
		},
		{
			name:        "Invalid format",
			timestamp:   "not-a-timestamp",
			expectError: true,
		},
		{
			name:        "Empty string",
			timestamp:   "",
			expectError: true,
		},
		{
			name:        "Partial timestamp",
			timestamp:   "2023-01",
			expectError: true,
		},
		{
			name:        "Invalid date",
			timestamp:   "2023-13-45",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsedTime, err := utils.ParseTimestamp(tt.timestamp)

			if tt.expectError {
				validateExpectedError(t, err, tt.timestamp)
			} else {
				validateSuccessfulParse(t, err, parsedTime, tt.timestamp, tt.expectedTime)
			}
		})
	}
}

func TestParseTimestampEdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		timestamp string
		check     func(time.Time, error) bool
		desc      string
	}{
		{
			name:      "leap year date",
			timestamp: "2024-02-29T12:00:00Z",
			check: func(t time.Time, err error) bool {
				return err == nil && t.Year() == 2024 && t.Month() == 2 && t.Day() == 29
			},
			desc: "should parse leap year date correctly",
		},
		{
			name:      "end of year",
			timestamp: "2023-12-31T23:59:59Z",
			check: func(t time.Time, err error) bool {
				return err == nil && t.Year() == 2023 && t.Month() == 12 && t.Day() == 31
			},
			desc: "should parse end of year correctly",
		},
		{
			name:      "start of year",
			timestamp: "2023-01-01T00:00:00Z",
			check: func(t time.Time, err error) bool {
				return err == nil && t.Year() == 2023 && t.Month() == 1 && t.Day() == 1
			},
			desc: "should parse start of year correctly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsedTime, err := utils.ParseTimestamp(tt.timestamp)
			if !tt.check(parsedTime, err) {
				t.Errorf("%s: failed for timestamp %q", tt.desc, tt.timestamp)
			}
		})
	}
}

func TestParseTimestampFromLogLinePerformance(t *testing.T) {
	// Test with a large number of log lines to ensure reasonable performance
	logLines := []string{
		"2023-01-15T10:30:45.123456789Z INFO Application started",
		"2023-01-15T10:30:46.123456789Z ERROR Database connection failed",
		"2023-01-15T10:30:47.123456789Z WARNING Memory usage high",
		"2023-01-15T10:30:48.123456789Z DEBUG Processing request",
		"Plain log line without timestamp",
	}

	// Run parsing multiple times to test performance
	iterations := 1000
	for i := 0; i < iterations; i++ {
		for _, line := range logLines {
			_, _ = utils.ParseTimestampFromLogLine(line)
		}
	}

	// If we get here without timeout, performance is acceptable
	t.Logf("Successfully parsed %d log lines %d times", len(logLines), iterations)
}

func TestTimestampFormatsComprehensive(t *testing.T) {
	// Test various timestamp formats that might appear in real logs
	formats := []struct {
		timestamp  string
		shouldWork bool
	}{
		// Kubernetes/Docker logs
		{"2023-01-15T10:30:45.123456789Z", true},
		{"2023-01-15T10:30:45.123Z", true},

		// Application logs
		{"2023-01-15 10:30:45", true},
		{"2023/01/15 10:30:45", false}, // Not currently supported

		// Syslog formats
		{"Jan 15 10:30:45", false}, // Month name not supported yet

		// Custom formats
		{"2023.01.15", false}, // Not currently supported
		{"2023-01-15", true},

		// Invalid formats
		{"15-01-2023", false}, // Wrong order
		{"2023", false},       // Too short
		{"25:61:99", false},   // Invalid time
	}

	for _, format := range formats {
		t.Run(format.timestamp, func(t *testing.T) {
			_, err := utils.ParseTimestamp(format.timestamp)
			if format.shouldWork && err != nil {
				t.Errorf("Expected %q to parse successfully, but got error: %v", format.timestamp, err)
			}

			if !format.shouldWork && err == nil {
				t.Errorf("Expected %q to fail parsing, but it succeeded", format.timestamp)
			}
		})
	}
}
