// Package analysis provides core log analysis functionality.
package analysis

import (
	"errors"
	"fmt"
)

// Common error types for the analysis package.
var (
	// ErrPermissionDenied indicates a file couldn't be accessed due to permissions.
	ErrPermissionDenied = errors.New("permission denied")

	// ErrTokenTooLong indicates a log line exceeded the maximum buffer size.
	ErrTokenTooLong = errors.New("token too long")

	// ErrFileNotFound indicates a file could not be found.
	ErrFileNotFound = errors.New("file not found")
)

// FileError wraps an error with file context information.
type FileError struct {
	Path string
	Op   string
	Err  error
}

// Error implements the error interface.
func (e *FileError) Error() string {
	return fmt.Sprintf("%s %s: %v", e.Op, e.Path, e.Err)
}

// Unwrap returns the underlying error.
func (e *FileError) Unwrap() error {
	return e.Err
}

// IsPermissionDenied checks if an error is a permission denied error.
func IsPermissionDenied(err error) bool {
	return errors.Is(err, ErrPermissionDenied)
}

// IsTokenTooLong checks if an error is a token too long error.
func IsTokenTooLong(err error) bool {
	return errors.Is(err, ErrTokenTooLong)
}
