// pkg\xibocmsapi\types.go
package xibocmsapi

import (
	"context"
	"time"
)

// Client interface defines the main client operations
type Client interface {
	// Authentication
	Authenticate(ctx context.Context) error
	GetAccessToken() string
	IsAuthenticated() bool

	// HTTP operations
	Get(ctx context.Context, endpoint string, params map[string]string) (*Response, error)
	Post(ctx context.Context, endpoint string, body interface{}) (*Response, error)
	Put(ctx context.Context, endpoint string, body interface{}) (*Response, error)
	Delete(ctx context.Context, endpoint string) (*Response, error)

	// Configuration
	GetConfig() *Config
}

// Response represents a generic API response
type Response struct {
	StatusCode int                 `json:"status_code"`
	Headers    map[string][]string `json:"headers"`
	Body       []byte              `json:"body"`
	Data       interface{}         `json:"data,omitempty"`
	Meta       *ResponseMeta       `json:"meta,omitempty"`
	Error      *APIError           `json:"error,omitempty"`
}

// ResponseMeta contains metadata about the response
type ResponseMeta struct {
	Pagination *PaginationMeta `json:"pagination,omitempty"`
	RequestID  string          `json:"request_id,omitempty"`
	Timestamp  time.Time       `json:"timestamp"`
}

// PaginationMeta contains pagination information
type PaginationMeta struct {
	CurrentPage int  `json:"current_page"`
	PerPage     int  `json:"per_page"`
	Total       int  `json:"total"`
	TotalPages  int  `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrev     bool `json:"has_prev"`
}

// PaginationOptions defines pagination parameters
type PaginationOptions struct {
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
}

// ListOptions defines common list operation parameters
type ListOptions struct {
	Pagination *PaginationOptions `json:"pagination,omitempty"`
	Search     string             `json:"search,omitempty"`
	OrderBy    string             `json:"order_by,omitempty"`
	Order      string             `json:"order,omitempty"` // asc or desc
	Filters    map[string]string  `json:"filters,omitempty"`
}

// TokenInfo represents OAuth2 token information
type TokenInfo struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Scope        string    `json:"scope,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// IsExpired checks if the token is expired or will expire within the next minute
func (t *TokenInfo) IsExpired() bool {
	return time.Now().Add(time.Minute).After(t.ExpiresAt)
}

// GrantType represents OAuth2 grant types
type GrantType string

const (
	// GrantTypeClientCredentials represents the client credentials grant type
	GrantTypeClientCredentials GrantType = "client_credentials"
	// GrantTypeAuthorizationCode represents the authorization code grant type
	GrantTypeAuthorizationCode GrantType = "authorization_code"
)

// LogLevel represents logging levels
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// HTTPMethod represents HTTP methods
type HTTPMethod string

const (
	HTTPMethodGet    HTTPMethod = "GET"
	HTTPMethodPost   HTTPMethod = "POST"
	HTTPMethodPut    HTTPMethod = "PUT"
	HTTPMethodDelete HTTPMethod = "DELETE"
	HTTPMethodPatch  HTTPMethod = "PATCH"
)

// ContentType represents content types
type ContentType string

const (
	ContentTypeJSON        ContentType = "application/json"
	ContentTypeFormData    ContentType = "application/x-www-form-urlencoded"
	ContentTypeMultipart   ContentType = "multipart/form-data"
	ContentTypeOctetStream ContentType = "application/octet-stream"
)

// Common HTTP status codes
const (
	StatusOK                  = 200
	StatusCreated             = 201
	StatusNoContent           = 204
	StatusBadRequest          = 400
	StatusUnauthorized        = 401
	StatusForbidden           = 403
	StatusNotFound            = 404
	StatusTooManyRequests     = 429
	StatusInternalServerError = 500
	StatusBadGateway          = 502
	StatusServiceUnavailable  = 503
)
