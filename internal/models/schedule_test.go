package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test Schedule helper methods
func TestSchedule_GetFromTime(t *testing.T) {
	tests := []struct {
		name     string
		fromDt   int64
		expected time.Time
	}{
		{
			name:     "valid timestamp",
			fromDt:   1609459200, // 2021-01-01 00:00:00 UTC
			expected: time.Unix(1609459200, 0),
		},
		{
			name:     "zero timestamp",
			fromDt:   0,
			expected: time.Unix(0, 0),
		},
		{
			name:     "negative timestamp",
			fromDt:   -1,
			expected: time.Unix(-1, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Schedule{FromDt: tt.fromDt}
			result := s.GetFromTime()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSchedule_GetToTime(t *testing.T) {
	tests := []struct {
		name     string
		toDt     int64
		expected time.Time
	}{
		{
			name:     "valid timestamp",
			toDt:     1609545600, // 2021-01-02 00:00:00 UTC
			expected: time.Unix(1609545600, 0),
		},
		{
			name:     "zero timestamp",
			toDt:     0,
			expected: time.Unix(0, 0),
		},
		{
			name:     "negative timestamp",
			toDt:     -1,
			expected: time.Unix(-1, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Schedule{ToDt: tt.toDt}
			result := s.GetToTime()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSchedule_GetRecurrenceRangeTime(t *testing.T) {
	tests := []struct {
		name            string
		recurrenceRange int64
		expected        time.Time
	}{
		{
			name:            "valid timestamp",
			recurrenceRange: 1609632000, // 2021-01-03 00:00:00 UTC
			expected:        time.Unix(1609632000, 0),
		},
		{
			name:            "zero timestamp",
			recurrenceRange: 0,
			expected:        time.Time{},
		},
		{
			name:            "negative timestamp",
			recurrenceRange: -1,
			expected:        time.Unix(-1, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Schedule{RecurrenceRange: tt.recurrenceRange}
			result := s.GetRecurrenceRangeTime()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSchedule_IsRecurring(t *testing.T) {
	tests := []struct {
		name           string
		recurrenceType string
		expected       bool
	}{
		{
			name:           "daily recurrence",
			recurrenceType: RecurrenceTypeDay,
			expected:       true,
		},
		{
			name:           "weekly recurrence",
			recurrenceType: RecurrenceTypeWeek,
			expected:       true,
		},
		{
			name:           "monthly recurrence",
			recurrenceType: RecurrenceTypeMonth,
			expected:       true,
		},
		{
			name:           "yearly recurrence",
			recurrenceType: RecurrenceTypeYear,
			expected:       true,
		},
		{
			name:           "hourly recurrence",
			recurrenceType: RecurrenceTypeHour,
			expected:       true,
		},
		{
			name:           "minute recurrence",
			recurrenceType: RecurrenceTypeMinute,
			expected:       true,
		},
		{
			name:           "no recurrence - empty string",
			recurrenceType: RecurrenceTypeNone,
			expected:       false,
		},
		{
			name:           "no recurrence - empty",
			recurrenceType: "",
			expected:       false,
		},
		{
			name:           "custom recurrence type",
			recurrenceType: "Custom",
			expected:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Schedule{RecurrenceType: tt.recurrenceType}
			result := s.IsRecurring()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Test ScheduleReminder helper methods
func TestScheduleReminder_GetReminderTime(t *testing.T) {
	tests := []struct {
		name       string
		reminderDt int64
		expected   time.Time
	}{
		{
			name:       "valid timestamp",
			reminderDt: 1609459200, // 2021-01-01 00:00:00 UTC
			expected:   time.Unix(1609459200, 0),
		},
		{
			name:       "zero timestamp",
			reminderDt: 0,
			expected:   time.Time{},
		},
		{
			name:       "negative timestamp",
			reminderDt: -1,
			expected:   time.Unix(-1, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sr := &ScheduleReminder{ReminderDt: tt.reminderDt}
			result := sr.GetReminderTime()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestScheduleReminder_GetLastReminderTime(t *testing.T) {
	tests := []struct {
		name           string
		lastReminderDt int64
		expected       time.Time
	}{
		{
			name:           "valid timestamp",
			lastReminderDt: 1609459200, // 2021-01-01 00:00:00 UTC
			expected:       time.Unix(1609459200, 0),
		},
		{
			name:           "zero timestamp",
			lastReminderDt: 0,
			expected:       time.Time{},
		},
		{
			name:           "negative timestamp",
			lastReminderDt: -1,
			expected:       time.Unix(-1, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sr := &ScheduleReminder{LastReminderDt: tt.lastReminderDt}
			result := sr.GetLastReminderTime()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Test constants
func TestEventTypeConstants(t *testing.T) {
	assert.Equal(t, 1, EventTypeLayout)
	assert.Equal(t, 2, EventTypeCommand)
	assert.Equal(t, 3, EventTypeOverlay)
	assert.Equal(t, 4, EventTypeInterrupt)
	assert.Equal(t, 5, EventTypeCampaign)
	assert.Equal(t, 6, EventTypeAction)
	assert.Equal(t, 7, EventTypeMediaLibrary)
	assert.Equal(t, 8, EventTypePlaylist)
}

func TestRecurrenceTypeConstants(t *testing.T) {
	assert.Equal(t, "", RecurrenceTypeNone)
	assert.Equal(t, "Minute", RecurrenceTypeMinute)
	assert.Equal(t, "Hour", RecurrenceTypeHour)
	assert.Equal(t, "Day", RecurrenceTypeDay)
	assert.Equal(t, "Week", RecurrenceTypeWeek)
	assert.Equal(t, "Month", RecurrenceTypeMonth)
	assert.Equal(t, "Year", RecurrenceTypeYear)
}

func TestActionTypeConstants(t *testing.T) {
	assert.Equal(t, "command", ActionTypeCommand)
	assert.Equal(t, "navLayout", ActionTypeNavLayout)
}

// Test JSON serialization for Schedule
func TestSchedule_JSONSerialization(t *testing.T) {
	schedule := &Schedule{
		EventID:                    1,
		EventTypeID:                EventTypeCampaign,
		CampaignID:                 100,
		CommandID:                  200,
		UserID:                     1,
		FromDt:                     1609459200,
		ToDt:                       1609545600,
		IsPriority:                 1,
		DisplayOrder:               1,
		RecurrenceType:             RecurrenceTypeDay,
		RecurrenceDetail:           1,
		RecurrenceRange:            1609632000,
		RecurrenceRepeatsOn:        "1,2,3",
		RecurrenceMonthlyRepeatsOn: 1,
		Campaign:                   "Test Campaign",
		Command:                    "Test Command",
		DayPartID:                  1,
		IsAlways:                   0,
		IsCustom:                   0,
		SyncEvent:                  0,
		SyncTimezone:               1,
		ShareOfVoice:               50,
		MaxPlaysPerHour:            10,
		IsGeoAware:                 1,
		GeoLocation:                "40.7128,-74.0060",
		ActionTriggerCode:          "trigger123",
		ActionType:                 ActionTypeCommand,
		ActionLayoutCode:           "layout123",
		ParentCampaignID:           50,
		SyncGroupID:                25,
		DataSetID:                  75,
		DataSetParams:              "param1=value1",
		ModifiedBy:                 1,
		CreatedOn:                  "2021-01-01 00:00:00",
		UpdatedOn:                  "2021-01-02 00:00:00",
		Name:                       "Test Schedule",
		DisplayGroups: []*DisplayGroup{
			{DisplayGroupID: 1, DisplayGroup: "Group 1"},
		},
		ScheduleReminders: []*ScheduleReminder{
			{ScheduleReminderID: 1, EventID: 1, Value: 30, Type: 1},
		},
		Criteria: []*ScheduleCriteria{
			{},
		},
	}

	// Test marshaling
	jsonData, err := json.Marshal(schedule)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"eventId":1`)
	assert.Contains(t, string(jsonData), `"eventTypeId":5`)
	assert.Contains(t, string(jsonData), `"campaignId":100`)

	// Test unmarshaling
	var unmarshaled Schedule
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, schedule.EventID, unmarshaled.EventID)
	assert.Equal(t, schedule.EventTypeID, unmarshaled.EventTypeID)
	assert.Equal(t, schedule.CampaignID, unmarshaled.CampaignID)
	assert.Equal(t, schedule.FromDt, unmarshaled.FromDt)
	assert.Equal(t, schedule.ToDt, unmarshaled.ToDt)
	assert.Equal(t, schedule.RecurrenceType, unmarshaled.RecurrenceType)
}

func TestSchedule_JSONSerialization_EmptyStruct(t *testing.T) {
	schedule := &Schedule{}

	// Test marshaling empty struct
	jsonData, err := json.Marshal(schedule)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"eventId":0`)
	assert.Contains(t, string(jsonData), `"eventTypeId":0`)

	// Test unmarshaling into empty struct
	var unmarshaled Schedule
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, 0, unmarshaled.EventID)
	assert.Equal(t, 0, unmarshaled.EventTypeID)
}

// Test JSON serialization for ScheduleReminder
func TestScheduleReminder_JSONSerialization(t *testing.T) {
	reminder := &ScheduleReminder{
		ScheduleReminderID: 1,
		EventID:            100,
		Value:              30,
		Type:               1,
		Option:             2,
		IsEmail:            1,
		ReminderDt:         1609459200,
		LastReminderDt:     1609545600,
	}

	// Test marshaling
	jsonData, err := json.Marshal(reminder)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"scheduleReminderId":1`)
	assert.Contains(t, string(jsonData), `"eventId":100`)
	assert.Contains(t, string(jsonData), `"value":30`)

	// Test unmarshaling
	var unmarshaled ScheduleReminder
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, reminder.ScheduleReminderID, unmarshaled.ScheduleReminderID)
	assert.Equal(t, reminder.EventID, unmarshaled.EventID)
	assert.Equal(t, reminder.Value, unmarshaled.Value)
	assert.Equal(t, reminder.ReminderDt, unmarshaled.ReminderDt)
	assert.Equal(t, reminder.LastReminderDt, unmarshaled.LastReminderDt)
}

// Test JSON serialization for ScheduleCalendarData
func TestScheduleCalendarData_JSONSerialization(t *testing.T) {
	calendarData := &ScheduleCalendarData{
		ID:      1,
		Title:   "Test Event",
		SameDay: 1,
		Event: &Schedule{
			EventID:     100,
			EventTypeID: EventTypeCampaign,
		},
	}

	// Test marshaling
	jsonData, err := json.Marshal(calendarData)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"id":1`)
	assert.Contains(t, string(jsonData), `"title":"Test Event"`)
	assert.Contains(t, string(jsonData), `"sameDay":1`)

	// Test unmarshaling
	var unmarshaled ScheduleCalendarData
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, calendarData.ID, unmarshaled.ID)
	assert.Equal(t, calendarData.Title, unmarshaled.Title)
	assert.Equal(t, calendarData.SameDay, unmarshaled.SameDay)
	assert.NotNil(t, unmarshaled.Event)
	assert.Equal(t, 100, unmarshaled.Event.EventID)
}

// Test JSON serialization for ScheduleListOptions
func TestScheduleListOptions_JSONSerialization(t *testing.T) {
	options := &ScheduleListOptions{
		EventTypeID:     EventTypeCampaign,
		FromDt:          "2021-01-01 00:00:00",
		ToDt:            "2021-01-02 00:00:00",
		GeoAware:        1,
		Recurring:       1,
		CampaignID:      100,
		DisplayGroupIDs: []int{1, 2, 3},
	}

	// Test marshaling
	jsonData, err := json.Marshal(options)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"eventTypeId":5`)
	assert.Contains(t, string(jsonData), `"displayGroupIds":[1,2,3]`)

	// Test unmarshaling
	var unmarshaled ScheduleListOptions
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, options.EventTypeID, unmarshaled.EventTypeID)
	assert.Equal(t, options.DisplayGroupIDs, unmarshaled.DisplayGroupIDs)
}

// Test JSON serialization for CalendarDataOptions
func TestCalendarDataOptions_JSONSerialization(t *testing.T) {
	options := &CalendarDataOptions{
		DisplayGroupIDs: []int{1, 2, 3},
		From:            "2021-01-01",
		To:              "2021-01-31",
	}

	// Test marshaling
	jsonData, err := json.Marshal(options)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"displayGroupIds":[1,2,3]`)
	assert.Contains(t, string(jsonData), `"from":"2021-01-01"`)

	// Test unmarshaling
	var unmarshaled CalendarDataOptions
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, options.DisplayGroupIDs, unmarshaled.DisplayGroupIDs)
	assert.Equal(t, options.From, unmarshaled.From)
	assert.Equal(t, options.To, unmarshaled.To)
}

// Test JSON serialization for DisplayGroupEventsOptions
func TestDisplayGroupEventsOptions_JSONSerialization(t *testing.T) {
	options := &DisplayGroupEventsOptions{
		Date: "2021-01-01",
	}

	// Test marshaling
	jsonData, err := json.Marshal(options)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"date":"2021-01-01"`)

	// Test unmarshaling
	var unmarshaled DisplayGroupEventsOptions
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, options.Date, unmarshaled.Date)
}

// Test JSON serialization for ScheduleCreateRequest
func TestScheduleCreateRequest_JSONSerialization(t *testing.T) {
	request := &ScheduleCreateRequest{
		EventTypeID:          EventTypeCampaign,
		CampaignID:           100,
		FullScreenCampaignID: 200,
		CommandID:            300,
		DisplayOrder:         1,
		IsPriority:           1,
		DisplayGroupIDs:      []int{1, 2, 3},
		DayPartID:            10,
		SyncTimezone:         1,
		FromDt:               "2021-01-01 00:00:00",
		ToDt:                 "2021-01-02 00:00:00",
		RecurrenceType:       RecurrenceTypeDay,
		RecurrenceDetail:     1,
		RecurrenceRange:      "2021-12-31 23:59:59",
		RecurrenceRepeatsOn:  []int{1, 2, 3, 4, 5},
		ScheduleReminders: []*ScheduleReminderRequest{
			{ReminderValue: 30, ReminderType: 1},
		},
		IsGeoAware:        1,
		GeoLocation:       []string{"40.7128,-74.0060"},
		GeoLocationJSON:   `{"lat":40.7128,"lng":-74.0060}`,
		ActionType:        ActionTypeCommand,
		ActionTriggerCode: "trigger123",
		ActionLayoutCode:  "layout123",
		DataSetID:         75,
		DataSetParams:     "param1=value1",
	}

	// Test marshaling
	jsonData, err := json.Marshal(request)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"eventTypeId":5`)
	assert.Contains(t, string(jsonData), `"displayGroupIds":[1,2,3]`)
	assert.Contains(t, string(jsonData), `"recurrenceRepeatsOn":[1,2,3,4,5]`)

	// Test unmarshaling
	var unmarshaled ScheduleCreateRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, request.EventTypeID, unmarshaled.EventTypeID)
	assert.Equal(t, request.DisplayGroupIDs, unmarshaled.DisplayGroupIDs)
	assert.Equal(t, request.RecurrenceRepeatsOn, unmarshaled.RecurrenceRepeatsOn)
	assert.Equal(t, request.GeoLocation, unmarshaled.GeoLocation)
}

// Test JSON serialization for ScheduleUpdateRequest
func TestScheduleUpdateRequest_JSONSerialization(t *testing.T) {
	request := &ScheduleUpdateRequest{
		EventTypeID:         EventTypeCommand,
		CampaignID:          100,
		CommandID:           300,
		DisplayOrder:        2,
		IsPriority:          0,
		DisplayGroupIDs:     []int{4, 5, 6},
		DayPartID:           20,
		SyncTimezone:        0,
		FromDt:              "2021-02-01 00:00:00",
		ToDt:                "2021-02-02 00:00:00",
		RecurrenceType:      RecurrenceTypeWeek,
		RecurrenceDetail:    2,
		RecurrenceRange:     "2021-12-31 23:59:59",
		RecurrenceRepeatsOn: []int{1, 3, 5},
		ScheduleReminders: []*ScheduleReminderRequest{
			{ReminderValue: 60, ReminderType: 2},
		},
		IsGeoAware:        0,
		GeoLocation:       []string{},
		ActionType:        ActionTypeNavLayout,
		ActionTriggerCode: "trigger456",
		ActionLayoutCode:  "layout456",
		DataSetID:         85,
		DataSetParams:     "param2=value2",
	}

	// Test marshaling
	jsonData, err := json.Marshal(request)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"eventTypeId":2`)
	assert.Contains(t, string(jsonData), `"displayGroupIds":[4,5,6]`)

	// Test unmarshaling
	var unmarshaled ScheduleUpdateRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, request.EventTypeID, unmarshaled.EventTypeID)
	assert.Equal(t, request.DisplayGroupIDs, unmarshaled.DisplayGroupIDs)
	assert.Equal(t, request.RecurrenceRepeatsOn, unmarshaled.RecurrenceRepeatsOn)
}

// Test JSON serialization for ScheduleReminderRequest
func TestScheduleReminderRequest_JSONSerialization(t *testing.T) {
	request := &ScheduleReminderRequest{
		ReminderValue:         30,
		ReminderType:          1,
		ReminderOption:        2,
		ReminderIsEmailHidden: 0,
	}

	// Test marshaling
	jsonData, err := json.Marshal(request)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"reminder_value":30`)
	assert.Contains(t, string(jsonData), `"reminder_type":1`)

	// Test unmarshaling
	var unmarshaled ScheduleReminderRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, request.ReminderValue, unmarshaled.ReminderValue)
	assert.Equal(t, request.ReminderType, unmarshaled.ReminderType)
	assert.Equal(t, request.ReminderOption, unmarshaled.ReminderOption)
	assert.Equal(t, request.ReminderIsEmailHidden, unmarshaled.ReminderIsEmailHidden)
}

// Test edge cases
func TestSchedule_EdgeCases(t *testing.T) {
	t.Run("nil slices", func(t *testing.T) {
		schedule := &Schedule{
			DisplayGroups:     nil,
			ScheduleReminders: nil,
			Criteria:          nil,
		}

		jsonData, err := json.Marshal(schedule)
		require.NoError(t, err)

		var unmarshaled Schedule
		err = json.Unmarshal(jsonData, &unmarshaled)
		require.NoError(t, err)
		assert.Nil(t, unmarshaled.DisplayGroups)
		assert.Nil(t, unmarshaled.ScheduleReminders)
		assert.Nil(t, unmarshaled.Criteria)
	})

	t.Run("empty slices", func(t *testing.T) {
		schedule := &Schedule{
			DisplayGroups:     []*DisplayGroup{},
			ScheduleReminders: []*ScheduleReminder{},
			Criteria:          []*ScheduleCriteria{},
		}

		jsonData, err := json.Marshal(schedule)
		require.NoError(t, err)

		var unmarshaled Schedule
		err = json.Unmarshal(jsonData, &unmarshaled)
		require.NoError(t, err)
		assert.Empty(t, unmarshaled.DisplayGroups)
		assert.Empty(t, unmarshaled.ScheduleReminders)
		assert.Empty(t, unmarshaled.Criteria)
	})
}

func TestScheduleListOptions_EdgeCases(t *testing.T) {
	t.Run("nil display group IDs", func(t *testing.T) {
		options := &ScheduleListOptions{
			DisplayGroupIDs: nil,
		}

		jsonData, err := json.Marshal(options)
		require.NoError(t, err)

		var unmarshaled ScheduleListOptions
		err = json.Unmarshal(jsonData, &unmarshaled)
		require.NoError(t, err)
		assert.Nil(t, unmarshaled.DisplayGroupIDs)
	})

	t.Run("empty display group IDs", func(t *testing.T) {
		options := &ScheduleListOptions{
			DisplayGroupIDs: []int{},
		}

		jsonData, err := json.Marshal(options)
		require.NoError(t, err)

		var unmarshaled ScheduleListOptions
		err = json.Unmarshal(jsonData, &unmarshaled)
		require.NoError(t, err)
		assert.Empty(t, unmarshaled.DisplayGroupIDs)
	})
}

// Benchmark tests
func BenchmarkSchedule_GetFromTime(b *testing.B) {
	schedule := &Schedule{FromDt: 1609459200}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = schedule.GetFromTime()
	}
}

func BenchmarkSchedule_GetToTime(b *testing.B) {
	schedule := &Schedule{ToDt: 1609545600}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = schedule.GetToTime()
	}
}

func BenchmarkSchedule_IsRecurring(b *testing.B) {
	schedule := &Schedule{RecurrenceType: RecurrenceTypeDay}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = schedule.IsRecurring()
	}
}

func BenchmarkScheduleReminder_GetReminderTime(b *testing.B) {
	reminder := &ScheduleReminder{ReminderDt: 1609459200}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = reminder.GetReminderTime()
	}
}

func BenchmarkSchedule_JSONMarshal(b *testing.B) {
	schedule := &Schedule{
		EventID:           1,
		EventTypeID:       EventTypeCampaign,
		CampaignID:        100,
		FromDt:            1609459200,
		ToDt:              1609545600,
		RecurrenceType:    RecurrenceTypeDay,
		DisplayGroups:     []*DisplayGroup{{DisplayGroupID: 1}},
		ScheduleReminders: []*ScheduleReminder{{ScheduleReminderID: 1}},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(schedule)
	}
}

func BenchmarkSchedule_JSONUnmarshal(b *testing.B) {
	jsonData := []byte(`{
		"eventId": 1,
		"eventTypeId": 5,
		"campaignId": 100,
		"fromDt": 1609459200,
		"toDt": 1609545600,
		"recurrenceType": "Day",
		"displayGroups": [{"displayGroupId": 1}],
		"scheduleReminders": [{"scheduleReminderId": 1}]
	}`)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var schedule Schedule
		_ = json.Unmarshal(jsonData, &schedule)
	}
}

// Test JSON tag compliance
func TestSchedule_JSONTagCompliance(t *testing.T) {
	schedule := &Schedule{
		EventID:                    1,
		EventTypeID:                2,
		CampaignID:                 3,
		CommandID:                  4,
		UserID:                     5,
		FromDt:                     1609459200,
		ToDt:                       1609545600,
		IsPriority:                 1,
		DisplayOrder:               1,
		RecurrenceType:             "Day",
		RecurrenceDetail:           1,
		RecurrenceRange:            1609632000,
		RecurrenceRepeatsOn:        "1,2,3",
		RecurrenceMonthlyRepeatsOn: 1,
		Campaign:                   "Test",
		Command:                    "Test",
		DayPartID:                  1,
		IsAlways:                   0,
		IsCustom:                   0,
		SyncEvent:                  0,
		SyncTimezone:               1,
		ShareOfVoice:               50,
		MaxPlaysPerHour:            10,
		IsGeoAware:                 1,
		GeoLocation:                "test",
		ActionTriggerCode:          "test",
		ActionType:                 "test",
		ActionLayoutCode:           "test",
		ParentCampaignID:           1,
		SyncGroupID:                2,
		DataSetID:                  3,
		DataSetParams:              "test",
		ModifiedBy:                 1,
		CreatedOn:                  "2021-01-01",
		UpdatedOn:                  "2021-01-02",
		Name:                       "Test",
	}

	// Test marshaling
	jsonData, err := json.Marshal(schedule)
	require.NoError(t, err)

	// Verify key JSON tags are present (only check fields that don't have omitempty or have non-zero values)
	assert.Contains(t, string(jsonData), `"eventId":1`)
	assert.Contains(t, string(jsonData), `"eventTypeId":2`)
	assert.Contains(t, string(jsonData), `"campaignId":3`)
	assert.Contains(t, string(jsonData), `"commandId":4`)
	assert.Contains(t, string(jsonData), `"userId":5`)
	assert.Contains(t, string(jsonData), `"fromDt":1609459200`)
	assert.Contains(t, string(jsonData), `"toDt":1609545600`)
	assert.Contains(t, string(jsonData), `"isPriority":1`)
	assert.Contains(t, string(jsonData), `"displayOrder":1`)
	assert.Contains(t, string(jsonData), `"recurrenceType":"Day"`)
	assert.Contains(t, string(jsonData), `"recurrenceDetail":1`)
	assert.Contains(t, string(jsonData), `"recurrenceRange":1609632000`)
	assert.Contains(t, string(jsonData), `"recurrenceRepeatsOn":"1,2,3"`)
	assert.Contains(t, string(jsonData), `"recurrenceMonthlyRepeatsOn":1`)
	assert.Contains(t, string(jsonData), `"campaign":"Test"`)
	assert.Contains(t, string(jsonData), `"command":"Test"`)
	assert.Contains(t, string(jsonData), `"dayPartId":1`)
	assert.Contains(t, string(jsonData), `"syncTimezone":1`)
	assert.Contains(t, string(jsonData), `"shareOfVoice":50`)
	assert.Contains(t, string(jsonData), `"maxPlaysPerHour":10`)
	assert.Contains(t, string(jsonData), `"isGeoAware":1`)
	assert.Contains(t, string(jsonData), `"geoLocation":"test"`)
	assert.Contains(t, string(jsonData), `"actionTriggerCode":"test"`)
	assert.Contains(t, string(jsonData), `"actionType":"test"`)
	assert.Contains(t, string(jsonData), `"actionLayoutCode":"test"`)
	assert.Contains(t, string(jsonData), `"parentCampaignId":1`)
	assert.Contains(t, string(jsonData), `"syncGroupId":2`)
	assert.Contains(t, string(jsonData), `"dataSetId":3`)
	assert.Contains(t, string(jsonData), `"dataSetParams":"test"`)
	assert.Contains(t, string(jsonData), `"modifiedBy":1`)
	assert.Contains(t, string(jsonData), `"createdOn":"2021-01-01"`)
	assert.Contains(t, string(jsonData), `"updatedOn":"2021-01-02"`)
	assert.Contains(t, string(jsonData), `"name":"Test"`)

	// Verify that zero values with omitempty are not present in JSON
	assert.NotContains(t, string(jsonData), `"isAlways":0`)
	assert.NotContains(t, string(jsonData), `"isCustom":0`)
	assert.NotContains(t, string(jsonData), `"syncEvent":0`)

	// Test unmarshaling
	var unmarshaled Schedule
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, schedule.EventID, unmarshaled.EventID)
	assert.Equal(t, schedule.EventTypeID, unmarshaled.EventTypeID)
	assert.Equal(t, schedule.CampaignID, unmarshaled.CampaignID)
	assert.Equal(t, schedule.FromDt, unmarshaled.FromDt)
	assert.Equal(t, schedule.ToDt, unmarshaled.ToDt)
	assert.Equal(t, schedule.RecurrenceType, unmarshaled.RecurrenceType)
	assert.Equal(t, schedule.Name, unmarshaled.Name)
}
