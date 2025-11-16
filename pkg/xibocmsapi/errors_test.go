// pkg\xibocmsapi\errors_test.go
package xibocmsapi

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name     string
		apiError *APIError
		expected string
	}{
		{
			name: "basic error message",
			apiError: &APIError{
				StatusCode: 404,
				Message:    "Resource not found",
			},
			expected: "API error 404: Resource not found",
		},
		{
			name: "error with property",
			apiError: &APIError{
				StatusCode: 400,
				Message:    "Invalid input",
				Property:   "email",
			},
			expected: "API error 400: Invalid input | Property: email",
		},
		{
			name: "error with help",
			apiError: &APIError{
				StatusCode: 400,
				Message:    "Invalid input",
				Help:       "Please check the documentation",
			},
			expected: "API error 400: Invalid input | Help: Please check the documentation",
		},
		{
			name: "error with details",
			apiError: &APIError{
				StatusCode: 500,
				Message:    "Internal server error",
				Details:    "Database connection failed",
			},
			expected: "API error 500: Internal server error | Details: Database connection failed",
		},
		{
			name: "error with all fields",
			apiError: &APIError{
				StatusCode: 422,
				Message:    "Validation failed",
				Details:    "The email field is required",
				Property:   "email",
				Help:       "Provide a valid email address",
				RequestID:  "req-123",
			},
			expected: "API error 422: Validation failed | Property: email | Help: Provide a valid email address | Details: The email field is required",
		},
		{
			name: "error with empty optional fields",
			apiError: &APIError{
				StatusCode: 401,
				Message:    "Unauthorized",
				Details:    "",
				Property:   "",
				Help:       "",
			},
			expected: "API error 401: Unauthorized",
		},
		{
			name: "error with mixed empty and filled fields",
			apiError: &APIError{
				StatusCode: 403,
				Message:    "Forbidden",
				Property:   "role",
				Help:       "",
				Details:    "Insufficient permissions",
			},
			expected: "API error 403: Forbidden | Property: role | Details: Insufficient permissions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.apiError.Error()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAPIError_IsRetryable(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{
			name:       "200 OK - not retryable",
			statusCode: http.StatusOK,
			expected:   false,
		},
		{
			name:       "400 Bad Request - not retryable",
			statusCode: http.StatusBadRequest,
			expected:   false,
		},
		{
			name:       "401 Unauthorized - not retryable",
			statusCode: http.StatusUnauthorized,
			expected:   false,
		},
		{
			name:       "403 Forbidden - not retryable",
			statusCode: http.StatusForbidden,
			expected:   false,
		},
		{
			name:       "404 Not Found - not retryable",
			statusCode: http.StatusNotFound,
			expected:   false,
		},
		{
			name:       "422 Unprocessable Entity - not retryable",
			statusCode: http.StatusUnprocessableEntity,
			expected:   false,
		},
		{
			name:       "429 Too Many Requests - retryable",
			statusCode: http.StatusTooManyRequests,
			expected:   true,
		},
		{
			name:       "500 Internal Server Error - retryable",
			statusCode: http.StatusInternalServerError,
			expected:   true,
		},
		{
			name:       "502 Bad Gateway - retryable",
			statusCode: http.StatusBadGateway,
			expected:   true,
		},
		{
			name:       "503 Service Unavailable - retryable",
			statusCode: http.StatusServiceUnavailable,
			expected:   true,
		},
		{
			name:       "504 Gateway Timeout - retryable",
			statusCode: http.StatusGatewayTimeout,
			expected:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiError := &APIError{
				StatusCode: tt.statusCode,
				Message:    "Test error",
			}
			result := apiError.IsRetryable()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAuthError_Error(t *testing.T) {
	tests := []struct {
		name      string
		authError *AuthError
		expected  string
	}{
		{
			name: "error without underlying error",
			authError: &AuthError{
				Message: "Invalid credentials",
			},
			expected: "authentication error: Invalid credentials",
		},
		{
			name: "error with underlying error",
			authError: &AuthError{
				Message: "Token request failed",
				Err:     errors.New("network timeout"),
			},
			expected: "authentication error: Token request failed - network timeout",
		},
		{
			name: "error with nil underlying error",
			authError: &AuthError{
				Message: "Authentication failed",
				Err:     nil,
			},
			expected: "authentication error: Authentication failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.authError.Error()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAuthError_Unwrap(t *testing.T) {
	tests := []struct {
		name      string
		authError *AuthError
		expected  error
	}{
		{
			name: "with underlying error",
			authError: &AuthError{
				Message: "Test error",
				Err:     errors.New("underlying error"),
			},
			expected: errors.New("underlying error"),
		},
		{
			name: "without underlying error",
			authError: &AuthError{
				Message: "Test error",
				Err:     nil,
			},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.authError.Unwrap()
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.Equal(t, tt.expected.Error(), result.Error())
			}
		})
	}
}

func TestRateLimitError_Error(t *testing.T) {
	tests := []struct {
		name           string
		rateLimitError *RateLimitError
		expected       string
	}{
		{
			name: "basic rate limit error",
			rateLimitError: &RateLimitError{
				RetryAfter: 60,
				Message:    "Too many requests",
			},
			expected: "rate limit exceeded: Too many requests (retry after 60 seconds)",
		},
		{
			name: "rate limit with zero retry after",
			rateLimitError: &RateLimitError{
				RetryAfter: 0,
				Message:    "Rate limited",
			},
			expected: "rate limit exceeded: Rate limited (retry after 0 seconds)",
		},
		{
			name: "rate limit with large retry after",
			rateLimitError: &RateLimitError{
				RetryAfter: 3600,
				Message:    "Daily limit exceeded",
			},
			expected: "rate limit exceeded: Daily limit exceeded (retry after 3600 seconds)",
		},
		{
			name: "rate limit with empty message",
			rateLimitError: &RateLimitError{
				RetryAfter: 30,
				Message:    "",
			},
			expected: "rate limit exceeded:  (retry after 30 seconds)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.rateLimitError.Error()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name            string
		validationError *ValidationError
		expected        string
	}{
		{
			name: "basic validation error",
			validationError: &ValidationError{
				Field:   "email",
				Message: "is required",
			},
			expected: "validation error for field 'email': is required",
		},
		{
			name: "validation error with complex message",
			validationError: &ValidationError{
				Field:   "password",
				Message: "must be at least 8 characters long and contain uppercase, lowercase, and numeric characters",
			},
			expected: "validation error for field 'password': must be at least 8 characters long and contain uppercase, lowercase, and numeric characters",
		},
		{
			name: "validation error with empty field",
			validationError: &ValidationError{
				Field:   "",
				Message: "unknown field error",
			},
			expected: "validation error for field '': unknown field error",
		},
		{
			name: "validation error with empty message",
			validationError: &ValidationError{
				Field:   "username",
				Message: "",
			},
			expected: "validation error for field 'username': ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.validationError.Error()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNetworkError_Error(t *testing.T) {
	tests := []struct {
		name         string
		networkError *NetworkError
		expected     string
	}{
		{
			name: "error without underlying error",
			networkError: &NetworkError{
				Message: "Connection failed",
			},
			expected: "network error: Connection failed",
		},
		{
			name: "error with underlying error",
			networkError: &NetworkError{
				Message: "Request timeout",
				Err:     errors.New("context deadline exceeded"),
			},
			expected: "network error: Request timeout - context deadline exceeded",
		},
		{
			name: "error with nil underlying error",
			networkError: &NetworkError{
				Message: "Network unreachable",
				Err:     nil,
			},
			expected: "network error: Network unreachable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.networkError.Error()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNetworkError_Unwrap(t *testing.T) {
	tests := []struct {
		name         string
		networkError *NetworkError
		expected     error
	}{
		{
			name: "with underlying error",
			networkError: &NetworkError{
				Message: "Test error",
				Err:     errors.New("underlying network error"),
			},
			expected: errors.New("underlying network error"),
		},
		{
			name: "without underlying error",
			networkError: &NetworkError{
				Message: "Test error",
				Err:     nil,
			},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.networkError.Unwrap()
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.Equal(t, tt.expected.Error(), result.Error())
			}
		})
	}
}

func TestNetworkError_IsRetryable(t *testing.T) {
	networkError := &NetworkError{
		Message: "Connection failed",
		Err:     errors.New("network timeout"),
	}

	// Network errors should always be retryable
	assert.True(t, networkError.IsRetryable())

	// Test with different underlying errors
	networkError.Err = nil
	assert.True(t, networkError.IsRetryable())

	networkError.Err = errors.New("DNS resolution failed")
	assert.True(t, networkError.IsRetryable())
}

func TestErrorTypes_AsError(t *testing.T) {
	// Test that all error types implement the error interface
	var err error

	// APIError
	apiErr := &APIError{StatusCode: 404, Message: "Not found"}
	err = apiErr
	assert.Equal(t, "API error 404: Not found", err.Error())

	// AuthError
	authErr := &AuthError{Message: "Auth failed"}
	err = authErr
	assert.Equal(t, "authentication error: Auth failed", err.Error())

	// RateLimitError
	rateLimitErr := &RateLimitError{RetryAfter: 60, Message: "Rate limited"}
	err = rateLimitErr
	assert.Equal(t, "rate limit exceeded: Rate limited (retry after 60 seconds)", err.Error())

	// ValidationError
	validationErr := &ValidationError{Field: "email", Message: "is required"}
	err = validationErr
	assert.Equal(t, "validation error for field 'email': is required", err.Error())

	// NetworkError
	networkErr := &NetworkError{Message: "Network failed"}
	err = networkErr
	assert.Equal(t, "network error: Network failed", err.Error())
}

func TestErrorChaining(t *testing.T) {
	// Test error unwrapping with errors.Is and errors.As
	originalErr := errors.New("original error")

	authErr := &AuthError{
		Message: "Authentication failed",
		Err:     originalErr,
	}

	// Test that we can unwrap to the original error
	assert.True(t, errors.Is(authErr, originalErr))

	networkErr := &NetworkError{
		Message: "Network error",
		Err:     originalErr,
	}

	// Test that we can unwrap to the original error
	assert.True(t, errors.Is(networkErr, originalErr))

	// Test errors.As functionality
	var targetAuthErr *AuthError
	assert.True(t, errors.As(authErr, &targetAuthErr))
	assert.Equal(t, "Authentication failed", targetAuthErr.Message)

	var targetNetworkErr *NetworkError
	assert.True(t, errors.As(networkErr, &targetNetworkErr))
	assert.Equal(t, "Network error", targetNetworkErr.Message)
}

func TestAPIError_ComplexScenarios(t *testing.T) {
	// Test APIError with various combinations of fields
	tests := []struct {
		name     string
		apiError *APIError
		checks   func(*testing.T, *APIError)
	}{
		{
			name: "server error should be retryable",
			apiError: &APIError{
				StatusCode: 500,
				Message:    "Internal server error",
			},
			checks: func(t *testing.T, err *APIError) {
				assert.True(t, err.IsRetryable())
				assert.Contains(t, err.Error(), "500")
				assert.Contains(t, err.Error(), "Internal server error")
			},
		},
		{
			name: "client error should not be retryable",
			apiError: &APIError{
				StatusCode: 400,
				Message:    "Bad request",
			},
			checks: func(t *testing.T, err *APIError) {
				assert.False(t, err.IsRetryable())
				assert.Contains(t, err.Error(), "400")
				assert.Contains(t, err.Error(), "Bad request")
			},
		},
		{
			name: "rate limit error should be retryable",
			apiError: &APIError{
				StatusCode: 429,
				Message:    "Too many requests",
			},
			checks: func(t *testing.T, err *APIError) {
				assert.True(t, err.IsRetryable())
				assert.Contains(t, err.Error(), "429")
				assert.Contains(t, err.Error(), "Too many requests")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.checks(t, tt.apiError)
		})
	}
}

func TestErrorConstruction(t *testing.T) {
	// Test creating errors with various constructors
	t.Run("APIError construction", func(t *testing.T) {
		err := &APIError{
			StatusCode: 422,
			Message:    "Validation failed",
			Details:    "Email is invalid",
			Property:   "email",
			Help:       "Provide a valid email address",
			RequestID:  "req-12345",
		}

		assert.Equal(t, 422, err.StatusCode)
		assert.Equal(t, "Validation failed", err.Message)
		assert.Equal(t, "Email is invalid", err.Details)
		assert.Equal(t, "email", err.Property)
		assert.Equal(t, "Provide a valid email address", err.Help)
		assert.Equal(t, "req-12345", err.RequestID)
		assert.False(t, err.IsRetryable())
	})

	t.Run("AuthError construction", func(t *testing.T) {
		underlyingErr := errors.New("connection refused")
		err := &AuthError{
			Message: "Failed to authenticate",
			Err:     underlyingErr,
		}

		assert.Equal(t, "Failed to authenticate", err.Message)
		assert.Equal(t, underlyingErr, err.Err)
		assert.Equal(t, underlyingErr, err.Unwrap())
	})

	t.Run("RateLimitError construction", func(t *testing.T) {
		err := &RateLimitError{
			RetryAfter: 120,
			Message:    "API quota exceeded",
		}

		assert.Equal(t, 120, err.RetryAfter)
		assert.Equal(t, "API quota exceeded", err.Message)
	})

	t.Run("ValidationError construction", func(t *testing.T) {
		err := &ValidationError{
			Field:   "password",
			Message: "must contain at least one uppercase letter",
		}

		assert.Equal(t, "password", err.Field)
		assert.Equal(t, "must contain at least one uppercase letter", err.Message)
	})

	t.Run("NetworkError construction", func(t *testing.T) {
		underlyingErr := errors.New("DNS lookup failed")
		err := &NetworkError{
			Message: "Failed to resolve hostname",
			Err:     underlyingErr,
		}

		assert.Equal(t, "Failed to resolve hostname", err.Message)
		assert.Equal(t, underlyingErr, err.Err)
		assert.Equal(t, underlyingErr, err.Unwrap())
		assert.True(t, err.IsRetryable())
	})
}

// Benchmark tests for error string generation
func BenchmarkAPIError_Error(b *testing.B) {
	apiErr := &APIError{
		StatusCode: 422,
		Message:    "Validation failed",
		Details:    "The email field is required and must be a valid email address",
		Property:   "email",
		Help:       "Please provide a valid email address in the format user@domain.com",
		RequestID:  "req-12345-67890-abcdef",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = apiErr.Error()
	}
}

func BenchmarkAuthError_Error(b *testing.B) {
	authErr := &AuthError{
		Message: "Authentication failed due to invalid credentials",
		Err:     errors.New("underlying network connection timeout after 30 seconds"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = authErr.Error()
	}
}

func BenchmarkNetworkError_Error(b *testing.B) {
	networkErr := &NetworkError{
		Message: "Failed to establish connection to remote server",
		Err:     errors.New("dial tcp 192.168.1.1:443: connect: connection refused"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = networkErr.Error()
	}
}
