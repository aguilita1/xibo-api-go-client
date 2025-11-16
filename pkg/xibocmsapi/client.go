// pkg\xibocmsapi\client.go
package xibocmsapi

import (
	"context"
	"os"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/utils"
)

// XiboClient is the main client for interacting with the Xibo CMS API
type XiboClient struct {
	config     *Config
	logger     *utils.Logger
	authMgr    *AuthManager
	httpClient *HTTPClient
}

// NewClient creates a new Xibo CMS API client
func NewClient(config *Config) (*XiboClient, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// Load configuration from environment variables if not provided
	loadConfigFromEnv(config)

	// Validate required configuration
	if err := validateConfig(config); err != nil {
		return nil, err
	}

	// Create logger
	logger := utils.NewLogger(config.LogLevel, nil)

	// Create authentication manager
	authMgr := NewAuthManager(config, logger)

	// Create HTTP client
	httpClient := NewHTTPClient(config, logger, authMgr)

	client := &XiboClient{
		config:     config,
		logger:     logger,
		authMgr:    authMgr,
		httpClient: httpClient,
	}

	return client, nil
}

// NewClientWithConfig creates a new client with the provided configuration
func NewClientWithConfig(config *Config) (*XiboClient, error) {
	return NewClient(config)
}

// NewClientFromEnv creates a new client using environment variables
func NewClientFromEnv() (*XiboClient, error) {
	config := DefaultConfig()
	return NewClient(config)
}

// Authenticate performs OAuth2 authentication
func (c *XiboClient) Authenticate(ctx context.Context) error {
	return c.authMgr.Authenticate(ctx)
}

// AuthenticateWithCode performs OAuth2 authentication using authorization code
func (c *XiboClient) AuthenticateWithCode(ctx context.Context, code, redirectURI string) error {
	return c.authMgr.AuthenticateAuthorizationCode(ctx, code, redirectURI)
}

// GetAuthorizationURL returns the OAuth2 authorization URL
func (c *XiboClient) GetAuthorizationURL(redirectURI, state string, scopes []string) string {
	return c.authMgr.GetAuthorizationURL(redirectURI, state, scopes)
}

// IsAuthenticated checks if the client is authenticated
func (c *XiboClient) IsAuthenticated() bool {
	return c.authMgr.IsAuthenticated()
}

// GetAccessToken returns the current access token
func (c *XiboClient) GetAccessToken() string {
	return c.authMgr.GetAccessToken()
}

// Get performs a GET request to the specified endpoint
func (c *XiboClient) Get(ctx context.Context, endpoint string, params map[string]string) (*Response, error) {
	return c.httpClient.Get(ctx, endpoint, params)
}

// Post performs a POST request to the specified endpoint
func (c *XiboClient) Post(ctx context.Context, endpoint string, body interface{}) (*Response, error) {
	return c.httpClient.Post(ctx, endpoint, body)
}

// Put performs a PUT request to the specified endpoint
func (c *XiboClient) Put(ctx context.Context, endpoint string, body interface{}) (*Response, error) {
	return c.httpClient.Put(ctx, endpoint, body)
}

// Delete performs a DELETE request to the specified endpoint
func (c *XiboClient) Delete(ctx context.Context, endpoint string) (*Response, error) {
	return c.httpClient.Delete(ctx, endpoint)
}

// GetConfig returns the client configuration
func (c *XiboClient) GetConfig() *Config {
	return c.config
}

// SetLogLevel sets the logging level
func (c *XiboClient) SetLogLevel(level string) {
	c.logger.SetLevel(level)
	c.config.LogLevel = level
}

// ClearToken clears the stored authentication token
func (c *XiboClient) ClearToken() {
	c.authMgr.ClearToken()
}

// loadConfigFromEnv loads configuration values from environment variables
func loadConfigFromEnv(config *Config) {
	if baseURL := os.Getenv("XIBO_BASE_URL"); baseURL != "" {
		config.BaseURL = baseURL
	}

	if clientID := os.Getenv("XIBO_CLIENT_ID"); clientID != "" {
		config.ClientID = clientID
	}

	if clientSecret := os.Getenv("XIBO_CLIENT_SECRET"); clientSecret != "" {
		config.ClientSecret = clientSecret
	}

	if tokenURL := os.Getenv("XIBO_TOKEN_URL"); tokenURL != "" {
		config.TokenURL = tokenURL
	}

	if authURL := os.Getenv("XIBO_AUTH_URL"); authURL != "" {
		config.AuthURL = authURL
	}

	if logLevel := os.Getenv("XIBO_LOG_LEVEL"); logLevel != "" {
		config.LogLevel = logLevel
	}

	if debug := os.Getenv("XIBO_DEBUG"); debug == "true" || debug == "1" {
		config.Debug = true
		config.LogLevel = "debug"
	}
}

// validateConfig validates the required configuration values
func validateConfig(config *Config) error {
	if config.BaseURL == "" {
		return &ValidationError{
			Field:   "BaseURL",
			Message: "base URL is required",
		}
	}

	if config.ClientID == "" {
		return &ValidationError{
			Field:   "ClientID",
			Message: "client ID is required",
		}
	}

	if config.ClientSecret == "" {
		return &ValidationError{
			Field:   "ClientSecret",
			Message: "client secret is required",
		}
	}

	if config.TokenURL == "" {
		return &ValidationError{
			Field:   "TokenURL",
			Message: "token URL is required",
		}
	}

	return nil
}

// Close cleans up resources used by the client
func (c *XiboClient) Close() error {
	// Clear any stored tokens
	c.ClearToken()

	// Log client shutdown
	c.logger.Info("Xibo CMS API client closed")

	return nil
}
