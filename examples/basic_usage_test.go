package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi/endpoints"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockClient implements the xibocmsapi.Client interface for testing
type MockClient struct {
	mock.Mock
}

func (m *MockClient) Get(ctx context.Context, endpoint string, params map[string]string) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint, params)
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) Post(ctx context.Context, endpoint string, body interface{}) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint, body)
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) Put(ctx context.Context, endpoint string, body interface{}) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint, body)
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) Delete(ctx context.Context, endpoint string) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint)
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) Authenticate(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockClient) GetAccessToken() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockClient) IsAuthenticated() bool {
	args := m.Called()
	return args.Bool(0)
}

func (m *MockClient) GetConfig() *xibocmsapi.Config {
	args := m.Called()
	return args.Get(0).(*xibocmsapi.Config)
}

func (m *MockClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

// Test configuration creation
func TestConfigurationCreation(t *testing.T) {
	// Set test environment variables
	if err := os.Setenv("XIBO_BASE_URL", "https://test.xibo.com"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_CLIENT_ID", "test-client-id"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_CLIENT_SECRET", "test-client-secret"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_TOKEN_URL", "https://test.xibo.com/token"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	if err := os.Setenv("XIBO_AUTH_URL", "https://test.xibo.com/auth"); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}
	defer func() {
		if err := os.Unsetenv("XIBO_BASE_URL"); err != nil {
			t.Fatalf("failed to unset env: %v", err)
		}
		if err := os.Unsetenv("XIBO_CLIENT_ID"); err != nil {
			t.Fatalf("failed to unset env: %v", err)
		}
		if err := os.Unsetenv("XIBO_CLIENT_SECRET"); err != nil {
			t.Fatalf("failed to unset env: %v", err)
		}
		if err := os.Unsetenv("XIBO_TOKEN_URL"); err != nil {
			t.Fatalf("failed to unset env: %v", err)
		}
		if err := os.Unsetenv("XIBO_AUTH_URL"); err != nil {
			t.Fatalf("failed to unset env: %v", err)
		}
	}()

	config := xibocmsapi.DefaultConfig().
		WithBaseURL(os.Getenv("XIBO_BASE_URL")).
		WithOAuth2Credentials(
			os.Getenv("XIBO_CLIENT_ID"),
			os.Getenv("XIBO_CLIENT_SECRET"),
			os.Getenv("XIBO_TOKEN_URL"),
			os.Getenv("XIBO_AUTH_URL"),
		).
		WithTimeout(30*time.Second).
		WithRetryConfig(3, 2*time.Second).
		WithDebug(true)

	assert.NotNil(t, config)
	assert.Equal(t, "https://test.xibo.com", config.BaseURL)
	assert.Equal(t, "test-client-id", config.ClientID)
	assert.Equal(t, "test-client-secret", config.ClientSecret)
	assert.Equal(t, "https://test.xibo.com/token", config.TokenURL)
	assert.Equal(t, "https://test.xibo.com/auth", config.AuthURL)
	assert.Equal(t, 30*time.Second, config.Timeout)
	assert.Equal(t, 3, config.RetryAttempts)
	assert.Equal(t, 2*time.Second, config.RetryDelay)
	assert.True(t, config.Debug)
}

// Test displays service creation
func TestDisplaysServiceCreation(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)

	assert.NotNil(t, displaysService)
}

// Test display list functionality with mock
func TestDisplayListFunctionality(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()

	// Mock response for list displays
	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data: []interface{}{
			map[string]interface{}{
				"displayId":         1,
				"display":           "Test Display 1",
				"statusDescription": "Online",
			},
			map[string]interface{}{
				"displayId":         2,
				"display":           "Test Display 2",
				"statusDescription": "Offline",
			},
		},
		Meta: &xibocmsapi.ResponseMeta{
			Pagination: &xibocmsapi.PaginationMeta{
				CurrentPage: 1,
				TotalPages:  1,
				Total:       2,
			},
		},
	}

	mockClient.On("Get", ctx, "display", map[string]string{}).Return(mockResponse, nil)

	displays, pagination, err := displaysService.List(ctx, nil)

	require.NoError(t, err)
	assert.Len(t, displays, 2)
	assert.NotNil(t, pagination)
	assert.Equal(t, 1, pagination.CurrentPage)
	assert.Equal(t, 1, pagination.TotalPages)
	assert.Equal(t, 2, pagination.Total)

	mockClient.AssertExpectations(t)
}

// Test display list with filters
func TestDisplayListWithFilters(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()

	listOpts := &models.DisplayListOptions{
		Authorised: 1,
		LoggedIn:   1,
	}

	expectedParams := map[string]string{
		"authorised": "1",
		"loggedIn":   "1",
	}

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data: []interface{}{
			map[string]interface{}{
				"displayId":    1,
				"display":      "Authorized Display",
				"lastAccessed": "2021-01-01 12:00:00",
			},
		},
		Meta: &xibocmsapi.ResponseMeta{
			Pagination: &xibocmsapi.PaginationMeta{
				CurrentPage: 1,
				TotalPages:  1,
				Total:       1,
			},
		},
	}

	mockClient.On("Get", ctx, "display", expectedParams).Return(mockResponse, nil)

	displays, _, err := displaysService.List(ctx, listOpts)

	require.NoError(t, err)
	assert.Len(t, displays, 1)
	assert.Equal(t, "Authorized Display", displays[0].Display)

	mockClient.AssertExpectations(t)
}

// Test get specific display
func TestGetSpecificDisplay(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()
	displayID := 1

	expectedParams := map[string]string{
		"displayId": "1",
	}

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data: []interface{}{
			map[string]interface{}{
				"displayId":   1,
				"display":     "Test Display",
				"description": "Test Description",
			},
		},
		Meta: &xibocmsapi.ResponseMeta{
			Pagination: &xibocmsapi.PaginationMeta{
				CurrentPage: 1,
				TotalPages:  1,
				Total:       1,
			},
		},
	}

	mockClient.On("Get", ctx, "display", expectedParams).Return(mockResponse, nil)

	display, err := displaysService.Get(ctx, displayID)

	require.NoError(t, err)
	assert.NotNil(t, display)
	assert.Equal(t, 1, display.DisplayID)
	assert.Equal(t, "Test Display", display.Display)

	mockClient.AssertExpectations(t)
}

// Test display status retrieval
func TestGetDisplayStatus(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()
	displayID := 1

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data: []interface{}{
			"Status message 1",
			"Status message 2",
		},
	}

	mockClient.On("Get", ctx, "display/status/1", map[string]string(nil)).Return(mockResponse, nil)

	status, err := displaysService.GetStatus(ctx, displayID)

	require.NoError(t, err)
	assert.Len(t, status, 2)
	assert.Equal(t, "Status message 1", status[0])
	assert.Equal(t, "Status message 2", status[1])

	mockClient.AssertExpectations(t)
}

// Test display update
func TestUpdateDisplay(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()
	displayID := 1

	updateReq := &models.DisplayUpdateRequest{
		Display:          "Updated Display",
		Description:      "Updated Description",
		DefaultLayoutID:  505,
		Licensed:         1,
		License:          "test-license",
		IncSchedule:      0,
		EmailAlert:       0,
		WakeOnLanEnabled: 0,
	}

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data: map[string]interface{}{
			"displayId":   1,
			"display":     "Updated Display",
			"description": "Updated Description",
		},
	}

	mockClient.On("Put", ctx, "display/1", updateReq).Return(mockResponse, nil)

	display, err := displaysService.Update(ctx, displayID, updateReq)

	require.NoError(t, err)
	assert.NotNil(t, display)
	assert.Equal(t, 1, display.DisplayID)
	assert.Equal(t, "Updated Display", display.Display)
	assert.Equal(t, "Updated Description", display.Description)

	mockClient.AssertExpectations(t)
}

// Test request screenshot
func TestRequestScreenshot(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()
	displayID := 1

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
	}

	mockClient.On("Put", ctx, "display/requestscreenshot/1", interface{}(nil)).Return(mockResponse, nil)

	err := displaysService.RequestScreenshot(ctx, displayID)

	require.NoError(t, err)
	mockClient.AssertExpectations(t)
}

// Test licence check
func TestLicenceCheck(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()
	displayID := 1

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
	}

	mockClient.On("Put", ctx, "display/licenceCheck/1", interface{}(nil)).Return(mockResponse, nil)

	err := displaysService.LicenceCheck(ctx, displayID)

	require.NoError(t, err)
	mockClient.AssertExpectations(t)
}

// Test wake on LAN
func TestWakeOnLan(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()
	displayID := 1

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
	}

	mockClient.On("Post", ctx, "display/wol/1", interface{}(nil)).Return(mockResponse, nil)

	err := displaysService.WakeOnLan(ctx, displayID)

	require.NoError(t, err)
	mockClient.AssertExpectations(t)
}

// Test direct API calls
func TestDirectAPICalls(t *testing.T) {
	mockClient := &MockClient{}
	ctx := context.Background()

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data: map[string]interface{}{
			"version": "3.0.0",
			"name":    "Xibo CMS",
		},
	}

	mockClient.On("Get", ctx, "about", map[string]string(nil)).Return(mockResponse, nil)

	resp, err := mockClient.Get(ctx, "about", nil)

	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.NotNil(t, resp.Data)

	mockClient.AssertExpectations(t)
}

// Test authentication flow
func TestAuthenticationFlow(t *testing.T) {
	mockClient := &MockClient{}
	ctx := context.Background()

	// Test successful authentication
	mockClient.On("Authenticate", ctx).Return(nil)
	mockClient.On("IsAuthenticated").Return(true)

	err := mockClient.Authenticate(ctx)
	require.NoError(t, err)

	isAuth := mockClient.IsAuthenticated()
	assert.True(t, isAuth)

	mockClient.AssertExpectations(t)
}

// Test client cleanup
func TestClientCleanup(t *testing.T) {
	mockClient := &MockClient{}

	mockClient.On("Close").Return(nil)

	err := mockClient.Close()
	require.NoError(t, err)

	mockClient.AssertExpectations(t)
}

// Test environment variable handling
func TestEnvironmentVariableHandling(t *testing.T) {
	// Test with missing environment variables
	originalBaseURL := os.Getenv("XIBO_BASE_URL")
	if err := os.Unsetenv("XIBO_BASE_URL"); err != nil {
		t.Fatalf("failed to unset env: %v", err)
	}
	defer func() {
		if originalBaseURL != "" {
			if err := os.Setenv("XIBO_BASE_URL", originalBaseURL); err != nil {
				t.Fatalf("failed to set env: %v", err)
			}
		}
	}()

	config := xibocmsapi.DefaultConfig().
		WithBaseURL(os.Getenv("XIBO_BASE_URL"))

	// Should handle empty environment variable gracefully
	assert.Equal(t, "", config.BaseURL)
}

// Test context handling
func TestContextHandling(t *testing.T) {
	// Test context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	assert.NotNil(t, ctx)

	// Verify context has timeout
	deadline, ok := ctx.Deadline()
	assert.True(t, ok)
	assert.True(t, deadline.After(time.Now()))
}

// Test display list options creation
func TestDisplayListOptionsCreation(t *testing.T) {
	listOpts := &models.DisplayListOptions{
		Authorised: 1,
		LoggedIn:   1,
	}

	assert.Equal(t, 1, listOpts.Authorised)
	assert.Equal(t, 1, listOpts.LoggedIn)
}

// Test display update request creation
func TestDisplayUpdateRequestCreation(t *testing.T) {
	req := &models.DisplayUpdateRequest{
		Display:          "PT Entire Room",
		Description:      "test go-client",
		DefaultLayoutID:  505,
		Licensed:         1,
		License:          "4c819f3c-3053-392a-bd53-76fe657e3c88-2",
		IncSchedule:      0,
		EmailAlert:       0,
		WakeOnLanEnabled: 0,
	}

	assert.Equal(t, "PT Entire Room", req.Display)
	assert.Equal(t, "test go-client", req.Description)
	assert.Equal(t, 505, req.DefaultLayoutID)
	assert.Equal(t, 1, req.Licensed)
	assert.Equal(t, "4c819f3c-3053-392a-bd53-76fe657e3c88-2", req.License)
	assert.Equal(t, 0, req.IncSchedule)
	assert.Equal(t, 0, req.EmailAlert)
	assert.Equal(t, 0, req.WakeOnLanEnabled)
}

// Test error handling scenarios
func TestErrorHandlingScenarios(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()

	// Test error in list displays
	mockClient.On("Get", ctx, "display", map[string]string{}).Return((*xibocmsapi.Response)(nil), assert.AnError)

	displays, pagination, err := displaysService.List(ctx, nil)

	assert.Error(t, err)
	assert.Nil(t, displays)
	assert.Nil(t, pagination)

	mockClient.AssertExpectations(t)
}

// Test empty display list handling
func TestEmptyDisplayListHandling(t *testing.T) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()

	// Mock response with empty data
	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data:       []interface{}{},
		Meta: &xibocmsapi.ResponseMeta{
			Pagination: &xibocmsapi.PaginationMeta{
				CurrentPage: 1,
				TotalPages:  1,
				Total:       0,
			},
		},
	}

	mockClient.On("Get", ctx, "display", map[string]string{}).Return(mockResponse, nil)

	displays, pagination, err := displaysService.List(ctx, nil)

	require.NoError(t, err)
	assert.Empty(t, displays)
	assert.NotNil(t, pagination)
	assert.Equal(t, 0, pagination.Total)

	mockClient.AssertExpectations(t)
}

// Benchmark test for display operations
func BenchmarkDisplayOperations(b *testing.B) {
	mockClient := &MockClient{}
	displaysService := endpoints.NewDisplaysService(mockClient)
	ctx := context.Background()

	mockResponse := &xibocmsapi.Response{
		StatusCode: 200,
		Data: []interface{}{
			map[string]interface{}{
				"displayId": 1,
				"display":   "Test Display",
			},
		},
	}

	// Setup mock expectations for benchmark
	for i := 0; i < b.N; i++ {
		mockClient.On("Get", ctx, "display", map[string]string{}).Return(mockResponse, nil).Once()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = displaysService.List(ctx, nil)
	}
}

// Test configuration validation
func TestConfigurationValidation(t *testing.T) {
	tests := []struct {
		name         string
		baseURL      string
		clientID     string
		clientSecret string
		tokenURL     string
		authURL      string
		expectValid  bool
	}{
		{
			name:         "valid configuration",
			baseURL:      "https://test.xibo.com",
			clientID:     "test-client",
			clientSecret: "test-secret",
			tokenURL:     "https://test.xibo.com/token",
			authURL:      "https://test.xibo.com/auth",
			expectValid:  true,
		},
		{
			name:         "empty base URL",
			baseURL:      "",
			clientID:     "test-client",
			clientSecret: "test-secret",
			tokenURL:     "https://test.xibo.com/token",
			authURL:      "https://test.xibo.com/auth",
			expectValid:  false,
		},
		{
			name:         "empty client ID",
			baseURL:      "https://test.xibo.com",
			clientID:     "",
			clientSecret: "test-secret",
			tokenURL:     "https://test.xibo.com/token",
			authURL:      "https://test.xibo.com/auth",
			expectValid:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := xibocmsapi.DefaultConfig().
				WithBaseURL(tt.baseURL).
				WithOAuth2Credentials(tt.clientID, tt.clientSecret, tt.tokenURL, tt.authURL)

			assert.Equal(t, tt.baseURL, config.BaseURL)
			assert.Equal(t, tt.clientID, config.ClientID)
			assert.Equal(t, tt.clientSecret, config.ClientSecret)

			// Basic validation - non-empty required fields
			isValid := config.BaseURL != "" && config.ClientID != "" && config.ClientSecret != ""
			assert.Equal(t, tt.expectValid, isValid)
		})
	}
}

// Test timeout configuration
func TestTimeoutConfiguration(t *testing.T) {
	config := xibocmsapi.DefaultConfig().
		WithTimeout(45 * time.Second)

	assert.Equal(t, 45*time.Second, config.Timeout)
}

// Test retry configuration
func TestRetryConfiguration(t *testing.T) {
	config := xibocmsapi.DefaultConfig().
		WithRetryConfig(5, 3*time.Second)

	assert.Equal(t, 5, config.RetryAttempts)
	assert.Equal(t, 3*time.Second, config.RetryDelay)
}

// Test debug configuration
func TestDebugConfiguration(t *testing.T) {
	config := xibocmsapi.DefaultConfig().
		WithDebug(true)

	assert.True(t, config.Debug)

	config = xibocmsapi.DefaultConfig().
		WithDebug(false)

	assert.False(t, config.Debug)
}
