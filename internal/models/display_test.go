// internal\models\display_test.go
package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestXiboTime_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name        string
		input       []byte
		expected    time.Time
		expectError bool
	}{
		{
			name:     "valid Xibo datetime format",
			input:    []byte(`"2025-11-10 13:03:58"`),
			expected: time.Date(2025, 11, 10, 13, 3, 58, 0, time.UTC),
		},
		{
			name:     "valid ISO format",
			input:    []byte(`"2025-11-10T13:03:58Z"`),
			expected: time.Date(2025, 11, 10, 13, 3, 58, 0, time.UTC),
		},
		{
			name:     "null value",
			input:    []byte(`"null"`),
			expected: time.Time{},
		},
		{
			name:     "empty string",
			input:    []byte(`""`),
			expected: time.Time{},
		},
		{
			name:     "nil string",
			input:    []byte(`"<nil>"`),
			expected: time.Time{},
		},
		{
			name:     "invalid format falls back to zero time",
			input:    []byte(`"invalid-date"`),
			expected: time.Time{},
		},
		{
			name:     "JSON null",
			input:    []byte(`null`),
			expected: time.Time{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var xt XiboTime
			err := xt.UnmarshalJSON(tt.input)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if !tt.expected.IsZero() {
					assert.True(t, tt.expected.Equal(xt.Time), "Expected %v, got %v", tt.expected, xt.Time)
				} else {
					assert.True(t, xt.IsZero(), "Expected zero time, got %v", xt.Time)
				}
			}
		})
	}
}

func TestXiboTime_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    XiboTime
		expected string
	}{
		{
			name:     "valid time",
			input:    XiboTime{Time: time.Date(2025, 11, 10, 13, 3, 58, 0, time.UTC)},
			expected: `"2025-11-10 13:03:58"`,
		},
		{
			name:     "zero time",
			input:    XiboTime{Time: time.Time{}},
			expected: `null`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.input.MarshalJSON()
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, string(result))
		})
	}
}

func TestXiboTime_JSONRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		original XiboTime
	}{
		{
			name:     "valid time",
			original: XiboTime{Time: time.Date(2025, 11, 10, 13, 3, 58, 0, time.UTC)},
		},
		{
			name:     "zero time",
			original: XiboTime{Time: time.Time{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal to JSON
			jsonData, err := json.Marshal(tt.original)
			require.NoError(t, err)

			// Unmarshal back
			var unmarshaled XiboTime
			err = json.Unmarshal(jsonData, &unmarshaled)
			require.NoError(t, err)

			// Compare
			if tt.original.IsZero() {
				assert.True(t, unmarshaled.IsZero())
			} else {
				assert.True(t, tt.original.Equal(unmarshaled.Time))
			}
		})
	}
}

func TestTagLink_JSONSerialization(t *testing.T) {
	tagLink := TagLink{
		Tag:   "test-tag",
		TagID: 123,
		Value: "test-value",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(tagLink)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled TagLink
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, tagLink, unmarshaled)
}

func TestDisplayGroup_JSONSerialization(t *testing.T) {
	displayGroup := DisplayGroup{
		DisplayGroupID: 456,
		DisplayGroup:   "Test Group",
		Description:    "Test Description",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(displayGroup)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled DisplayGroup
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, displayGroup, unmarshaled)
}

func TestDisplay_JSONSerialization(t *testing.T) {
	display := Display{
		DisplayID:   123,
		Display:     "Test Display",
		Description: "Test Description",
		License:     "test-license",
		Licensed:    1,
		Tags: []TagLink{
			{Tag: "tag1", TagID: 1, Value: "value1"},
			{Tag: "tag2", TagID: 2, Value: "value2"},
		},
		DisplayGroups: []DisplayGroup{
			{DisplayGroupID: 1, DisplayGroup: "Group 1", Description: "Desc 1"},
		},
		AuditingUntil: XiboTime{Time: time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)},
		LastAccessed:  XiboTime{Time: time.Date(2025, 11, 10, 13, 3, 58, 0, time.UTC)},
		Latitude:      40.7128,
		Longitude:     -74.0060,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(display)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled Display
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare key fields
	assert.Equal(t, display.DisplayID, unmarshaled.DisplayID)
	assert.Equal(t, display.Display, unmarshaled.Display)
	assert.Equal(t, display.Description, unmarshaled.Description)
	assert.Equal(t, display.License, unmarshaled.License)
	assert.Equal(t, display.Licensed, unmarshaled.Licensed)
	assert.Equal(t, display.Tags, unmarshaled.Tags)
	assert.Equal(t, display.DisplayGroups, unmarshaled.DisplayGroups)
	assert.Equal(t, display.Latitude, unmarshaled.Latitude)
	assert.Equal(t, display.Longitude, unmarshaled.Longitude)

	// Compare XiboTime fields
	assert.True(t, display.AuditingUntil.Equal(unmarshaled.AuditingUntil.Time))
	assert.True(t, display.LastAccessed.Equal(unmarshaled.LastAccessed.Time))
}

func TestDisplayCreateRequest_JSONSerialization(t *testing.T) {
	request := DisplayCreateRequest{
		Display:       "New Display",
		Description:   "New Description",
		DisplayTypeID: 1,
		VenueID:       123,
		Address:       "123 Test St",
		IsMobile:      1,
		IsOutdoor:     0,
		Languages:     "en,es",
		ScreenSize:    55,
		Latitude:      40.7128,
		Longitude:     -74.0060,
		TimeZone:      "America/New_York",
		CustomID:      "custom-123",
		CostPerPlay:   1.50,
		Tags:          "tag1,tag2",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(request)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled DisplayCreateRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, request, unmarshaled)
}

func TestDisplayUpdateRequest_JSONSerialization(t *testing.T) {
	request := DisplayUpdateRequest{
		Display:         "Updated Display",
		Description:     "Updated Description",
		DisplayTypeID:   2,
		VenueID:         456,
		Address:         "456 Updated St",
		IsMobile:        0,
		IsOutdoor:       1,
		Languages:       "en,fr",
		ScreenSize:      65,
		Latitude:        51.5074,
		Longitude:       -0.1278,
		TimeZone:        "Europe/London",
		CustomID:        "custom-456",
		CostPerPlay:     2.00,
		Tags:            "tag3,tag4",
		ClearCachedData: 1,
		RekeyXmr:        1,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(request)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled DisplayUpdateRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, request, unmarshaled)
}

func TestDisplayListOptions_JSONSerialization(t *testing.T) {
	options := DisplayListOptions{
		DisplayID:       123,
		DisplayGroupID:  456,
		Display:         "test-display",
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
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(options)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled DisplayListOptions
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, options, unmarshaled)
}

func TestDisplayStatus_JSONSerialization(t *testing.T) {
	status := DisplayStatus{
		DisplayID:         123,
		Status:            1,
		StatusDescription: "Online",
		LastAccessed:      time.Date(2025, 11, 10, 13, 3, 58, 0, time.UTC),
		LoggedIn:          1,
		Licensed:          1,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(status)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled DisplayStatus
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, status.DisplayID, unmarshaled.DisplayID)
	assert.Equal(t, status.Status, unmarshaled.Status)
	assert.Equal(t, status.StatusDescription, unmarshaled.StatusDescription)
	assert.Equal(t, status.LoggedIn, unmarshaled.LoggedIn)
	assert.Equal(t, status.Licensed, unmarshaled.Licensed)
	assert.True(t, status.LastAccessed.Equal(unmarshaled.LastAccessed))
}

func TestDisplayScreenshot_JSONSerialization(t *testing.T) {
	screenshot := DisplayScreenshot{
		DisplayID:   123,
		ScreenShot:  "base64-encoded-image-data",
		RequestDate: "2025-11-10 13:03:58",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(screenshot)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled DisplayScreenshot
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, screenshot, unmarshaled)
}

func TestDisplayCommand_JSONSerialization(t *testing.T) {
	command := DisplayCommand{
		DisplayID:   123,
		Command:     "reboot",
		CommandID:   456,
		Success:     1,
		RequestDate: "2025-11-10 13:03:58",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(command)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled DisplayCommand
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	// Compare
	assert.Equal(t, command, unmarshaled)
}

// Test edge cases and special scenarios
func TestDisplay_EdgeCases(t *testing.T) {
	t.Run("empty display", func(t *testing.T) {
		display := Display{}

		jsonData, err := json.Marshal(display)
		require.NoError(t, err)

		var unmarshaled Display
		err = json.Unmarshal(jsonData, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, display, unmarshaled)
	})

	t.Run("display with nil slices", func(t *testing.T) {
		display := Display{
			DisplayID: 123,
			Tags:      nil,
		}

		jsonData, err := json.Marshal(display)
		require.NoError(t, err)

		var unmarshaled Display
		err = json.Unmarshal(jsonData, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, display.DisplayID, unmarshaled.DisplayID)
		assert.Nil(t, unmarshaled.Tags)
	})

	t.Run("display with zero XiboTime", func(t *testing.T) {
		display := Display{
			DisplayID:     123,
			AuditingUntil: XiboTime{},
			LastAccessed:  XiboTime{},
		}

		jsonData, err := json.Marshal(display)
		require.NoError(t, err)

		var unmarshaled Display
		err = json.Unmarshal(jsonData, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, display.DisplayID, unmarshaled.DisplayID)
		assert.True(t, unmarshaled.AuditingUntil.IsZero())
		assert.True(t, unmarshaled.LastAccessed.IsZero())
	})
}

// Test JSON tag compliance
func TestJSONTags(t *testing.T) {
	t.Run("Display JSON tags", func(t *testing.T) {
		display := Display{
			DisplayID:   123,
			Display:     "Test Display",
			Description: "Test Description",
		}

		jsonData, err := json.Marshal(display)
		require.NoError(t, err)

		// Verify JSON contains expected field names
		jsonStr := string(jsonData)
		assert.Contains(t, jsonStr, `"displayId":123`)
		assert.Contains(t, jsonStr, `"display":"Test Display"`)
		assert.Contains(t, jsonStr, `"description":"Test Description"`)
	})

	t.Run("DisplayCreateRequest JSON tags", func(t *testing.T) {
		request := DisplayCreateRequest{
			Display:       "New Display",
			DisplayTypeID: 1,
			VenueID:       123,
		}

		jsonData, err := json.Marshal(request)
		require.NoError(t, err)

		// Verify JSON contains expected field names
		jsonStr := string(jsonData)
		assert.Contains(t, jsonStr, `"display":"New Display"`)
		assert.Contains(t, jsonStr, `"displayTypeId":1`)
		assert.Contains(t, jsonStr, `"venueId":123`)
	})
}

// Benchmark tests
func BenchmarkXiboTime_UnmarshalJSON(b *testing.B) {
	data := []byte(`"2025-11-10 13:03:58"`)
	var xt XiboTime

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = xt.UnmarshalJSON(data)
	}
}

func BenchmarkXiboTime_MarshalJSON(b *testing.B) {
	xt := XiboTime{Time: time.Date(2025, 11, 10, 13, 3, 58, 0, time.UTC)}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = xt.MarshalJSON()
	}
}

func BenchmarkDisplay_JSONMarshal(b *testing.B) {
	display := Display{
		DisplayID:   123,
		Display:     "Test Display",
		Description: "Test Description",
		License:     "test-license",
		Licensed:    1,
		Tags: []TagLink{
			{Tag: "tag1", TagID: 1, Value: "value1"},
		},
		AuditingUntil: XiboTime{Time: time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(display)
	}
}

func BenchmarkDisplay_JSONUnmarshal(b *testing.B) {
	jsonData := []byte(`{
		"displayId": 123,
		"display": "Test Display",
		"description": "Test Description",
		"license": "test-license",
		"licensed": 1,
		"tags": [{"tag": "tag1", "tagId": 1, "value": "value1"}],
		"auditingUntil": "2025-12-31 23:59:59"
	}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var display Display
		_ = json.Unmarshal(jsonData, &display)
	}
}
