// pkg\xibocmsapi\config.go
package xibocmsapi

import (
	"time"
)

// Config holds the configuration for the Xibo CMS API client
type Config struct {
	// BaseURL is the base URL of the Xibo CMS instance
	BaseURL string

	// OAuth2 configuration
	ClientID     string
	ClientSecret string
	TokenURL     string
	AuthURL      string

	// HTTP client configuration
	Timeout       time.Duration
	RetryAttempts int
	RetryDelay    time.Duration

	// Rate limiting configuration
	CollectionInterval time.Duration

	// Logging configuration
	LogLevel string
	Debug    bool
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Timeout:            30 * time.Second,
		RetryAttempts:      3,
		RetryDelay:         1 * time.Second,
		CollectionInterval: 5 * time.Second,
		LogLevel:           "info",
		Debug:              false,
	}
}

// WithBaseURL sets the base URL for the Xibo CMS instance
func (c *Config) WithBaseURL(baseURL string) *Config {
	c.BaseURL = baseURL
	return c
}

// WithOAuth2Credentials sets the OAuth2 credentials
func (c *Config) WithOAuth2Credentials(clientID, clientSecret, tokenURL, authURL string) *Config {
	c.ClientID = clientID
	c.ClientSecret = clientSecret
	c.TokenURL = tokenURL
	c.AuthURL = authURL
	return c
}

// WithTimeout sets the HTTP client timeout
func (c *Config) WithTimeout(timeout time.Duration) *Config {
	c.Timeout = timeout
	return c
}

// WithRetryConfig sets the retry configuration
func (c *Config) WithRetryConfig(attempts int, delay time.Duration) *Config {
	c.RetryAttempts = attempts
	c.RetryDelay = delay
	return c
}

// WithDebug enables debug logging
func (c *Config) WithDebug(debug bool) *Config {
	c.Debug = debug
	if debug {
		c.LogLevel = "debug"
	}
	return c
}
