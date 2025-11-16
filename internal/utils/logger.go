// internal\utils\logger.go
package utils

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Logger provides structured logging functionality
type Logger struct {
	level  LogLevel
	output io.Writer
	logger *log.Logger
}

// NewLogger creates a new logger instance
func NewLogger(level string, output io.Writer) *Logger {
	if output == nil {
		output = os.Stdout
	}

	logLevel := parseLogLevel(level)
	logger := log.New(output, "", 0)

	return &Logger{
		level:  logLevel,
		output: output,
		logger: logger,
	}
}

// parseLogLevel converts string log level to LogLevel
func parseLogLevel(level string) LogLevel {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return DebugLevel
	case "INFO":
		return InfoLevel
	case "WARN", "WARNING":
		return WarnLevel
	case "ERROR":
		return ErrorLevel
	default:
		return InfoLevel
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...interface{}) {
	if l.level <= DebugLevel {
		l.log(DebugLevel, msg, args...)
	}
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...interface{}) {
	if l.level <= InfoLevel {
		l.log(InfoLevel, msg, args...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...interface{}) {
	if l.level <= WarnLevel {
		l.log(WarnLevel, msg, args...)
	}
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...interface{}) {
	if l.level <= ErrorLevel {
		l.log(ErrorLevel, msg, args...)
	}
}

// log formats and writes the log message
func (l *Logger) log(level LogLevel, msg string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	levelStr := level.String()

	var message string
	if len(args) > 0 {
		message = fmt.Sprintf(msg, args...)
	} else {
		message = msg
	}

	logLine := fmt.Sprintf("[%s] %s: %s", timestamp, levelStr, message)
	l.logger.Println(logLine)
}

// SetLevel sets the logging level
func (l *Logger) SetLevel(level string) {
	l.level = parseLogLevel(level)
}

// GetLevel returns the current logging level
func (l *Logger) GetLevel() LogLevel {
	return l.level
}

// IsDebugEnabled returns true if debug logging is enabled
func (l *Logger) IsDebugEnabled() bool {
	return l.level <= DebugLevel
}

// WithFields returns a new logger with additional fields (simplified implementation)
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	// For now, we'll just return the same logger
	// In a more sophisticated implementation, we'd create a new logger with context
	return l
}

// LogHTTPRequest logs an HTTP request
func (l *Logger) LogHTTPRequest(method, url string, headers map[string]string) {
	if l.IsDebugEnabled() {
		l.Debug("HTTP Request: %s %s", method, url)
		for key, value := range headers {
			l.Debug("  Header: %s: %s", key, value)
		}
	}
}

// LogHTTPResponse logs an HTTP response
func (l *Logger) LogHTTPResponse(statusCode int, contentLength int64, duration time.Duration) {
	if l.IsDebugEnabled() {
		l.Debug("HTTP Response: %d (Content-Length: %d, Duration: %v)", statusCode, contentLength, duration)
	}
}

// LogRetry logs a retry attempt
func (l *Logger) LogRetry(attempt int, maxAttempts int, err error, delay time.Duration) {
	l.Warn("Retry attempt %d/%d after error: %v (waiting %v)", attempt, maxAttempts, err, delay)
}

// LogMaxRetriesExceeded logs when max retries are exceeded
func (l *Logger) LogMaxRetriesExceeded(maxAttempts int, err error) {
	l.Error("Max retry attempts (%d) exceeded, final error: %v", maxAttempts, err)
}

// LogRateLimit logs rate limiting information
func (l *Logger) LogRateLimit(retryAfter int) {
	l.Warn("Rate limit exceeded, waiting %d seconds before retry", retryAfter)
}
