// pkg\xibocmsapi\endpoints\schedules.go
package endpoints

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/aguilita1/xibo-cms-api-go-client/internal/utils"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi"
)

// SchedulesService handles schedule-related API operations
type SchedulesService struct {
	client xibocmsapi.Client
}

// NewSchedulesService creates a new schedules service
func NewSchedulesService(client xibocmsapi.Client) *SchedulesService {
	return &SchedulesService{
		client: client,
	}
}

// List retrieves a list of schedules based on the provided options
func (s *SchedulesService) List(ctx context.Context, opts *models.ScheduleListOptions) ([]*models.Schedule, *xibocmsapi.PaginationMeta, error) {
	params := make(map[string]string)

	if opts != nil {
		if opts.EventTypeID != 0 {
			params["eventTypeId"] = strconv.Itoa(opts.EventTypeID)
		}
		if opts.FromDt != "" {
			params["fromDt"] = opts.FromDt
		}
		if opts.ToDt != "" {
			params["toDt"] = opts.ToDt
		}
		if opts.GeoAware != 0 {
			params["geoAware"] = strconv.Itoa(opts.GeoAware)
		}
		if opts.Recurring != 0 {
			params["recurring"] = strconv.Itoa(opts.Recurring)
		}
		if opts.CampaignID != 0 {
			params["campaignId"] = strconv.Itoa(opts.CampaignID)
		}
		if len(opts.DisplayGroupIDs) > 0 {
			// Convert slice of ints to comma-separated string
			displayGroupIDs := make([]string, len(opts.DisplayGroupIDs))
			for i, id := range opts.DisplayGroupIDs {
				displayGroupIDs[i] = strconv.Itoa(id)
			}
			params["displayGroupIds"] = strings.Join(displayGroupIDs, ",")
		}
	}

	resp, err := s.client.Get(ctx, "schedule", params)
	if err != nil {
		return nil, nil, err
	}

	var schedules []*models.Schedule
	if resp.Data != nil {
		// Handle different response formats
		switch data := resp.Data.(type) {
		case map[string]interface{}:
			// Standard JSON response with data array
			if dataArray, ok := data["data"].([]interface{}); ok {
				for _, item := range dataArray {
					if scheduleData, ok := item.(map[string]interface{}); ok {
						schedule := &models.Schedule{}
						if err := utils.MapToStruct(scheduleData, schedule); err == nil {
							schedules = append(schedules, schedule)
						}
					}
				}
			}
		case []interface{}:
			// Direct array response
			for _, item := range data {
				if scheduleData, ok := item.(map[string]interface{}); ok {
					schedule := &models.Schedule{}
					if err := utils.MapToStruct(scheduleData, schedule); err != nil {
						// Log the error but continue processing other schedules
						fmt.Printf("Warning: Failed to map schedule data: %v\n", err)
					} else {
						schedules = append(schedules, schedule)
					}
				}
			}
		}
	}

	return schedules, resp.Meta.Pagination, nil
}

// GetCalendarData retrieves calendar event data (deprecated endpoint)
// This endpoint is deprecated in the API but included for backward compatibility
func (s *SchedulesService) GetCalendarData(ctx context.Context, opts *models.CalendarDataOptions) ([]*models.ScheduleCalendarData, error) {
	params := make(map[string]string)

	if opts != nil {
		if len(opts.DisplayGroupIDs) > 0 {
			// Convert slice of ints to comma-separated string
			displayGroupIDs := make([]string, len(opts.DisplayGroupIDs))
			for i, id := range opts.DisplayGroupIDs {
				displayGroupIDs[i] = strconv.Itoa(id)
			}
			params["displayGroupIds"] = strings.Join(displayGroupIDs, ",")
		}
		if opts.From != "" {
			params["from"] = opts.From
		}
		if opts.To != "" {
			params["to"] = opts.To
		}
	}

	resp, err := s.client.Get(ctx, "schedule/data/events", params)
	if err != nil {
		return nil, err
	}

	var calendarData []*models.ScheduleCalendarData
	if resp.Data != nil {
		// Handle different response formats
		switch data := resp.Data.(type) {
		case []interface{}:
			for _, item := range data {
				if eventData, ok := item.(map[string]interface{}); ok {
					event := &models.ScheduleCalendarData{}
					if err := utils.MapToStruct(eventData, event); err == nil {
						calendarData = append(calendarData, event)
					}
				}
			}
		}
	}

	return calendarData, nil
}

// GetDisplayGroupEvents retrieves events for a specific display group
func (s *SchedulesService) GetDisplayGroupEvents(ctx context.Context, displayGroupID int, opts *models.DisplayGroupEventsOptions) (interface{}, error) {
	endpoint := fmt.Sprintf("schedule/%d/events", displayGroupID)
	params := make(map[string]string)

	if opts != nil && opts.Date != "" {
		params["date"] = opts.Date
	}

	resp, err := s.client.Get(ctx, endpoint, params)
	if err != nil {
		return nil, err
	}

	// Return the raw data since the API response structure is not well-defined in the swagger
	return resp.Data, nil
}

// Create creates a new scheduled event
func (s *SchedulesService) Create(ctx context.Context, req *models.ScheduleCreateRequest) (*models.Schedule, error) {
	if req == nil {
		return nil, &xibocmsapi.ValidationError{
			Field:   "request",
			Message: "create request is required",
		}
	}

	// Validate required fields
	if req.EventTypeID == 0 {
		return nil, &xibocmsapi.ValidationError{
			Field:   "eventTypeId",
			Message: "event type ID is required",
		}
	}

	if len(req.DisplayGroupIDs) == 0 {
		return nil, &xibocmsapi.ValidationError{
			Field:   "displayGroupIds",
			Message: "at least one display group ID is required",
		}
	}

	if req.FromDt == "" {
		return nil, &xibocmsapi.ValidationError{
			Field:   "fromDt",
			Message: "from date is required",
		}
	}

	// Convert the request to form data format expected by the API
	body := s.convertCreateRequestToFormData(req)

	resp, err := s.client.Post(ctx, "schedule", body)
	if err != nil {
		return nil, err
	}

	var schedule *models.Schedule
	if resp.Data != nil {
		schedule = &models.Schedule{}
		if err := utils.MapToStruct(resp.Data, schedule); err != nil {
			return nil, &xibocmsapi.ValidationError{
				Field:   "response",
				Message: fmt.Sprintf("failed to parse schedule data: %v", err),
			}
		}
	}

	return schedule, nil
}

// Update updates an existing scheduled event
func (s *SchedulesService) Update(ctx context.Context, eventID int, req *models.ScheduleUpdateRequest) (*models.Schedule, error) {
	if req == nil {
		return nil, &xibocmsapi.ValidationError{
			Field:   "request",
			Message: "update request is required",
		}
	}

	// Validate required fields
	if req.EventTypeID == 0 {
		return nil, &xibocmsapi.ValidationError{
			Field:   "eventTypeId",
			Message: "event type ID is required",
		}
	}

	if len(req.DisplayGroupIDs) == 0 {
		return nil, &xibocmsapi.ValidationError{
			Field:   "displayGroupIds",
			Message: "at least one display group ID is required",
		}
	}

	if req.FromDt == "" {
		return nil, &xibocmsapi.ValidationError{
			Field:   "fromDt",
			Message: "from date is required",
		}
	}

	endpoint := fmt.Sprintf("schedule/%d", eventID)

	// Convert the request to form data format expected by the API
	body := s.convertUpdateRequestToFormData(req)

	resp, err := s.client.Put(ctx, endpoint, body)
	if err != nil {
		return nil, err
	}

	var schedule *models.Schedule
	if resp.Data != nil {
		schedule = &models.Schedule{}
		if err := utils.MapToStruct(resp.Data, schedule); err != nil {
			return nil, &xibocmsapi.ValidationError{
				Field:   "response",
				Message: fmt.Sprintf("failed to parse schedule data: %v", err),
			}
		}
	}

	return schedule, nil
}

// Delete deletes a scheduled event
func (s *SchedulesService) Delete(ctx context.Context, eventID int) error {
	endpoint := fmt.Sprintf("schedule/%d", eventID)
	_, err := s.client.Delete(ctx, endpoint)
	return err
}

// DeleteRecurrence deletes a recurring event
func (s *SchedulesService) DeleteRecurrence(ctx context.Context, eventID int) error {
	endpoint := fmt.Sprintf("schedulerecurrence/%d", eventID)
	_, err := s.client.Delete(ctx, endpoint)
	return err
}

// convertCreateRequestToFormData converts a ScheduleCreateRequest to form data format
func (s *SchedulesService) convertCreateRequestToFormData(req *models.ScheduleCreateRequest) map[string]interface{} {
	body := make(map[string]interface{})

	body["eventTypeId"] = req.EventTypeID
	body["displayOrder"] = req.DisplayOrder
	body["isPriority"] = req.IsPriority
	body["displayGroupIds"] = req.DisplayGroupIDs
	body["fromDt"] = req.FromDt

	// Optional fields
	if req.CampaignID != 0 {
		body["campaignId"] = req.CampaignID
	}
	if req.FullScreenCampaignID != 0 {
		body["fullScreenCampaignId"] = req.FullScreenCampaignID
	}
	if req.CommandID != 0 {
		body["commandId"] = req.CommandID
	}
	if req.DayPartID != 0 {
		body["dayPartId"] = req.DayPartID
	}
	if req.SyncTimezone != 0 {
		body["syncTimezone"] = req.SyncTimezone
	}
	if req.ToDt != "" {
		body["toDt"] = req.ToDt
	}
	if req.RecurrenceType != "" {
		body["recurrenceType"] = req.RecurrenceType
	}
	if req.RecurrenceDetail != 0 {
		body["recurrenceDetail"] = req.RecurrenceDetail
	}
	if req.RecurrenceRange != "" {
		body["recurrenceRange"] = req.RecurrenceRange
	}
	if len(req.RecurrenceRepeatsOn) > 0 {
		body["recurrenceRepeatsOn"] = req.RecurrenceRepeatsOn
	}
	if len(req.ScheduleReminders) > 0 {
		body["scheduleReminders"] = req.ScheduleReminders
	}
	if req.IsGeoAware != 0 {
		body["isGeoAware"] = req.IsGeoAware
	}
	if len(req.GeoLocation) > 0 {
		body["geoLocation"] = req.GeoLocation
	}
	if req.GeoLocationJSON != "" {
		body["geoLocationJson"] = req.GeoLocationJSON
	}
	if req.ActionType != "" {
		body["actionType"] = req.ActionType
	}
	if req.ActionTriggerCode != "" {
		body["actionTriggerCode"] = req.ActionTriggerCode
	}
	if req.ActionLayoutCode != "" {
		body["actionLayoutCode"] = req.ActionLayoutCode
	}
	if req.DataSetID != 0 {
		body["dataSetId"] = req.DataSetID
	}
	if req.DataSetParams != "" {
		body["dataSetParams"] = req.DataSetParams
	}

	return body
}

// convertUpdateRequestToFormData converts a ScheduleUpdateRequest to form data format
func (s *SchedulesService) convertUpdateRequestToFormData(req *models.ScheduleUpdateRequest) map[string]interface{} {
	body := make(map[string]interface{})

	body["eventTypeId"] = req.EventTypeID
	body["displayOrder"] = req.DisplayOrder
	body["isPriority"] = req.IsPriority
	body["displayGroupIds"] = req.DisplayGroupIDs
	body["fromDt"] = req.FromDt

	// Optional fields
	if req.CampaignID != 0 {
		body["campaignId"] = req.CampaignID
	}
	if req.CommandID != 0 {
		body["commandId"] = req.CommandID
	}
	if req.DayPartID != 0 {
		body["dayPartId"] = req.DayPartID
	}
	if req.SyncTimezone != 0 {
		body["syncTimezone"] = req.SyncTimezone
	}
	if req.ToDt != "" {
		body["toDt"] = req.ToDt
	}
	if req.RecurrenceType != "" {
		body["recurrenceType"] = req.RecurrenceType
	}
	if req.RecurrenceDetail != 0 {
		body["recurrenceDetail"] = req.RecurrenceDetail
	}
	if req.RecurrenceRange != "" {
		body["recurrenceRange"] = req.RecurrenceRange
	}
	if len(req.RecurrenceRepeatsOn) > 0 {
		body["recurrenceRepeatsOn"] = req.RecurrenceRepeatsOn
	}
	if len(req.ScheduleReminders) > 0 {
		body["scheduleReminders"] = req.ScheduleReminders
	}
	if req.IsGeoAware != 0 {
		body["isGeoAware"] = req.IsGeoAware
	}
	if len(req.GeoLocation) > 0 {
		body["geoLocation"] = req.GeoLocation
	}
	if req.GeoLocationJSON != "" {
		body["geoLocationJson"] = req.GeoLocationJSON
	}
	if req.ActionType != "" {
		body["actionType"] = req.ActionType
	}
	if req.ActionTriggerCode != "" {
		body["actionTriggerCode"] = req.ActionTriggerCode
	}
	if req.ActionLayoutCode != "" {
		body["actionLayoutCode"] = req.ActionLayoutCode
	}
	if req.DataSetID != 0 {
		body["dataSetId"] = req.DataSetID
	}
	if req.DataSetParams != "" {
		body["dataSetParams"] = req.DataSetParams
	}

	return body
}
