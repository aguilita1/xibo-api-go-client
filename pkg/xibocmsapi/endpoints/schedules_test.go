// pkg\xibocmsapi\endpoints\schedules_test.go
package endpoints

import (
	"context"
	"errors"
	"testing"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNewSchedulesService(t *testing.T) {
	mockClient := &MockClient{}
	service := NewSchedulesService(mockClient)

	assert.NotNil(t, service)
	assert.Equal(t, mockClient, service.client)
}

func TestSchedulesService_List(t *testing.T) {
	tests := []struct {
		name           string
		opts           *models.ScheduleListOptions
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
						"eventId":     float64(1),
						"eventTypeId": float64(1),
						"fromDt":      float64(1640995200),
						"toDt":        float64(1641081600),
					},
					map[string]interface{}{
						"eventId":     float64(2),
						"eventTypeId": float64(2),
						"fromDt":      float64(1641081600),
						"toDt":        float64(1641168000),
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
			opts: &models.ScheduleListOptions{
				EventTypeID:     1,
				FromDt:          "2023-01-01 00:00:00",
				ToDt:            "2023-12-31 23:59:59",
				GeoAware:        1,
				Recurring:       1,
				CampaignID:      123,
				DisplayGroupIDs: []int{456, 789},
			},
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{
					map[string]interface{}{
						"eventId":     float64(1),
						"eventTypeId": float64(1),
						"campaignId":  float64(123),
						"fromDt":      float64(1640995200),
						"toDt":        float64(1641081600),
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
				"eventTypeId":     "1",
				"fromDt":          "2023-01-01 00:00:00",
				"toDt":            "2023-12-31 23:59:59",
				"geoAware":        "1",
				"recurring":       "1",
				"campaignId":      "123",
				"displayGroupIds": "456,789",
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
							"eventId":     float64(1),
							"eventTypeId": float64(1),
							"fromDt":      float64(1640995200),
							"toDt":        float64(1641081600),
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
			service := NewSchedulesService(mockClient)

			mockClient.On("Get", mock.Anything, "schedule", tt.expectedParams).Return(tt.mockResponse, tt.mockError)

			schedules, pagination, err := service.List(context.Background(), tt.opts)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, schedules)
				assert.Nil(t, pagination)
			} else {
				assert.NoError(t, err)
				assert.Len(t, schedules, tt.expectedCount)
				if tt.mockResponse != nil && tt.mockResponse.Meta != nil {
					assert.Equal(t, tt.mockResponse.Meta.Pagination, pagination)
				}
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestSchedulesService_GetCalendarData(t *testing.T) {
	tests := []struct {
		name           string
		opts           *models.CalendarDataOptions
		mockResponse   *xibocmsapi.Response
		mockError      error
		expectedParams map[string]string
		expectedCount  int
		expectError    bool
	}{
		{
			name: "successful get calendar data with no options",
			opts: nil,
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{
					map[string]interface{}{
						"id":      float64(1),
						"title":   "Test Event",
						"sameDay": float64(1),
					},
				},
			},
			expectedParams: map[string]string{},
			expectedCount:  1,
			expectError:    false,
		},
		{
			name: "successful get calendar data with options",
			opts: &models.CalendarDataOptions{
				DisplayGroupIDs: []int{123, 456},
				From:            "2023-01-01",
				To:              "2023-12-31",
			},
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{
					map[string]interface{}{
						"id":      float64(1),
						"title":   "Test Event",
						"sameDay": float64(1),
					},
					map[string]interface{}{
						"id":      float64(2),
						"title":   "Another Event",
						"sameDay": float64(0),
					},
				},
			},
			expectedParams: map[string]string{
				"displayGroupIds": "123,456",
				"from":            "2023-01-01",
				"to":              "2023-12-31",
			},
			expectedCount: 2,
			expectError:   false,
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
			service := NewSchedulesService(mockClient)

			mockClient.On("Get", mock.Anything, "schedule/data/events", tt.expectedParams).Return(tt.mockResponse, tt.mockError)

			calendarData, err := service.GetCalendarData(context.Background(), tt.opts)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, calendarData)
			} else {
				assert.NoError(t, err)
				assert.Len(t, calendarData, tt.expectedCount)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestSchedulesService_GetDisplayGroupEvents(t *testing.T) {
	tests := []struct {
		name           string
		displayGroupID int
		opts           *models.DisplayGroupEventsOptions
		mockResponse   *xibocmsapi.Response
		mockError      error
		expectedParams map[string]string
		expectedData   interface{}
		expectError    bool
	}{
		{
			name:           "successful get display group events with no options",
			displayGroupID: 123,
			opts:           nil,
			mockResponse: &xibocmsapi.Response{
				Data: map[string]interface{}{
					"events": []interface{}{
						map[string]interface{}{
							"eventId": float64(1),
							"title":   "Test Event",
						},
					},
				},
			},
			expectedParams: map[string]string{},
			expectedData: map[string]interface{}{
				"events": []interface{}{
					map[string]interface{}{
						"eventId": float64(1),
						"title":   "Test Event",
					},
				},
			},
			expectError: false,
		},
		{
			name:           "successful get display group events with date option",
			displayGroupID: 123,
			opts: &models.DisplayGroupEventsOptions{
				Date: "2023-01-01",
			},
			mockResponse: &xibocmsapi.Response{
				Data: []interface{}{
					map[string]interface{}{
						"eventId": float64(1),
						"title":   "Test Event",
					},
				},
			},
			expectedParams: map[string]string{
				"date": "2023-01-01",
			},
			expectedData: []interface{}{
				map[string]interface{}{
					"eventId": float64(1),
					"title":   "Test Event",
				},
			},
			expectError: false,
		},
		{
			name:           "client error",
			displayGroupID: 123,
			opts:           nil,
			mockError:      errors.New("client error"),
			expectedParams: map[string]string{},
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewSchedulesService(mockClient)

			expectedEndpoint := "schedule/123/events"
			mockClient.On("Get", mock.Anything, expectedEndpoint, tt.expectedParams).Return(tt.mockResponse, tt.mockError)

			data, err := service.GetDisplayGroupEvents(context.Background(), tt.displayGroupID, tt.opts)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, data)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedData, data)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestSchedulesService_Create(t *testing.T) {
	tests := []struct {
		name         string
		request      *models.ScheduleCreateRequest
		mockResponse *xibocmsapi.Response
		mockError    error
		expectError  bool
		errorType    string
	}{
		{
			name: "successful create",
			request: &models.ScheduleCreateRequest{
				EventTypeID:     1,
				DisplayGroupIDs: []int{123, 456},
				FromDt:          "2023-01-01 00:00:00",
				ToDt:            "2023-01-01 23:59:59",
				DisplayOrder:    1,
				IsPriority:      0,
				CampaignID:      789,
			},
			mockResponse: &xibocmsapi.Response{
				Data: map[string]interface{}{
					"eventId":     float64(1),
					"eventTypeId": float64(1),
					"campaignId":  float64(789),
					"fromDt":      float64(1640995200),
					"toDt":        float64(1641081600),
				},
			},
			expectError: false,
		},
		{
			name:        "nil request",
			request:     nil,
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name: "missing event type ID",
			request: &models.ScheduleCreateRequest{
				DisplayGroupIDs: []int{123},
				FromDt:          "2023-01-01 00:00:00",
			},
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name: "missing display group IDs",
			request: &models.ScheduleCreateRequest{
				EventTypeID: 1,
				FromDt:      "2023-01-01 00:00:00",
			},
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name: "missing from date",
			request: &models.ScheduleCreateRequest{
				EventTypeID:     1,
				DisplayGroupIDs: []int{123},
			},
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name: "client error",
			request: &models.ScheduleCreateRequest{
				EventTypeID:     1,
				DisplayGroupIDs: []int{123},
				FromDt:          "2023-01-01 00:00:00",
			},
			mockError:   errors.New("client error"),
			expectError: true,
		},
		{
			name: "invalid response data",
			request: &models.ScheduleCreateRequest{
				EventTypeID:     1,
				DisplayGroupIDs: []int{123},
				FromDt:          "2023-01-01 00:00:00",
			},
			mockResponse: &xibocmsapi.Response{
				Data: "invalid data",
			},
			expectError: true,
			errorType:   "ValidationError",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewSchedulesService(mockClient)

			if tt.request != nil && (tt.mockError != nil || tt.mockResponse != nil) {
				expectedBody := service.convertCreateRequestToFormData(tt.request)
				mockClient.On("Post", mock.Anything, "schedule", expectedBody).Return(tt.mockResponse, tt.mockError)
			}

			schedule, err := service.Create(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, schedule)
				if tt.errorType == "ValidationError" {
					var validationErr *xibocmsapi.ValidationError
					assert.True(t, errors.As(err, &validationErr))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, schedule)
			}

			if tt.request != nil && (tt.mockError != nil || tt.errorType == "") {
				mockClient.AssertExpectations(t)
			}
		})
	}
}

func TestSchedulesService_Update(t *testing.T) {
	tests := []struct {
		name         string
		eventID      int
		request      *models.ScheduleUpdateRequest
		mockResponse *xibocmsapi.Response
		mockError    error
		expectError  bool
		errorType    string
	}{
		{
			name:    "successful update",
			eventID: 123,
			request: &models.ScheduleUpdateRequest{
				EventTypeID:     1,
				DisplayGroupIDs: []int{456, 789},
				FromDt:          "2023-01-01 00:00:00",
				ToDt:            "2023-01-01 23:59:59",
				DisplayOrder:    1,
				IsPriority:      1,
				CampaignID:      999,
			},
			mockResponse: &xibocmsapi.Response{
				Data: map[string]interface{}{
					"eventId":     float64(123),
					"eventTypeId": float64(1),
					"campaignId":  float64(999),
					"fromDt":      float64(1640995200),
					"toDt":        float64(1641081600),
				},
			},
			expectError: false,
		},
		{
			name:        "nil request",
			eventID:     123,
			request:     nil,
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name:    "missing event type ID",
			eventID: 123,
			request: &models.ScheduleUpdateRequest{
				DisplayGroupIDs: []int{123},
				FromDt:          "2023-01-01 00:00:00",
			},
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name:    "missing display group IDs",
			eventID: 123,
			request: &models.ScheduleUpdateRequest{
				EventTypeID: 1,
				FromDt:      "2023-01-01 00:00:00",
			},
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name:    "missing from date",
			eventID: 123,
			request: &models.ScheduleUpdateRequest{
				EventTypeID:     1,
				DisplayGroupIDs: []int{123},
			},
			expectError: true,
			errorType:   "ValidationError",
		},
		{
			name:    "client error",
			eventID: 123,
			request: &models.ScheduleUpdateRequest{
				EventTypeID:     1,
				DisplayGroupIDs: []int{123},
				FromDt:          "2023-01-01 00:00:00",
			},
			mockError:   errors.New("client error"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewSchedulesService(mockClient)

			if tt.request != nil && (tt.mockError != nil || tt.mockResponse != nil) {
				expectedEndpoint := "schedule/123"
				expectedBody := service.convertUpdateRequestToFormData(tt.request)
				mockClient.On("Put", mock.Anything, expectedEndpoint, expectedBody).Return(tt.mockResponse, tt.mockError)
			}

			schedule, err := service.Update(context.Background(), tt.eventID, tt.request)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, schedule)
				if tt.errorType == "ValidationError" {
					var validationErr *xibocmsapi.ValidationError
					assert.True(t, errors.As(err, &validationErr))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, schedule)
				assert.Equal(t, tt.eventID, schedule.EventID)
			}

			if tt.request != nil && (tt.mockError != nil || tt.errorType == "") {
				mockClient.AssertExpectations(t)
			}
		})
	}
}

// testScheduleServiceMethod is a helper function to test schedule service methods that take an eventID and return only an error
func testScheduleServiceMethod(t *testing.T, methodName string, serviceMethod func(*SchedulesService, context.Context, int) error, endpointTemplate string) {
	tests := []struct {
		name         string
		eventID      int
		mockResponse *xibocmsapi.Response
		mockError    error
		expectError  bool
	}{
		{
			name:         "successful " + methodName,
			eventID:      123,
			mockResponse: &xibocmsapi.Response{},
			expectError:  false,
		},
		{
			name:        "client error",
			eventID:     123,
			mockError:   errors.New("client error"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockClient{}
			service := NewSchedulesService(mockClient)

			expectedEndpoint := endpointTemplate + "123"
			mockClient.On("Delete", mock.Anything, expectedEndpoint).Return(tt.mockResponse, tt.mockError)

			err := serviceMethod(service, context.Background(), tt.eventID)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestSchedulesService_Delete(t *testing.T) {
	testScheduleServiceMethod(t, "delete",
		func(s *SchedulesService, ctx context.Context, id int) error {
			return s.Delete(ctx, id)
		},
		"schedule/")
}

func TestSchedulesService_DeleteRecurrence(t *testing.T) {
	testScheduleServiceMethod(t, "delete recurrence",
		func(s *SchedulesService, ctx context.Context, id int) error {
			return s.DeleteRecurrence(ctx, id)
		},
		"schedulerecurrence/")
}

func TestSchedulesService_ConvertCreateRequestToFormData(t *testing.T) {
	service := &SchedulesService{}

	req := &models.ScheduleCreateRequest{
		EventTypeID:          1,
		CampaignID:           123,
		FullScreenCampaignID: 456,
		CommandID:            789,
		DisplayOrder:         1,
		IsPriority:           1,
		DisplayGroupIDs:      []int{111, 222},
		DayPartID:            333,
		SyncTimezone:         1,
		FromDt:               "2023-01-01 00:00:00",
		ToDt:                 "2023-01-01 23:59:59",
		RecurrenceType:       "Day",
		RecurrenceDetail:     1,
		RecurrenceRange:      "2023-12-31",
		RecurrenceRepeatsOn:  []int{1, 2, 3},
		IsGeoAware:           1,
		GeoLocation:          []string{"location1", "location2"},
		GeoLocationJSON:      `{"lat": 40.7128, "lng": -74.0060}`,
		ActionType:           "command",
		ActionTriggerCode:    "trigger123",
		ActionLayoutCode:     "layout456",
		DataSetID:            999,
		DataSetParams:        "param1=value1",
	}

	result := service.convertCreateRequestToFormData(req)

	// Test required fields
	assert.Equal(t, req.EventTypeID, result["eventTypeId"])
	assert.Equal(t, req.DisplayOrder, result["displayOrder"])
	assert.Equal(t, req.IsPriority, result["isPriority"])
	assert.Equal(t, req.DisplayGroupIDs, result["displayGroupIds"])
	assert.Equal(t, req.FromDt, result["fromDt"])

	// Test optional fields
	assert.Equal(t, req.CampaignID, result["campaignId"])
	assert.Equal(t, req.FullScreenCampaignID, result["fullScreenCampaignId"])
	assert.Equal(t, req.CommandID, result["commandId"])
	assert.Equal(t, req.DayPartID, result["dayPartId"])
	assert.Equal(t, req.SyncTimezone, result["syncTimezone"])
	assert.Equal(t, req.ToDt, result["toDt"])
	assert.Equal(t, req.RecurrenceType, result["recurrenceType"])
	assert.Equal(t, req.RecurrenceDetail, result["recurrenceDetail"])
	assert.Equal(t, req.RecurrenceRange, result["recurrenceRange"])
	assert.Equal(t, req.RecurrenceRepeatsOn, result["recurrenceRepeatsOn"])
	assert.Equal(t, req.IsGeoAware, result["isGeoAware"])
	assert.Equal(t, req.GeoLocation, result["geoLocation"])
	assert.Equal(t, req.GeoLocationJSON, result["geoLocationJson"])
	assert.Equal(t, req.ActionType, result["actionType"])
	assert.Equal(t, req.ActionTriggerCode, result["actionTriggerCode"])
	assert.Equal(t, req.ActionLayoutCode, result["actionLayoutCode"])
	assert.Equal(t, req.DataSetID, result["dataSetId"])
	assert.Equal(t, req.DataSetParams, result["dataSetParams"])
}

func TestSchedulesService_ConvertUpdateRequestToFormData(t *testing.T) {
	service := &SchedulesService{}

	req := &models.ScheduleUpdateRequest{
		EventTypeID:         1,
		CampaignID:          123,
		CommandID:           789,
		DisplayOrder:        1,
		IsPriority:          1,
		DisplayGroupIDs:     []int{111, 222},
		DayPartID:           333,
		SyncTimezone:        1,
		FromDt:              "2023-01-01 00:00:00",
		ToDt:                "2023-01-01 23:59:59",
		RecurrenceType:      "Week",
		RecurrenceDetail:    2,
		RecurrenceRange:     "2023-12-31",
		RecurrenceRepeatsOn: []int{1, 3, 5},
		IsGeoAware:          1,
		GeoLocation:         []string{"location1"},
		GeoLocationJSON:     `{"lat": 51.5074, "lng": -0.1278}`,
		ActionType:          "navLayout",
		ActionTriggerCode:   "trigger456",
		ActionLayoutCode:    "layout789",
		DataSetID:           888,
		DataSetParams:       "param2=value2",
	}

	result := service.convertUpdateRequestToFormData(req)

	// Test required fields
	assert.Equal(t, req.EventTypeID, result["eventTypeId"])
	assert.Equal(t, req.DisplayOrder, result["displayOrder"])
	assert.Equal(t, req.IsPriority, result["isPriority"])
	assert.Equal(t, req.DisplayGroupIDs, result["displayGroupIds"])
	assert.Equal(t, req.FromDt, result["fromDt"])

	// Test optional fields
	assert.Equal(t, req.CampaignID, result["campaignId"])
	assert.Equal(t, req.CommandID, result["commandId"])
	assert.Equal(t, req.DayPartID, result["dayPartId"])
	assert.Equal(t, req.SyncTimezone, result["syncTimezone"])
	assert.Equal(t, req.ToDt, result["toDt"])
	assert.Equal(t, req.RecurrenceType, result["recurrenceType"])
	assert.Equal(t, req.RecurrenceDetail, result["recurrenceDetail"])
	assert.Equal(t, req.RecurrenceRange, result["recurrenceRange"])
	assert.Equal(t, req.RecurrenceRepeatsOn, result["recurrenceRepeatsOn"])
	assert.Equal(t, req.IsGeoAware, result["isGeoAware"])
	assert.Equal(t, req.GeoLocation, result["geoLocation"])
	assert.Equal(t, req.GeoLocationJSON, result["geoLocationJson"])
	assert.Equal(t, req.ActionType, result["actionType"])
	assert.Equal(t, req.ActionTriggerCode, result["actionTriggerCode"])
	assert.Equal(t, req.ActionLayoutCode, result["actionLayoutCode"])
	assert.Equal(t, req.DataSetID, result["dataSetId"])
	assert.Equal(t, req.DataSetParams, result["dataSetParams"])
}

// Test edge cases and error scenarios
func TestSchedulesService_EdgeCases(t *testing.T) {
	t.Run("List with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewSchedulesService(mockClient)

		mockResponse := &xibocmsapi.Response{
			Data: nil,
			Meta: &xibocmsapi.ResponseMeta{
				Pagination: &xibocmsapi.PaginationMeta{},
			},
		}

		mockClient.On("Get", mock.Anything, "schedule", map[string]string{}).Return(mockResponse, nil)

		schedules, pagination, err := service.List(context.Background(), nil)

		assert.NoError(t, err)
		assert.Empty(t, schedules)
		assert.NotNil(t, pagination)

		mockClient.AssertExpectations(t)
	})

	t.Run("GetCalendarData with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewSchedulesService(mockClient)

		mockResponse := &xibocmsapi.Response{
			Data: nil,
		}

		mockClient.On("Get", mock.Anything, "schedule/data/events", map[string]string{}).Return(mockResponse, nil)

		calendarData, err := service.GetCalendarData(context.Background(), nil)

		assert.NoError(t, err)
		assert.Empty(t, calendarData)

		mockClient.AssertExpectations(t)
	})

	t.Run("GetDisplayGroupEvents with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewSchedulesService(mockClient)

		mockResponse := &xibocmsapi.Response{
			Data: nil,
		}

		mockClient.On("Get", mock.Anything, "schedule/123/events", map[string]string{}).Return(mockResponse, nil)

		data, err := service.GetDisplayGroupEvents(context.Background(), 123, nil)

		assert.NoError(t, err)
		assert.Nil(t, data)

		mockClient.AssertExpectations(t)
	})

	t.Run("Create with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewSchedulesService(mockClient)

		request := &models.ScheduleCreateRequest{
			EventTypeID:     1,
			DisplayGroupIDs: []int{123},
			FromDt:          "2023-01-01 00:00:00",
		}

		mockResponse := &xibocmsapi.Response{
			Data: nil,
		}

		expectedBody := service.convertCreateRequestToFormData(request)
		mockClient.On("Post", mock.Anything, "schedule", expectedBody).Return(mockResponse, nil)

		schedule, err := service.Create(context.Background(), request)

		assert.NoError(t, err)
		assert.Nil(t, schedule)

		mockClient.AssertExpectations(t)
	})

	t.Run("Update with nil response data", func(t *testing.T) {
		mockClient := &MockClient{}
		service := NewSchedulesService(mockClient)

		request := &models.ScheduleUpdateRequest{
			EventTypeID:     1,
			DisplayGroupIDs: []int{123},
			FromDt:          "2023-01-01 00:00:00",
		}

		mockResponse := &xibocmsapi.Response{
			Data: nil,
		}

		expectedBody := service.convertUpdateRequestToFormData(request)
		mockClient.On("Put", mock.Anything, "schedule/123", expectedBody).Return(mockResponse, nil)

		schedule, err := service.Update(context.Background(), 123, request)

		assert.NoError(t, err)
		assert.Nil(t, schedule)

		mockClient.AssertExpectations(t)
	})
}

// Benchmark tests
func BenchmarkSchedulesService_List(b *testing.B) {
	mockClient := &MockClient{}
	service := NewSchedulesService(mockClient)

	mockResponse := &xibocmsapi.Response{
		Data: []interface{}{
			map[string]interface{}{
				"eventId":     float64(1),
				"eventTypeId": float64(1),
				"fromDt":      float64(1640995200),
				"toDt":        float64(1641081600),
			},
		},
		Meta: &xibocmsapi.ResponseMeta{
			Pagination: &xibocmsapi.PaginationMeta{},
		},
	}

	mockClient.On("Get", mock.Anything, "schedule", mock.Anything).Return(mockResponse, nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = service.List(context.Background(), nil)
	}
}
