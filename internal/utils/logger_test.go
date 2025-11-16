// internal\utils\logger_test.go
package utils

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogLevel_String(t *testing.T) {
	tests := []struct {
		name     string
		level    LogLevel
		expected string
	}{
		{
			name:     "debug level",
			level:    DebugLevel,
			expected: "DEBUG",
		},
		{
			name:     "info level",
			level:    InfoLevel,
			expected: "INFO",
		},
		{
			name:     "warn level",
			level:    WarnLevel,
			expected: "WARN",
		},
		{
			name:     "error level",
			level:    ErrorLevel,
			expected: "ERROR",
		},
		{
			name:     "unknown level",
			level:    LogLevel(999),
			expected: "UNKNOWN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.level.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected LogLevel
	}{
		{
			name:     "debug lowercase",
			input:    "debug",
			expected: DebugLevel,
		},
		{
			name:     "debug uppercase",
			input:    "DEBUG",
			expected: DebugLevel,
		},
		{
			name:     "info lowercase",
			input:    "info",
			expected: InfoLevel,
		},
		{
			name:     "info uppercase",
			input:    "INFO",
			expected: InfoLevel,
		},
		{
			name:     "warn lowercase",
			input:    "warn",
			expected: WarnLevel,
		},
		{
			name:     "warn uppercase",
			input:    "WARN",
			expected: WarnLevel,
		},
		{
			name:     "warning lowercase",
			input:    "warning",
			expected: WarnLevel,
		},
		{
			name:     "warning uppercase",
			input:    "WARNING",
			expected: WarnLevel,
		},
		{
			name:     "error lowercase",
			input:    "error",
			expected: ErrorLevel,
		},
		{
			name:     "error uppercase",
			input:    "ERROR",
			expected: ErrorLevel,
		},
		{
			name:     "unknown level defaults to info",
			input:    "unknown",
			expected: InfoLevel,
		},
		{
			name:     "empty string defaults to info",
			input:    "",
			expected: InfoLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseLogLevel(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name          string
		level         string
		output        *bytes.Buffer
		expectedLevel LogLevel
	}{
		{
			name:          "debug logger",
			level:         "debug",
			output:        &bytes.Buffer{},
			expectedLevel: DebugLevel,
		},
		{
			name:          "info logger",
			level:         "info",
			output:        &bytes.Buffer{},
			expectedLevel: InfoLevel,
		},
		{
			name:          "warn logger",
			level:         "warn",
			output:        &bytes.Buffer{},
			expectedLevel: WarnLevel,
		},
		{
			name:          "error logger",
			level:         "error",
			output:        &bytes.Buffer{},
			expectedLevel: ErrorLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := NewLogger(tt.level, tt.output)

			require.NotNil(t, logger)
			assert.Equal(t, tt.expectedLevel, logger.level)
			assert.Equal(t, tt.output, logger.output)
			assert.NotNil(t, logger.logger)
		})
	}
}

func TestNewLogger_NilOutput(t *testing.T) {
	logger := NewLogger("info", nil)

	require.NotNil(t, logger)
	assert.Equal(t, InfoLevel, logger.level)
	// When output is nil, it should default to os.Stdout
	assert.NotNil(t, logger.output)
	assert.NotNil(t, logger.logger)
}

// testLoggerMethod is a helper function to test logger methods with different log levels
func testLoggerMethod(t *testing.T, methodName string, logMethod func(*Logger, string), expectedPrefix string, shouldLogAtLevels []LogLevel) {
	allLevels := []LogLevel{DebugLevel, InfoLevel, WarnLevel, ErrorLevel}

	for _, loggerLevel := range allLevels {
		shouldLog := false
		for _, allowedLevel := range shouldLogAtLevels {
			if loggerLevel == allowedLevel {
				shouldLog = true
				break
			}
		}

		testName := fmt.Sprintf("%s level should %slog %s",
			loggerLevel.String(),
			map[bool]string{true: "", false: "not "}[shouldLog],
			strings.ToLower(methodName))

		t.Run(testName, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			logger := &Logger{
				level:  loggerLevel,
				output: buffer,
				logger: NewLogger("debug", buffer).logger,
			}

			logMethod(logger, fmt.Sprintf("test %s message", strings.ToLower(methodName)))

			if shouldLog {
				assert.Contains(t, buffer.String(), fmt.Sprintf("%s: test %s message", expectedPrefix, strings.ToLower(methodName)))
			} else {
				assert.Empty(t, buffer.String())
			}
		})
	}
}

func TestLogger_Debug(t *testing.T) {
	testLoggerMethod(t, "Debug",
		func(l *Logger, msg string) { l.Debug("%s", msg) },
		"DEBUG",
		[]LogLevel{DebugLevel})
}

func TestLogger_Info(t *testing.T) {
	testLoggerMethod(t, "Info",
		func(l *Logger, msg string) { l.Info("%s", msg) },
		"INFO",
		[]LogLevel{DebugLevel, InfoLevel})
}

func TestLogger_Warn(t *testing.T) {
	testLoggerMethod(t, "Warn",
		func(l *Logger, msg string) { l.Warn("%s", msg) },
		"WARN",
		[]LogLevel{DebugLevel, InfoLevel, WarnLevel})
}

func TestLogger_Error(t *testing.T) {
	testLoggerMethod(t, "Error",
		func(l *Logger, msg string) { l.Error("%s", msg) },
		"ERROR",
		[]LogLevel{DebugLevel, InfoLevel, WarnLevel, ErrorLevel})
}

func TestLogger_LogWithFormatting(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("debug", buffer)

	logger.Info("test message with %s and %d", "string", 42)

	output := buffer.String()
	assert.Contains(t, output, "INFO: test message with string and 42")
}

func TestLogger_LogWithoutFormatting(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("debug", buffer)

	logger.Info("simple message")

	output := buffer.String()
	assert.Contains(t, output, "INFO: simple message")
}

func TestLogger_LogFormat(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("debug", buffer)

	logger.Info("test message")

	output := buffer.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")
	require.Len(t, lines, 1)

	// Check that the log line contains timestamp, level, and message
	logLine := lines[0]
	assert.Contains(t, logLine, "INFO: test message")

	// Check timestamp format (should be in format [YYYY-MM-DD HH:MM:SS])
	assert.True(t, strings.HasPrefix(logLine, "["))
	timestampEnd := strings.Index(logLine, "]")
	assert.True(t, timestampEnd > 0)

	timestamp := logLine[1:timestampEnd]
	_, err := time.Parse("2006-01-02 15:04:05", timestamp)
	assert.NoError(t, err, "timestamp should be in correct format")
}

func TestLogger_SetLevel(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("info", buffer)

	assert.Equal(t, InfoLevel, logger.GetLevel())

	logger.SetLevel("debug")
	assert.Equal(t, DebugLevel, logger.GetLevel())

	logger.SetLevel("error")
	assert.Equal(t, ErrorLevel, logger.GetLevel())
}

func TestLogger_GetLevel(t *testing.T) {
	tests := []struct {
		name          string
		initialLevel  string
		expectedLevel LogLevel
	}{
		{
			name:          "debug level",
			initialLevel:  "debug",
			expectedLevel: DebugLevel,
		},
		{
			name:          "info level",
			initialLevel:  "info",
			expectedLevel: InfoLevel,
		},
		{
			name:          "warn level",
			initialLevel:  "warn",
			expectedLevel: WarnLevel,
		},
		{
			name:          "error level",
			initialLevel:  "error",
			expectedLevel: ErrorLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			logger := NewLogger(tt.initialLevel, buffer)

			assert.Equal(t, tt.expectedLevel, logger.GetLevel())
		})
	}
}

func TestLogger_IsDebugEnabled(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		expected bool
	}{
		{
			name:     "debug level enables debug",
			level:    "debug",
			expected: true,
		},
		{
			name:     "info level disables debug",
			level:    "info",
			expected: false,
		},
		{
			name:     "warn level disables debug",
			level:    "warn",
			expected: false,
		},
		{
			name:     "error level disables debug",
			level:    "error",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			logger := NewLogger(tt.level, buffer)

			assert.Equal(t, tt.expected, logger.IsDebugEnabled())
		})
	}
}

func TestLogger_WithFields(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("debug", buffer)

	fields := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
	}

	newLogger := logger.WithFields(fields)

	// For now, WithFields just returns the same logger
	assert.Equal(t, logger, newLogger)
}

func TestLogger_LogHTTPRequest(t *testing.T) {
	tests := []struct {
		name      string
		level     string
		shouldLog bool
	}{
		{
			name:      "debug level should log HTTP request",
			level:     "debug",
			shouldLog: true,
		},
		{
			name:      "info level should not log HTTP request",
			level:     "info",
			shouldLog: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			logger := NewLogger(tt.level, buffer)

			headers := map[string]string{
				"Content-Type":  "application/json",
				"Authorization": "Bearer token123",
			}

			logger.LogHTTPRequest("GET", "https://api.example.com/test", headers)

			output := buffer.String()
			if tt.shouldLog {
				assert.Contains(t, output, "HTTP Request: GET https://api.example.com/test")
				assert.Contains(t, output, "Header: Content-Type: application/json")
				assert.Contains(t, output, "Header: Authorization: Bearer token123")
			} else {
				assert.Empty(t, output)
			}
		})
	}
}

func TestLogger_LogHTTPResponse(t *testing.T) {
	tests := []struct {
		name      string
		level     string
		shouldLog bool
	}{
		{
			name:      "debug level should log HTTP response",
			level:     "debug",
			shouldLog: true,
		},
		{
			name:      "info level should not log HTTP response",
			level:     "info",
			shouldLog: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			logger := NewLogger(tt.level, buffer)

			duration := 250 * time.Millisecond
			logger.LogHTTPResponse(200, 1024, duration)

			output := buffer.String()
			if tt.shouldLog {
				assert.Contains(t, output, "HTTP Response: 200 (Content-Length: 1024, Duration: 250ms)")
			} else {
				assert.Empty(t, output)
			}
		})
	}
}

func TestLogger_LogRetry(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("warn", buffer)

	err := errors.New("connection timeout")
	delay := 2 * time.Second

	logger.LogRetry(2, 5, err, delay)

	output := buffer.String()
	assert.Contains(t, output, "WARN: Retry attempt 2/5 after error: connection timeout (waiting 2s)")
}

func TestLogger_LogMaxRetriesExceeded(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("error", buffer)

	err := errors.New("final connection error")

	logger.LogMaxRetriesExceeded(5, err)

	output := buffer.String()
	assert.Contains(t, output, "ERROR: Max retry attempts (5) exceeded, final error: final connection error")
}

func TestLogger_LogRateLimit(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("warn", buffer)

	logger.LogRateLimit(60)

	output := buffer.String()
	assert.Contains(t, output, "WARN: Rate limit exceeded, waiting 60 seconds before retry")
}

func TestLogger_ConcurrentLogging(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("debug", buffer)

	// Test concurrent logging to ensure thread safety
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			logger.Info("concurrent message %d", id)
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	output := buffer.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")

	// Should have 10 log lines
	assert.Len(t, lines, 10)

	// Each line should contain "concurrent message"
	for _, line := range lines {
		assert.Contains(t, line, "INFO: concurrent message")
	}
}

// Benchmark tests
func BenchmarkLogger_Info(b *testing.B) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("info", buffer)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("benchmark message %d", i)
	}
}

func BenchmarkLogger_Debug_Disabled(b *testing.B) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("info", buffer) // Debug disabled

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Debug("benchmark debug message %d", i)
	}
}

func BenchmarkLogger_Debug_Enabled(b *testing.B) {
	buffer := &bytes.Buffer{}
	logger := NewLogger("debug", buffer) // Debug enabled

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Debug("benchmark debug message %d", i)
	}
}

func BenchmarkParseLogLevel(b *testing.B) {
	levels := []string{"debug", "info", "warn", "error", "unknown"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parseLogLevel(levels[i%len(levels)])
	}
}
