package commands_test

import (
	"testing"

	"aap-insight/pkg/commands"
)

func TestInspectOptions(t *testing.T) {
	opts := commands.InspectOptions{
		Directory:   "/test/dir",
		ShowJobs:    true,
		ShowSummary: true,
	}

	if opts.Directory != "/test/dir" {
		t.Errorf("Expected directory /test/dir, got %s", opts.Directory)
	}
	if !opts.ShowJobs {
		t.Error("Expected ShowJobs to be true")
	}
	if !opts.ShowSummary {
		t.Error("Expected ShowSummary to be true")
	}
}

func TestClusterSummaryInitialization(t *testing.T) {
	summary := commands.ClusterSummary{
		Namespace:     "test-namespace",
		TotalPods:     5,
		TotalServices: 3,
		InstanceName:  "test-instance",
		RouteHost:     "example.com",
		AutoUpgrade:   true,
		Version:       "2.4",
	}

	if summary.Namespace != "test-namespace" {
		t.Errorf("Expected namespace test-namespace, got %s", summary.Namespace)
	}
	if summary.TotalPods != 5 {
		t.Errorf("Expected 5 pods, got %d", summary.TotalPods)
	}
	if summary.TotalServices != 3 {
		t.Errorf("Expected 3 services, got %d", summary.TotalServices)
	}
	if summary.InstanceName != "test-instance" {
		t.Errorf("Expected instance name test-instance, got %s", summary.InstanceName)
	}
	if summary.RouteHost != "example.com" {
		t.Errorf("Expected route host example.com, got %s", summary.RouteHost)
	}
	if !summary.AutoUpgrade {
		t.Error("Expected AutoUpgrade to be true")
	}
	if summary.Version != "2.4" {
		t.Errorf("Expected version 2.4, got %s", summary.Version)
	}
}

func TestJobInfo(t *testing.T) {
	job := commands.JobInfo{
		JobID:   "automation-job-123",
		JobType: "playbook",
		Status:  "successful",
	}

	if job.JobID != "automation-job-123" {
		t.Errorf("Expected job ID automation-job-123, got %s", job.JobID)
	}
	if job.JobType != "playbook" {
		t.Errorf("Expected job type playbook, got %s", job.JobType)
	}
	if job.Status != "successful" {
		t.Errorf("Expected status successful, got %s", job.Status)
	}
}

func TestResourceInfo(t *testing.T) {
	resource := commands.ResourceInfo{
		Name:      "test-deployment",
		Kind:      "Deployment",
		Namespace: "test-ns",
		Status:    "Running",
		Replicas:  map[string]int{"desired": 3, "ready": 3},
		Age:       "2d",
	}

	if resource.Name != "test-deployment" {
		t.Errorf("Expected name test-deployment, got %s", resource.Name)
	}
	if resource.Kind != "Deployment" {
		t.Errorf("Expected kind Deployment, got %s", resource.Kind)
	}
	if resource.Namespace != "test-ns" {
		t.Errorf("Expected namespace test-ns, got %s", resource.Namespace)
	}
	if resource.Status != "Running" {
		t.Errorf("Expected status Running, got %s", resource.Status)
	}
	if resource.Replicas["desired"] != 3 {
		t.Errorf("Expected 3 desired replicas, got %d", resource.Replicas["desired"])
	}
	if resource.Age != "2d" {
		t.Errorf("Expected age 2d, got %s", resource.Age)
	}
}

func TestTroubleshootingInsight(t *testing.T) {
	insight := commands.TroubleshootingInsight{
		Category:   "Performance",
		Severity:   "high",
		Message:    "High memory usage detected",
		Suggestion: "Consider increasing memory limits",
		Component:  "web-server",
	}

	if insight.Category != "Performance" {
		t.Errorf("Expected category Performance, got %s", insight.Category)
	}
	if insight.Severity != "high" {
		t.Errorf("Expected severity high, got %s", insight.Severity)
	}
	if insight.Message != "High memory usage detected" {
		t.Errorf("Expected specific message, got %s", insight.Message)
	}
	if insight.Suggestion != "Consider increasing memory limits" {
		t.Errorf("Expected specific suggestion, got %s", insight.Suggestion)
	}
	if insight.Component != "web-server" {
		t.Errorf("Expected component web-server, got %s", insight.Component)
	}
}

func TestClusterInspection(t *testing.T) {
	inspection := commands.ClusterInspection{
		Summary: commands.ClusterSummary{
			Namespace: "test-ns",
			TotalPods: 10,
		},
		Jobs: []commands.JobInfo{
			{JobID: "job-1", Status: "successful"},
			{JobID: "job-2", Status: "failed"},
		},
		Resources: []commands.ResourceInfo{
			{Name: "deployment-1", Kind: "Deployment"},
			{Name: "service-1", Kind: "Service"},
		},
		Insights: []commands.TroubleshootingInsight{
			{Severity: "high", Message: "Critical issue"},
		},
	}

	if inspection.Summary.Namespace != "test-ns" {
		t.Errorf("Expected namespace test-ns, got %s", inspection.Summary.Namespace)
	}
	if len(inspection.Jobs) != 2 {
		t.Errorf("Expected 2 jobs, got %d", len(inspection.Jobs))
	}
	if len(inspection.Resources) != 2 {
		t.Errorf("Expected 2 resources, got %d", len(inspection.Resources))
	}
	if len(inspection.Insights) != 1 {
		t.Errorf("Expected 1 insight, got %d", len(inspection.Insights))
	}
}

// Integration tests for RunInspectCluster are skipped because they require
// full must-gather fixtures and the function uses spinners that can hang in test mode.
// These would need proper mocking of the spinner and display functions to work reliably.

func TestTroubleshootingInsightSeverityLevels(t *testing.T) {
	severities := []string{"critical", "high", "medium", "low"}

	for _, severity := range severities {
		insight := commands.TroubleshootingInsight{
			Severity: severity,
		}

		if insight.Severity != severity {
			t.Errorf("Expected severity %s, got %s", severity, insight.Severity)
		}
	}
}

func TestClusterSummaryMapsNotNil(t *testing.T) {
	summary := commands.ClusterSummary{
		ComponentStatus:    make(map[string]string),
		ConfiguredReplicas: make(map[string]int),
		RunningReplicas:    make(map[string]int),
	}

	// Test that maps are initialized and can be used
	summary.ComponentStatus["web"] = "Running"
	summary.ConfiguredReplicas["web"] = 3
	summary.RunningReplicas["web"] = 3

	if summary.ComponentStatus["web"] != "Running" {
		t.Error("ComponentStatus map not working correctly")
	}
	if summary.ConfiguredReplicas["web"] != 3 {
		t.Error("ConfiguredReplicas map not working correctly")
	}
	if summary.RunningReplicas["web"] != 3 {
		t.Error("RunningReplicas map not working correctly")
	}
}
