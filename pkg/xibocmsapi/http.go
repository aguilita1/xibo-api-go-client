// pkg\xibocmsapi\http.go
package xibocmsapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/utils"
)

// HTTPClient handles HTTP requests with retry logic and rate limiting
type HTTPClient struct {
	config     *Config
	logger     *utils.Logger
	authMgr    *AuthManager
	httpClient *http.Client
}

// NewHTTPClient creates a new HTTP client
func NewHTTPClient(config *Config, logger *utils.Logger, authMgr *AuthManager) *HTTPClient {
	return &HTTPClient{
		config:  config,
		logger:  logger,
		authMgr: authMgr,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// Get performs a GET request
func (c *HTTPClient) Get(ctx context.Context, endpoint string, params map[string]string) (*Response, error) {
	url := c.buildURL(endpoint)
	if len(params) > 0 {
		url += "?" + c.encodeParams(params)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, &NetworkError{
			Message: "failed to create GET request",
			Err:     err,
		}
	}

	return c.doRequest(ctx, req)
}

// Post performs a POST request
func (c *HTTPClient) Post(ctx context.Context, endpoint string, body interface{}) (*Response, error) {
	url := c.buildURL(endpoint)

	var reqBody io.Reader
	var contentType string

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, &ValidationError{
				Field:   "body",
				Message: fmt.Sprintf("failed to marshal request body: %v", err),
			}
		}
		reqBody = bytes.NewReader(jsonData)
		contentType = string(ContentTypeJSON)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, reqBody)
	if err != nil {
		return nil, &NetworkError{
			Message: "failed to create POST request",
			Err:     err,
		}
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return c.doRequest(ctx, req)
}

// Put performs a PUT request
func (c *HTTPClient) Put(ctx context.Context, endpoint string, body interface{}) (*Response, error) {
	url := c.buildURL(endpoint)

	var reqBody io.Reader
	var contentType string

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, &ValidationError{
				Field:   "body",
				Message: fmt.Sprintf("failed to marshal request body: %v", err),
			}
		}
		reqBody = bytes.NewReader(jsonData)
		contentType = string(ContentTypeJSON)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", url, reqBody)
	if err != nil {
		return nil, &NetworkError{
			Message: "failed to create PUT request",
			Err:     err,
		}
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return c.doRequest(ctx, req)
}

// Delete performs a DELETE request
func (c *HTTPClient) Delete(ctx context.Context, endpoint string) (*Response, error) {
	url := c.buildURL(endpoint)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return nil, &NetworkError{
			Message: "failed to create DELETE request",
			Err:     err,
		}
	}

	return c.doRequest(ctx, req)
}

// doRequest executes the HTTP request with retry logic
func (c *HTTPClient) doRequest(ctx context.Context, req *http.Request) (*Response, error) {
	// Ensure we have a valid token
	if err := c.authMgr.EnsureValidToken(ctx); err != nil {
		return nil, err
	}

	// Add authentication header
	token := c.authMgr.GetAccessToken()
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// Set default headers
	req.Header.Set("Accept", string(ContentTypeJSON))
	req.Header.Set("User-Agent", "xibo-cms-api-go-client/1.0")

	var lastErr error
	for attempt := 1; attempt <= c.config.RetryAttempts; attempt++ {
		// Log the request
		c.logger.LogHTTPRequest(req.Method, req.URL.String(), c.headersToMap(req.Header))

		// Make the request
		start := time.Now()
		resp, err := c.httpClient.Do(req)
		duration := time.Since(start)

		if err != nil {
			lastErr = &NetworkError{
				Message: fmt.Sprintf("HTTP request failed (attempt %d/%d)", attempt, c.config.RetryAttempts),
				Err:     err,
			}

			if attempt < c.config.RetryAttempts {
				delay := c.calculateRetryDelay(attempt)
				c.logger.LogRetry(attempt, c.config.RetryAttempts, err, delay)

				select {
				case <-time.After(delay):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			continue
		}

		// Log the response
		c.logger.LogHTTPResponse(resp.StatusCode, resp.ContentLength, duration)

		// Handle rate limiting
		if resp.StatusCode == StatusTooManyRequests {
			defer func() { _ = resp.Body.Close() }()

			retryAfter := c.parseRetryAfter(resp.Header.Get("Retry-After"))
			if retryAfter == 0 {
				retryAfter = int(c.config.CollectionInterval.Seconds())
			}

			if attempt < c.config.RetryAttempts {
				c.logger.LogRateLimit(retryAfter)

				select {
				case <-time.After(time.Duration(retryAfter) * time.Second):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}

			lastErr = &RateLimitError{
				RetryAfter: retryAfter,
				Message:    "rate limit exceeded",
			}
			continue
		}

		// Handle other retryable errors
		if c.isRetryableStatusCode(resp.StatusCode) {
			defer func() { _ = resp.Body.Close() }()

			if attempt < c.config.RetryAttempts {
				delay := c.calculateRetryDelay(attempt)
				lastErr = &APIError{
					StatusCode: resp.StatusCode,
					Message:    fmt.Sprintf("HTTP %d error", resp.StatusCode),
				}
				c.logger.LogRetry(attempt, c.config.RetryAttempts, lastErr, delay)

				select {
				case <-time.After(delay):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
		}

		// Read response body
		body, err := io.ReadAll(resp.Body)
		defer func() { _ = resp.Body.Close() }()
		if err != nil {
			return nil, &NetworkError{
				Message: "failed to read response body",
				Err:     err,
			}
		}

		// Create response object
		response := &Response{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
			Body:       body,
			Meta: &ResponseMeta{
				RequestID: resp.Header.Get("X-Request-ID"),
				Timestamp: time.Now(),
			},
		}

		// Handle error responses
		if resp.StatusCode >= 400 {
			apiErr := &APIError{
				StatusCode: resp.StatusCode,
				Message:    fmt.Sprintf("HTTP %d error", resp.StatusCode),
				RequestID:  response.Meta.RequestID,
			}

			// Try to parse error details from response body
			if len(body) > 0 {
				var errorResp struct {
					Error    interface{} `json:"error,omitempty"`
					Message  string      `json:"message,omitempty"`
					Details  string      `json:"details,omitempty"`
					Property interface{} `json:"property,omitempty"`
					Help     interface{} `json:"help,omitempty"`
				}
				if json.Unmarshal(body, &errorResp) == nil {
					if errorResp.Message != "" {
						apiErr.Message = errorResp.Message
					}
					if errorResp.Details != "" {
						apiErr.Details = errorResp.Details
					}

					// Handle property field (can be string or null)
					if errorResp.Property != nil {
						if propStr, ok := errorResp.Property.(string); ok && propStr != "" {
							apiErr.Property = propStr
						}
					}

					// Handle help field (can be string or null)
					if errorResp.Help != nil {
						if helpStr, ok := errorResp.Help.(string); ok && helpStr != "" {
							apiErr.Help = helpStr
						}
					}
				}
			}

			response.Error = apiErr
			return response, apiErr
		}

		// Parse successful response
		if len(body) > 0 {
			var data interface{}
			if err := json.Unmarshal(body, &data); err != nil {
				maxLen := 200
				if len(body) < maxLen {
					maxLen = len(body)
				}
				c.logger.Debug("Response body is not JSON (length: %d): %s", len(body), string(body[:maxLen]))
				// Store raw body as string if it's not JSON
				response.Data = string(body)
			} else {
				response.Data = data
			}
		}

		return response, nil
	}

	// All retries exhausted
	c.logger.LogMaxRetriesExceeded(c.config.RetryAttempts, lastErr)
	return nil, lastErr
}

// buildURL constructs the full URL for an endpoint
func (c *HTTPClient) buildURL(endpoint string) string {
	baseURL := strings.TrimRight(c.config.BaseURL, "/")
	endpoint = strings.TrimLeft(endpoint, "/")
	return fmt.Sprintf("%s/%s", baseURL, endpoint)
}

// encodeParams encodes query parameters
func (c *HTTPClient) encodeParams(params map[string]string) string {
	var parts []string
	for key, value := range params {
		parts = append(parts, fmt.Sprintf("%s=%s", key, value))
	}
	return strings.Join(parts, "&")
}

// headersToMap converts http.Header to map[string]string for logging
func (c *HTTPClient) headersToMap(headers http.Header) map[string]string {
	result := make(map[string]string)
	for key, values := range headers {
		if len(values) > 0 {
			// Only log the first value and mask sensitive headers
			value := values[0]
			if strings.ToLower(key) == "authorization" {
				value = "Bearer ***"
			}
			result[key] = value
		}
	}
	return result
}

// calculateRetryDelay calculates the delay for retry attempts using exponential backoff
func (c *HTTPClient) calculateRetryDelay(attempt int) time.Duration {
	// Exponential backoff: base delay * 2^(attempt-1)
	delay := c.config.RetryDelay * time.Duration(math.Pow(2, float64(attempt-1)))

	// Cap the delay at 30 seconds
	maxDelay := 30 * time.Second
	if delay > maxDelay {
		delay = maxDelay
	}

	return delay
}

// parseRetryAfter parses the Retry-After header value
func (c *HTTPClient) parseRetryAfter(retryAfter string) int {
	if retryAfter == "" {
		return 0
	}

	// Try to parse as seconds
	if seconds, err := strconv.Atoi(retryAfter); err == nil {
		return seconds
	}

	// Try to parse as HTTP date
	if t, err := time.Parse(time.RFC1123, retryAfter); err == nil {
		seconds := int(time.Until(t).Seconds())
		if seconds > 0 {
			return seconds
		}
	}

	return 0
}

// isRetryableStatusCode checks if a status code is retryable
func (c *HTTPClient) isRetryableStatusCode(statusCode int) bool {
	return statusCode >= 500 || statusCode == StatusTooManyRequests
}
