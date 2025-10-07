package utils_test

import (
	"testing"
	"time"

	"aap-insight/pkg/utils"
)

func TestNewSpinner(t *testing.T) {
	spinner := utils.NewSpinner()
	if spinner == nil {
		t.Fatal("NewSpinner returned nil")
	}
}

func TestSpinnerStartStop(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping spinner test in short mode")
	}

	spinner := utils.NewSpinner()

	// Start the spinner
	spinner.Start("Testing spinner")

	// Let it run for a short time
	time.Sleep(50 * time.Millisecond)

	// Stop the spinner (should not panic)
	spinner.Stop()
}

func TestSpinnerImmediateStop(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping spinner test in short mode")
	}

	spinner := utils.NewSpinner()

	// Start and immediately stop
	spinner.Start("Quick message")
	time.Sleep(10 * time.Millisecond)
	spinner.Stop()
}
