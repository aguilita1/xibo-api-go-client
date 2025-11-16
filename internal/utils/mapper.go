// internal\utils\mapper.go
package utils

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/mitchellh/mapstructure"
)

// MapperConfig holds the configuration for the mapstructure decoder
var MapperConfig = &mapstructure.DecoderConfig{
	WeaklyTypedInput: true,
	Result:           nil, // Will be set per call
	DecodeHook: mapstructure.ComposeDecodeHookFunc(
		StringToXiboTimeHookFunc(),
		StringToTimeHookFunc(),
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
	),
	TagName: "json",
}

// StringToXiboTimeHookFunc returns a DecodeHookFunc that converts
// strings and numbers to models.XiboTime
func StringToXiboTimeHookFunc() mapstructure.DecodeHookFunc {
	return func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
		if t != reflect.TypeOf(models.XiboTime{}) {
			return data, nil
		}

		// Handle different input types
		switch v := data.(type) {
		case string:
			// Handle null/empty values
			if v == "" || v == "null" || v == "<nil>" {
				return models.XiboTime{Time: time.Time{}}, nil
			}

			// Try parsing the Xibo datetime format: "2025-11-10 13:03:58"
			if t, err := time.Parse("2006-01-02 15:04:05", v); err == nil {
				return models.XiboTime{Time: t}, nil
			}

			// Try parsing ISO format as fallback
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				return models.XiboTime{Time: t}, nil
			}

			// If all parsing fails, set to zero time
			return models.XiboTime{Time: time.Time{}}, nil

		case float64:
			// Handle numeric values (often 0 for null timestamps)
			if v == 0 {
				return models.XiboTime{Time: time.Time{}}, nil
			}
			// Try to interpret as Unix timestamp
			return models.XiboTime{Time: time.Unix(int64(v), 0)}, nil

		case int64:
			// Handle Unix timestamps
			if v == 0 {
				return models.XiboTime{Time: time.Time{}}, nil
			}
			return models.XiboTime{Time: time.Unix(v, 0)}, nil

		case int:
			// Handle Unix timestamps
			if v == 0 {
				return models.XiboTime{Time: time.Time{}}, nil
			}
			return models.XiboTime{Time: time.Unix(int64(v), 0)}, nil

		case nil:
			// Handle nil values
			return models.XiboTime{Time: time.Time{}}, nil

		default:
			// For any other type, return zero time
			return models.XiboTime{Time: time.Time{}}, nil
		}
	}
}

// StringToTimeHookFunc returns a DecodeHookFunc that converts
// strings to time.Time (for non-XiboTime fields)
func StringToTimeHookFunc() mapstructure.DecodeHookFunc {
	return func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
		if f.Kind() != reflect.String {
			return data, nil
		}

		if t != reflect.TypeOf(time.Time{}) {
			return data, nil
		}

		str, ok := data.(string)
		if !ok {
			return data, nil
		}

		// Handle null/empty values
		if str == "" || str == "null" || str == "<nil>" {
			return time.Time{}, nil
		}

		// Try parsing common time formats
		formats := []string{
			time.RFC3339,
			"2006-01-02 15:04:05",
			"2006-01-02T15:04:05",
			"2006-01-02",
		}

		for _, format := range formats {
			if t, err := time.Parse(format, str); err == nil {
				return t, nil
			}
		}

		// If all parsing fails, return zero time
		return time.Time{}, nil
	}
}

// MapToStruct converts a map[string]interface{} or interface{} to a target struct
// using mapstructure with custom decoders for better performance and type safety
func MapToStruct(data interface{}, target interface{}) error {
	if data == nil {
		return fmt.Errorf("input data is nil")
	}

	if target == nil {
		return fmt.Errorf("target is nil")
	}

	// Ensure target is a pointer
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr {
		return fmt.Errorf("target must be a pointer")
	}

	// Create a copy of the config and set the result
	config := *MapperConfig
	config.Result = target

	// Create decoder
	decoder, err := mapstructure.NewDecoder(&config)
	if err != nil {
		return fmt.Errorf("failed to create decoder: %w", err)
	}

	// Decode the data
	if err := decoder.Decode(data); err != nil {
		return fmt.Errorf("failed to decode data: %w", err)
	}

	return nil
}

// MapToStructWithOptions converts data to target struct with custom options
func MapToStructWithOptions(data interface{}, target interface{}, options *mapstructure.DecoderConfig) error {
	if data == nil {
		return fmt.Errorf("input data is nil")
	}

	if target == nil {
		return fmt.Errorf("target is nil")
	}

	// Ensure target is a pointer
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr {
		return fmt.Errorf("target must be a pointer")
	}

	// Use provided options or default
	config := options
	if config == nil {
		config = MapperConfig
	}

	// Set the result
	config.Result = target

	// Create decoder
	decoder, err := mapstructure.NewDecoder(config)
	if err != nil {
		return fmt.Errorf("failed to create decoder: %w", err)
	}

	// Decode the data
	if err := decoder.Decode(data); err != nil {
		return fmt.Errorf("failed to decode data: %w", err)
	}

	return nil
}

// MapSliceToStructSlice converts a slice of maps to a slice of structs
func MapSliceToStructSlice(data []interface{}, targetSlice interface{}) error {
	if data == nil {
		return fmt.Errorf("input data is nil")
	}

	targetValue := reflect.ValueOf(targetSlice)
	if targetValue.Kind() != reflect.Ptr || targetValue.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("targetSlice must be a pointer to a slice")
	}

	sliceValue := targetValue.Elem()
	sliceType := sliceValue.Type()
	elementType := sliceType.Elem()

	// Clear the slice
	sliceValue.Set(reflect.MakeSlice(sliceType, 0, len(data)))

	for i, item := range data {
		// Create new element
		var newElement reflect.Value
		if elementType.Kind() == reflect.Ptr {
			newElement = reflect.New(elementType.Elem())
		} else {
			newElement = reflect.New(elementType)
		}

		// Map the data to the new element
		if err := MapToStruct(item, newElement.Interface()); err != nil {
			return fmt.Errorf("failed to map item %d: %w", i, err)
		}

		// Append to slice
		if elementType.Kind() == reflect.Ptr {
			sliceValue.Set(reflect.Append(sliceValue, newElement))
		} else {
			sliceValue.Set(reflect.Append(sliceValue, newElement.Elem()))
		}
	}

	return nil
}

// ValidateStructMapping validates that a struct can be properly mapped
func ValidateStructMapping(target interface{}) error {
	if target == nil {
		return fmt.Errorf("target is nil")
	}

	targetType := reflect.TypeOf(target)
	if targetType.Kind() == reflect.Ptr {
		targetType = targetType.Elem()
	}

	if targetType.Kind() != reflect.Struct {
		return fmt.Errorf("target must be a struct or pointer to struct")
	}

	// Check for json tags
	hasJSONTags := false
	for i := 0; i < targetType.NumField(); i++ {
		field := targetType.Field(i)
		if tag := field.Tag.Get("json"); tag != "" && tag != "-" {
			hasJSONTags = true
			break
		}
	}

	if !hasJSONTags {
		return fmt.Errorf("target struct should have json tags for proper mapping")
	}

	return nil
}

// GetMappingInfo returns information about how a struct would be mapped
func GetMappingInfo(target interface{}) (map[string]string, error) {
	if target == nil {
		return nil, fmt.Errorf("target is nil")
	}

	targetType := reflect.TypeOf(target)
	if targetType.Kind() == reflect.Ptr {
		targetType = targetType.Elem()
	}

	if targetType.Kind() != reflect.Struct {
		return nil, fmt.Errorf("target must be a struct or pointer to struct")
	}

	mapping := make(map[string]string)

	for i := 0; i < targetType.NumField(); i++ {
		field := targetType.Field(i)
		jsonTag := field.Tag.Get("json")

		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		// Parse json tag (remove omitempty, etc.)
		tagParts := strings.Split(jsonTag, ",")
		fieldName := tagParts[0]

		mapping[fieldName] = field.Name
	}

	return mapping, nil
}
