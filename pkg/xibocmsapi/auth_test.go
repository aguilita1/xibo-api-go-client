// pkg\xibocmsapi\auth_test.go
package xibocmsapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAuthManager(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("info", nil)

	authMgr := NewAuthManager(config, logger)

	assert.NotNil(t, authMgr)
	assert.Equal(t, config, authMgr.config)
	assert.Equal(t, logger, authMgr.logger)
	assert.NotNil(t, authMgr.httpClient)
	assert.Equal(t, config.Timeout, authMgr.httpClient.Timeout)
	assert.Nil(t, authMgr.token)
}

func TestAuthManager_Authenticate(t *testing.T) {
	// Test successful authentication
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/token", r.URL.Path)
		assert.Equal(t, string(ContentTypeFormData), r.Header.Get("Content-Type"))
		assert.Equal(t, string(ContentTypeJSON), r.Header.Get("Accept"))

		// Parse form data
		err := r.ParseForm()
		require.NoError(t, err)
		assert.Equal(t, string(GrantTypeClientCredentials), r.Form.Get("grant_type"))
		assert.Equal(t, "test-client-id", r.Form.Get("client_id"))
		assert.Equal(t, "test-client-secret", r.Form.Get("client_secret"))

		// Return successful token response
		response := map[string]interface{}{
			"access_token": "test-access-token",
			"token_type":   "Bearer",
			"expires_in":   3600,
			"scope":        "read write",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     server.URL + "/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	ctx := context.Background()
	err := authMgr.Authenticate(ctx)

	assert.NoError(t, err)
	assert.True(t, authMgr.IsAuthenticated())
	assert.Equal(t, "test-access-token", authMgr.GetAccessToken())

	token := authMgr.getToken()
	assert.NotNil(t, token)
	assert.Equal(t, "test-access-token", token.AccessToken)
	assert.Equal(t, "Bearer", token.TokenType)
	assert.Equal(t, 3600, token.ExpiresIn)
	assert.Equal(t, "read write", token.Scope)
	assert.True(t, token.ExpiresAt.After(time.Now()))
}

func TestAuthManager_AuthenticateClientCredentials_Errors(t *testing.T) {
	tests := []struct {
		name           string
		serverResponse func(w http.ResponseWriter, r *http.Request)
		expectedError  string
	}{
		{
			name: "HTTP error status",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
			},
			expectedError: "token request failed with status 400",
		},
		{
			name: "OAuth2 error response",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				response := map[string]interface{}{
					"error":             "invalid_client",
					"error_description": "Client authentication failed",
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Fatalf("failed to encode response: %v", err)
				}
			},
			expectedError: "OAuth2 error: invalid_client - Client authentication failed",
		},
		{
			name: "missing access token",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				response := map[string]interface{}{
					"token_type": "Bearer",
					"expires_in": 3600,
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Fatalf("failed to encode response: %v", err)
				}
			},
			expectedError: "no access token in response",
		},
		{
			name: "invalid JSON response",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte("invalid json")); err != nil {
					t.Fatalf("failed to write response: %v", err)
				}
			},
			expectedError: "failed to parse token response",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverResponse))
			defer server.Close()

			config := &Config{
				BaseURL:      "https://example.com/api",
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				TokenURL:     server.URL + "/token",
				Timeout:      30 * time.Second,
			}
			logger := utils.NewLogger("debug", nil)
			authMgr := NewAuthManager(config, logger)

			ctx := context.Background()
			err := authMgr.Authenticate(ctx)

			assert.Error(t, err)
			authErr, ok := err.(*AuthError)
			require.True(t, ok, "Expected AuthError")
			assert.Contains(t, authErr.Message, tt.expectedError)
			assert.False(t, authMgr.IsAuthenticated())
			assert.Empty(t, authMgr.GetAccessToken())
		})
	}
}

func TestAuthManager_AuthenticateAuthorizationCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/token", r.URL.Path)

		// Parse form data
		err := r.ParseForm()
		require.NoError(t, err)
		assert.Equal(t, string(GrantTypeAuthorizationCode), r.Form.Get("grant_type"))
		assert.Equal(t, "test-client-id", r.Form.Get("client_id"))
		assert.Equal(t, "test-client-secret", r.Form.Get("client_secret"))
		assert.Equal(t, "auth-code-123", r.Form.Get("code"))
		assert.Equal(t, "https://example.com/callback", r.Form.Get("redirect_uri"))

		// Return successful token response
		response := map[string]interface{}{
			"access_token":  "test-access-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "test-refresh-token",
			"scope":         "read write",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     server.URL + "/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	ctx := context.Background()
	err := authMgr.AuthenticateAuthorizationCode(ctx, "auth-code-123", "https://example.com/callback")

	assert.NoError(t, err)
	assert.True(t, authMgr.IsAuthenticated())
	assert.Equal(t, "test-access-token", authMgr.GetAccessToken())

	token := authMgr.getToken()
	assert.NotNil(t, token)
	assert.Equal(t, "test-access-token", token.AccessToken)
	assert.Equal(t, "Bearer", token.TokenType)
	assert.Equal(t, 3600, token.ExpiresIn)
	assert.Equal(t, "test-refresh-token", token.RefreshToken)
	assert.Equal(t, "read write", token.Scope)
}

func TestAuthManager_RefreshToken(t *testing.T) {
	// Test successful token refresh
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/token", r.URL.Path)

		// Parse form data
		err := r.ParseForm()
		require.NoError(t, err)
		assert.Equal(t, "refresh_token", r.Form.Get("grant_type"))
		assert.Equal(t, "test-client-id", r.Form.Get("client_id"))
		assert.Equal(t, "test-client-secret", r.Form.Get("client_secret"))
		assert.Equal(t, "old-refresh-token", r.Form.Get("refresh_token"))

		// Return successful token response
		response := map[string]interface{}{
			"access_token":  "new-access-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "new-refresh-token",
			"scope":         "read write",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     server.URL + "/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Set an existing token with refresh token
	existingToken := &TokenInfo{
		AccessToken:  "old-access-token",
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		RefreshToken: "old-refresh-token",
		Scope:        "read write",
		ExpiresAt:    time.Now().Add(time.Hour),
	}
	authMgr.setToken(existingToken)

	ctx := context.Background()
	err := authMgr.RefreshToken(ctx)

	assert.NoError(t, err)
	assert.True(t, authMgr.IsAuthenticated())
	assert.Equal(t, "new-access-token", authMgr.GetAccessToken())

	token := authMgr.getToken()
	assert.NotNil(t, token)
	assert.Equal(t, "new-access-token", token.AccessToken)
	assert.Equal(t, "new-refresh-token", token.RefreshToken)
}

func TestAuthManager_RefreshToken_NoRefreshToken(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Test with no token
	ctx := context.Background()
	err := authMgr.RefreshToken(ctx)
	assert.Error(t, err)
	authErr, ok := err.(*AuthError)
	require.True(t, ok)
	assert.Equal(t, "no refresh token available", authErr.Message)

	// Test with token but no refresh token
	tokenWithoutRefresh := &TokenInfo{
		AccessToken: "access-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(time.Hour),
	}
	authMgr.setToken(tokenWithoutRefresh)

	err = authMgr.RefreshToken(ctx)
	assert.Error(t, err)
	authErr, ok = err.(*AuthError)
	require.True(t, ok)
	assert.Equal(t, "no refresh token available", authErr.Message)
}

func TestAuthManager_RefreshToken_KeepOldRefreshToken(t *testing.T) {
	// Test when server doesn't return new refresh token
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return response without refresh_token
		response := map[string]interface{}{
			"access_token": "new-access-token",
			"token_type":   "Bearer",
			"expires_in":   3600,
			"scope":        "read write",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     server.URL + "/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Set an existing token with refresh token
	existingToken := &TokenInfo{
		AccessToken:  "old-access-token",
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		RefreshToken: "old-refresh-token",
		Scope:        "read write",
		ExpiresAt:    time.Now().Add(time.Hour),
	}
	authMgr.setToken(existingToken)

	ctx := context.Background()
	err := authMgr.RefreshToken(ctx)

	assert.NoError(t, err)
	token := authMgr.getToken()
	assert.NotNil(t, token)
	assert.Equal(t, "new-access-token", token.AccessToken)
	assert.Equal(t, "old-refresh-token", token.RefreshToken) // Should keep old refresh token
}

func TestAuthManager_GetAccessToken(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// No token initially
	assert.Empty(t, authMgr.GetAccessToken())

	// Set a token
	token := &TokenInfo{
		AccessToken: "test-access-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(time.Hour),
	}
	authMgr.setToken(token)

	assert.Equal(t, "test-access-token", authMgr.GetAccessToken())
}

func TestAuthManager_IsAuthenticated(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// No token initially
	assert.False(t, authMgr.IsAuthenticated())

	// Set a valid token
	validToken := &TokenInfo{
		AccessToken: "test-access-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(time.Hour),
	}
	authMgr.setToken(validToken)
	assert.True(t, authMgr.IsAuthenticated())

	// Set an expired token
	expiredToken := &TokenInfo{
		AccessToken: "expired-access-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(-time.Hour), // Expired
	}
	authMgr.setToken(expiredToken)
	assert.False(t, authMgr.IsAuthenticated())
}

func TestAuthManager_EnsureValidToken(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	ctx := context.Background()

	// No token
	err := authMgr.EnsureValidToken(ctx)
	assert.Error(t, err)
	authErr, ok := err.(*AuthError)
	require.True(t, ok)
	assert.Equal(t, "no token available, authentication required", authErr.Message)

	// Valid token
	validToken := &TokenInfo{
		AccessToken: "test-access-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(time.Hour),
	}
	authMgr.setToken(validToken)
	err = authMgr.EnsureValidToken(ctx)
	assert.NoError(t, err)

	// Expired token without refresh token
	expiredToken := &TokenInfo{
		AccessToken: "expired-access-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(-time.Hour),
	}
	authMgr.setToken(expiredToken)
	err = authMgr.EnsureValidToken(ctx)
	assert.Error(t, err)
	authErr, ok = err.(*AuthError)
	require.True(t, ok)
	assert.Equal(t, "token expired and no refresh token available", authErr.Message)
}

func TestAuthManager_EnsureValidToken_WithRefresh(t *testing.T) {
	// Mock server for refresh token request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"access_token":  "refreshed-access-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "new-refresh-token",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     server.URL + "/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Expired token with refresh token
	expiredToken := &TokenInfo{
		AccessToken:  "expired-access-token",
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		RefreshToken: "refresh-token",
		ExpiresAt:    time.Now().Add(-time.Hour),
	}
	authMgr.setToken(expiredToken)

	ctx := context.Background()
	err := authMgr.EnsureValidToken(ctx)

	assert.NoError(t, err)
	assert.Equal(t, "refreshed-access-token", authMgr.GetAccessToken())
}

func TestAuthManager_GetAuthorizationURL(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		AuthURL:      "https://example.com/auth",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	redirectURI := "https://example.com/callback"
	state := "random-state-123"
	scopes := []string{"read", "write", "admin"}

	authURL := authMgr.GetAuthorizationURL(redirectURI, state, scopes)

	// Parse the URL to verify parameters
	parsedURL, err := url.Parse(authURL)
	require.NoError(t, err)

	assert.Equal(t, "https", parsedURL.Scheme)
	assert.Equal(t, "example.com", parsedURL.Host)
	assert.Equal(t, "/auth", parsedURL.Path)

	params := parsedURL.Query()
	assert.Equal(t, "code", params.Get("response_type"))
	assert.Equal(t, "test-client-id", params.Get("client_id"))
	assert.Equal(t, redirectURI, params.Get("redirect_uri"))
	assert.Equal(t, state, params.Get("state"))
	assert.Equal(t, "read write admin", params.Get("scope"))
}

func TestAuthManager_GetAuthorizationURL_NoScopes(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		AuthURL:      "https://example.com/auth",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	authURL := authMgr.GetAuthorizationURL("https://example.com/callback", "state", nil)

	parsedURL, err := url.Parse(authURL)
	require.NoError(t, err)

	params := parsedURL.Query()
	assert.Empty(t, params.Get("scope"))
}

func TestAuthManager_ClearToken(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Set a token
	token := &TokenInfo{
		AccessToken: "test-access-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		ExpiresAt:   time.Now().Add(time.Hour),
	}
	authMgr.setToken(token)

	assert.True(t, authMgr.IsAuthenticated())
	assert.Equal(t, "test-access-token", authMgr.GetAccessToken())

	// Clear the token
	authMgr.ClearToken()

	assert.False(t, authMgr.IsAuthenticated())
	assert.Empty(t, authMgr.GetAccessToken())
	assert.Nil(t, authMgr.getToken())
}

func TestAuthManager_ThreadSafety(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "https://example.com/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Test concurrent access to token operations
	var wg sync.WaitGroup
	numGoroutines := 100

	// Concurrent token setting and getting
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			token := &TokenInfo{
				AccessToken: fmt.Sprintf("token-%d", id),
				TokenType:   "Bearer",
				ExpiresIn:   3600,
				ExpiresAt:   time.Now().Add(time.Hour),
			}

			authMgr.setToken(token)
			retrievedToken := authMgr.getToken()
			accessToken := authMgr.GetAccessToken()
			isAuth := authMgr.IsAuthenticated()

			// Basic assertions to ensure no panics and reasonable values
			assert.NotNil(t, retrievedToken)
			assert.NotEmpty(t, accessToken)
			assert.True(t, isAuth)
		}(i)
	}

	wg.Wait()

	// Ensure final state is consistent
	finalToken := authMgr.getToken()
	assert.NotNil(t, finalToken)
	assert.True(t, authMgr.IsAuthenticated())
	assert.NotEmpty(t, authMgr.GetAccessToken())
}

func TestAuthManager_ContextCancellation(t *testing.T) {
	// Server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		response := map[string]interface{}{
			"access_token": "test-access-token",
			"token_type":   "Bearer",
			"expires_in":   3600,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     server.URL + "/token",
		Timeout:      30 * time.Second,
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	// Create a context that will be cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := authMgr.Authenticate(ctx)
	assert.Error(t, err)
	// The error should be related to context cancellation
	assert.True(t, strings.Contains(err.Error(), "context canceled") || strings.Contains(err.Error(), "authentication error"))
}

func TestTokenInfo_IsExpired(t *testing.T) {
	// Test non-expired token
	validToken := &TokenInfo{
		AccessToken: "test-token",
		ExpiresAt:   time.Now().Add(2 * time.Minute), // Expires in 2 minutes
	}
	assert.False(t, validToken.IsExpired())

	// Test expired token
	expiredToken := &TokenInfo{
		AccessToken: "test-token",
		ExpiresAt:   time.Now().Add(-time.Hour), // Expired 1 hour ago
	}
	assert.True(t, expiredToken.IsExpired())

	// Test token expiring within 1 minute (should be considered expired)
	soonExpiredToken := &TokenInfo{
		AccessToken: "test-token",
		ExpiresAt:   time.Now().Add(30 * time.Second), // Expires in 30 seconds
	}
	assert.True(t, soonExpiredToken.IsExpired())
}

func TestAuthManager_NetworkError(t *testing.T) {
	config := &Config{
		BaseURL:      "https://example.com/api",
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		TokenURL:     "http://invalid-url-that-does-not-exist.local/token",
		Timeout:      1 * time.Second, // Short timeout
	}
	logger := utils.NewLogger("debug", nil)
	authMgr := NewAuthManager(config, logger)

	ctx := context.Background()
	err := authMgr.Authenticate(ctx)

	assert.Error(t, err)
	authErr, ok := err.(*AuthError)
	require.True(t, ok)
	assert.Equal(t, "failed to make token request", authErr.Message)
	assert.NotNil(t, authErr.Err)
}
