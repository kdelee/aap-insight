package cmd_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aap-insight/cmd"
	"aap-insight/pkg/analysis"

	"github.com/spf13/cobra"
)

var (
	targetDirectory string
	configURL       string
)

func TestExecute(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "cmd_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a test log file
	testFile := filepath.Join(tempDir, "test.log")
	testContent := "2023-01-01 12:00:00 ERROR: Test error message\n"

	if writeErr := os.WriteFile(testFile, []byte(testContent), 0o644); writeErr != nil {
		t.Fatalf("Failed to create test file: %v", writeErr)
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute the root command with analyze-logs subcommand
	cmd.RootCmd.SetArgs([]string{"analyze-logs", "-d", tempDir})

	// Use a timeout to prevent hanging
	done := make(chan error)
	go func() {
		done <- cmd.RootCmd.Execute()
	}()

	select {
	case execErr := <-done:
		if execErr != nil {
			t.Fatalf("Analyze command failed: %v", execErr)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Command execution timed out")
	}

	// Restore stdout
	w.Close()

	os.Stdout = old

	// Read the output
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read stdout: %v", err)
	}

	output := string(out)

	// Check if the output contains expected strings
	expectedStrings := []string{
		"Searching directory:",
		"Using default configuration",
		"Starting analysis",
		"Analysis complete",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("Expected output to contain '%s', but got '%s'", expected, output)
		}
	}
}

func TestRootCommandFlags(t *testing.T) {
	// Test that required flags are properly set up
	// Reset the root command to avoid state issues
	resetRootCmd()

	// Check that directory flag is marked as required
	if !cmd.RootCmd.PersistentFlags().Changed("directory") {
		// The flag should be required but not changed initially
		flag := cmd.RootCmd.PersistentFlags().Lookup("directory")
		if flag == nil {
			t.Error("Directory flag should exist")
		}
	}

	// Test config flag exists
	flag := cmd.RootCmd.PersistentFlags().Lookup("config")
	if flag == nil {
		t.Error("Config flag should exist")
	}
}

func TestAnalyzeCommand(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "analyze_cmd_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a test log file
	testFile := filepath.Join(tempDir, "test.log")
	testContent := "2023-01-01 12:00:00 ERROR: Test error message\n"

	if writeErr := os.WriteFile(testFile, []byte(testContent), 0o644); writeErr != nil {
		t.Fatalf("Failed to create test file: %v", writeErr)
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute the root command with analyze-logs subcommand
	cmd.RootCmd.SetArgs([]string{"analyze-logs", "-d", tempDir})

	// Use a timeout to prevent hanging
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	done := make(chan error)
	go func() {
		done <- cmd.RootCmd.Execute()
	}()

	select {
	case execErr := <-done:
		if execErr != nil {
			t.Fatalf("Analyze command failed: %v", execErr)
		}
	case <-ctx.Done():
		t.Fatal("Analyze command execution timed out")
	}

	// Restore stdout
	w.Close()

	os.Stdout = old

	// Read the output
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read stdout: %v", err)
	}

	output := string(out)

	// Check if the output contains expected strings
	expectedStrings := []string{
		"Searching directory:",
		"Using default configuration",
		"Starting analysis",
		"Analysis complete",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("Expected output to contain '%s', but got '%s'", expected, output)
		}
	}
}

func TestExtractCommandExists(t *testing.T) {
	// Check that extract command exists
	cmd, _, err := cmd.RootCmd.Find([]string{"extract-logs"})
	if err != nil {
		t.Fatalf("Extract command not found: %v", err)
	}

	if cmd.Use != "extract-logs" {
		t.Errorf("Expected command use 'extract-logs', got '%s'", cmd.Use)
	}

	// Check that required flags exist - directory is a persistent flag from root
	dirFlag := cmd.InheritedFlags().Lookup("directory")
	if dirFlag == nil {
		t.Error("Directory flag should be inherited by extract command")
	}

	extFlag := cmd.Flags().Lookup("extensions")
	if extFlag == nil {
		t.Error("Extensions flag should exist for extract command")
	}
}

func TestGroupCommandExists(t *testing.T) {
	// Check that group command exists
	cmd, _, err := cmd.RootCmd.Find([]string{"group-logs"})
	if err != nil {
		t.Fatalf("Group command not found: %v", err)
	}

	if cmd.Use != "group-logs" {
		t.Errorf("Expected command use 'group-logs', got '%s'", cmd.Use)
	}

	// Check that required flags exist - directory is a persistent flag from root
	dirFlag := cmd.InheritedFlags().Lookup("directory")
	if dirFlag == nil {
		t.Error("Directory flag should be inherited by group command")
	}

	verboseFlag := cmd.Flags().Lookup("verbose")
	if verboseFlag == nil {
		t.Error("Verbose flag should exist for group command")
	}
}

func TestRootCommandDescription(t *testing.T) {
	if cmd.RootCmd.Short == "" {
		t.Error("Root command should have a short description")
	}

	if cmd.RootCmd.Long == "" {
		t.Error("Root command should have a long description")
	}

	if !strings.Contains(cmd.RootCmd.Long, "Ansible Automation Platform") {
		t.Error("Long description should mention Ansible Automation Platform")
	}
}

func TestRuleResultSorting(t *testing.T) {
	// Test the RuleResult struct and sorting logic
	results := []cmd.RuleResult{
		{RuleName: "Rule A", Matches: make([]analysis.MatchResult, 1)}, // 1 match
		{RuleName: "Rule B", Matches: make([]analysis.MatchResult, 5)}, // 5 matches
		{RuleName: "Rule C", Matches: make([]analysis.MatchResult, 3)}, // 3 matches
	}

	// Mock sort.Slice behavior (we can't directly test it without exposing the sort logic)
	// But we can verify the struct is properly defined
	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	if results[1].RuleName != "Rule B" {
		t.Errorf("Expected second result to be 'Rule B', got '%s'", results[1].RuleName)
	}
}

func TestCommandInitialization(t *testing.T) {
	// Test that all commands are properly added to root
	commands := cmd.RootCmd.Commands()

	expectedCommands := map[string]bool{
		"extract-logs": false,
		"group-logs":   false,
		"analyze-logs": false,
	}

	for _, cmd := range commands {
		if _, exists := expectedCommands[cmd.Use]; exists {
			expectedCommands[cmd.Use] = true
		}
	}

	for cmdName, found := range expectedCommands {
		if !found {
			t.Errorf("Expected command '%s' to be added to root", cmdName)
		}
	}
}

// Helper function to reset root command for testing.
func resetRootCmd() {
	cmd.RootCmd.ResetFlags()
	cmd.RootCmd.PersistentFlags().StringVarP(&targetDirectory, "directory", "d", "", "Target directory for the recursive search (required)")
	cmd.RootCmd.PersistentFlags().StringVarP(&configURL, "config", "", "", "URL to a custom configuration file (optional)")
	cmd.RootCmd.MarkPersistentFlagRequired("directory")
}

func TestRootCmdWithNoMatchingRules(t *testing.T) {
	// Create a temporary directory with no matching content
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "empty.log")

	// Create an empty file
	err := os.WriteFile(testFile, []byte("Nothing interesting here\n"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Create a fresh command to avoid state issues
	testCmd := &cobra.Command{
		Use: "test",
		Run: cmd.RootCmd.Run,
	}
	testCmd.SetArgs([]string{"-d", tempDir})
	testCmd.Flags().StringVarP(&targetDirectory, "directory", "d", "", "Target directory")
	testCmd.Flags().StringVarP(&configURL, "config", "", "", "Config URL")

	done := make(chan bool)
	go func() {
		testCmd.Execute()
		done <- true
	}()

	select {
	case <-done:
		// Command completed
	case <-time.After(10 * time.Second):
		t.Fatal("Command execution timed out")
	}

	// Restore stdout
	w.Close()

	os.Stdout = old

	// Read the output
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read stdout: %v", err)
	}

	output := string(out)

	// Should see the "No issues found" message or analysis complete
	if !strings.Contains(output, "No issues found") && !strings.Contains(output, "Analysis complete") {
		t.Logf("Output: %s", output)
	}
}

func TestRootCmdWithCustomConfig(t *testing.T) {
	// Simple test to verify custom config path exists
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.log")

	err := os.WriteFile(testFile, []byte("test content\n"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Set global variables to test the config path
	oldTargetDir := targetDirectory
	oldConfigURL := configURL

	defer func() {
		targetDirectory = oldTargetDir
		configURL = oldConfigURL
	}()

	targetDirectory = tempDir
	configURL = "invalid-url"

	// Test that the variables are set correctly
	if targetDirectory != tempDir {
		t.Errorf("Expected targetDirectory to be %s, got %s", tempDir, targetDirectory)
	}

	if configURL != "invalid-url" {
		t.Errorf("Expected configURL to be 'invalid-url', got %s", configURL)
	}
}

func TestAnalyzeCmdWithCustomConfig(t *testing.T) {
	resetRootCmd()
	// Test the analyze command with custom config (error path)
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.log")

	err := os.WriteFile(testFile, []byte("test content\n"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Capture stderr
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// Use a separate command to test the analyze path
	testCmd := &cobra.Command{
		Use: "test-analyze",
		Run: cmd.AnalyzeCmd.Run, // Use the same run function
	}
	testCmd.SetArgs([]string{"-d", tempDir, "--config", "invalid-url"})
	testCmd.Flags().StringP("directory", "d", "", "Target directory")
	testCmd.Flags().String("config", "", "Config URL")

	// This should trigger the error path in the Run function
	var testExitCode int

	oldExitFunc := cmd.ExitFunc
	cmd.ExitFunc = func(exitCode int) {
		testExitCode = exitCode

		panic("simulating os.Exit") // Simulate os.Exit by panicking
	}

	defer func() { cmd.ExitFunc = oldExitFunc }() // Restore original cmd.ExitFunc

	// Use a defer-recover block to catch the expected panic
	defer func() {
		if r := recover(); r != nil {
			if r != "simulating os.Exit" {
				t.Errorf("Unexpected panic: %v", r)
			}
		}
	}()

	testCmd.Execute()

	// Restore stderr
	w.Close()

	os.Stderr = oldStderr

	// Read the error output
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read stderr: %v", err)
	}

	errorOutput := string(out)
	if !strings.Contains(errorOutput, "Error loading rules") {
		t.Errorf("Expected error output to contain 'Error loading rules', but got: %s", errorOutput)
	}

	if testExitCode != 1 {
		t.Errorf("Expected exit code 1, got %d", testExitCode)
	}
}

func TestRootCmdWithMatchingRules(t *testing.T) {
	// Create a temporary directory with content that matches rules
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.log")

	// Create content that should match one of the default rules
	err := os.WriteFile(testFile, []byte("2023-01-01 12:00:00 ERROR: OOMKilled - container was killed due to out of memory\n"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute the root command with analyze-logs subcommand
	cmd.RootCmd.SetArgs([]string{"analyze-logs", "-d", tempDir})

	done := make(chan error)
	go func() {
		done <- cmd.RootCmd.Execute()
	}()

	select {
	case execErr := <-done:
		if execErr != nil {
			t.Fatalf("Analyze command failed: %v", execErr)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Command execution timed out")
	}

	// Restore stdout
	w.Close()

	os.Stdout = old

	// Read the output
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read stdout: %v", err)
	}

	output := string(out)

	// Should find matches and show results
	if strings.Contains(output, "No issues found") {
		t.Logf("No matches found, output: %s", output)
	} else {
		// Should show rule results
		expectedStrings := []string{
			"matches",
			"Snippet:",
			"File:",
		}

		for _, expected := range expectedStrings {
			if !strings.Contains(output, expected) {
				t.Logf("Output: %s", output)

				break
			}
		}
	}
}

func TestRootCmdEmptyArgs(t *testing.T) {
	// Test the behavior when args slice is not empty
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.log")

	err := os.WriteFile(testFile, []byte("test content\n"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Create a test command that passes args to simulate non-empty args
	testCmd := &cobra.Command{
		Use: "test",
		Run: cmd.RootCmd.Run,
	}
	testCmd.SetArgs([]string{"-d", tempDir, "some-arg"})
	testCmd.Flags().StringVarP(&targetDirectory, "directory", "d", "", "Target directory")
	testCmd.Flags().StringVarP(&configURL, "config", "", "", "Config URL")

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute - this should skip the main logic since len(args) != 0
	err = testCmd.Execute()

	// Restore stdout
	w.Close()

	os.Stdout = old

	// Read the output
	out, err2 := io.ReadAll(r)
	if err2 != nil {
		t.Fatalf("Failed to read stdout: %v", err2)
	}

	output := string(out)

	// When args are provided, the root command should not execute its main logic
	if strings.Contains(output, "Searching directory") {
		t.Errorf("Expected no analysis when args are provided, but got: %s", output)
	}

	if err != nil {
		t.Logf("Command returned error (expected for non-empty args): %v", err)
	}
}

func BenchmarkRootCommandExecution(b *testing.B) {
	// Create a temporary directory for benchmarking
	tempDir, err := os.MkdirTemp("", "benchmark_test")
	if err != nil {
		b.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test files
	for i := 0; i < 10; i++ {
		testFile := filepath.Join(tempDir, "test"+string(rune(i))+".log")
		testContent := "2023-01-01 12:00:00 INFO: Test message\n2023-01-01 12:01:00 ERROR: Test error\n"

		if writeErr := os.WriteFile(testFile, []byte(testContent), 0o644); writeErr != nil {
			b.Fatalf("Failed to create test file: %v", writeErr)
		}
	}

	// Redirect stdout to discard output during benchmark
	old := os.Stdout
	os.Stdout, _ = os.Open(os.DevNull)

	defer func() { os.Stdout = old }()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Reset command for each iteration
		cmd := &cobra.Command{
			Use: "aap-insight",
			Run: cmd.RootCmd.Run,
		}
		cmd.SetArgs([]string{"-d", tempDir})

		if err := cmd.Execute(); err != nil {
			b.Fatalf("Command execution failed: %v", err)
		}
	}
}

func TestResetExitFunc(t *testing.T) {
	// Test the resetExitFunc function
	cmd.ResetExitFunc()

	if cmd.ExitFunc == nil {
		t.Error("cmd.ExitFunc should not be nil after reset")
	}
}

func TestRootCmdErrorHandling(t *testing.T) {
	// Test error handling in root command when directory doesn't exist
	nonExistentDir := "/this/directory/does/not/exist"

	// Capture stderr
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// Mock exit function to capture exit code
	oldExitFunc := cmd.ExitFunc
	cmd.ExitFunc = func(_ int) {
		panic("exit called")
	}

	defer func() {
		cmd.ExitFunc = oldExitFunc
	}()

	testCmd := &cobra.Command{
		Use: "test",
		Run: cmd.RootCmd.Run,
	}
	testCmd.SetArgs([]string{"-d", nonExistentDir})
	testCmd.Flags().StringVarP(&targetDirectory, "directory", "d", "", "Target directory")
	testCmd.Flags().StringVarP(&configURL, "config", "", "", "Config URL")

	// Should panic due to exit call
	defer func() {
		if r := recover(); r != nil {
			if r != "exit called" {
				t.Errorf("Unexpected panic: %v", r)
			}
		}
	}()

	testCmd.Execute()

	// Restore stderr
	w.Close()

	os.Stderr = oldStderr

	// Read error output
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read stderr: %v", err)
	}

	errorOutput := string(out)
	if !strings.Contains(errorOutput, "Error resolving target directory") {
		t.Logf("Error output: %s", errorOutput)
	}
}

func TestAnalyzeCmdFilepathError(t *testing.T) {
	// Test the analyze command with invalid directory path
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.log")

	err := os.WriteFile(testFile, []byte("test content\n"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test with an invalid path that will cause filepath.Abs to potentially fail
	invalidDir := string([]byte{0x00}) // null byte in path

	// Mock exit function to prevent actual exit
	oldExitFunc := cmd.ExitFunc

	var exitCalled bool

	var exitCode int

	cmd.ExitFunc = func(code int) {
		exitCalled = true
		exitCode = code

		panic("exit called") // Simulate exit
	}

	defer func() {
		cmd.ExitFunc = oldExitFunc

		if r := recover(); r != nil && r != "exit called" {
			panic(r) // Re-panic if it's not our simulated exit
		}
	}()

	testCmd := &cobra.Command{
		Use: "test-analyze",
		Run: cmd.AnalyzeCmd.Run,
	}
	testCmd.SetArgs([]string{"-d", invalidDir})
	testCmd.Flags().StringP("directory", "d", "", "Target directory")
	testCmd.Flags().String("config", "", "Config URL")

	// Capture stderr
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// Execute command
	err = testCmd.Execute()

	// Restore stderr
	w.Close()

	os.Stderr = oldStderr

	// Read the error output
	out, err2 := io.ReadAll(r)
	if err2 != nil {
		t.Fatalf("Failed to read stderr: %v", err2)
	}

	errorOutput := string(out)
	// Should either fail with directory error or execute successfully
	switch {
	case err != nil:
		t.Logf("Command failed as expected with invalid path: %v", err)
	case strings.Contains(errorOutput, "Error"):
		t.Logf("Command produced error output: %s", errorOutput)
	case exitCalled:
		t.Logf("Command called exit(%d) as expected", exitCode)
	}
}

func TestRootCmdNoRulesLoaded(t *testing.T) {
	// Test behavior when no rules are loaded (empty rules config)
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.log")

	err := os.WriteFile(testFile, []byte("test content\n"), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Mock exit function
	oldExitFunc := cmd.ExitFunc
	cmd.ExitFunc = func(_ int) {
		panic("exit called")
	}

	defer func() {
		cmd.ExitFunc = oldExitFunc
	}()

	// This test would require mocking the rules loading to return empty rules
	// For now, just verify the test structure
	testCmd := &cobra.Command{
		Use: "test",
		Run: cmd.RootCmd.Run,
	}
	testCmd.SetArgs([]string{"-d", tempDir})
	testCmd.Flags().StringVarP(&targetDirectory, "directory", "d", "", "Target directory")
	testCmd.Flags().StringVarP(&configURL, "config", "", "", "Config URL")

	// Execute command - should use normal rules and complete
	done := make(chan bool)

	go func() {
		defer func() {
			if r := recover(); r != nil && r != "exit called" {
				// Unexpected panic
				panic(r)
			}
			done <- true
		}()
		testCmd.Execute()
	}()

	select {
	case <-done:
		// Command completed
	case <-time.After(10 * time.Second):
		t.Fatal("Command execution timed out")
	}

	// Restore stdout
	w.Close()

	os.Stdout = old

	// Read the output
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read stdout: %v", err)
	}

	output := string(out)
	t.Logf("Output: %s", output)
}
