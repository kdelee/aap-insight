// Package analysis provides must-gather directory detection and resolution functionality.
package analysis

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxSearchDepth = 3 // Maximum depth for must-gather directory search
)

// MustGatherResolver handles must-gather directory detection and resolution.
type MustGatherResolver struct{}

// NewMustGatherResolver creates a new must-gather resolver.
func NewMustGatherResolver() *MustGatherResolver {
	return &MustGatherResolver{}
}

// ResolvePaths identifies and resolves must-gather directory paths within the target directory.
func (mgr *MustGatherResolver) ResolvePaths(targetDir string) ([]string, error) {
	var mustGatherPaths []string

	// First check if the target directory itself is a must-gather directory
	if mgr.IsMustGatherDirectory(targetDir) {
		resolvedPath := mgr.ResolveActualContent(targetDir)
		mustGatherPaths = append(mustGatherPaths, resolvedPath)

		return mustGatherPaths, nil
	}

	// Search for must-gather directories within the target directory
	err := filepath.WalkDir(targetDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip files, only process directories
		if !d.IsDir() {
			return nil
		}

		// Calculate depth to avoid going too deep
		relPath, err := filepath.Rel(targetDir, path)
		if err != nil {
			return err
		}

		depth := strings.Count(relPath, string(filepath.Separator))
		if depth > maxSearchDepth {
			return filepath.SkipDir
		}

		// Check if this directory is a must-gather directory
		if mgr.IsMustGatherDirectory(path) {
			resolvedPath := mgr.ResolveActualContent(path)
			mustGatherPaths = append(mustGatherPaths, resolvedPath)

			return filepath.SkipDir // Don't recurse into must-gather directories
		}

		return nil
	})

	// If no must-gather directories found, use the original target directory
	if len(mustGatherPaths) == 0 {
		mustGatherPaths = append(mustGatherPaths, targetDir)
	}

	return mustGatherPaths, err
}

// IsMustGatherDirectory determines if a directory is a must-gather directory.
func (mgr *MustGatherResolver) IsMustGatherDirectory(dirPath string) bool {
	// Check for must-gather directory patterns
	dirName := filepath.Base(dirPath)

	// Common must-gather directory name patterns
	mustGatherPatterns := []string{
		"must-gather.local.",
		"registry-redhat-io-ansible-automation-platform",
		"inspect.local.",
	}

	for _, pattern := range mustGatherPatterns {
		if strings.Contains(dirName, pattern) {
			return mgr.HasRequiredMustGatherFiles(dirPath)
		}
	}

	// Check for standard must-gather structure
	return mgr.HasRequiredMustGatherFiles(dirPath)
}

// HasRequiredMustGatherFiles checks for the presence of must-gather indicator files.
func (mgr *MustGatherResolver) HasRequiredMustGatherFiles(dirPath string) bool {
	// Files that indicate a must-gather directory
	requiredFiles := []string{
		"event-filter.html",
		"timestamp",
	}

	foundFiles := 0

	for _, file := range requiredFiles {
		filePath := filepath.Join(dirPath, file)
		if mgr.fileExists(filePath) {
			foundFiles++
		}
	}

	// At least one required file should be present
	return foundFiles > 0
}

// ResolveActualContent resolves the actual content directory within a must-gather directory.
func (mgr *MustGatherResolver) ResolveActualContent(mustGatherPath string) string {
	// Look for nested content directories (e.g., inspect.local.* or registry-*)
	entries, err := filepath.Glob(filepath.Join(mustGatherPath, "*"))
	if err != nil {
		return mustGatherPath
	}

	for _, entry := range entries {
		if mgr.isDirectory(entry) {
			entryName := filepath.Base(entry)

			// Check for nested must-gather content patterns
			if strings.HasPrefix(entryName, "inspect.local.") ||
				strings.HasPrefix(entryName, "registry-redhat-io-") {
				// Check if this nested directory has the actual content
				if mgr.HasLogContent(entry) {
					return entry
				}
			}
		}
	}

	// If no nested content directory found, return the original path
	return mustGatherPath
}

// HasLogContent checks if a directory contains log files.
func (mgr *MustGatherResolver) HasLogContent(dirPath string) bool {
	// Look for common log directories
	logDirs := []string{
		"namespaces",
		"cluster-scoped-resources",
	}

	for _, logDir := range logDirs {
		logDirPath := filepath.Join(dirPath, logDir)
		if mgr.isDirectory(logDirPath) {
			return true
		}
	}

	return false
}

// fileExists checks if a file exists.
func (mgr *MustGatherResolver) fileExists(filePath string) bool {
	_, err := os.Stat(filePath)

	return err == nil
}

// isDirectory checks if a path is a directory.
func (mgr *MustGatherResolver) isDirectory(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return info.IsDir()
}
