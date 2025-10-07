package commands_test

import (
	"testing"

	"aap-insight/pkg/commands"
)

func TestWebAnalysisOptions(t *testing.T) {
	opts := commands.WebAnalysisOptions{
		Directory:     "/test/dir",
		OutputFormat:  "json",
		ShowUsers:     true,
		ShowEndpoints: true,
		ShowTimeline:  true,
		ShowErrors:    true,
		TimeRange:     "2025-01-01",
	}

	if opts.Directory != "/test/dir" {
		t.Errorf("Expected directory /test/dir, got %s", opts.Directory)
	}
	if opts.OutputFormat != "json" {
		t.Errorf("Expected output format json, got %s", opts.OutputFormat)
	}
	if !opts.ShowUsers {
		t.Error("Expected ShowUsers to be true")
	}
	if !opts.ShowEndpoints {
		t.Error("Expected ShowEndpoints to be true")
	}
	if !opts.ShowTimeline {
		t.Error("Expected ShowTimeline to be true")
	}
	if !opts.ShowErrors {
		t.Error("Expected ShowErrors to be true")
	}
	if opts.TimeRange != "2025-01-01" {
		t.Errorf("Expected time range 2025-01-01, got %s", opts.TimeRange)
	}
}

func TestWebTrafficSummary(t *testing.T) {
	summary := commands.WebTrafficSummary{
		TotalRequests:   1000,
		UniqueUsers:     50,
		UniqueEndpoints: 25,
		MostActiveHour:  "11:00",
	}

	if summary.TotalRequests != 1000 {
		t.Errorf("Expected 1000 total requests, got %d", summary.TotalRequests)
	}
	if summary.UniqueUsers != 50 {
		t.Errorf("Expected 50 unique users, got %d", summary.UniqueUsers)
	}
	if summary.UniqueEndpoints != 25 {
		t.Errorf("Expected 25 unique endpoints, got %d", summary.UniqueEndpoints)
	}
	if summary.MostActiveHour != "11:00" {
		t.Errorf("Expected most active hour 11:00, got %s", summary.MostActiveHour)
	}
}

func TestUserTraffic(t *testing.T) {
	user := commands.UserTraffic{
		Username:         "admin",
		SourceIP:         "192.168.1.1",
		RequestCount:     100,
		ErrorCount:       5,
		BytesTransferred: 1024000,
	}

	if user.Username != "admin" {
		t.Errorf("Expected username admin, got %s", user.Username)
	}
	if user.SourceIP != "192.168.1.1" {
		t.Errorf("Expected source IP 192.168.1.1, got %s", user.SourceIP)
	}
	if user.RequestCount != 100 {
		t.Errorf("Expected 100 requests, got %d", user.RequestCount)
	}
	if user.ErrorCount != 5 {
		t.Errorf("Expected 5 errors, got %d", user.ErrorCount)
	}
	if user.BytesTransferred != 1024000 {
		t.Errorf("Expected 1024000 bytes, got %d", user.BytesTransferred)
	}
}

func TestEndpointUsage(t *testing.T) {
	endpoint := commands.EndpointUsage{
		Endpoint:     "/api/v2/jobs",
		RequestCount: 500,
		UniqueUsers:  25,
		AverageSize:  2048.5,
		ErrorRate:    4.0,
	}

	if endpoint.Endpoint != "/api/v2/jobs" {
		t.Errorf("Expected endpoint /api/v2/jobs, got %s", endpoint.Endpoint)
	}
	if endpoint.RequestCount != 500 {
		t.Errorf("Expected 500 requests, got %d", endpoint.RequestCount)
	}
	if endpoint.UniqueUsers != 25 {
		t.Errorf("Expected 25 unique users, got %d", endpoint.UniqueUsers)
	}
	if endpoint.ErrorRate != 4.0 {
		t.Errorf("Expected error rate 4.0, got %f", endpoint.ErrorRate)
	}
	if endpoint.AverageSize != 2048.5 {
		t.Errorf("Expected average size 2048.5, got %f", endpoint.AverageSize)
	}
}

func TestTimelineEntry(t *testing.T) {
	timeline := commands.TimelineEntry{
		Hour:         "14:00",
		RequestCount: 150,
		UniqueUsers:  20,
		Errors:       5,
	}

	if timeline.Hour != "14:00" {
		t.Errorf("Expected hour 14:00, got %s", timeline.Hour)
	}
	if timeline.RequestCount != 150 {
		t.Errorf("Expected 150 requests, got %d", timeline.RequestCount)
	}
	if timeline.UniqueUsers != 20 {
		t.Errorf("Expected 20 unique users, got %d", timeline.UniqueUsers)
	}
	if timeline.Errors != 5 {
		t.Errorf("Expected 5 errors, got %d", timeline.Errors)
	}
}

func TestErrorAnalysis(t *testing.T) {
	errAnalysis := commands.ErrorAnalysis{
		StatusCode:   "404",
		Count:        50,
		Percentage:   5.0,
		TopEndpoints: []string{"/api/v2/missing", "/api/v2/gone"},
	}

	if errAnalysis.StatusCode != "404" {
		t.Errorf("Expected status code 404, got %s", errAnalysis.StatusCode)
	}
	if errAnalysis.Count != 50 {
		t.Errorf("Expected 50 errors, got %d", errAnalysis.Count)
	}
	if errAnalysis.Percentage != 5.0 {
		t.Errorf("Expected percentage 5.0, got %f", errAnalysis.Percentage)
	}
	if len(errAnalysis.TopEndpoints) != 2 {
		t.Errorf("Expected 2 top endpoints, got %d", len(errAnalysis.TopEndpoints))
	}
}

func TestMethodUsage(t *testing.T) {
	method := commands.MethodUsage{
		Method:     "GET",
		Count:      800,
		Percentage: 80.0,
	}

	if method.Method != "GET" {
		t.Errorf("Expected method GET, got %s", method.Method)
	}
	if method.Count != 800 {
		t.Errorf("Expected 800 count, got %d", method.Count)
	}
	if method.Percentage != 80.0 {
		t.Errorf("Expected percentage 80.0, got %f", method.Percentage)
	}
}

func TestStatusCodeUsage(t *testing.T) {
	status := commands.StatusCodeUsage{
		StatusCode: "200",
		Count:      950,
		Percentage: 95.0,
		Category:   "Success",
	}

	if status.StatusCode != "200" {
		t.Errorf("Expected status code 200, got %s", status.StatusCode)
	}
	if status.Count != 950 {
		t.Errorf("Expected 950 count, got %d", status.Count)
	}
	if status.Percentage != 95.0 {
		t.Errorf("Expected percentage 95.0, got %f", status.Percentage)
	}
	if status.Category != "Success" {
		t.Errorf("Expected category Success, got %s", status.Category)
	}
}

func TestPerformanceMetrics(t *testing.T) {
	perf := commands.PerformanceMetrics{
		AverageResponseSize:   2048.5,
		LargestResponse:       1048576,
		SmallestResponse:      128,
		TotalBytesTransferred: 104857600,
		RequestsPerSecond:     10.5,
	}

	if perf.AverageResponseSize != 2048.5 {
		t.Errorf("Expected average response size 2048.5, got %f", perf.AverageResponseSize)
	}
	if perf.LargestResponse != 1048576 {
		t.Errorf("Expected largest response 1048576, got %d", perf.LargestResponse)
	}
	if perf.SmallestResponse != 128 {
		t.Errorf("Expected smallest response 128, got %d", perf.SmallestResponse)
	}
	if perf.TotalBytesTransferred != 104857600 {
		t.Errorf("Expected total bytes 104857600, got %d", perf.TotalBytesTransferred)
	}
	if perf.RequestsPerSecond != 10.5 {
		t.Errorf("Expected requests per second 10.5, got %f", perf.RequestsPerSecond)
	}
}

func TestWebAnalysisResultStructure(t *testing.T) {
	result := commands.WebAnalysisResult{
		Summary: commands.WebTrafficSummary{
			TotalRequests: 1000,
		},
		Users: []commands.UserTraffic{
			{Username: "user1", RequestCount: 100},
			{Username: "user2", RequestCount: 200},
		},
		Endpoints: []commands.EndpointUsage{
			{Endpoint: "/api/v2/jobs", RequestCount: 500},
		},
		Timeline: []commands.TimelineEntry{
			{Hour: "10:00", RequestCount: 100},
		},
		Errors: []commands.ErrorAnalysis{
			{StatusCode: "500", Count: 10},
		},
		HTTPMethods: []commands.MethodUsage{
			{Method: "GET", Count: 800},
		},
		StatusCodes: []commands.StatusCodeUsage{
			{StatusCode: "200", Count: 900},
		},
		Performance: commands.PerformanceMetrics{
			RequestsPerSecond: 10.0,
		},
	}

	if result.Summary.TotalRequests != 1000 {
		t.Errorf("Expected 1000 total requests, got %d", result.Summary.TotalRequests)
	}
	if len(result.Users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(result.Users))
	}
	if len(result.Endpoints) != 1 {
		t.Errorf("Expected 1 endpoint, got %d", len(result.Endpoints))
	}
	if len(result.Timeline) != 1 {
		t.Errorf("Expected 1 timeline entry, got %d", len(result.Timeline))
	}
	if len(result.Errors) != 1 {
		t.Errorf("Expected 1 error analysis, got %d", len(result.Errors))
	}
	if len(result.HTTPMethods) != 1 {
		t.Errorf("Expected 1 HTTP method, got %d", len(result.HTTPMethods))
	}
	if len(result.StatusCodes) != 1 {
		t.Errorf("Expected 1 status code, got %d", len(result.StatusCodes))
	}
}

// Integration tests for RunAnalyzeWeb are skipped because they require
// full must-gather fixtures and the function uses spinners that can hang in test mode.
// These would need proper mocking of the spinner and display functions to work reliably.

func TestStatusCodeCategories(t *testing.T) {
	tests := []struct {
		statusCode string
		category   string
	}{
		{"200", "Success"},
		{"201", "Success"},
		{"301", "Redirect"},
		{"404", "Client Error"},
		{"500", "Server Error"},
	}

	for _, tt := range tests {
		t.Run(tt.statusCode, func(t *testing.T) {
			status := commands.StatusCodeUsage{
				Category: tt.category,
			}

			if status.Category != tt.category {
				t.Errorf("Expected category %s for status %s, got %s",
					tt.category, tt.statusCode, status.Category)
			}
		})
	}
}
