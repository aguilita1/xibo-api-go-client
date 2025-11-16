// internal\models\schedule.go
package models

import (
	"time"
)

// Schedule represents a scheduled event in the Xibo CMS
type Schedule struct {
	EventID                    int                 `json:"eventId" mapstructure:"eventId"`
	EventTypeID                int                 `json:"eventTypeId" mapstructure:"eventTypeId"`
	CampaignID                 int                 `json:"campaignId,omitempty" mapstructure:"campaignId"`
	CommandID                  int                 `json:"commandId,omitempty" mapstructure:"commandId"`
	DisplayGroups              []*DisplayGroup     `json:"displayGroups,omitempty" mapstructure:"displayGroups"`
	ScheduleReminders          []*ScheduleReminder `json:"scheduleReminders,omitempty" mapstructure:"scheduleReminders"`
	Criteria                   []*ScheduleCriteria `json:"criteria,omitempty" mapstructure:"criteria"`
	UserID                     int                 `json:"userId" mapstructure:"userId"`
	FromDt                     int64               `json:"fromDt" mapstructure:"fromDt"`
	ToDt                       int64               `json:"toDt" mapstructure:"toDt"`
	IsPriority                 int                 `json:"isPriority" mapstructure:"isPriority"`
	DisplayOrder               int                 `json:"displayOrder" mapstructure:"displayOrder"`
	RecurrenceType             string              `json:"recurrenceType,omitempty" mapstructure:"recurrenceType"`
	RecurrenceDetail           int                 `json:"recurrenceDetail,omitempty" mapstructure:"recurrenceDetail"`
	RecurrenceRange            int64               `json:"recurrenceRange,omitempty" mapstructure:"recurrenceRange"`
	RecurrenceRepeatsOn        string              `json:"recurrenceRepeatsOn,omitempty" mapstructure:"recurrenceRepeatsOn"`
	RecurrenceMonthlyRepeatsOn int                 `json:"recurrenceMonthlyRepeatsOn,omitempty" mapstructure:"recurrenceMonthlyRepeatsOn"`
	Campaign                   string              `json:"campaign,omitempty" mapstructure:"campaign"`
	Command                    string              `json:"command,omitempty" mapstructure:"command"`
	DayPartID                  int                 `json:"dayPartId,omitempty" mapstructure:"dayPartId"`
	IsAlways                   int                 `json:"isAlways,omitempty" mapstructure:"isAlways"`
	IsCustom                   int                 `json:"isCustom,omitempty" mapstructure:"isCustom"`
	SyncEvent                  int                 `json:"syncEvent,omitempty" mapstructure:"syncEvent"`
	SyncTimezone               int                 `json:"syncTimezone,omitempty" mapstructure:"syncTimezone"`
	ShareOfVoice               int                 `json:"shareOfVoice,omitempty" mapstructure:"shareOfVoice"`
	MaxPlaysPerHour            int                 `json:"maxPlaysPerHour,omitempty" mapstructure:"maxPlaysPerHour"`
	IsGeoAware                 int                 `json:"isGeoAware,omitempty" mapstructure:"isGeoAware"`
	GeoLocation                string              `json:"geoLocation,omitempty" mapstructure:"geoLocation"`
	ActionTriggerCode          string              `json:"actionTriggerCode,omitempty" mapstructure:"actionTriggerCode"`
	ActionType                 string              `json:"actionType,omitempty" mapstructure:"actionType"`
	ActionLayoutCode           string              `json:"actionLayoutCode,omitempty" mapstructure:"actionLayoutCode"`
	ParentCampaignID           int                 `json:"parentCampaignId,omitempty" mapstructure:"parentCampaignId"`
	SyncGroupID                int                 `json:"syncGroupId,omitempty" mapstructure:"syncGroupId"`
	DataSetID                  int                 `json:"dataSetId,omitempty" mapstructure:"dataSetId"`
	DataSetParams              string              `json:"dataSetParams,omitempty" mapstructure:"dataSetParams"`
	ModifiedBy                 int                 `json:"modifiedBy,omitempty" mapstructure:"modifiedBy"`
	CreatedOn                  string              `json:"createdOn,omitempty" mapstructure:"createdOn"`
	UpdatedOn                  string              `json:"updatedOn,omitempty" mapstructure:"updatedOn"`
	Name                       string              `json:"name,omitempty" mapstructure:"name"`
}

// ScheduleReminder represents a reminder for a scheduled event
type ScheduleReminder struct {
	ScheduleReminderID int   `json:"scheduleReminderId" mapstructure:"scheduleReminderId"`
	EventID            int   `json:"eventId" mapstructure:"eventId"`
	Value              int   `json:"value" mapstructure:"value"`
	Type               int   `json:"type" mapstructure:"type"`
	Option             int   `json:"option" mapstructure:"option"`
	IsEmail            int   `json:"isEmail" mapstructure:"isEmail"`
	ReminderDt         int64 `json:"reminderDt,omitempty" mapstructure:"reminderDt"`
	LastReminderDt     int64 `json:"lastReminderDt,omitempty" mapstructure:"lastReminderDt"`
}

// ScheduleCriteria represents criteria for a scheduled event
type ScheduleCriteria struct {
	// Add fields as needed based on the API response
	// The Swagger spec doesn't provide detailed structure for this
}

// ScheduleCalendarData represents calendar event data (deprecated endpoint)
type ScheduleCalendarData struct {
	ID      int       `json:"id" mapstructure:"id"`
	Title   string    `json:"title" mapstructure:"title"`
	SameDay int       `json:"sameDay" mapstructure:"sameDay"`
	Event   *Schedule `json:"event,omitempty" mapstructure:"event"`
}

// ScheduleListOptions defines options for listing schedules
type ScheduleListOptions struct {
	EventTypeID     int    `json:"eventTypeId,omitempty"`
	FromDt          string `json:"fromDt,omitempty"`
	ToDt            string `json:"toDt,omitempty"`
	GeoAware        int    `json:"geoAware,omitempty"`
	Recurring       int    `json:"recurring,omitempty"`
	CampaignID      int    `json:"campaignId,omitempty"`
	DisplayGroupIDs []int  `json:"displayGroupIds,omitempty"`
}

// CalendarDataOptions defines options for calendar data (deprecated endpoint)
type CalendarDataOptions struct {
	DisplayGroupIDs []int  `json:"displayGroupIds"`
	From            string `json:"from,omitempty"`
	To              string `json:"to,omitempty"`
}

// DisplayGroupEventsOptions defines options for display group events
type DisplayGroupEventsOptions struct {
	Date string `json:"date"`
}

// ScheduleCreateRequest represents a request to create a new schedule
type ScheduleCreateRequest struct {
	EventTypeID          int                        `json:"eventTypeId"`
	CampaignID           int                        `json:"campaignId,omitempty"`
	FullScreenCampaignID int                        `json:"fullScreenCampaignId,omitempty"`
	CommandID            int                        `json:"commandId,omitempty"`
	DisplayOrder         int                        `json:"displayOrder"`
	IsPriority           int                        `json:"isPriority"`
	DisplayGroupIDs      []int                      `json:"displayGroupIds"`
	DayPartID            int                        `json:"dayPartId,omitempty"`
	SyncTimezone         int                        `json:"syncTimezone,omitempty"`
	FromDt               string                     `json:"fromDt"`
	ToDt                 string                     `json:"toDt,omitempty"`
	RecurrenceType       string                     `json:"recurrenceType,omitempty"`
	RecurrenceDetail     int                        `json:"recurrenceDetail,omitempty"`
	RecurrenceRange      string                     `json:"recurrenceRange,omitempty"`
	RecurrenceRepeatsOn  []int                      `json:"recurrenceRepeatsOn,omitempty"`
	ScheduleReminders    []*ScheduleReminderRequest `json:"scheduleReminders,omitempty"`
	IsGeoAware           int                        `json:"isGeoAware,omitempty"`
	GeoLocation          []string                   `json:"geoLocation,omitempty"`
	GeoLocationJSON      string                     `json:"geoLocationJson,omitempty"`
	ActionType           string                     `json:"actionType,omitempty"`
	ActionTriggerCode    string                     `json:"actionTriggerCode,omitempty"`
	ActionLayoutCode     string                     `json:"actionLayoutCode,omitempty"`
	DataSetID            int                        `json:"dataSetId,omitempty"`
	DataSetParams        string                     `json:"dataSetParams,omitempty"`
}

// ScheduleUpdateRequest represents a request to update an existing schedule
type ScheduleUpdateRequest struct {
	EventTypeID         int                        `json:"eventTypeId"`
	CampaignID          int                        `json:"campaignId,omitempty"`
	CommandID           int                        `json:"commandId,omitempty"`
	DisplayOrder        int                        `json:"displayOrder"`
	IsPriority          int                        `json:"isPriority"`
	DisplayGroupIDs     []int                      `json:"displayGroupIds"`
	DayPartID           int                        `json:"dayPartId,omitempty"`
	SyncTimezone        int                        `json:"syncTimezone,omitempty"`
	FromDt              string                     `json:"fromDt"`
	ToDt                string                     `json:"toDt,omitempty"`
	RecurrenceType      string                     `json:"recurrenceType,omitempty"`
	RecurrenceDetail    int                        `json:"recurrenceDetail,omitempty"`
	RecurrenceRange     string                     `json:"recurrenceRange,omitempty"`
	RecurrenceRepeatsOn []int                      `json:"recurrenceRepeatsOn,omitempty"`
	ScheduleReminders   []*ScheduleReminderRequest `json:"scheduleReminders,omitempty"`
	IsGeoAware          int                        `json:"isGeoAware,omitempty"`
	GeoLocation         []string                   `json:"geoLocation,omitempty"`
	GeoLocationJSON     string                     `json:"geoLocationJson,omitempty"`
	ActionType          string                     `json:"actionType,omitempty"`
	ActionTriggerCode   string                     `json:"actionTriggerCode,omitempty"`
	ActionLayoutCode    string                     `json:"actionLayoutCode,omitempty"`
	DataSetID           int                        `json:"dataSetId,omitempty"`
	DataSetParams       string                     `json:"dataSetParams,omitempty"`
}

// ScheduleReminderRequest represents a schedule reminder in create/update requests
type ScheduleReminderRequest struct {
	ReminderValue         int `json:"reminder_value"`
	ReminderType          int `json:"reminder_type"`
	ReminderOption        int `json:"reminder_option"`
	ReminderIsEmailHidden int `json:"reminder_isEmailHidden"`
}

// Event type constants
const (
	EventTypeLayout       = 1
	EventTypeCommand      = 2
	EventTypeOverlay      = 3
	EventTypeInterrupt    = 4
	EventTypeCampaign     = 5
	EventTypeAction       = 6
	EventTypeMediaLibrary = 7
	EventTypePlaylist     = 8
)

// Recurrence type constants
const (
	RecurrenceTypeNone   = ""
	RecurrenceTypeMinute = "Minute"
	RecurrenceTypeHour   = "Hour"
	RecurrenceTypeDay    = "Day"
	RecurrenceTypeWeek   = "Week"
	RecurrenceTypeMonth  = "Month"
	RecurrenceTypeYear   = "Year"
)

// Action type constants
const (
	ActionTypeCommand   = "command"
	ActionTypeNavLayout = "navLayout"
)

// Helper methods for Schedule

// GetFromTime returns the from date as a time.Time
func (s *Schedule) GetFromTime() time.Time {
	return time.Unix(s.FromDt, 0)
}

// GetToTime returns the to date as a time.Time
func (s *Schedule) GetToTime() time.Time {
	return time.Unix(s.ToDt, 0)
}

// GetRecurrenceRangeTime returns the recurrence range as a time.Time
func (s *Schedule) GetRecurrenceRangeTime() time.Time {
	if s.RecurrenceRange == 0 {
		return time.Time{}
	}
	return time.Unix(s.RecurrenceRange, 0)
}

// IsRecurring returns true if the schedule has recurrence
func (s *Schedule) IsRecurring() bool {
	return s.RecurrenceType != "" && s.RecurrenceType != RecurrenceTypeNone
}

// Helper methods for ScheduleReminder

// GetReminderTime returns the reminder date as a time.Time
func (sr *ScheduleReminder) GetReminderTime() time.Time {
	if sr.ReminderDt == 0 {
		return time.Time{}
	}
	return time.Unix(sr.ReminderDt, 0)
}

// GetLastReminderTime returns the last reminder date as a time.Time
func (sr *ScheduleReminder) GetLastReminderTime() time.Time {
	if sr.LastReminderDt == 0 {
		return time.Time{}
	}
	return time.Unix(sr.LastReminderDt, 0)
}
