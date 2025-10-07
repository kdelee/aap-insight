package utils

import (
	"fmt"
	"sync"
	"time"
)

const (
	// spinnerInterval is the interval between spinner animation frames.
	spinnerInterval = 100 * time.Millisecond
)

// Spinner represents a simple spinning progress indicator.
type Spinner struct {
	chars    []string
	current  int
	running  bool
	mu       sync.Mutex
	stopChan chan bool
}

// NewSpinner creates a new spinner instance.
func NewSpinner() *Spinner {
	return &Spinner{
		chars:    []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		stopChan: make(chan bool),
	}
}

// Start begins the spinner animation.
func (s *Spinner) Start(message string) {
	s.mu.Lock()
	s.running = true
	s.mu.Unlock()

	go func() {
		ticker := time.NewTicker(spinnerInterval)
		defer ticker.Stop()

		for {
			select {
			case <-s.stopChan:
				return
			case <-ticker.C:
				s.mu.Lock()
				if s.running {
					fmt.Printf("\r  %s %s", s.chars[s.current], message)
					s.current = (s.current + 1) % len(s.chars)
				}
				s.mu.Unlock()
			}
		}
	}()
}

// Stop ends the spinner animation and clears the line.
func (s *Spinner) Stop() {
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()

	s.stopChan <- true

	fmt.Print("\r                                                      \r")
}
