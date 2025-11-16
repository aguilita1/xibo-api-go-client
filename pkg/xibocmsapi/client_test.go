// pkg\xibocmsapi\client_test.go
package xibocmsapi

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
		errorField  string
	}{
		{
			name:        "nil config should use defaults",
			config:      nil,
			expectError: true, // Will fail validation due to missing required fields
			errorField:  "BaseURL",
		},
		{
			name: "missing base URL",
			config: &Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				TokenURL:     "https://example.com/token",
			},
			expectError: true,
			errorField:  "BaseURL",
		},
		{
			name: "missing client ID",
			config: &Config{
				BaseURL:      "https://example.com/api",
				ClientSecret: "test-client-secret",
				TokenURL:     "https://example.com/token",
			},
			expectError: true,
			errorField:  "ClientID",
		},
		{
			name: "missing client secret",
			config: &Config{
				BaseURL:  "https://example.com/api",
				ClientID: "test-client-id",
				TokenURL: "https://example.com/token",
			},
			expectError: true,
			errorField:  "ClientSecret",
		},
		{
			name: "missing token URL",
			config: &Config{
				BaseURL:      "https://example.com/api",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
			},
			expectError: true,
			errorField:  "TokenURL",
		},
		{
			name: "valid config",
			config: &Config{
				BaseURL:      "https://example.com/api",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				TokenURL:     "https://example.com/token",
				AuthURL:      "https://example.com/auth",
				Timeout:      30 * time.Second,
				LogLevel:     "info",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, client)

				if tt.errorField != "" {
					validationErr, ok := err.(*ValidationError)
					require.True(t, ok, "Expected ValidationError")
					assert.Equal(t, tt.errorField, validationErr.Field)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)

				// Verify client configuration
				config := client.GetConfig()
				assert.Equal(t, tt.config.BaseURL, config.BaseURL)
				assert.Equal(t, tt.config.ClientID, config.ClientID)
				assert.Equal(t, tt.config.ClientSecret, config.ClientSecret)
				assert.Equal(t, tt.config.TokenURL, config.TokenURL)

				// Clean up
				defer func() { _ = client.Close() }()
			}
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	assert.NotNil(t, config)
	assert.Equal(t, 30*time.Second, config.Timeout)
	assert.Equal(t, 3, config.RetryAttempts)
	assert.Equal(t, 1*time.Second, config.RetryDelay)
	assert.Equal(t, 5*time.Second, config.CollectionInterval)
	assert.Equal(t, "info", config.LogLevel)
	assert.False(t, config.Debug)
}

func TestConfigChaining(t *testing.T) {
	config := DefaultConfig().
		WithBaseURL("https://test.example.com/api").
		WithOAuth2Credentials("client-id", "client-secret", "token-url", "auth-url").
		WithTimeout(60*time.Second).
		WithRetryConfig(5, 3*time.Second).
		WithDebug(true)

	assert.Equal(t, "https://test.example.com/api", config.BaseURL)
	assert.Equal(t, "client-id", config.ClientID)
	assert.Equal(t, "client-secret", config.ClientSecret)
	assert.Equal(t, "token-url", config.TokenURL)
	assert.Equal(t, "auth-url", config.AuthURL)
	assert.Equal(t, 60*time.Second, config.Timeout)
	assert.Equal(t, 5, config.RetryAttempts)
	assert.Equal(t, 3*time.Second, config.RetryDelay)
	assert.True(t, config.Debug)
	assert.Equal(t, "debug", config.LogLevel)
}

func TestClientAuthentication(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		AuthURL:      "https://example.com/auth",
		Timeout:      30 * time.Second,
		LogLevel:     "debug",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer func() { _ = client.Close() }()

	// Initially not authenticated
	assert.False(t, client.IsAuthenticated())
	assert.Empty(t, client.GetAccessToken())

	// Note: We can't test actual authentication without a real server
	// In a real test, you would mock the HTTP client or use a test server
}

func TestClientClose(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
		LogLevel:     "info",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)

	// Close should not return an error
	err = client.Close()
	assert.NoError(t, err)

	// After close, client should not be authenticated
	assert.False(t, client.IsAuthenticated())
	assert.Empty(t, client.GetAccessToken())
}

func TestClientSetLogLevel(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
		LogLevel:     "info",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer func() { _ = client.Close() }()

	// Initial log level
	assert.Equal(t, "info", client.GetConfig().LogLevel)

	// Change log level
	client.SetLogLevel("debug")
	assert.Equal(t, "debug", client.GetConfig().LogLevel)

	client.SetLogLevel("error")
	assert.Equal(t, "error", client.GetConfig().LogLevel)
}

func TestNewClientFromEnv(t *testing.T) {
	// This test would require setting environment variables
	// For now, we'll just test that it doesn't panic
	client, err := NewClientFromEnv()

	// Should fail due to missing environment variables
	assert.Error(t, err)
	assert.Nil(t, client)
}

func TestNewClientWithConfig(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		AuthURL:      "https://example.com/auth",
		Timeout:      30 * time.Second,
		LogLevel:     "info",
	}

	client, err := NewClientWithConfig(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer func() { _ = client.Close() }()

	// Verify it's the same as NewClient
	assert.Equal(t, config.BaseURL, client.GetConfig().BaseURL)
	assert.Equal(t, config.ClientID, client.GetConfig().ClientID)
}

func TestNewClientWithConfigError(t *testing.T) {
	config := &Config{
		// Missing required fields
		BaseURL: "https://example.com/api",
	}

	client, err := NewClientWithConfig(config)
	assert.Error(t, err)
	assert.Nil(t, client)
}

func TestLoadConfigFromEnv(t *testing.T) {
	// Save original environment
	originalEnv := map[string]string{
		"XIBO_BASE_URL":      os.Getenv("XIBO_BASE_URL"),
		"XIBO_CLIENT_ID":     os.Getenv("XIBO_CLIENT_ID"),
		"XIBO_CLIENT_SECRET": os.Getenv("XIBO_CLIENT_SECRET"),
		"XIBO_TOKEN_URL":     os.Getenv("XIBO_TOKEN_URL"),
		"XIBO_AUTH_URL":      os.Getenv("XIBO_AUTH_URL"),
		"XIBO_LOG_LEVEL":     os.Getenv("XIBO_LOG_LEVEL"),
		"XIBO_DEBUG":         os.Getenv("XIBO_DEBUG"),
	}

	// Clean up environment after test
	defer func() {
		for key, value := range originalEnv {
			if value == "" {
				if err := os.Unsetenv(key); err != nil {
					t.Fatalf("failed to unset env: %v", err)
				}
			} else {
				if err := os.Setenv(key, value); err != nil {
					t.Fatalf("failed to set env: %v", err)
				}
			}
		}
	}()

	// Test with environment variables set
	if err := os.Setenv("XIBO_BASE_URL", "https://env.example.com/api"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_CLIENT_ID", "env-client-id"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_CLIENT_SECRET", "env-client-secret"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_TOKEN_URL", "https://env.example.com/token"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_AUTH_URL", "https://env.example.com/auth"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_LOG_LEVEL", "debug"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_DEBUG", "true"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}

	config := DefaultConfig()
	loadConfigFromEnv(config)

	assert.Equal(t, "https://env.example.com/api", config.BaseURL)
	assert.Equal(t, "env-client-id", config.ClientID)
	assert.Equal(t, "env-client-secret", config.ClientSecret)
	assert.Equal(t, "https://env.example.com/token", config.TokenURL)
	assert.Equal(t, "https://env.example.com/auth", config.AuthURL)
	assert.Equal(t, "debug", config.LogLevel)
	assert.True(t, config.Debug)
}

func TestLoadConfigFromEnvDebugFlag(t *testing.T) {
	// Save original environment
	originalDebug := os.Getenv("XIBO_DEBUG")
	defer func() {
		if originalDebug == "" {
			if err := os.Unsetenv("XIBO_DEBUG"); err != nil {
				t.Fatalf("failed to unset env: %v", err)
			}
		} else {
			if err := os.Setenv("XIBO_DEBUG", originalDebug); err != nil {
				t.Fatalf("failed to set env: %v", err)
			}
		}
	}()

	// Test with XIBO_DEBUG=1
	if err := os.Setenv("XIBO_DEBUG", "1"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	config := DefaultConfig()
	loadConfigFromEnv(config)
	assert.True(t, config.Debug)
	assert.Equal(t, "debug", config.LogLevel)

	// Test with XIBO_DEBUG=false
	if err := os.Setenv("XIBO_DEBUG", "false"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	config = DefaultConfig()
	loadConfigFromEnv(config)
	assert.False(t, config.Debug)
}

func TestClientAuthenticationMethods(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		AuthURL:      "https://example.com/auth",
		Timeout:      30 * time.Second,
		LogLevel:     "info",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer func() { _ = client.Close() }()

	ctx := context.Background()

	// Test Authenticate method (will fail without real server)
	err = client.Authenticate(ctx)
	assert.Error(t, err)

	// Test AuthenticateWithCode method (will fail without real server)
	err = client.AuthenticateWithCode(ctx, "test-code", "https://example.com/callback")
	assert.Error(t, err)

	// Test GetAuthorizationURL
	authURL := client.GetAuthorizationURL("https://example.com/callback", "test-state", []string{"read", "write"})
	assert.Contains(t, authURL, config.AuthURL)
	assert.Contains(t, authURL, "client_id=test-client-id")
	assert.Contains(t, authURL, "redirect_uri=https%3A%2F%2Fexample.com%2Fcallback")
	assert.Contains(t, authURL, "state=test-state")
	assert.Contains(t, authURL, "scope=read+write")
}

func TestClientHTTPMethods(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
		LogLevel:     "info",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer func() { _ = client.Close() }()

	ctx := context.Background()

	// Test GET method (will fail without real server)
	_, err = client.Get(ctx, "/test", map[string]string{"param": "value"})
	assert.Error(t, err)

	// Test POST method (will fail without real server)
	_, err = client.Post(ctx, "/test", map[string]interface{}{"key": "value"})
	assert.Error(t, err)

	// Test PUT method (will fail without real server)
	_, err = client.Put(ctx, "/test", map[string]interface{}{"key": "value"})
	assert.Error(t, err)

	// Test DELETE method (will fail without real server)
	_, err = client.Delete(ctx, "/test")
	assert.Error(t, err)
}

func TestClientClearToken(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
		LogLevel:     "info",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer func() { _ = client.Close() }()

	// Clear token should not cause any issues
	client.ClearToken()
	assert.False(t, client.IsAuthenticated())
	assert.Empty(t, client.GetAccessToken())
}

func TestClientContextCancellation(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
		LogLevel:     "info",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer func() { _ = client.Close() }()

	// Create a cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Operations with cancelled context should fail
	err = client.Authenticate(ctx)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled), "expected context.Canceled, got %v", err)
}

func TestValidateConfigAllFields(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
		errorField  string
	}{
		{
			name: "all fields present",
			config: &Config{
				BaseURL:      "https://example.com/api",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				TokenURL:     "https://example.com/token",
			},
			expectError: false,
		},
		{
			name: "empty base URL",
			config: &Config{
				BaseURL:      "",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				TokenURL:     "https://example.com/token",
			},
			expectError: true,
			errorField:  "BaseURL",
		},
		{
			name: "empty client ID",
			config: &Config{
				BaseURL:      "https://example.com/api",
				ClientID:     "",
				ClientSecret: "test-client-secret",
				TokenURL:     "https://example.com/token",
			},
			expectError: true,
			errorField:  "ClientID",
		},
		{
			name: "empty client secret",
			config: &Config{
				BaseURL:      "https://example.com/api",
				ClientID:     "test-client-id",
				ClientSecret: "",
				TokenURL:     "https://example.com/token",
			},
			expectError: true,
			errorField:  "ClientSecret",
		},
		{
			name: "empty token URL",
			config: &Config{
				BaseURL:      "https://example.com/api",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				TokenURL:     "",
			},
			expectError: true,
			errorField:  "TokenURL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.config)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorField != "" {
					validationErr, ok := err.(*ValidationError)
					require.True(t, ok, "Expected ValidationError")
					assert.Equal(t, tt.errorField, validationErr.Field)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
