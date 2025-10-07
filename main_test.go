package main

import (
	"os"
	"testing"
)

func TestMain(t *testing.T) {
	// Test that main function doesn't panic
	// We can't easily test the actual execution without mocking,
	// but we can at least ensure the function exists and can be called
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("main() panicked: %v", r)
		}
	}()

	// Mock os.Args to prevent actual command execution
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Set minimal args to avoid command execution
	os.Args = []string{"aap-insight", "--help"}

	// This will execute cmd.Execute() but with --help which should exit gracefully
	// We're mainly testing that the function can be called without panicking
	main()
}
