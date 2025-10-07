package analysis_test

import (
	"os"
	"path/filepath"
	"testing"

	"aap-insight/pkg/analysis"
)

func TestNewMustGatherResolver(t *testing.T) {
	resolver := analysis.NewMustGatherResolver()
	if resolver == nil {
		t.Fatal("NewMustGatherResolver returned nil")
	}
}

func TestIsMustGatherDirectory(t *testing.T) {
	resolver := analysis.NewMustGatherResolver()

	// Create temporary test directories
	tempDir, err := os.MkdirTemp("", "mustgather_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	tests := []struct {
		name     string
		setup    func() string
		expected bool
	}{
		{
			name: "must-gather.local directory with required files",
			setup: func() string {
				dir := filepath.Join(tempDir, "must-gather.local.123456")
				os.MkdirAll(dir, 0o755)
				// Create required files
				os.WriteFile(filepath.Join(dir, "event-filter.html"), []byte("test"), 0o644)
				os.WriteFile(filepath.Join(dir, "timestamp"), []byte("test"), 0o644)

				return dir
			},
			expected: true,
		},
		{
			name: "registry directory with required files",
			setup: func() string {
				dir := filepath.Join(tempDir, "registry-redhat-io-ansible-automation-platform-24-aap-must-gather-rhel8-sha256-test")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "event-filter.html"), []byte("test"), 0o644)

				return dir
			},
			expected: true,
		},
		{
			name: "inspect.local directory with required files",
			setup: func() string {
				dir := filepath.Join(tempDir, "inspect.local.789")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "timestamp"), []byte("test"), 0o644)

				return dir
			},
			expected: true,
		},
		{
			name: "must-gather directory without required files",
			setup: func() string {
				dir := filepath.Join(tempDir, "must-gather.local.empty")
				os.MkdirAll(dir, 0o755)

				return dir
			},
			expected: false,
		},
		{
			name: "regular directory",
			setup: func() string {
				dir := filepath.Join(tempDir, "regular-directory")
				os.MkdirAll(dir, 0o755)

				return dir
			},
			expected: false,
		},
		{
			name: "nonexistent directory",
			setup: func() string {
				return filepath.Join(tempDir, "nonexistent")
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dirPath := tt.setup()

			result := resolver.IsMustGatherDirectory(dirPath)
			if result != tt.expected {
				t.Errorf("IsMustGatherDirectory(%s) = %v, expected %v", dirPath, result, tt.expected)
			}
		})
	}
}

func TestResolvePaths(t *testing.T) {
	resolver := analysis.NewMustGatherResolver()

	tempDir, err := os.MkdirTemp("", "resolve_paths_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	tests := []struct {
		name     string
		setup    func() string
		expected int // Number of expected paths
	}{
		{
			name: "target directory is must-gather",
			setup: func() string {
				dir := filepath.Join(tempDir, "must-gather.local.123")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "event-filter.html"), []byte("test"), 0o644)

				return dir
			},
			expected: 1,
		},
		{
			name: "target contains must-gather directories",
			setup: func() string {
				baseDir := filepath.Join(tempDir, "container")
				os.MkdirAll(baseDir, 0o755)

				// Create multiple must-gather directories
				mg1 := filepath.Join(baseDir, "must-gather.local.111")
				os.MkdirAll(mg1, 0o755)
				os.WriteFile(filepath.Join(mg1, "timestamp"), []byte("test"), 0o644)

				mg2 := filepath.Join(baseDir, "must-gather.local.222")
				os.MkdirAll(mg2, 0o755)
				os.WriteFile(filepath.Join(mg2, "event-filter.html"), []byte("test"), 0o644)

				return baseDir
			},
			expected: 2,
		},
		{
			name: "no must-gather directories",
			setup: func() string {
				dir := filepath.Join(tempDir, "regular")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "regular-file.txt"), []byte("test"), 0o644)

				return dir
			},
			expected: 1, // Should return the original directory
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			targetDir := tt.setup()
			paths, err := resolver.ResolvePaths(targetDir)
			if err != nil {
				t.Errorf("ResolvePaths returned error: %v", err)
			}

			if len(paths) != tt.expected {
				t.Errorf("Expected %d paths, got %d", tt.expected, len(paths))
			}
		})
	}
}

func TestResolveActualContent(t *testing.T) {
	resolver := analysis.NewMustGatherResolver()

	tempDir, err := os.MkdirTemp("", "actual_content_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	tests := []struct {
		name     string
		setup    func() string
		expected string // Expected suffix of the returned path
	}{
		{
			name: "directory with nested inspect content",
			setup: func() string {
				baseDir := filepath.Join(tempDir, "must-gather.local.base")
				os.MkdirAll(baseDir, 0o755)

				// Create nested inspect directory with log content
				inspectDir := filepath.Join(baseDir, "inspect.local.123")
				os.MkdirAll(inspectDir, 0o755)
				namespacesDir := filepath.Join(inspectDir, "namespaces")
				os.MkdirAll(namespacesDir, 0o755)

				return baseDir
			},
			expected: "inspect.local.123",
		},
		{
			name: "directory with nested registry content",
			setup: func() string {
				baseDir := filepath.Join(tempDir, "must-gather.local.registry")
				os.MkdirAll(baseDir, 0o755)

				// Create nested registry directory with log content
				registryDir := filepath.Join(baseDir, "registry-redhat-io-test")
				os.MkdirAll(registryDir, 0o755)
				clusterDir := filepath.Join(registryDir, "cluster-scoped-resources")
				os.MkdirAll(clusterDir, 0o755)

				return baseDir
			},
			expected: "registry-redhat-io-test",
		},
		{
			name: "directory without nested content",
			setup: func() string {
				baseDir := filepath.Join(tempDir, "must-gather.local.simple")
				os.MkdirAll(baseDir, 0o755)

				return baseDir
			},
			expected: "must-gather.local.simple",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseDir := tt.setup()
			result := resolver.ResolveActualContent(baseDir)

			if !filepath.IsAbs(result) {
				t.Errorf("Expected absolute path, got %s", result)
			}

			if !contains(result, tt.expected) {
				t.Errorf("Expected path to contain %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestHasRequiredMustGatherFiles(t *testing.T) {
	resolver := analysis.NewMustGatherResolver()

	tempDir, err := os.MkdirTemp("", "required_files_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	tests := []struct {
		name     string
		setup    func() string
		expected bool
	}{
		{
			name: "has event-filter.html",
			setup: func() string {
				dir := filepath.Join(tempDir, "with_event_filter")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "event-filter.html"), []byte("test"), 0o644)

				return dir
			},
			expected: true,
		},
		{
			name: "has timestamp",
			setup: func() string {
				dir := filepath.Join(tempDir, "with_timestamp")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "timestamp"), []byte("test"), 0o644)

				return dir
			},
			expected: true,
		},
		{
			name: "has both files",
			setup: func() string {
				dir := filepath.Join(tempDir, "with_both")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "event-filter.html"), []byte("test"), 0o644)
				os.WriteFile(filepath.Join(dir, "timestamp"), []byte("test"), 0o644)

				return dir
			},
			expected: true,
		},
		{
			name: "has neither file",
			setup: func() string {
				dir := filepath.Join(tempDir, "empty_dir")
				os.MkdirAll(dir, 0o755)

				return dir
			},
			expected: false,
		},
		{
			name: "has other files",
			setup: func() string {
				dir := filepath.Join(tempDir, "other_files")
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "other.txt"), []byte("test"), 0o644)

				return dir
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dirPath := tt.setup()
			result := resolver.HasRequiredMustGatherFiles(dirPath)

			if result != tt.expected {
				t.Errorf("hasRequiredMustGatherFiles(%s) = %v, expected %v", dirPath, result, tt.expected)
			}
		})
	}
}

func TestHasLogContent(t *testing.T) {
	resolver := analysis.NewMustGatherResolver()

	tempDir, err := os.MkdirTemp("", "log_content_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	tests := []struct {
		name     string
		setup    func() string
		expected bool
	}{
		{
			name: "has namespaces directory",
			setup: func() string {
				dir := filepath.Join(tempDir, "with_namespaces")
				namespacesDir := filepath.Join(dir, "namespaces")
				os.MkdirAll(namespacesDir, 0o755)

				return dir
			},
			expected: true,
		},
		{
			name: "has cluster-scoped-resources directory",
			setup: func() string {
				dir := filepath.Join(tempDir, "with_cluster")
				clusterDir := filepath.Join(dir, "cluster-scoped-resources")
				os.MkdirAll(clusterDir, 0o755)

				return dir
			},
			expected: true,
		},
		{
			name: "has both directories",
			setup: func() string {
				dir := filepath.Join(tempDir, "with_both_logs")
				os.MkdirAll(filepath.Join(dir, "namespaces"), 0o755)
				os.MkdirAll(filepath.Join(dir, "cluster-scoped-resources"), 0o755)

				return dir
			},
			expected: true,
		},
		{
			name: "has neither directory",
			setup: func() string {
				dir := filepath.Join(tempDir, "no_logs")
				os.MkdirAll(dir, 0o755)

				return dir
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dirPath := tt.setup()
			result := resolver.HasLogContent(dirPath)

			if result != tt.expected {
				t.Errorf("hasLogContent(%s) = %v, expected %v", dirPath, result, tt.expected)
			}
		})
	}
}

// Helper function to check if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[len(s)-len(substr):] == substr ||
		len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && filepath.Base(s) == substr)
}
