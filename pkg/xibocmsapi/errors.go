// pkg\xibocmsapi\errors.go
package xibocmsapi

import (
	"fmt"
	"net/http"
)

// APIError represents an error returned by the Xibo CMS API
type APIError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
	Property   string `json:"property,omitempty"`
	Help       string `json:"help,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	var parts []string

	// Start with the basic error message
	baseMsg := fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
	parts = append(parts, baseMsg)

	// Add property if available
	if e.Property != "" {
		parts = append(parts, fmt.Sprintf("Property: %s", e.Property))
	}

	// Add help if available
	if e.Help != "" {
		parts = append(parts, fmt.Sprintf("Help: %s", e.Help))
	}

	// Add details if available
	if e.Details != "" {
		parts = append(parts, fmt.Sprintf("Details: %s", e.Details))
	}

	// Join all parts with " | "
	if len(parts) == 1 {
		return parts[0]
	}

	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += " | " + parts[i]
	}

	return result
}

// IsRetryable returns true if the error is retryable
func (e *APIError) IsRetryable() bool {
	return e.StatusCode >= 500 || e.StatusCode == http.StatusTooManyRequests
}

// AuthError represents an authentication error
type AuthError struct {
	Message string
	Err     error
}

// Error implements the error interface
func (e *AuthError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("authentication error: %s - %v", e.Message, e.Err)
	}
	return fmt.Sprintf("authentication error: %s", e.Message)
}

// Unwrap returns the underlying error
func (e *AuthError) Unwrap() error {
	return e.Err
}

// RateLimitError represents a rate limiting error
type RateLimitError struct {
	RetryAfter int // seconds to wait before retrying
	Message    string
}

// Error implements the error interface
func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limit exceeded: %s (retry after %d seconds)", e.Message, e.RetryAfter)
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

// NetworkError represents a network-related error
type NetworkError struct {
	Message string
	Err     error
}

// Error implements the error interface
func (e *NetworkError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("network error: %s - %v", e.Message, e.Err)
	}
	return fmt.Sprintf("network error: %s", e.Message)
}

// Unwrap returns the underlying error
func (e *NetworkError) Unwrap() error {
	return e.Err
}

// IsRetryable returns true if the network error is retryable
func (e *NetworkError) IsRetryable() bool {
	return true // Most network errors are retryable
}
