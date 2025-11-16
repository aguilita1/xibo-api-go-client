// pkg\xibocmsapi\http_test.go
package xibocmsapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createTestAuthManager(token string) *AuthManager {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Set a mock token if provided
	if token != "" {
		tokenInfo := &TokenInfo{
			AccessToken: token,
			TokenType:   "Bearer",
			ExpiresIn:   3600,
			ExpiresAt:   time.Now().Add(time.Hour),
		}
		authMgr.setToken(tokenInfo)
	}

	return authMgr
}

func TestNewHTTPClient(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("info", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	assert.NotNil(t, httpClient)
	assert.Equal(t, config, httpClient.config)
	assert.Equal(t, logger, httpClient.logger)
	assert.Equal(t, authMgr, httpClient.authMgr)
	assert.NotNil(t, httpClient.httpClient)
	assert.Equal(t, config.Timeout, httpClient.httpClient.Timeout)
}

func TestHTTPClient_Get(t *testing.T) {
	// Test successful GET request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/test-endpoint", r.URL.Path)
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		assert.Equal(t, string(ContentTypeJSON), r.Header.Get("Accept"))
		assert.Equal(t, "xibo-cms-api-go-client/1.0", r.Header.Get("User-Agent"))

		// Check query parameters
		assert.Equal(t, "value1", r.URL.Query().Get("param1"))
		assert.Equal(t, "value2", r.URL.Query().Get("param2"))

		response := map[string]interface{}{
			"success": true,
			"data":    "test data",
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-ID", "test-request-id")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 3,
		RetryDelay:    100 * time.Millisecond,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	params := map[string]string{
		"param1": "value1",
		"param2": "value2",
	}

	resp, err := httpClient.Get(ctx, "/test-endpoint", params)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
	assert.NotNil(t, resp.Data)
	assert.Equal(t, "test-request-id", resp.Meta.RequestID)

	// Verify response data
	data, ok := resp.Data.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, true, data["success"])
	assert.Equal(t, "test data", data["data"])
}

func TestHTTPClient_Get_NoParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/test-endpoint", r.URL.Path)
		assert.Empty(t, r.URL.RawQuery)

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("success")); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test-endpoint", nil)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "success", resp.Data)
}

func TestHTTPClient_Post(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/test-endpoint", r.URL.Path)
		assert.Equal(t, string(ContentTypeJSON), r.Header.Get("Content-Type"))
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

		// Read and verify request body
		var requestBody map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&requestBody)
		require.NoError(t, err)
		assert.Equal(t, "test", requestBody["name"])
		assert.Equal(t, float64(123), requestBody["value"])

		response := map[string]interface{}{
			"id":      1,
			"created": true,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	body := map[string]interface{}{
		"name":  "test",
		"value": 123,
	}

	resp, err := httpClient.Post(ctx, "/test-endpoint", body)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 201, resp.StatusCode)

	data, ok := resp.Data.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, float64(1), data["id"])
	assert.Equal(t, true, data["created"])
}

func TestHTTPClient_Post_NilBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Empty(t, r.Header.Get("Content-Type"))

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Post(ctx, "/test-endpoint", nil)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestHTTPClient_Put(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "PUT", r.Method)
		assert.Equal(t, "/test-endpoint", r.URL.Path)
		assert.Equal(t, string(ContentTypeJSON), r.Header.Get("Content-Type"))

		var requestBody map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&requestBody)
		require.NoError(t, err)
		assert.Equal(t, "updated", requestBody["status"])

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"updated": true}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	body := map[string]interface{}{
		"status": "updated",
	}

	resp, err := httpClient.Put(ctx, "/test-endpoint", body)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)

	data, ok := resp.Data.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, true, data["updated"])
}

func TestHTTPClient_Delete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Equal(t, "/test-endpoint", r.URL.Path)

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Delete(ctx, "/test-endpoint")

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 204, resp.StatusCode)
}

func TestHTTPClient_RetryLogic(t *testing.T) {
	attemptCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		if attemptCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"success": true}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 3,
		RetryDelay:    10 * time.Millisecond,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test", nil)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, 3, attemptCount) // Should have made 3 attempts
}

func TestHTTPClient_RetryExhausted(t *testing.T) {
	attemptCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 2,
		RetryDelay:    10 * time.Millisecond,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test", nil)

	assert.Error(t, err)
	assert.NotNil(t, resp) // Response is returned even for errors
	assert.Equal(t, 500, resp.StatusCode)
	assert.Equal(t, 2, attemptCount) // Should have made 2 attempts

	apiErr, ok := err.(*APIError)
	require.True(t, ok)
	assert.Equal(t, 500, apiErr.StatusCode)
}

func TestHTTPClient_RateLimit(t *testing.T) {
	attemptCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		if attemptCount == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"success": true}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:            server.URL,
		RetryAttempts:      2,
		RetryDelay:         10 * time.Millisecond,
		CollectionInterval: 1 * time.Second,
		Timeout:            30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	start := time.Now()
	resp, err := httpClient.Get(ctx, "/test", nil)
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, 2, attemptCount)
	assert.True(t, duration >= 1*time.Second) // Should have waited for rate limit
}

func TestHTTPClient_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errorResp := map[string]interface{}{
			"message":  "Resource not found",
			"details":  "The requested resource does not exist",
			"property": "id",
			"help":     "Check the resource ID",
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-ID", "error-request-id")
		w.WriteHeader(http.StatusNotFound)
		if err := json.NewEncoder(w).Encode(errorResp); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test", nil)

	assert.Error(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 404, resp.StatusCode)
	assert.NotNil(t, resp.Error)

	apiErr, ok := err.(*APIError)
	require.True(t, ok)
	assert.Equal(t, 404, apiErr.StatusCode)
	assert.Equal(t, "Resource not found", apiErr.Message)
	assert.Equal(t, "The requested resource does not exist", apiErr.Details)
	assert.Equal(t, "id", apiErr.Property)
	assert.Equal(t, "Check the resource ID", apiErr.Help)
	assert.Equal(t, "error-request-id", apiErr.RequestID)
}

func TestHTTPClient_NonJSONResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("plain text response")); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test", nil)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "plain text response", resp.Data)
}

func TestHTTPClient_NetworkError(t *testing.T) {
	config := &Config{
		BaseURL:       "http://invalid-url-that-does-not-exist.local",
		RetryAttempts: 2,
		RetryDelay:    10 * time.Millisecond,
		Timeout:       1 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test", nil)

	assert.Error(t, err)
	assert.Nil(t, resp)

	networkErr, ok := err.(*NetworkError)
	require.True(t, ok)
	assert.Contains(t, networkErr.Message, "HTTP request failed")
	assert.NotNil(t, networkErr.Err)
}

func TestHTTPClient_MarshalError(t *testing.T) {
	config := &Config{
		BaseURL:       "https://example.com",
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("test-token")

	httpClient := NewHTTPClient(config, logger, authMgr)

	// Create a body that can't be marshaled to JSON
	invalidBody := make(chan int)

	ctx := context.Background()
	resp, err := httpClient.Post(ctx, "/test", invalidBody)

	assert.Error(t, err)
	assert.Nil(t, resp)

	validationErr, ok := err.(*ValidationError)
	require.True(t, ok)
	assert.Equal(t, "body", validationErr.Field)
	assert.Contains(t, validationErr.Message, "failed to marshal request body")
}

func TestHTTPClient_buildURL(t *testing.T) {
	config := &Config{
		BaseURL: "https://example.com/api/",
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("")

	httpClient := NewHTTPClient(config, logger, authMgr)

	tests := []struct {
		endpoint string
		expected string
	}{
		{"/test", "https://example.com/api/test"},
		{"test", "https://example.com/api/test"},
		{"/test/", "https://example.com/api/test/"},
		{"", "https://example.com/api/"},
	}

	for _, tt := range tests {
		result := httpClient.buildURL(tt.endpoint)
		assert.Equal(t, tt.expected, result)
	}
}

func TestHTTPClient_encodeParams(t *testing.T) {
	config := &Config{}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("")

	httpClient := NewHTTPClient(config, logger, authMgr)

	params := map[string]string{
		"param1": "value1",
		"param2": "value2",
	}

	result := httpClient.encodeParams(params)

	// Since map iteration order is not guaranteed, check both possible orders
	assert.True(t,
		result == "param1=value1&param2=value2" ||
			result == "param2=value2&param1=value1")
}

func TestHTTPClient_headersToMap(t *testing.T) {
	config := &Config{}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("")

	httpClient := NewHTTPClient(config, logger, authMgr)

	headers := http.Header{
		"Content-Type":  []string{"application/json"},
		"Authorization": []string{"Bearer secret-token"},
		"Accept":        []string{"application/json", "text/plain"},
	}

	result := httpClient.headersToMap(headers)

	assert.Equal(t, "application/json", result["Content-Type"])
	assert.Equal(t, "Bearer ***", result["Authorization"]) // Should be masked
	assert.Equal(t, "application/json", result["Accept"])  // Should take first value
}

func TestHTTPClient_calculateRetryDelay(t *testing.T) {
	config := &Config{
		RetryDelay: 1 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("")

	httpClient := NewHTTPClient(config, logger, authMgr)

	tests := []struct {
		attempt  int
		expected time.Duration
	}{
		{1, 1 * time.Second},  // 1 * 2^0 = 1
		{2, 2 * time.Second},  // 1 * 2^1 = 2
		{3, 4 * time.Second},  // 1 * 2^2 = 4
		{4, 8 * time.Second},  // 1 * 2^3 = 8
		{5, 16 * time.Second}, // 1 * 2^4 = 16
		{6, 30 * time.Second}, // 1 * 2^5 = 32, but capped at 30
	}

	for _, tt := range tests {
		result := httpClient.calculateRetryDelay(tt.attempt)
		assert.Equal(t, tt.expected, result)
	}
}

func TestHTTPClient_parseRetryAfter(t *testing.T) {
	config := &Config{}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("")

	httpClient := NewHTTPClient(config, logger, authMgr)

	tests := []struct {
		retryAfter string
		expected   int
	}{
		{"", 0},
		{"60", 60},
		{"0", 0},
		{"invalid", 0},
		{time.Now().Add(5 * time.Second).Format(time.RFC1123), 5},
		{time.Now().Add(-5 * time.Second).Format(time.RFC1123), 0}, // Past date
	}

	for _, tt := range tests {
		result := httpClient.parseRetryAfter(tt.retryAfter)
		if tt.retryAfter != "" && strings.Contains(tt.retryAfter, ":") {
			// For date parsing, allow some tolerance
			assert.True(t, result >= tt.expected-1 && result <= tt.expected+1)
		} else {
			assert.Equal(t, tt.expected, result)
		}
	}
}

func TestHTTPClient_isRetryableStatusCode(t *testing.T) {
	config := &Config{}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("")

	httpClient := NewHTTPClient(config, logger, authMgr)

	tests := []struct {
		statusCode int
		expected   bool
	}{
		{200, false},
		{400, false},
		{404, false},
		{429, true}, // Too Many Requests
		{500, true}, // Internal Server Error
		{502, true}, // Bad Gateway
		{503, true}, // Service Unavailable
	}

	for _, tt := range tests {
		result := httpClient.isRetryableStatusCode(tt.statusCode)
		assert.Equal(t, tt.expected, result)
	}
}

func TestHTTPClient_NoToken(t *testing.T) {
	config := &Config{
		BaseURL:       "https://example.com",
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := createTestAuthManager("") // No token

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test", nil)

	// Should fail because no token is available
	assert.Error(t, err)
	assert.Nil(t, resp)

	authErr, ok := err.(*AuthError)
	require.True(t, ok)
	assert.Equal(t, "no token available, authentication required", authErr.Message)
}

func TestHTTPClient_EmptyToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify no Authorization header is set when token is empty
		assert.Empty(t, r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"success": true}`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:       server.URL,
		RetryAttempts: 1,
		Timeout:       30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)

	// Create auth manager with empty token but set as valid
	authMgr := createTestAuthManager("")
	// Manually set an empty token that's not expired to bypass EnsureValidToken
	tokenInfo := &TokenInfo{
		AccessToken: "", // Empty token
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(time.Hour),
	}
	authMgr.setToken(tokenInfo)

	httpClient := NewHTTPClient(config, logger, authMgr)

	ctx := context.Background()
	resp, err := httpClient.Get(ctx, "/test", nil)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
}
