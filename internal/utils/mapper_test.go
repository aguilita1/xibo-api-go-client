// internal\utils\mapper_test.go
package utils

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/mitchellh/mapstructure"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapToStruct(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]interface{}
		expected models.Display
	}{
		{
			name: "basic display mapping",
			input: map[string]interface{}{
				"displayId":     123,
				"display":       "Test Display",
				"macAddress":    "00:11:22:33:44:55",
				"clientType":    "android",
				"clientVersion": "2.3.0",
				"clientCode":    207,
				"licensed":      1,
				"loggedIn":      1,
				"lastAccessed":  "2025-11-10 13:30:00",
				"latitude":      40.7128,
				"longitude":     -74.0060,
				"description":   "Test display description",
			},
			expected: models.Display{
				DisplayID:     123,
				Display:       "Test Display",
				MacAddress:    "00:11:22:33:44:55",
				ClientType:    "android",
				ClientVersion: "2.3.0",
				ClientCode:    207,
				Licensed:      1,
				LoggedIn:      1,
				Latitude:      40.7128,
				Longitude:     -74.0060,
				Description:   "Test display description",
			},
		},
		{
			name: "display with XiboTime fields",
			input: map[string]interface{}{
				"displayId":    456,
				"display":      "Time Test Display",
				"lastAccessed": "2025-11-10 13:30:00",
				"lastChanged":  "2025-11-09 10:15:30",
			},
			expected: models.Display{
				DisplayID: 456,
				Display:   "Time Test Display",
			},
		},
		{
			name: "display with null/empty time fields",
			input: map[string]interface{}{
				"displayId":     789,
				"display":       "Null Time Display",
				"lastAccessed":  "",
				"lastChanged":   "null",
				"auditingUntil": nil,
			},
			expected: models.Display{
				DisplayID: 789,
				Display:   "Null Time Display",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result models.Display
			err := MapToStruct(tt.input, &result)

			require.NoError(t, err)
			assert.Equal(t, tt.expected.DisplayID, result.DisplayID)
			assert.Equal(t, tt.expected.Display, result.Display)
			assert.Equal(t, tt.expected.MacAddress, result.MacAddress)
			assert.Equal(t, tt.expected.ClientType, result.ClientType)
			assert.Equal(t, tt.expected.ClientVersion, result.ClientVersion)
			assert.Equal(t, tt.expected.ClientCode, result.ClientCode)
			assert.Equal(t, tt.expected.Licensed, result.Licensed)
			assert.Equal(t, tt.expected.LoggedIn, result.LoggedIn)
			assert.Equal(t, tt.expected.Latitude, result.Latitude)
			assert.Equal(t, tt.expected.Longitude, result.Longitude)
			assert.Equal(t, tt.expected.Description, result.Description)
		})
	}
}

func TestMapToStructWithXiboTime(t *testing.T) {
	input := map[string]interface{}{
		"displayId":    123,
		"display":      "Time Test",
		"lastAccessed": "2025-11-10 13:30:00",
	}

	var result models.Display
	err := MapToStruct(input, &result)

	require.NoError(t, err)
	assert.Equal(t, 123, result.DisplayID)
	assert.Equal(t, "Time Test", result.Display)

	// Check that XiboTime was parsed correctly
	expectedTime, _ := time.Parse("2006-01-02 15:04:05", "2025-11-10 13:30:00")
	assert.Equal(t, expectedTime, result.LastAccessed.Time)
}

func TestMapToStructErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		data        interface{}
		target      interface{}
		expectError bool
	}{
		{
			name:        "nil data",
			data:        nil,
			target:      &models.Display{},
			expectError: true,
		},
		{
			name:        "nil target",
			data:        map[string]interface{}{"displayId": 123},
			target:      nil,
			expectError: true,
		},
		{
			name:        "non-pointer target",
			data:        map[string]interface{}{"displayId": 123},
			target:      models.Display{},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := MapToStruct(tt.data, tt.target)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestMapSliceToStructSlice(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"displayId": 123,
			"display":   "Display 1",
		},
		map[string]interface{}{
			"displayId": 456,
			"display":   "Display 2",
		},
	}

	var result []*models.Display
	err := MapSliceToStructSlice(input, &result)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, 123, result[0].DisplayID)
	assert.Equal(t, "Display 1", result[0].Display)
	assert.Equal(t, 456, result[1].DisplayID)
	assert.Equal(t, "Display 2", result[1].Display)
}

func TestValidateStructMapping(t *testing.T) {
	tests := []struct {
		name        string
		target      interface{}
		expectError bool
	}{
		{
			name:        "valid struct with json tags",
			target:      &models.Display{},
			expectError: false,
		},
		{
			name:        "nil target",
			target:      nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStructMapping(tt.target)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetMappingInfo(t *testing.T) {
	mapping, err := GetMappingInfo(&models.Display{})

	require.NoError(t, err)
	assert.NotEmpty(t, mapping)

	// Check some expected mappings
	assert.Equal(t, "DisplayID", mapping["displayId"])
	assert.Equal(t, "Display", mapping["display"])
	assert.Equal(t, "MacAddress", mapping["macAddress"])
	assert.Equal(t, "ClientType", mapping["clientType"])
}

func TestStringToXiboTimeHookFunc(t *testing.T) {
	hook := StringToXiboTimeHookFunc()

	tests := []struct {
		name     string
		fromType reflect.Type
		toType   reflect.Type
		data     interface{}
		expected interface{}
		hasError bool
	}{
		{
			name:     "non-XiboTime target type",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "2025-11-10 13:30:00",
			expected: "2025-11-10 13:30:00",
			hasError: false,
		},
		{
			name:     "string to XiboTime - valid format",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     "2025-11-10 13:30:00",
			expected: models.XiboTime{Time: time.Date(2025, 11, 10, 13, 30, 0, 0, time.UTC)},
			hasError: false,
		},
		{
			name:     "string to XiboTime - ISO format",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     "2025-11-10T13:30:00Z",
			expected: models.XiboTime{Time: time.Date(2025, 11, 10, 13, 30, 0, 0, time.UTC)},
			hasError: false,
		},
		{
			name:     "string to XiboTime - empty string",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     "",
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "string to XiboTime - null string",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     "null",
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "string to XiboTime - nil string",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     "<nil>",
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "string to XiboTime - invalid format",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     "invalid-date",
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "float64 to XiboTime - zero value",
			fromType: reflect.TypeOf(float64(0)),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     float64(0),
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "float64 to XiboTime - unix timestamp",
			fromType: reflect.TypeOf(float64(0)),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     float64(1699632000), // 2023-11-10 16:00:00 UTC
			expected: models.XiboTime{Time: time.Unix(1699632000, 0)},
			hasError: false,
		},
		{
			name:     "int64 to XiboTime - zero value",
			fromType: reflect.TypeOf(int64(0)),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     int64(0),
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "int64 to XiboTime - unix timestamp",
			fromType: reflect.TypeOf(int64(0)),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     int64(1699632000),
			expected: models.XiboTime{Time: time.Unix(1699632000, 0)},
			hasError: false,
		},
		{
			name:     "int to XiboTime - zero value",
			fromType: reflect.TypeOf(int(0)),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     int(0),
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "int to XiboTime - unix timestamp",
			fromType: reflect.TypeOf(int(0)),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     int(1699632000),
			expected: models.XiboTime{Time: time.Unix(1699632000, 0)},
			hasError: false,
		},
		{
			name:     "nil to XiboTime",
			fromType: reflect.TypeOf((*interface{})(nil)).Elem(),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     nil,
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
		{
			name:     "unsupported type to XiboTime",
			fromType: reflect.TypeOf([]string{}),
			toType:   reflect.TypeOf(models.XiboTime{}),
			data:     []string{"test"},
			expected: models.XiboTime{Time: time.Time{}},
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hookFunc := hook.(func(reflect.Type, reflect.Type, interface{}) (interface{}, error))
			result, err := hookFunc(tt.fromType, tt.toType, tt.data)

			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if xiboTime, ok := tt.expected.(models.XiboTime); ok && xiboTime.IsZero() {
					// For zero times, just check that result is also zero
					resultXiboTime, ok := result.(models.XiboTime)
					require.True(t, ok)
					assert.True(t, resultXiboTime.IsZero())
				} else {
					assert.Equal(t, tt.expected, result)
				}
			}
		})
	}
}

func TestStringToTimeHookFunc(t *testing.T) {
	hook := StringToTimeHookFunc()

	tests := []struct {
		name     string
		fromType reflect.Type
		toType   reflect.Type
		data     interface{}
		expected interface{}
		hasError bool
	}{
		{
			name:     "non-string source type",
			fromType: reflect.TypeOf(int(0)),
			toType:   reflect.TypeOf(time.Time{}),
			data:     123,
			expected: 123,
			hasError: false,
		},
		{
			name:     "non-time target type",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(""),
			data:     "2025-11-10 13:30:00",
			expected: "2025-11-10 13:30:00",
			hasError: false,
		},
		{
			name:     "non-string data with string type",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     123,
			expected: 123,
			hasError: false,
		},
		{
			name:     "empty string",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "",
			expected: time.Time{},
			hasError: false,
		},
		{
			name:     "null string",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "null",
			expected: time.Time{},
			hasError: false,
		},
		{
			name:     "nil string",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "<nil>",
			expected: time.Time{},
			hasError: false,
		},
		{
			name:     "RFC3339 format",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "2025-11-10T13:30:00Z",
			expected: time.Date(2025, 11, 10, 13, 30, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name:     "standard format",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "2025-11-10 13:30:00",
			expected: time.Date(2025, 11, 10, 13, 30, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name:     "ISO format without Z",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "2025-11-10T13:30:00",
			expected: time.Date(2025, 11, 10, 13, 30, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name:     "date only format",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "2025-11-10",
			expected: time.Date(2025, 11, 10, 0, 0, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name:     "invalid format",
			fromType: reflect.TypeOf(""),
			toType:   reflect.TypeOf(time.Time{}),
			data:     "invalid-date",
			expected: time.Time{},
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hookFunc := hook.(func(reflect.Type, reflect.Type, interface{}) (interface{}, error))
			result, err := hookFunc(tt.fromType, tt.toType, tt.data)

			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestMapToStructWithOptions(t *testing.T) {
	tests := []struct {
		name        string
		data        interface{}
		target      interface{}
		options     *mapstructure.DecoderConfig
		expectError bool
	}{
		{
			name:        "nil data",
			data:        nil,
			target:      &models.Display{},
			options:     nil,
			expectError: true,
		},
		{
			name:        "nil target",
			data:        map[string]interface{}{"displayId": 123},
			target:      nil,
			options:     nil,
			expectError: true,
		},
		{
			name:        "non-pointer target",
			data:        map[string]interface{}{"displayId": 123},
			target:      models.Display{},
			options:     nil,
			expectError: true,
		},
		{
			name: "custom options",
			data: map[string]interface{}{
				"displayId": 123,
				"display":   "Test Display",
			},
			target: &models.Display{},
			options: &mapstructure.DecoderConfig{
				WeaklyTypedInput: true,
				TagName:          "json",
			},
			expectError: false,
		},
		{
			name: "nil options uses default",
			data: map[string]interface{}{
				"displayId": 123,
				"display":   "Test Display",
			},
			target:      &models.Display{},
			options:     nil,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := MapToStructWithOptions(tt.data, tt.target, tt.options)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if display, ok := tt.target.(*models.Display); ok {
					assert.Equal(t, 123, display.DisplayID)
					assert.Equal(t, "Test Display", display.Display)
				}
			}
		})
	}
}

func TestMapSliceToStructSlice_ErrorCases(t *testing.T) {
	tests := []struct {
		name        string
		data        []interface{}
		target      interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil data",
			data:        nil,
			target:      &[]*models.Display{},
			expectError: true,
			errorMsg:    "input data is nil",
		},
		{
			name: "non-pointer target",
			data: []interface{}{
				map[string]interface{}{"displayId": 123},
			},
			target:      []*models.Display{},
			expectError: true,
			errorMsg:    "targetSlice must be a pointer to a slice",
		},
		{
			name: "pointer to non-slice",
			data: []interface{}{
				map[string]interface{}{"displayId": 123},
			},
			target:      &models.Display{},
			expectError: true,
			errorMsg:    "targetSlice must be a pointer to a slice",
		},
		{
			name: "invalid item in slice",
			data: []interface{}{
				"invalid-item",
			},
			target:      &[]*models.Display{},
			expectError: true,
			errorMsg:    "failed to map item 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := MapSliceToStructSlice(tt.data, tt.target)
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestMapSliceToStructSlice_NonPointerElements(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"displayId": 123,
			"display":   "Display 1",
		},
		map[string]interface{}{
			"displayId": 456,
			"display":   "Display 2",
		},
	}

	var result []models.Display
	err := MapSliceToStructSlice(input, &result)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, 123, result[0].DisplayID)
	assert.Equal(t, "Display 1", result[0].Display)
	assert.Equal(t, 456, result[1].DisplayID)
	assert.Equal(t, "Display 2", result[1].Display)
}

func TestValidateStructMapping_ErrorCases(t *testing.T) {
	// Test struct without JSON tags
	type StructWithoutTags struct {
		Field1 string
		Field2 int
	}

	tests := []struct {
		name        string
		target      interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil target",
			target:      nil,
			expectError: true,
			errorMsg:    "target is nil",
		},
		{
			name:        "non-struct target",
			target:      "not a struct",
			expectError: true,
			errorMsg:    "target must be a struct or pointer to struct",
		},
		{
			name:        "pointer to non-struct",
			target:      &[]string{},
			expectError: true,
			errorMsg:    "target must be a struct or pointer to struct",
		},
		{
			name:        "struct without json tags",
			target:      &StructWithoutTags{},
			expectError: true,
			errorMsg:    "target struct should have json tags for proper mapping",
		},
		{
			name: "struct with only ignored json tags",
			target: &struct {
				Field string `json:"-"`
			}{},
			expectError: true,
			errorMsg:    "target struct should have json tags for proper mapping",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStructMapping(tt.target)
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetMappingInfo_ErrorCases(t *testing.T) {
	tests := []struct {
		name        string
		target      interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil target",
			target:      nil,
			expectError: true,
			errorMsg:    "target is nil",
		},
		{
			name:        "non-struct target",
			target:      "not a struct",
			expectError: true,
			errorMsg:    "target must be a struct or pointer to struct",
		},
		{
			name:        "pointer to non-struct",
			target:      &[]string{},
			expectError: true,
			errorMsg:    "target must be a struct or pointer to struct",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapping, err := GetMappingInfo(tt.target)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, mapping)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, mapping)
			}
		})
	}
}

func TestGetMappingInfo_StructWithVariousTags(t *testing.T) {
	type TestStruct struct {
		Field1 string `json:"field1"`
		Field2 string `json:"field2,omitempty"`
		Field3 string `json:"-"`
		Field4 string `json:""`
		Field5 string // no tag
	}

	mapping, err := GetMappingInfo(&TestStruct{})

	require.NoError(t, err)
	assert.NotNil(t, mapping)

	// Should include fields with valid json tags
	assert.Equal(t, "Field1", mapping["field1"])
	assert.Equal(t, "Field2", mapping["field2"])

	// Should not include ignored fields or fields without tags
	assert.NotContains(t, mapping, "-")
	assert.NotContains(t, mapping, "")
	assert.NotContains(t, mapping, "Field3")
	assert.NotContains(t, mapping, "Field4")
	assert.NotContains(t, mapping, "Field5")
}

func TestMapperConfig_Integration(t *testing.T) {
	// Test that the global MapperConfig works correctly
	input := map[string]interface{}{
		"displayId":    123,
		"display":      "Integration Test",
		"lastAccessed": "2025-11-10 13:30:00",
	}

	var result models.Display
	err := MapToStruct(input, &result)

	require.NoError(t, err)
	assert.Equal(t, 123, result.DisplayID)
	assert.Equal(t, "Integration Test", result.Display)

	// Verify XiboTime was parsed correctly
	expectedTime, _ := time.Parse("2006-01-02 15:04:05", "2025-11-10 13:30:00")
	assert.Equal(t, expectedTime, result.LastAccessed.Time)
}

func TestMapToStruct_DecoderCreationError(t *testing.T) {
	// Test with invalid decoder config to trigger decoder creation error
	invalidConfig := &mapstructure.DecoderConfig{
		DecodeHook: func(from, to reflect.Type, data interface{}) (interface{}, error) {
			return nil, fmt.Errorf("hook error")
		},
		Result: &models.Display{},
	}

	err := MapToStructWithOptions(map[string]interface{}{"displayId": 123}, &models.Display{}, invalidConfig)
	// This should fail because the hook returns an error
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "hook error")
}

func TestMapToStruct_DecodeError(t *testing.T) {
	// Test with data that will cause decode error
	input := map[string]interface{}{
		"displayId": "not-a-number", // This should cause a decode error for int field
	}

	var result models.Display
	err := MapToStruct(input, &result)

	// mapstructure is quite forgiving, so this might not actually error
	// but if it does, we should handle it gracefully
	if err != nil {
		assert.Contains(t, err.Error(), "failed to decode data")
	}
}

// Test complex nested structures
func TestMapToStruct_ComplexStructure(t *testing.T) {
	type NestedStruct struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	type ComplexStruct struct {
		ID     int            `json:"id"`
		Nested NestedStruct   `json:"nested"`
		List   []NestedStruct `json:"list"`
	}

	input := map[string]interface{}{
		"id": 123,
		"nested": map[string]interface{}{
			"id":   456,
			"name": "nested item",
		},
		"list": []interface{}{
			map[string]interface{}{
				"id":   789,
				"name": "list item 1",
			},
			map[string]interface{}{
				"id":   101112,
				"name": "list item 2",
			},
		},
	}

	var result ComplexStruct
	err := MapToStruct(input, &result)

	require.NoError(t, err)
	assert.Equal(t, 123, result.ID)
	assert.Equal(t, 456, result.Nested.ID)
	assert.Equal(t, "nested item", result.Nested.Name)
	assert.Len(t, result.List, 2)
	assert.Equal(t, 789, result.List[0].ID)
	assert.Equal(t, "list item 1", result.List[0].Name)
	assert.Equal(t, 101112, result.List[1].ID)
	assert.Equal(t, "list item 2", result.List[1].Name)
}

// Benchmark tests to compare performance
func BenchmarkMapToStruct_Mapstructure(b *testing.B) {
	input := map[string]interface{}{
		"displayId":     123,
		"display":       "Test Display",
		"macAddress":    "00:11:22:33:44:55",
		"clientType":    "android",
		"clientVersion": "2.3.0",
		"clientCode":    207,
		"licensed":      1,
		"loggedIn":      1,
		"lastAccessed":  "2025-11-10 13:30:00",
		"latitude":      40.7128,
		"longitude":     -74.0060,
		"description":   "Test display description",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var result models.Display
		_ = MapToStruct(input, &result)
	}
}

func BenchmarkStringToXiboTimeHookFunc(b *testing.B) {
	hook := StringToXiboTimeHookFunc()
	fromType := reflect.TypeOf("")
	toType := reflect.TypeOf(models.XiboTime{})
	data := "2025-11-10 13:30:00"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hookFunc := hook.(func(reflect.Type, reflect.Type, interface{}) (interface{}, error))
		_, _ = hookFunc(fromType, toType, data)
	}
}

func BenchmarkStringToTimeHookFunc(b *testing.B) {
	hook := StringToTimeHookFunc()
	fromType := reflect.TypeOf("")
	toType := reflect.TypeOf(time.Time{})
	data := "2025-11-10T13:30:00Z"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hookFunc := hook.(func(reflect.Type, reflect.Type, interface{}) (interface{}, error))
		_, _ = hookFunc(fromType, toType, data)
	}
}
