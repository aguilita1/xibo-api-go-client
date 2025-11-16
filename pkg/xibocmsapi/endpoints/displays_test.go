// pkg\xibocmsapi\endpoints\displays_test.go
package endpoints

import (
	"context"
	"errors"
	"testing"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockClient is a mock implementation of the xibocmsapi.Client interface
type MockClient struct {
	mock.Mock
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

func (m *MockClient) Get(ctx context.Context, endpoint string, params map[string]string) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) Post(ctx context.Context, endpoint string, body interface{}) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint, body)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) Put(ctx context.Context, endpoint string, body interface{}) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint, body)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) Delete(ctx context.Context, endpoint string) (*xibocmsapi.Response, error) {
	args := m.Called(ctx, endpoint)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*xibocmsapi.Response), args.Error(1)
}

func (m *MockClient) GetConfig() *xibocmsapi.Config {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*xibocmsapi.Config)
}

func TestNewDisplaysService(t *testing.T) {
	mockClient := &MockClient{}
	service := NewDisplaysService(mockClient)

	assert.NotNil(t, service)
	assert.Equal(t, mockClient, service.client)
}

func TestDisplaysService_List(t *testing.T) {
	tests := []struct {
		name           string
		opts           *models.DisplayListOptions
		mockResponse   *xibocmsapi.Response
		mockError      error
		expectedParams map[string]string
		expectedCount  int
		expectError    bool
	}{
		{
			name: "successful list with no options",
			opts: nil,
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{
					map[string]interface{}{
						"displayId": float64(1),
						"display":   "Test Display 1",
					},
					map[string]interface{}{
						"displayId": float64(2),
						"display":   "Test Display 2",
					},
				},
				Meta: &xibocmsapi.ResponseMeta{
					Pagination: &xibocmsapi.PaginationMeta{
						CurrentPage: 1,
						PerPage:     10,
						Total:       2,
					},
				},
			},
			expectedParams: map[string]string{},
			expectedCount:  2,
			expectError:    false,
		},
		{
			name: "successful list with options",
			opts: &models.DisplayListOptions{
				DisplayID:       123,
				DisplayGroupID:  456,
				Display:         "test",
				MacAddress:      "00:11:22:33:44:55",
				ClientVersion:   "1.8.0",
				ClientType:      "android",
				ClientCode:      100,
				Authorised:      1,
				LoggedIn:        1,
				LastAccessed:    "2023-01-01",
				Embed:           "displayGroups",
				Tags:            "tag1,tag2",
				ExactTags:       1,
				LogicalOperator: "AND",
			},
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{
					map[string]interface{}{
						"displayId": float64(123),
						"display":   "Test Display",
					},
				},
				Meta: &xibocmsapi.ResponseMeta{
					Pagination: &xibocmsapi.PaginationMeta{
						CurrentPage: 1,
						PerPage:     10,
						Total:       1,
					},
				},
			},
			expectedParams: map[string]string{
				"displayId":       "123",
				"displayGroupId":  "456",
				"display":         "test",
				"macAddress":      "00:11:22:33:44:55",
				"clientVersion":   "1.8.0",
				"clientType":      "android",
				"clientCode":      "100",
				"authorised":      "1",
				"loggedIn":        "1",
				"lastAccessed":    "2023-01-01",
				"embed":           "displayGroups",
				"tags":            "tag1,tag2",
				"exactTags":       "1",
				"logicalOperator": "AND",
			},
			expectedCount: 1,
			expectError:   false,
		},
		{
			name: "successful list with map response format",
			opts: nil,
			mockResponse: &xibocmsapi.Response{
				Data: map[string]interface{}{
					"data": []interface{}{
						map[string]interface{}{
							"displayId": float64(1),
							"display":   "Test Display 1",
						},
					},
				},
				Meta: &xibocmsapi.ResponseMeta{
					Pagination: &xibocmsapi.PaginationMeta{
						CurrentPage: 1,
						PerPage:     10,
						Total:       1,
					},
				},
			},
			expectedParams: map[string]string{},
			expectedCount:  1,
			expectError:    false,
		},
		{
			name: "string response format (HTML error)",
			opts: nil,
			mockResponse: &xibocmsapi.Response{
				Data: "<html><body>Error</body></html>",
				Meta: &xibocmsapi.ResponseMeta{
					Pagination: &xibocmsapi.PaginationMeta{
						CurrentPage: 1,
						PerPage:     10,
						Total:       0,
					},
				},
			},
			expectedParams: map[string]string{},
			expectedCount:  0,
			expectError:    false,
		},
		{
			name:           "client error",
			opts:           nil,
			mockError:      errors.New("client error"),
			expectedParams: map[string]string{},
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewDisplaysService(mockClient)

			mockClient.On("Get", mock.Anything, "display", tt.expectedParams).Return(tt.mockResponse, tt.mockError)

			displays, pagination, err := service.List(context.Background(), tt.opts)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, displays)
				assert.Nil(t, pagination)
			} else {
				assert.NoError(t, err)
				assert.Len(t, displays, tt.expectedCount)
				if tt.mockResponse != nil && tt.mockResponse.Meta != nil {
					assert.Equal(t, tt.mockResponse.Meta.Pagination, pagination)
				}
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestDisplaysService_Get(t *testing.T) {
	tests := []struct {
		name         string
		displayID    int
		mockResponse *xibocmsapi.Response
		mockError    error
		expectError  bool
		errorType    string
	}{
		{
			name:      "successful get with array response",
			displayID: 123,
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{
					map[string]interface{}{
						"displayId": float64(123),
						"display":   "Test Display",
					},
				},
			},
			expectError: false,
		},
		{
			name:      "successful get with map response",
			displayID: 123,
			mockResponse: &xibocmsapi.Response{
				Data: map[string]interface{}{
					"data": []interface{}{
						map[string]interface{}{
							"displayId": float64(123),
							"display":   "Test Display",
						},
					},
				},
			},
			expectError: false,
		},
		{
			name:      "display not found",
			displayID: 999,
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{},
			},
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name:        "client error",
			displayID:   123,
			mockError:   errors.New("client error"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewDisplaysService(mockClient)

			expectedParams := map[string]string{
				"displayId": "123",
			}
			if tt.displayID == 999 {
				expectedParams["displayId"] = "999"
			}

			mockClient.On("Get", mock.Anything, "display", expectedParams).Return(tt.mockResponse, tt.mockError)

			display, err := service.Get(context.Background(), tt.displayID)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, display)
				if tt.errorType == "ValidationError" {
					var validationErr *xibocmsapi.ValidationError
					assert.True(t, errors.As(err, &validationErr))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, display)
				assert.Equal(t, tt.displayID, display.DisplayID)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestDisplaysService_Update(t *testing.T) {
	tests := []struct {
		name         string
		displayID    int
		request      *models.DisplayUpdateRequest
		mockResponse *xibocmsapi.Response
		mockError    error
		expectError  bool
	}{
		{
			name:      "successful update",
			displayID: 123,
			request: &models.DisplayUpdateRequest{
				Display:     "Updated Display",
				Description: "Updated description",
			},
			mockResponse: &xibocmsapi.Response{
				Data: map[string]interface{}{
					"displayId":   float64(123),
					"display":     "Updated Display",
					"description": "Updated description",
				},
			},
			expectError: false,
		},
		{
			name:        "client error",
			displayID:   123,
			request:     &models.DisplayUpdateRequest{},
			mockError:   errors.New("client error"),
			expectError: true,
		},
		{
			name:      "invalid response data",
			displayID: 123,
			request:   &models.DisplayUpdateRequest{},
			mockResponse: &xibocmsapi.Response{
				Data: "invalid data",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewDisplaysService(mockClient)

			expectedEndpoint := "display/123"
			mockClient.On("Put", mock.Anything, expectedEndpoint, tt.request).Return(tt.mockResponse, tt.mockError)

			display, err := service.Update(context.Background(), tt.displayID, tt.request)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, display)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, display)
				assert.Equal(t, tt.displayID, display.DisplayID)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

// testDisplayServiceMethod is a helper function to test display service methods that take a displayID and return only an error
func testDisplayServiceMethod(t *testing.T, methodName string, serviceMethod func(*DisplaysService, context.Context, int) error, endpointTemplate string, httpMethod string) {
	tests := []struct {
		name         string
		displayID    int
		mockResponse *xibocmsapi.Response
		mockError    error
		expectError  bool
	}{
		{
			name:         "successful " + methodName,
			displayID:    123,
			mockResponse: &xibocmsapi.Response{},
			expectError:  false,
		},
		{
			name:        "client error",
			displayID:   123,
			mockError:   errors.New("client error"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewDisplaysService(mockClient)

			expectedEndpoint := endpointTemplate + "123"

			switch httpMethod {
			case "DELETE":
				mockClient.On("Delete", mock.Anything, expectedEndpoint).Return(tt.mockResponse, tt.mockError)
			case "PUT":
				mockClient.On("Put", mock.Anything, expectedEndpoint, nil).Return(tt.mockResponse, tt.mockError)
			case "POST":
				mockClient.On("Post", mock.Anything, expectedEndpoint, nil).Return(tt.mockResponse, tt.mockError)
			}

			err := serviceMethod(service, context.Background(), tt.displayID)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestDisplaysService_Delete(t *testing.T) {
	testDisplayServiceMethod(t, "delete",
		func(s *DisplaysService, ctx context.Context, id int) error {
			return s.Delete(ctx, id)
		},
		"display/", "DELETE")
}

func TestDisplaysService_ToggleAuthorise(t *testing.T) {
	testDisplayServiceMethod(t, "toggle",
		func(s *DisplaysService, ctx context.Context, id int) error {
			return s.ToggleAuthorise(ctx, id)
		},
		"display/authorise/", "PUT")
}

func TestDisplaysService_DefaultLayout(t *testing.T) {
	tests := []struct {
		name         string
		displayID    int
		layoutID     int
		mockResponse *xibocmsapi.Response
		mockError    error
		expectError  bool
	}{
		{
			name:         "successful default layout set",
			displayID:    123,
			layoutID:     456,
			mockResponse: &xibocmsapi.Response{},
			expectError:  false,
		},
		{
			name:        "client error",
			displayID:   123,
			layoutID:    456,
			mockError:   errors.New("client error"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewDisplaysService(mockClient)

			expectedEndpoint := "display/defaultlayout/123"
			expectedBody := map[string]interface{}{
				"layoutId": tt.layoutID,
			}
			mockClient.On("Put", mock.Anything, expectedEndpoint, expectedBody).Return(tt.mockResponse, tt.mockError)

			err := service.DefaultLayout(context.Background(), tt.displayID, tt.layoutID)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestDisplaysService_WakeOnLan(t *testing.T) {
	testDisplayServiceMethod(t, "wake on lan",
		func(s *DisplaysService, ctx context.Context, id int) error {
			return s.WakeOnLan(ctx, id)
		},
		"display/wol/", "POST")
}

func TestDisplaysService_RequestScreenshot(t *testing.T) {
	testDisplayServiceMethod(t, "screenshot request",
		func(s *DisplaysService, ctx context.Context, id int) error {
			return s.RequestScreenshot(ctx, id)
		},
		"display/requestscreenshot/", "PUT")
}

func TestDisplaysService_GetStatus(t *testing.T) {
	tests := []struct {
		name           string
		displayID      int
		mockResponse   *xibocmsapi.Response
		mockError      error
		expectedStatus []string
		expectError    bool
	}{
		{
			name:      "successful get status with array interface",
			displayID: 123,
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{"online", "licensed"},
			},
			expectedStatus: []string{"online", "licensed"},
			expectError:    false,
		},
		{
			name:      "successful get status with string array",
			displayID: 123,
			mockResponse: &xibocmsapi.Response{
				Data: []string{"offline", "unlicensed"},
			},
			expectedStatus: []string{"offline", "unlicensed"},
			expectError:    false,
		},
		{
			name:        "client error",
			displayID:   123,
			mockError:   errors.New("client error"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewDisplaysService(mockClient)

			expectedEndpoint := "display/status/123"
			mockClient.On("Get", mock.Anything, expectedEndpoint, map[string]string(nil)).Return(tt.mockResponse, tt.mockError)

			status, err := service.GetStatus(context.Background(), tt.displayID)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, status)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedStatus, status)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestDisplaysService_LicenceCheck(t *testing.T) {
	testDisplayServiceMethod(t, "licence check",
		func(s *DisplaysService, ctx context.Context, id int) error {
			return s.LicenceCheck(ctx, id)
		},
		"display/licenceCheck/", "PUT")
}

func TestDisplaysService_PurgeAll(t *testing.T) {
	testDisplayServiceMethod(t, "purge all",
		func(s *DisplaysService, ctx context.Context, id int) error {
			return s.PurgeAll(ctx, id)
		},
		"display/purgeAll/", "PUT")
}

// Test edge cases and error scenarios
func TestDisplaysService_EdgeCases(t *testing.T) {
	t.Run("List with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewDisplaysService(mockClient)

		mockResponse := &xibocmsapi.Response{
			Data: nil,
			Meta: &xibocmsapi.ResponseMeta{
				Pagination: &xibocmsapi.PaginationMeta{},
			},
		}

		mockClient.On("Get", mock.Anything, "display", map[string]string{}).Return(mockResponse, nil)

		displays, pagination, err := service.List(context.Background(), nil)

		assert.NoError(t, err)
		assert.Empty(t, displays)
		assert.NotNil(t, pagination)

		mockClient.AssertExpectations(t)
	})

	t.Run("Get with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewDisplaysService(mockClient)

		mockResponse := &xibocmsapi.Response{
			Data: nil,
		}

		expectedParams := map[string]string{
			"displayId": "123",
		}

		mockClient.On("Get", mock.Anything, "display", expectedParams).Return(mockResponse, nil)

		display, err := service.Get(context.Background(), 123)

		assert.Error(t, err)
		assert.Nil(t, display)

		var validationErr *xibocmsapi.ValidationError
		require.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "displayID", validationErr.Field)

		mockClient.AssertExpectations(t)
	})

	t.Run("Update with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewDisplaysService(mockClient)

		mockResponse := &xibocmsapi.Response{
			Data: nil,
		}

		request := &models.DisplayUpdateRequest{
			Display: "Test Display",
		}

		mockClient.On("Put", mock.Anything, "display/123", request).Return(mockResponse, nil)

		display, err := service.Update(context.Background(), 123, request)

		assert.NoError(t, err)
		assert.Nil(t, display)

		mockClient.AssertExpectations(t)
	})

	t.Run("GetStatus with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewDisplaysService(mockClient)

		mockResponse := &xibocmsapi.Response{
			Data: nil,
		}

		mockClient.On("Get", mock.Anything, "display/status/123", map[string]string(nil)).Return(mockResponse, nil)

		status, err := service.GetStatus(context.Background(), 123)

		assert.NoError(t, err)
		assert.Empty(t, status)

		mockClient.AssertExpectations(t)
	})
}

// Benchmark tests
func BenchmarkDisplaysService_List(b *testing.B) {
	mockClient := &MockClient{}
	service := NewDisplaysService(mockClient)

	mockResponse := &xibocmsapi.Response{
		Data: []interface{}{
			map[string]interface{}{
				"displayId": float64(1),
				"display":   "Test Display 1",
			},
		},
		Meta: &xibocmsapi.ResponseMeta{
			Pagination: &xibocmsapi.PaginationMeta{},
		},
	}

	mockClient.On("Get", mock.Anything, "display", mock.Anything).Return(mockResponse, nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = service.List(context.Background(), nil)
	}
}
