package analysis_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"aap-insight/pkg/analysis"
)

func TestFileErrorError(t *testing.T) {
	tests := []struct {
		name           string
		fileError      *analysis.FileError
		expectedString string
	}{
		{
			name: "basic file error",
			fileError: &analysis.FileError{
				Op:   "read",
				Path: "/path/to/file.log",
				Err:  errors.New("file not found"),
			},
			expectedString: "read /path/to/file.log: file not found",
		},
		{
			name: "permission denied error",
			fileError: &analysis.FileError{
				Op:   "open",
				Path: "/etc/sensitive.log",
				Err:  os.ErrPermission,
			},
			expectedString: "open /etc/sensitive.log: permission denied",
		},
		{
			name: "write error",
			fileError: &analysis.FileError{
				Op:   "write",
				Path: "/tmp/output.log",
				Err:  errors.New("disk full"),
			},
			expectedString: "write /tmp/output.log: disk full",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.fileError.Error()
			if result != tt.expectedString {
				t.Errorf("Expected error string %q, got %q", tt.expectedString, result)
			}
		})
	}
}

func TestFileErrorUnwrap(t *testing.T) {
	originalErr := errors.New("original error")
	fileErr := &analysis.FileError{
		Op:   "read",
		Path: "/test/file",
		Err:  originalErr,
	}

	unwrapped := fileErr.Unwrap()
	if unwrapped != originalErr {
		t.Errorf("Expected unwrapped error to be %v, got %v", originalErr, unwrapped)
	}
}

func TestFileErrorUnwrapNil(t *testing.T) {
	fileErr := &analysis.FileError{
		Op:   "read",
		Path: "/test/file",
		Err:  nil,
	}

	unwrapped := fileErr.Unwrap()
	if unwrapped != nil {
		t.Errorf("Expected unwrapped error to be nil, got %v", unwrapped)
	}
}

func TestIsPermissionDenied(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "direct permission denied error",
			err:      analysis.ErrPermissionDenied,
			expected: true,
		},
		{
			name: "wrapped permission denied error",
			err: &analysis.FileError{
				Op:   "read",
				Path: "/test",
				Err:  analysis.ErrPermissionDenied,
			},
			expected: true,
		},
		{
			name:     "os permission error",
			err:      os.ErrPermission,
			expected: false, // This should be false because we're checking for our custom error
		},
		{
			name:     "other error",
			err:      errors.New("some other error"),
			expected: false,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := analysis.IsPermissionDenied(tt.err)
			if result != tt.expected {
				t.Errorf("IsPermissionDenied(%v) = %v, expected %v", tt.err, result, tt.expected)
			}
		})
	}
}

func TestIsTokenTooLong(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "direct token too long error",
			err:      analysis.ErrTokenTooLong,
			expected: true,
		},
		{
			name: "wrapped token too long error",
			err: &analysis.FileError{
				Op:   "scan",
				Path: "/test/large.log",
				Err:  analysis.ErrTokenTooLong,
			},
			expected: true,
		},
		{
			name:     "other error",
			err:      errors.New("different error"),
			expected: false,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := analysis.IsTokenTooLong(tt.err)
			if result != tt.expected {
				t.Errorf("IsTokenTooLong(%v) = %v, expected %v", tt.err, result, tt.expected)
			}
		})
	}
}

func TestErrorConstants(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "ErrPermissionDenied",
			err:      analysis.ErrPermissionDenied,
			expected: "permission denied",
		},
		{
			name:     "ErrTokenTooLong",
			err:      analysis.ErrTokenTooLong,
			expected: "token too long",
		},
		{
			name:     "ErrFileNotFound",
			err:      analysis.ErrFileNotFound,
			expected: "file not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.expected {
				t.Errorf("Expected error message %q, got %q", tt.expected, tt.err.Error())
			}
		})
	}
}

func TestFileErrorChaining(t *testing.T) {
	baseErr := errors.New("base error")
	fileErr := &analysis.FileError{
		Op:   "process",
		Path: "/data/logs.txt",
		Err:  baseErr,
	}

	// Test that errors.Is works with wrapped errors
	if !errors.Is(fileErr, baseErr) {
		t.Error("errors.Is should find the base error in the wrapped FileError")
	}
}

func TestFileErrorWithMultipleWrapping(t *testing.T) {
	// Create a chain of wrapped errors
	baseErr := analysis.ErrPermissionDenied
	fileErr1 := &analysis.FileError{
		Op:   "open",
		Path: "/first/path",
		Err:  baseErr,
	}
	fileErr2 := &analysis.FileError{
		Op:   "process",
		Path: "/second/path",
		Err:  fileErr1,
	}

	// Should be able to find the base error through multiple wrappings
	if !analysis.IsPermissionDenied(fileErr2) {
		t.Error("IsPermissionDenied should work through multiple FileError wrappings")
	}

	// Error message should contain all contexts
	errMsg := fileErr2.Error()
	if !strings.Contains(errMsg, "process") {
		t.Error("Error message should contain the outer operation")
	}
}
