# Xibo CMS API Go Client

[![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/aguilita1/xibo-cms-api-go-client)](https://goreportcard.com/report/github.com/aguilita1/xibo-cms-api-go-client)

A comprehensive Go client library for the Xibo CMS API with OAuth2 authentication, automatic retry logic, rate limiting support, and extensive error handling.

## Features

- **OAuth2 Authentication**: Support for both client credentials and authorization code flows
- **Automatic Token Management**: Token caching, refresh, and expiration handling
- **Retry Logic**: Exponential backoff with configurable retry attempts
- **Rate Limiting**: Intelligent handling of HTTP 429 responses with Retry-After support
- **Comprehensive Error Handling**: Detailed error types for different failure scenarios
- **Context Support**: Full context support for cancellation and timeouts
- **Structured Logging**: Configurable logging with different levels
- **Type Safety**: Strongly typed request/response models
- **Pagination Support**: Built-in pagination handling for list operations

## Installation

```bash
go get github.com/aguilita1/xibo-cms-api-go-client
```

## Quick Start

### 1. Set up environment variables

Create a `.env` file based on `.env.example`:

```bash
cp .env.example .env
```

Edit `.env` with your Xibo CMS credentials:

```env
XIBO_BASE_URL=https://your-xibo-cms.example.com/api
XIBO_CLIENT_ID=your_client_id
XIBO_CLIENT_SECRET=your_client_secret
XIBO_TOKEN_URL=https://your-xibo-cms.example.com/api/authorize/access_token
XIBO_AUTH_URL=https://your-xibo-cms.example.com/api/authorize
XIBO_LOG_LEVEL=info
XIBO_DEBUG=false
```

### 2. Basic usage

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi"
    "github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi/endpoints"
)

func main() {
    // Create client from environment variables
    client, err := xibocmsapi.NewClientFromEnv()
    if err != nil {
        log.Fatalf("Failed to create client: %v", err)
    }
    defer client.Close()

    // Create context with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    // Authenticate
    if err := client.Authenticate(ctx); err != nil {
        log.Fatalf("Authentication failed: %v", err)
    }

    // Use the displays service
    displaysService := endpoints.NewDisplaysService(client)
    displays, _, err := displaysService.List(ctx, nil)
    if err != nil {
        log.Fatalf("Failed to list displays: %v", err)
    }

    fmt.Printf("Found %d displays\n", len(displays))
}
```

### 3. Advanced configuration

```go
config := xibocmsapi.DefaultConfig().
    WithBaseURL("https://your-xibo-cms.example.com/api").
    WithOAuth2Credentials("client-id", "client-secret", "token-url", "auth-url").
    WithTimeout(30 * time.Second).
    WithRetryConfig(5, 2 * time.Second).
    WithDebug(true)

client, err := xibocmsapi.NewClient(config)
if err != nil {
    log.Fatalf("Failed to create client: %v", err)
}
defer client.Close()
```

## Authentication

### Client Credentials Flow (Recommended)

```go
// Authenticate using client credentials
err := client.Authenticate(ctx)
if err != nil {
    log.Fatalf("Authentication failed: %v", err)
}
```

### Authorization Code Flow

```go
// Get authorization URL
authURL := client.GetAuthorizationURL("http://localhost:8080/callback", "state123", []string{"read", "write"})
fmt.Printf("Visit: %s\n", authURL)

// After user authorization, exchange code for token
err := client.AuthenticateWithCode(ctx, "authorization_code", "http://localhost:8080/callback")
if err != nil {
    log.Fatalf("Authentication failed: %v", err)
}
```

## API Usage

### Display Management

```go
displaysService := endpoints.NewDisplaysService(client)

// List all displays
displays, pagination, err := displaysService.List(ctx, nil)

// List with filters
opts := &models.DisplayListOptions{
    Authorised: 1,
    LoggedIn:   1,
}
displays, _, err = displaysService.List(ctx, opts)

// Get specific display
display, err := displaysService.Get(ctx, displayID)

// Create new display
createReq := &models.DisplayCreateRequest{
    Display:     "New Display",
    Description: "Created via Go client",
    Licensed:    1,
}
newDisplay, err := displaysService.Create(ctx, createReq)

// Update display
updateReq := &models.DisplayUpdateRequest{
    Description: "Updated description",
}
updatedDisplay, err := displaysService.Update(ctx, displayID, updateReq)

// Delete display
err = displaysService.Delete(ctx, displayID)

// Display operations
err = displaysService.Authorise(ctx, displayID)
err = displaysService.WakeOnLan(ctx, displayID)
err = displaysService.RequestScreenshot(ctx, displayID)
screenshot, err := displaysService.GetScreenshot(ctx, displayID)
status, err := displaysService.GetStatus(ctx, displayID)
```

### Direct API Calls

```go
// Make direct GET request
resp, err := client.Get(ctx, "about", nil)

// Make POST request
body := map[string]interface{}{
    "name": "value",
}
resp, err := client.Post(ctx, "endpoint", body)

// Make PUT request
resp, err := client.Put(ctx, "endpoint/123", body)

// Make DELETE request
resp, err := client.Delete(ctx, "endpoint/123")
```

## Error Handling

The client provides detailed error types for different scenarios:

```go
if err != nil {
    switch e := err.(type) {
    case *xibocmsapi.AuthError:
        log.Printf("Authentication error: %v", e)
    case *xibocmsapi.RateLimitError:
        log.Printf("Rate limited, retry after %d seconds", e.RetryAfter)
    case *xibocmsapi.APIError:
        log.Printf("API error %d: %s", e.StatusCode, e.Message)
    case *xibocmsapi.NetworkError:
        log.Printf("Network error: %v", e)
    case *xibocmsapi.ValidationError:
        log.Printf("Validation error for field %s: %s", e.Field, e.Message)
    default:
        log.Printf("Unknown error: %v", e)
    }
}
```

## Configuration Options

| Option | Environment Variable | Default | Description |
|--------|---------------------|---------|-------------|
| BaseURL | `XIBO_BASE_URL` | - | Xibo CMS API base URL |
| ClientID | `XIBO_CLIENT_ID` | - | OAuth2 client ID |
| ClientSecret | `XIBO_CLIENT_SECRET` | - | OAuth2 client secret |
| TokenURL | `XIBO_TOKEN_URL` | - | OAuth2 token endpoint |
| AuthURL | `XIBO_AUTH_URL` | - | OAuth2 authorization endpoint |
| Timeout | - | 30s | HTTP request timeout |
| RetryAttempts | - | 3 | Maximum retry attempts |
| RetryDelay | - | 1s | Base retry delay |
| CollectionInterval | - | 5s | Rate limit fallback delay |
| LogLevel | `XIBO_LOG_LEVEL` | info | Logging level (debug, info, warn, error) |
| Debug | `XIBO_DEBUG` | false | Enable debug logging |

## Building and Testing

### Prerequisites

- Go 1.21 or later
- Make (optional, for using Makefile)

### Build

```bash
# Using Make
make build

# Using Go directly
go build -o xibo-cms-api-client ./examples/basic_usage.go
```

### Test

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific test
go test -v ./tests/unit/...
```

### Development

```bash
# Install dependencies
make deps

# Format code
make fmt

# Run linter
make lint

# Run all checks
make check

# Initialize project
make init
```

## Project Structure

```
xibo-cms-api-go-client/
├── pkg/xibocmsapi/           # Main package
│   ├── client.go             # Main client implementation
│   ├── auth.go               # OAuth2 authentication
│   ├── http.go               # HTTP client with retry logic
│   ├── config.go             # Configuration management
│   ├── types.go              # Common types and interfaces
│   ├── errors.go             # Error types
│   └── endpoints/            # API endpoint implementations
│       └── displays.go       # Display management endpoints
├── internal/
│   ├── models/               # Request/response models
│   │   └── display.go        # Display models
│   └── utils/
│       └── logger.go         # Logging utilities
├── tests/
│   ├── unit/                 # Unit tests
│   └── integration/          # Integration tests
├── examples/                 # Usage examples
│   └── basic_usage.go        # Basic usage example
├── .env.example              # Environment variables template
├── Makefile                  # Build automation
└── README.md                 # This file
```

## API Coverage

Currently implemented endpoints:

- ✅ **Displays**: Full CRUD operations, authorization, status, screenshots, commands
- 🚧 **Display Groups**: Planned
- 🚧 **Layouts**: Planned
- 🚧 **Playlists**: Planned
- 🚧 **Campaigns**: Planned
- 🚧 **Users**: Planned
- 🚧 **Libraries**: Planned
- 🚧 **Schedules**: Planned

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- 📖 [Documentation](https://pkg.go.dev/github.com/aguilita1/xibo-cms-api-go-client)
- 🐛 [Issue Tracker](https://github.com/aguilita1/xibo-cms-api-go-client/issues)
- 💬 [Discussions](https://github.com/aguilita1/xibo-cms-api-go-client/discussions)

## Acknowledgments

- [Xibo Signage](https://xibo.org.uk/) for the excellent digital signage platform
- [Xibo CMS API](https://github.com/xibosignage/xibo-cms) for the comprehensive API
