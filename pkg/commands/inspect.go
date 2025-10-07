// Package commands provides command implementations for aap-insight.
package commands

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"aap-insight/pkg/analysis"
	"aap-insight/pkg/utils"

	"gopkg.in/yaml.v3"
)

const (
	// timestampLength represents the expected length of ISO timestamp strings.
	timestampLength = 30
	// minJobsForFiltering represents the minimum number of jobs before applying display limits.
	minJobsForFiltering = 2
	// hoursInDay represents the number of hours in a day.
	hoursInDay = 24
	// minutesInHour represents the number of minutes in an hour.
	minutesInHour = 60
	// maxJobsToDisplay represents the maximum number of jobs to display.
	maxJobsToDisplay = 20

	// Status strings.
	statusPartiallyReady = "Partially Ready"
	statusNotReady       = "Not Ready"

	// Emoji constants.
	emojiCheckMark = "✅"
	emojiCross     = "❌"
	emojiWarning   = "⚠️ "
	emojiInfo      = "ℹ️ "
	emojiRunning   = "🔄"
)

// InspectOptions holds configuration for cluster inspection.
type InspectOptions struct {
	Directory   string
	ShowJobs    bool
	ShowSummary bool
}

// ClusterInspection holds the results of cluster inspection.
type ClusterInspection struct {
	Summary   ClusterSummary           `json:"summary"`
	Jobs      []JobInfo                `json:"jobs,omitempty"`
	Resources []ResourceInfo           `json:"resources,omitempty"`
	Insights  []TroubleshootingInsight `json:"insights,omitempty"`
}

// ClusterSummary provides high-level cluster information.
type ClusterSummary struct {
	Namespace          string            `json:"namespace"`
	TotalPods          int               `json:"total_pods"`
	TotalServices      int               `json:"total_services"`
	ComponentStatus    map[string]string `json:"component_status"`
	ConfiguredReplicas map[string]int    `json:"configured_replicas"`
	RunningReplicas    map[string]int    `json:"running_replicas"`
	InstanceName       string            `json:"instance_name,omitempty"`
	RouteHost          string            `json:"route_host,omitempty"`
	AutoUpgrade        bool              `json:"auto_upgrade,omitempty"`
	Version            string            `json:"version,omitempty"`
}

// JobInfo represents automation job information.
type JobInfo struct {
	JobID       string    `json:"job_id"`
	JobType     string    `json:"job_type"`
	Status      string    `json:"status"`
	Timestamp   time.Time `json:"timestamp"`
	Duration    string    `json:"duration,omitempty"`
	ProjectID   string    `json:"project_id,omitempty"`
	InventoryID string    `json:"inventory_id,omitempty"`
}

// ResourceInfo represents Kubernetes resource information.
type ResourceInfo struct {
	Name      string            `json:"name"`
	Kind      string            `json:"kind"`
	Namespace string            `json:"namespace"`
	Status    string            `json:"status"`
	Replicas  map[string]int    `json:"replicas,omitempty"`
	Age       string            `json:"age"`
	Labels    map[string]string `json:"labels,omitempty"`
}

// TroubleshootingInsight provides actionable troubleshooting information.
type TroubleshootingInsight struct {
	Category   string `json:"category"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
	Component  string `json:"component"`
}

// RunInspectCluster performs comprehensive cluster inspection for troubleshooting.
func RunInspectCluster(options InspectOptions) error {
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

	// Process each must-gather directory
	allInspections := make([]ClusterInspection, 0, len(mustGatherPaths))

	for i, mgPath := range mustGatherPaths {
		spinner.Stop()
		spinner = utils.NewSpinner()
		spinner.Start(fmt.Sprintf("Processing directory %d/%d...", i+1, len(mustGatherPaths)))

		inspection, err := inspectMustGatherDirectory(mgPath, options)
		if err != nil {
			spinner.Stop()
			fmt.Fprintf(os.Stderr, "Warning: Failed to inspect %s: %v\n", mgPath, err)

			continue
		}

		allInspections = append(allInspections, *inspection)
	}

	spinner.Stop()

	if len(allInspections) == 0 {
		return fmt.Errorf("no valid must-gather data found")
	}

	// Display results
	return displayInspectionResults(allInspections, options)
}

// inspectMustGatherDirectory inspects a single must-gather directory.
func inspectMustGatherDirectory(mgPath string, options InspectOptions) (*ClusterInspection, error) {
	actualPath, err := findMustGatherPath(mgPath)
	if err != nil {
		return nil, err
	}

	inspection, err := createBaseInspection(actualPath)
	if err != nil {
		return nil, err
	}

	populateOptionalData(inspection, actualPath, options)

	inspection.Insights = generateTroubleshootingInsights(inspection)

	return inspection, nil
}

// findMustGatherPath locates the actual must-gather directory structure.
func findMustGatherPath(mgPath string) (string, error) {
	var actualPath string

	err := filepath.WalkDir(mgPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() && strings.Contains(path, "namespaces") {
			actualPath = filepath.Dir(path)

			return filepath.SkipAll
		}

		return nil
	})
	if err != nil {
		return "", fmt.Errorf("error finding namespaces directory: %w", err)
	}

	if actualPath == "" {
		return "", fmt.Errorf("no namespaces directory found in %s", mgPath)
	}

	return actualPath, nil
}

// createBaseInspection creates a ClusterInspection with the basic cluster summary.
func createBaseInspection(actualPath string) (*ClusterInspection, error) {
	summary, err := extractClusterSummary(actualPath)
	if err != nil {
		return nil, fmt.Errorf("error extracting cluster summary: %w", err)
	}

	return &ClusterInspection{Summary: *summary}, nil
}

// populateOptionalData adds optional data to the inspection based on options.
func populateOptionalData(inspection *ClusterInspection, actualPath string, options InspectOptions) {
	if options.ShowJobs {
		if jobs, err := extractJobInfo(actualPath); err == nil {
			inspection.Jobs = jobs
		}
	}

	// Always load resources
	if resources, err := extractResourceInfo(actualPath); err == nil {
		inspection.Resources = resources
	}
}

// extractClusterSummary extracts high-level cluster information.
func extractClusterSummary(mgPath string) (*ClusterSummary, error) {
	summary := &ClusterSummary{
		ComponentStatus:    make(map[string]string),
		ConfiguredReplicas: make(map[string]int),
		RunningReplicas:    make(map[string]int),
	}

	namespacePath, err := extractNamespace(mgPath, summary)
	if err != nil {
		return nil, err
	}

	extractAutomationControllerData(namespacePath, summary)
	extractPodData(namespacePath, summary)
	extractDeploymentData(namespacePath, summary)
	extractRouteData(namespacePath, summary)

	return summary, nil
}

// extractNamespace finds and sets the namespace for the cluster summary.
func extractNamespace(mgPath string, summary *ClusterSummary) (string, error) {
	namespacePath := filepath.Join(mgPath, "namespaces")
	namespaces, err := os.ReadDir(namespacePath)
	if err != nil {
		return "", fmt.Errorf("error reading namespaces: %w", err)
	}

	if len(namespaces) > 0 {
		summary.Namespace = namespaces[0].Name()
	}

	return namespacePath, nil
}

// extractAutomationControllerData extracts configuration from AutomationController.
func extractAutomationControllerData(namespacePath string, summary *ClusterSummary) {
	acConfigPath := filepath.Join(namespacePath, summary.Namespace,
		"automationcontroller.ansible.com", "automationcontrollers")
	if _, err := os.Stat(acConfigPath); err == nil {
		if acInfo, err := extractAutomationControllerInfo(acConfigPath); err == nil {
			summary.InstanceName = acInfo.Name
			summary.RouteHost = acInfo.RouteHost
			summary.AutoUpgrade = acInfo.AutoUpgrade
			summary.Version = acInfo.Version
			summary.ConfiguredReplicas["web"] = acInfo.WebReplicas
			summary.ConfiguredReplicas["task"] = acInfo.TaskReplicas
		}
	}
}

// extractPodData counts pods and extracts running replica information.
func extractPodData(namespacePath string, summary *ClusterSummary) {
	podsPath := filepath.Join(namespacePath, summary.Namespace, "pods")
	if _, err := os.Stat(podsPath); err == nil {
		if pods, err := os.ReadDir(podsPath); err == nil {
			summary.TotalPods = len(pods)
			summary.RunningReplicas = countRunningReplicas(pods)
		}
	}
}

// extractDeploymentData extracts deployment status information.
func extractDeploymentData(namespacePath string, summary *ClusterSummary) {
	deploymentsPath := filepath.Join(namespacePath, summary.Namespace, "apps", "deployments.yaml")
	if _, err := os.Stat(deploymentsPath); err == nil {
		if deploymentInfo, err := extractDeploymentInfo(deploymentsPath); err == nil {
			for name, status := range deploymentInfo {
				summary.ComponentStatus[name] = status
			}
		}
	}
}

// extractRouteData extracts route information if not already set.
func extractRouteData(namespacePath string, summary *ClusterSummary) {
	if summary.RouteHost == "" {
		routesPath := filepath.Join(namespacePath, summary.Namespace, "route.openshift.io", "routes.yaml")
		if _, err := os.Stat(routesPath); err == nil {
			if routeHost, err := extractRouteHost(routesPath, summary.InstanceName); err == nil && routeHost != "" {
				summary.RouteHost = routeHost
			}
		}
	}
}

// AutomationControllerInfo holds AutomationController configuration details.
type AutomationControllerInfo struct {
	Name         string
	RouteHost    string
	AutoUpgrade  bool
	WebReplicas  int
	TaskReplicas int
	Version      string
}

// extractAutomationControllerInfo extracts AutomationController configuration.
func extractAutomationControllerInfo(acPath string) (*AutomationControllerInfo, error) {
	files, err := os.ReadDir(acPath)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".yaml") {
			continue
		}

		info, err := parseAutomationControllerFile(acPath, file.Name())
		if err != nil {
			continue
		}

		if info != nil {
			return info, nil
		}
	}

	return nil, fmt.Errorf("no AutomationController configuration found")
}

// parseAutomationControllerFile parses a single AC YAML file.
func parseAutomationControllerFile(acPath, filename string) (*AutomationControllerInfo, error) {
	content, err := os.ReadFile(filepath.Join(acPath, filename))
	if err != nil {
		return nil, err
	}

	var acConfig map[string]interface{}
	if err := yaml.Unmarshal(content, &acConfig); err != nil {
		return nil, err
	}

	info := &AutomationControllerInfo{}

	extractACMetadata(info, acConfig)
	extractACSpec(info, acConfig)
	extractACStatus(info, acConfig)

	return info, nil
}

// extractACMetadata extracts metadata from AC configuration.
func extractACMetadata(info *AutomationControllerInfo, acConfig map[string]interface{}) {
	metadata, ok := acConfig["metadata"].(map[string]interface{})
	if !ok {
		return
	}

	if name, ok := metadata["name"].(string); ok {
		info.Name = name
	}
}

// extractACSpec extracts spec information from AC configuration.
func extractACSpec(info *AutomationControllerInfo, acConfig map[string]interface{}) {
	spec, ok := acConfig["spec"].(map[string]interface{})
	if !ok {
		return
	}

	if routeHost, ok := spec["route_host"].(string); ok {
		info.RouteHost = routeHost
	}

	if autoUpgrade, ok := spec["auto_upgrade"].(bool); ok {
		info.AutoUpgrade = autoUpgrade
	}

	// Check for web replicas (can be 'web_replicas' or just 'replicas')
	if webReplicas, ok := spec["web_replicas"].(int); ok {
		info.WebReplicas = webReplicas
	} else if replicas, ok := spec["replicas"].(int); ok {
		info.WebReplicas = replicas
	}

	if taskReplicas, ok := spec["task_replicas"].(int); ok {
		info.TaskReplicas = taskReplicas
	}
}

// extractACStatus extracts status information from AC configuration.
func extractACStatus(info *AutomationControllerInfo, acConfig map[string]interface{}) {
	status, ok := acConfig["status"].(map[string]interface{})
	if !ok {
		return
	}

	if version, ok := status["version"].(string); ok {
		info.Version = version
	}
}

// extractRouteHost extracts the route host from routes.yaml file.
func extractRouteHost(routesPath, instanceName string) (string, error) {
	content, err := os.ReadFile(routesPath)
	if err != nil {
		return "", err
	}

	var routes map[string]interface{}
	if err := yaml.Unmarshal(content, &routes); err != nil {
		return "", err
	}

	return findRouteHostInItems(routes, instanceName)
}

// findRouteHostInItems searches for route host in route items.
func findRouteHostInItems(routes map[string]interface{}, instanceName string) (string, error) {
	items, ok := routes["items"].([]interface{})
	if !ok {
		return "", nil
	}

	for _, item := range items {
		route, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		if isMatchingRoute(route, instanceName) {
			if host := extractHostFromRouteSpec(route); host != "" {
				return host, nil
			}
		}
	}

	return "", nil
}

// isMatchingRoute checks if route matches our instance criteria.
func isMatchingRoute(route map[string]interface{}, instanceName string) bool {
	routeName := extractRouteNameFromMetadata(route)

	return routeName == instanceName ||
		(instanceName != "" && strings.Contains(routeName, instanceName)) ||
		isAutomationControllerRoute(route)
}

// extractRouteNameFromMetadata extracts route name from metadata.
func extractRouteNameFromMetadata(route map[string]interface{}) string {
	metadata, ok := route["metadata"].(map[string]interface{})
	if !ok {
		return ""
	}

	name, ok := metadata["name"].(string)
	if !ok {
		return ""
	}

	return name
}

// extractHostFromRouteSpec extracts host from route spec.
func extractHostFromRouteSpec(route map[string]interface{}) string {
	spec, ok := route["spec"].(map[string]interface{})
	if !ok {
		return ""
	}

	host, ok := spec["host"].(string)
	if !ok {
		return ""
	}

	return host
}

// isAutomationControllerRoute checks if a route belongs to an automation controller.
func isAutomationControllerRoute(route map[string]interface{}) bool {
	if metadata, ok := route["metadata"].(map[string]interface{}); ok {
		if labels, ok := metadata["labels"].(map[string]interface{}); ok {
			if component, ok := labels["app.kubernetes.io/component"].(string); ok {
				return component == "automationcontroller"
			}
		}
	}

	return false
}

// countRunningReplicas counts running replicas by component type.
func countRunningReplicas(pods []os.DirEntry) map[string]int {
	replicas := make(map[string]int)

	// Compile regex patterns for better matching
	// Matches: {instance-name}-web-{deployment-hash} or {instance-name}-web
	webPattern := regexp.MustCompile(`^[^-]+-web(-|$)`)
	// Matches: {instance-name}-task-{deployment-hash} or {instance-name}-task
	taskPattern := regexp.MustCompile(`^[^-]+-task(-|$)`)

	for _, pod := range pods {
		podName := pod.Name()

		// Match web components (any-instance-web-*, any-instance-web)
		switch {
		case webPattern.MatchString(podName):
			replicas["web"]++
		case taskPattern.MatchString(podName):
			replicas["task"]++
		case strings.Contains(podName, "operator"):
			replicas["operator"]++
		case strings.Contains(podName, "postgres"):
			replicas["postgres"]++
		case strings.Contains(podName, "redis"):
			replicas["redis"]++
		}
	}

	return replicas
}

// extractDeploymentInfo extracts deployment status information.
func extractDeploymentInfo(deploymentsPath string) (map[string]string, error) {
	content, err := os.ReadFile(deploymentsPath)
	if err != nil {
		return nil, err
	}

	var deployments map[string]interface{}
	if err := yaml.Unmarshal(content, &deployments); err != nil {
		return nil, err
	}

	return extractDeploymentStatusFromItems(deployments)
}

// extractDeploymentStatusFromItems extracts status from deployment items.
func extractDeploymentStatusFromItems(deployments map[string]interface{}) (map[string]string, error) {
	status := make(map[string]string)

	items, ok := deployments["items"].([]interface{})
	if !ok {
		return status, nil
	}

	for _, item := range items {
		deployment, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		name := extractDeploymentName(deployment)
		if name == "" {
			continue
		}

		deploymentStatus := extractDeploymentAvailabilityStatus(deployment)
		if deploymentStatus != "" {
			status[name] = deploymentStatus
		}
	}

	return status, nil
}

// extractDeploymentName extracts deployment name from metadata.
func extractDeploymentName(deployment map[string]interface{}) string {
	metadata, ok := deployment["metadata"].(map[string]interface{})
	if !ok {
		return ""
	}

	name, ok := metadata["name"].(string)
	if !ok {
		return ""
	}

	return name
}

// extractDeploymentAvailabilityStatus extracts the Available condition status.
func extractDeploymentAvailabilityStatus(deployment map[string]interface{}) string {
	deployStatus, ok := deployment["status"].(map[string]interface{})
	if !ok {
		return ""
	}

	conditions, ok := deployStatus["conditions"].([]interface{})
	if !ok {
		return ""
	}

	for _, condition := range conditions {
		cond, ok := condition.(map[string]interface{})
		if !ok {
			continue
		}

		condType, ok := cond["type"].(string)
		if !ok || condType != "Available" {
			continue
		}

		condStatus, ok := cond["status"].(string)
		if ok {
			return condStatus
		}
	}

	return ""
}

// extractJobInfo extracts job information from task container logs.
func extractJobInfo(mgPath string) ([]JobInfo, error) {
	var jobs []JobInfo

	// Find task container logs
	namespacePath := filepath.Join(mgPath, "namespaces")
	err := filepath.WalkDir(namespacePath, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if strings.Contains(path, "tower-task") && strings.HasSuffix(path, "current.log") {
			taskJobs, err := parseTaskLogForJobs(path)
			if err == nil {
				jobs = append(jobs, taskJobs...)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Sort jobs by timestamp (most recent first)
	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].Timestamp.After(jobs[j].Timestamp)
	})

	return jobs, nil
}

// parseTaskLogForJobs parses task container logs to extract job information.
func parseTaskLogForJobs(logPath string) ([]JobInfo, error) {
	content, err := os.ReadFile(logPath)
	if err != nil {
		return nil, err
	}

	var (
		jobs  []JobInfo
		lines = strings.Split(string(content), "\n")
	)

	for _, line := range lines {
		if strings.Contains(line, "awx.analytics.job_lifecycle") {
			job := parseJobLifecycleLine(line)
			if job != nil {
				jobs = append(jobs, *job)
			}
		}
	}

	return jobs, nil
}

// extractTimestampFromLine extracts timestamp from log line.
func extractTimestampFromLine(line string) time.Time {
	// Example: "2025-09-10T00:35:23.826835649Z"
	if len(line) > timestampLength {
		timeStr := line[0:timestampLength]
		if t, err := time.Parse("2006-01-02T15:04:05.000000000Z", timeStr); err == nil {
			return t
		}
	}

	return time.Time{}
}

// parseJobLifecycleLine parses a job lifecycle log line.
func parseJobLifecycleLine(line string) *JobInfo {
	// Example: "awx.analytics.job_lifecycle projectupdate-53708907 stats wrapup finished"
	timestamp := extractTimestampFromLine(line)

	idx := strings.Index(line, "job_lifecycle ")
	if idx == -1 {
		return nil
	}

	lifecyclePart := line[idx+14:]
	parts := strings.Fields(lifecyclePart)

	if len(parts) < minJobsForFiltering {
		return nil
	}

	jobWithID := parts[0]
	status := strings.Join(parts[1:], " ")

	// Extract job type and ID
	var jobType, jobID string
	if dashIdx := strings.LastIndex(jobWithID, "-"); dashIdx != -1 {
		jobType = jobWithID[:dashIdx]
		jobID = jobWithID[dashIdx+1:]
	}

	if jobID == "" {
		return nil
	}

	return &JobInfo{
		JobID:     jobID,
		JobType:   jobType,
		Status:    status,
		Timestamp: timestamp,
	}
}

// extractResourceInfo extracts Kubernetes resource information.
func extractResourceInfo(mgPath string) ([]ResourceInfo, error) {
	var resources []ResourceInfo

	// Extract deployment information
	namespacePath := filepath.Join(mgPath, "namespaces")
	namespaceDirs, err := os.ReadDir(namespacePath)
	if err != nil {
		return nil, err
	}

	for _, nsDir := range namespaceDirs {
		if !nsDir.IsDir() {
			continue
		}

		nsPath := filepath.Join(namespacePath, nsDir.Name())

		// Read deployments
		deploymentsPath := filepath.Join(nsPath, "apps", "deployments.yaml")
		if deployments, err := parseDeployments(deploymentsPath, nsDir.Name()); err == nil {
			resources = append(resources, deployments...)
		}

		// Read services
		servicesPath := filepath.Join(nsPath, "core", "services.yaml")
		if services, err := parseServices(servicesPath, nsDir.Name()); err == nil {
			resources = append(resources, services...)
		}
	}

	return resources, nil
}

// parseDeployments parses deployment YAML file.
func parseDeployments(deploymentsPath, namespace string) ([]ResourceInfo, error) {
	deployments, err := loadDeploymentsYAML(deploymentsPath)
	if err != nil {
		return nil, err
	}

	var resources []ResourceInfo

	if items, ok := deployments["items"].([]interface{}); ok {
		for _, item := range items {
			if deployment, ok := item.(map[string]interface{}); ok {
				resource := parseDeploymentResource(deployment, namespace)
				resources = append(resources, resource)
			}
		}
	}

	return resources, nil
}

// loadDeploymentsYAML loads and unmarshals the deployments YAML file.
func loadDeploymentsYAML(deploymentsPath string) (map[string]interface{}, error) {
	content, err := os.ReadFile(deploymentsPath)
	if err != nil {
		return nil, err
	}

	var deployments map[string]interface{}
	if err := yaml.Unmarshal(content, &deployments); err != nil {
		return nil, err
	}

	return deployments, nil
}

// parseDeploymentResource extracts ResourceInfo from a single deployment.
func parseDeploymentResource(deployment map[string]interface{}, namespace string) ResourceInfo {
	resource := ResourceInfo{
		Kind:      "Deployment",
		Namespace: namespace,
		Replicas:  make(map[string]int),
	}

	extractDeploymentMetadata(&resource, deployment)
	extractDeploymentSpec(&resource, deployment)
	extractDeploymentStatus(&resource, deployment)

	return resource
}

// extractDeploymentMetadata extracts metadata fields from deployment.
func extractDeploymentMetadata(resource *ResourceInfo, deployment map[string]interface{}) {
	metadata, ok := deployment["metadata"].(map[string]interface{})
	if !ok {
		return
	}

	if name, ok := metadata["name"].(string); ok {
		resource.Name = name
	}

	if creationTimestamp, ok := metadata["creationTimestamp"].(string); ok {
		if t, err := time.Parse(time.RFC3339, creationTimestamp); err == nil {
			resource.Age = formatAge(time.Since(t))
		}
	}

	if labels, ok := metadata["labels"].(map[string]interface{}); ok {
		resource.Labels = make(map[string]string)

		for k, v := range labels {
			if str, ok := v.(string); ok {
				resource.Labels[k] = str
			}
		}
	}
}

// extractDeploymentSpec extracts spec fields from deployment.
func extractDeploymentSpec(resource *ResourceInfo, deployment map[string]interface{}) {
	if spec, ok := deployment["spec"].(map[string]interface{}); ok {
		if replicas, ok := spec["replicas"].(int); ok {
			resource.Replicas["desired"] = replicas
		}
	}
}

// extractDeploymentStatus extracts status fields and determines overall status.
func extractDeploymentStatus(resource *ResourceInfo, deployment map[string]interface{}) {
	status, ok := deployment["status"].(map[string]interface{})
	if !ok {
		resource.Status = statusNotReady

		return
	}

	if readyReplicas, ok := status["readyReplicas"].(int); ok {
		resource.Replicas["ready"] = readyReplicas
	}

	if availableReplicas, ok := status["availableReplicas"].(int); ok {
		resource.Replicas["available"] = availableReplicas
	}

	desired := resource.Replicas["desired"]
	available := resource.Replicas["available"]

	switch {
	case available == desired && desired > 0:
		resource.Status = "Ready"
	case available > 0:
		resource.Status = statusPartiallyReady
	default:
		resource.Status = statusNotReady
	}
}

// parseServices parses services YAML file.
func parseServices(servicesPath, namespace string) ([]ResourceInfo, error) {
	content, err := os.ReadFile(servicesPath)
	if err != nil {
		return nil, err
	}

	var services map[string]interface{}
	if err := yaml.Unmarshal(content, &services); err != nil {
		return nil, err
	}

	var resources []ResourceInfo

	if items, ok := services["items"].([]interface{}); ok {
		for _, item := range items {
			if resource := processServiceItem(item, namespace); resource != nil {
				resources = append(resources, *resource)
			}
		}
	}

	return resources, nil
}

// processServiceItem processes a single service item and returns a ResourceInfo.
func processServiceItem(item interface{}, namespace string) *ResourceInfo {
	service, ok := item.(map[string]interface{})
	if !ok {
		return nil
	}

	resource := ResourceInfo{
		Kind:      "Service",
		Namespace: namespace,
		Status:    "Active", // Services are typically always active if they exist
	}

	// Extract metadata
	if metadata, ok := service["metadata"].(map[string]interface{}); ok {
		if name, ok := metadata["name"].(string); ok {
			resource.Name = name
		}

		if creationTimestamp, ok := metadata["creationTimestamp"].(string); ok {
			if t, err := time.Parse(time.RFC3339, creationTimestamp); err == nil {
				resource.Age = formatAge(time.Since(t))
			}
		}
	}

	return &resource
}

// formatAge formats a duration into a human-readable age string.
func formatAge(d time.Duration) string {
	days := int(d.Hours() / hoursInDay)
	hours := int(d.Hours()) % hoursInDay
	minutes := int(d.Minutes()) % minutesInHour

	if days > 0 {
		return fmt.Sprintf("%dd", days)
	}

	if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}

	return fmt.Sprintf("%dm", minutes)
}

// generateTroubleshootingInsights generates actionable troubleshooting insights.
func generateTroubleshootingInsights(inspection *ClusterInspection) []TroubleshootingInsight {
	var insights []TroubleshootingInsight

	insights = append(insights, checkReplicaMismatches(inspection)...)
	insights = append(insights, checkComponentStatus(inspection)...)
	insights = append(insights, checkResourceIssues(inspection)...)
	insights = append(insights, checkJobIssues(inspection)...)

	return insights
}

// checkReplicaMismatches checks for replica count mismatches.
func checkReplicaMismatches(inspection *ClusterInspection) []TroubleshootingInsight {
	var insights []TroubleshootingInsight

	for component, configured := range inspection.Summary.ConfiguredReplicas {
		if running, exists := inspection.Summary.RunningReplicas[component]; exists {
			if running != configured {
				severity := "medium"
				if running == 0 {
					severity = "critical"
				} else if running < configured/2 {
					severity = "high"
				}

				insights = append(insights, TroubleshootingInsight{
					Category:  "Resource Availability",
					Severity:  severity,
					Component: component,
					Message: fmt.Sprintf("%s component has %d running replicas but %d configured",
						component, running, configured),
					Suggestion: fmt.Sprintf("Check %s pod status and resource constraints. "+
						"Verify if nodes have sufficient resources.", component),
				})
			}
		}
	}

	return insights
}

// checkComponentStatus checks deployment component availability status.
func checkComponentStatus(inspection *ClusterInspection) []TroubleshootingInsight {
	var insights []TroubleshootingInsight

	for component, status := range inspection.Summary.ComponentStatus {
		if status != "True" {
			insights = append(insights, TroubleshootingInsight{
				Category:   "Component Health",
				Severity:   "high",
				Component:  component,
				Message:    fmt.Sprintf("%s deployment is not in available state (status: %s)", component, status),
				Suggestion: "Check deployment events and pod logs for error details",
			})
		}
	}

	return insights
}

// checkResourceIssues checks for resource readiness issues.
func checkResourceIssues(inspection *ClusterInspection) []TroubleshootingInsight {
	var insights []TroubleshootingInsight

	for _, resource := range inspection.Resources {
		if resource.Status == statusNotReady {
			insights = append(insights, TroubleshootingInsight{
				Category:   "Resource Issues",
				Severity:   "high",
				Component:  resource.Name,
				Message:    fmt.Sprintf("%s %s is not ready", resource.Kind, resource.Name),
				Suggestion: "Check resource events, logs, and dependent services",
			})
		} else if resource.Status == statusPartiallyReady {
			insights = append(insights, TroubleshootingInsight{
				Category:   "Resource Issues",
				Severity:   "medium",
				Component:  resource.Name,
				Message:    fmt.Sprintf("%s %s is partially ready", resource.Kind, resource.Name),
				Suggestion: "Some replicas may be failing - check pod status and logs",
			})
		}
	}

	return insights
}

// checkJobIssues checks for job execution problems.
func checkJobIssues(inspection *ClusterInspection) []TroubleshootingInsight {
	var insights []TroubleshootingInsight

	if len(inspection.Jobs) == 0 {
		return insights
	}

	failedJobs := 0

	for _, job := range inspection.Jobs {
		if strings.Contains(strings.ToLower(job.Status), "failed") ||
			strings.Contains(strings.ToLower(job.Status), "error") {
			failedJobs++
		}
	}

	if failedJobs > 0 {
		insights = append(insights, TroubleshootingInsight{
			Category:   "Job Execution",
			Severity:   "medium",
			Component:  "Jobs",
			Message:    fmt.Sprintf("%d jobs have failed or contain errors", failedJobs),
			Suggestion: "Review job logs for specific error details and check resource availability",
		})
	}

	return insights
}

// displayInspectionResults displays the inspection results.
func displayInspectionResults(inspections []ClusterInspection, options InspectOptions) error {
	// Display results for each inspection
	for i, inspection := range inspections {
		if len(inspections) > 1 {
			fmt.Printf("\n=== Must-Gather Directory %d ===\n", i+1)
		}

		// Always show summary
		displaySummary(inspection.Summary)

		// Show insights
		if len(inspection.Insights) > 0 {
			displayInsights(inspection.Insights)
		}

		// Show jobs if requested
		if options.ShowJobs && len(inspection.Jobs) > 0 {
			displayJobs(inspection.Jobs)
		}

		// Always show resources
		if len(inspection.Resources) > 0 {
			displayResources(inspection.Resources)
		}
	}

	return nil
}

// displaySummary displays cluster summary information.
func displaySummary(summary ClusterSummary) {
	fmt.Println("\n📊 Cluster Summary")
	fmt.Println("==================")
	fmt.Printf("Instance Name:    %s\n", summary.InstanceName)
	fmt.Printf("Namespace:        %s\n", summary.Namespace)
	fmt.Printf("Route Host:       %s\n", summary.RouteHost)

	if summary.Version != "" {
		fmt.Printf("Version:          %s\n", summary.Version)
	}

	fmt.Printf("Auto Upgrade:     %t\n", summary.AutoUpgrade)
	fmt.Printf("Total Pods:       %d\n", summary.TotalPods)

	if len(summary.ConfiguredReplicas) > 0 {
		fmt.Println("\nReplica Status:")

		for component, configured := range summary.ConfiguredReplicas {
			running := summary.RunningReplicas[component]
			status := emojiCheckMark

			if running != configured {
				if running == 0 {
					status = emojiCross
				} else {
					status = emojiWarning
				}
			}

			fmt.Printf("  %s %-8s: %d/%d running\n", status, component, running, configured)
		}
	}
}

// displayInsights displays troubleshooting insights.
func displayInsights(insights []TroubleshootingInsight) {
	fmt.Println("\n🔍 Troubleshooting Insights")
	fmt.Println("============================")

	// Group by severity
	severityOrder := []string{"critical", "high", "medium", "low"}
	groupedInsights := make(map[string][]TroubleshootingInsight)

	for _, insight := range insights {
		severity := strings.ToLower(insight.Severity)
		groupedInsights[severity] = append(groupedInsights[severity], insight)
	}

	for _, severity := range severityOrder {
		insights := groupedInsights[severity]
		if len(insights) == 0 {
			continue
		}

		var emoji string

		switch severity {
		case "critical":
			emoji = "🔥"
		case "high":
			emoji = "🔴"
		case "medium":
			emoji = "🟠"
		case "low":
			emoji = "🟡"
		}

		fmt.Printf("\n%s %s Severity:\n", emoji, strings.ToUpper(severity[:1])+severity[1:])

		for _, insight := range insights {
			fmt.Printf("  • [%s] %s\n", insight.Component, insight.Message)
			fmt.Printf("    💡 %s\n", insight.Suggestion)
		}
	}
}

// displayJobs displays job information.
func displayJobs(jobs []JobInfo) {
	fmt.Println("\n🔧 Recent Jobs")
	fmt.Println("==============")

	for i, job := range jobs {
		if i >= maxJobsToDisplay { // Limit to recent jobs
			break
		}

		status := job.Status
		lowerStatus := strings.ToLower(status)
		emoji := emojiInfo

		switch {
		case strings.Contains(lowerStatus, "failed") || strings.Contains(lowerStatus, "error"):
			emoji = emojiCross
		case strings.Contains(lowerStatus, "finished") || strings.Contains(lowerStatus, "success"):
			emoji = emojiCheckMark
		case strings.Contains(lowerStatus, "running"):
			emoji = emojiRunning
		}

		fmt.Printf("%s Job %s (%s): %s [%s]\n",
			emoji, job.JobID, job.JobType, status, job.Timestamp.Format("15:04:05"))
	}
}

// displayResources displays resource information.
func displayResources(resources []ResourceInfo) {
	fmt.Println("\n📦 Resources")
	fmt.Println("============")

	// Group by kind
	kinds := make(map[string][]ResourceInfo)
	for _, resource := range resources {
		kinds[resource.Kind] = append(kinds[resource.Kind], resource)
	}

	for kind, kindResources := range kinds {
		fmt.Printf("\n%s:\n", kind)

		for _, resource := range kindResources {
			status := resource.Status
			emoji := emojiCheckMark

			if status == statusNotReady {
				emoji = emojiCross
			} else if status == statusPartiallyReady {
				emoji = emojiWarning
			}

			replicaInfo := ""

			if len(resource.Replicas) > 0 {
				if ready, exists := resource.Replicas["ready"]; exists {
					if desired, exists := resource.Replicas["desired"]; exists {
						replicaInfo = fmt.Sprintf(" (%d/%d)", ready, desired)
					}
				}
			}

			fmt.Printf("  %s %-25s: %s%s [%s]\n", emoji, resource.Name, status, replicaInfo, resource.Age)
		}
	}
}
