// pkg\xibocmsapi\auth.go
package xibocmsapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/utils"
)

// AuthManager handles OAuth2 authentication for the Xibo CMS API
type AuthManager struct {
	config     *Config
	logger     *utils.Logger
	token      *TokenInfo
	tokenMux   sync.RWMutex
	httpClient *http.Client
}

// NewAuthManager creates a new authentication manager
func NewAuthManager(config *Config, logger *utils.Logger) *AuthManager {
	return &AuthManager{
		config: config,
		logger: logger,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// Authenticate performs OAuth2 authentication using client credentials flow
func (a *AuthManager) Authenticate(ctx context.Context) error {
	return a.authenticateClientCredentials(ctx)
}

// authenticateClientCredentials performs OAuth2 client credentials flow
func (a *AuthManager) authenticateClientCredentials(ctx context.Context) error {
	a.logger.Debug("Starting OAuth2 client credentials authentication")

	// Prepare the request data
	data := url.Values{}
	data.Set("grant_type", string(GrantTypeClientCredentials))
	data.Set("client_id", a.config.ClientID)
	data.Set("client_secret", a.config.ClientSecret)

	// Create the request
	req, err := http.NewRequestWithContext(ctx, "POST", a.config.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &AuthError{
			Message: "failed to create token request",
			Err:     err,
		}
	}

	req.Header.Set("Content-Type", string(ContentTypeFormData))
	req.Header.Set("Accept", string(ContentTypeJSON))

	a.logger.LogHTTPRequest(req.Method, req.URL.String(), map[string]string{
		"Content-Type": req.Header.Get("Content-Type"),
		"Accept":       req.Header.Get("Accept"),
	})

	// Make the request
	start := time.Now()
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return &AuthError{
			Message: "failed to make token request",
			Err:     err,
		}
	}
	defer func() { _ = resp.Body.Close() }()

	duration := time.Since(start)
	a.logger.LogHTTPResponse(resp.StatusCode, resp.ContentLength, duration)

	// Check for HTTP errors
	if resp.StatusCode != http.StatusOK {
		return &AuthError{
			Message: fmt.Sprintf("token request failed with status %d", resp.StatusCode),
		}
	}

	// Parse the response
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token,omitempty"`
		Scope        string `json:"scope,omitempty"`
		Error        string `json:"error,omitempty"`
		ErrorDesc    string `json:"error_description,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return &AuthError{
			Message: "failed to parse token response",
			Err:     err,
		}
	}

	// Check for OAuth2 errors
	if tokenResp.Error != "" {
		return &AuthError{
			Message: fmt.Sprintf("OAuth2 error: %s - %s", tokenResp.Error, tokenResp.ErrorDesc),
		}
	}

	// Validate required fields
	if tokenResp.AccessToken == "" {
		return &AuthError{
			Message: "no access token in response",
		}
	}

	// Store the token
	token := &TokenInfo{
		AccessToken:  tokenResp.AccessToken,
		TokenType:    tokenResp.TokenType,
		ExpiresIn:    tokenResp.ExpiresIn,
		RefreshToken: tokenResp.RefreshToken,
		Scope:        tokenResp.Scope,
		ExpiresAt:    time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}

	a.setToken(token)
	a.logger.Info("OAuth2 authentication successful, token expires at %v", token.ExpiresAt)

	return nil
}

// AuthenticateAuthorizationCode performs OAuth2 authorization code flow
func (a *AuthManager) AuthenticateAuthorizationCode(ctx context.Context, code, redirectURI string) error {
	a.logger.Debug("Starting OAuth2 authorization code authentication")

	// Prepare the request data
	data := url.Values{}
	data.Set("grant_type", string(GrantTypeAuthorizationCode))
	data.Set("client_id", a.config.ClientID)
	data.Set("client_secret", a.config.ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", redirectURI)

	// Create the request
	req, err := http.NewRequestWithContext(ctx, "POST", a.config.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &AuthError{
			Message: "failed to create token request",
			Err:     err,
		}
	}

	req.Header.Set("Content-Type", string(ContentTypeFormData))
	req.Header.Set("Accept", string(ContentTypeJSON))

	// Make the request
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return &AuthError{
			Message: "failed to make token request",
			Err:     err,
		}
	}
	defer func() { _ = resp.Body.Close() }()

	// Check for HTTP errors
	if resp.StatusCode != http.StatusOK {
		return &AuthError{
			Message: fmt.Sprintf("token request failed with status %d", resp.StatusCode),
		}
	}

	// Parse and store the token (similar to client credentials flow)
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token,omitempty"`
		Scope        string `json:"scope,omitempty"`
		Error        string `json:"error,omitempty"`
		ErrorDesc    string `json:"error_description,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return &AuthError{
			Message: "failed to parse token response",
			Err:     err,
		}
	}

	if tokenResp.Error != "" {
		return &AuthError{
			Message: fmt.Sprintf("OAuth2 error: %s - %s", tokenResp.Error, tokenResp.ErrorDesc),
		}
	}

	if tokenResp.AccessToken == "" {
		return &AuthError{
			Message: "no access token in response",
		}
	}

	token := &TokenInfo{
		AccessToken:  tokenResp.AccessToken,
		TokenType:    tokenResp.TokenType,
		ExpiresIn:    tokenResp.ExpiresIn,
		RefreshToken: tokenResp.RefreshToken,
		Scope:        tokenResp.Scope,
		ExpiresAt:    time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}

	a.setToken(token)
	a.logger.Info("OAuth2 authorization code authentication successful")

	return nil
}

// RefreshToken refreshes the access token using the refresh token
func (a *AuthManager) RefreshToken(ctx context.Context) error {
	token := a.getToken()
	if token == nil || token.RefreshToken == "" {
		return &AuthError{
			Message: "no refresh token available",
		}
	}

	a.logger.Debug("Refreshing access token")

	// Prepare the request data
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", a.config.ClientID)
	data.Set("client_secret", a.config.ClientSecret)
	data.Set("refresh_token", token.RefreshToken)

	// Create the request
	req, err := http.NewRequestWithContext(ctx, "POST", a.config.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &AuthError{
			Message: "failed to create refresh token request",
			Err:     err,
		}
	}

	req.Header.Set("Content-Type", string(ContentTypeFormData))
	req.Header.Set("Accept", string(ContentTypeJSON))

	// Make the request
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return &AuthError{
			Message: "failed to make refresh token request",
			Err:     err,
		}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return &AuthError{
			Message: fmt.Sprintf("refresh token request failed with status %d", resp.StatusCode),
		}
	}

	// Parse the response
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token,omitempty"`
		Scope        string `json:"scope,omitempty"`
		Error        string `json:"error,omitempty"`
		ErrorDesc    string `json:"error_description,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return &AuthError{
			Message: "failed to parse refresh token response",
			Err:     err,
		}
	}

	if tokenResp.Error != "" {
		return &AuthError{
			Message: fmt.Sprintf("OAuth2 refresh error: %s - %s", tokenResp.Error, tokenResp.ErrorDesc),
		}
	}

	if tokenResp.AccessToken == "" {
		return &AuthError{
			Message: "no access token in refresh response",
		}
	}

	// Update the token
	newToken := &TokenInfo{
		AccessToken:  tokenResp.AccessToken,
		TokenType:    tokenResp.TokenType,
		ExpiresIn:    tokenResp.ExpiresIn,
		RefreshToken: tokenResp.RefreshToken,
		Scope:        tokenResp.Scope,
		ExpiresAt:    time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}

	// If no new refresh token provided, keep the old one
	if newToken.RefreshToken == "" {
		newToken.RefreshToken = token.RefreshToken
	}

	a.setToken(newToken)
	a.logger.Info("Access token refreshed successfully")

	return nil
}

// GetAccessToken returns the current access token
func (a *AuthManager) GetAccessToken() string {
	token := a.getToken()
	if token == nil {
		return ""
	}
	return token.AccessToken
}

// IsAuthenticated checks if we have a valid access token
func (a *AuthManager) IsAuthenticated() bool {
	token := a.getToken()
	return token != nil && !token.IsExpired()
}

// EnsureValidToken ensures we have a valid access token, refreshing if necessary
func (a *AuthManager) EnsureValidToken(ctx context.Context) error {
	token := a.getToken()
	if token == nil {
		return &AuthError{
			Message: "no token available, authentication required",
		}
	}

	if token.IsExpired() {
		if token.RefreshToken != "" {
			return a.RefreshToken(ctx)
		}
		return &AuthError{
			Message: "token expired and no refresh token available",
		}
	}

	return nil
}

// GetAuthorizationURL generates the authorization URL for OAuth2 authorization code flow
func (a *AuthManager) GetAuthorizationURL(redirectURI, state string, scopes []string) string {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", a.config.ClientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)

	if len(scopes) > 0 {
		params.Set("scope", strings.Join(scopes, " "))
	}

	return fmt.Sprintf("%s?%s", a.config.AuthURL, params.Encode())
}

// setToken safely sets the token
func (a *AuthManager) setToken(token *TokenInfo) {
	a.tokenMux.Lock()
	defer a.tokenMux.Unlock()
	a.token = token
}

// getToken safely gets the token
func (a *AuthManager) getToken() *TokenInfo {
	a.tokenMux.RLock()
	defer a.tokenMux.RUnlock()
	return a.token
}

// ClearToken clears the stored token
func (a *AuthManager) ClearToken() {
	a.setToken(nil)
	a.logger.Info("Token cleared")
}
