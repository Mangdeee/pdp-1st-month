package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestNew(t *testing.T) {
	// Execute
	logger := New()

	// Assert
	assert.NotNil(t, logger)
	assert.NotNil(t, logger.SugaredLogger)

	// Test that logger can be used without panicking
	assert.NotPanics(t, func() {
		logger.Info("Test log message")
		logger.Error("Test error message")
		logger.Debug("Test debug message")
		logger.Warn("Test warning message")
	})
}

func TestNewForTesting(t *testing.T) {
	// Execute
	logger := NewForTesting()

	// Assert
	assert.NotNil(t, logger)
	assert.NotNil(t, logger.SugaredLogger)

	// Test that logger can be used without panicking
	assert.NotPanics(t, func() {
		logger.Info("Test log message")
		logger.Error("Test error message")
		logger.Debug("Test debug message")
		logger.Warn("Test warning message")
	})
}

func TestLogger_StructuredLogging(t *testing.T) {
	logger := NewForTesting()

	// Test structured logging methods
	assert.NotPanics(t, func() {
		logger.Infow("Test structured log",
			"key1", "value1",
			"key2", "value2",
			"number", 42,
		)
	})

	assert.NotPanics(t, func() {
		logger.Errorw("Test structured error",
			"error", "test error",
			"code", 500,
		)
	})

	assert.NotPanics(t, func() {
		logger.Debugw("Test structured debug",
			"debug_info", "some debug data",
		)
	})

	assert.NotPanics(t, func() {
		logger.Warnw("Test structured warning",
			"warning_type", "deprecation",
		)
	})
}

func TestLogger_FormattedLogging(t *testing.T) {
	logger := NewForTesting()

	// Test formatted logging methods
	assert.NotPanics(t, func() {
		logger.Infof("Test formatted log: %s", "value")
	})

	assert.NotPanics(t, func() {
		logger.Errorf("Test formatted error: %d", 404)
	})

	assert.NotPanics(t, func() {
		logger.Debugf("Test formatted debug: %v", map[string]string{"key": "value"})
	})

	assert.NotPanics(t, func() {
		logger.Warnf("Test formatted warning: %s", "deprecated")
	})
}

func TestLogger_Levels(t *testing.T) {
	logger := NewForTesting()

	// Test all log levels
	assert.NotPanics(t, func() {
		logger.Debug("Debug message")
		logger.Info("Info message")
		logger.Warn("Warning message")
		logger.Error("Error message")
	})
}

func TestLogger_WithFields(t *testing.T) {
	logger := NewForTesting()

	// Test With method for adding fields
	assert.NotPanics(t, func() {
		loggerWithFields := logger.With("service", "test-service", "version", "1.0.0")
		loggerWithFields.Info("Message with fields")
	})
}

func TestLogger_WithError(t *testing.T) {
	logger := NewForTesting()

	// Test With method for adding error
	assert.NotPanics(t, func() {
		err := assert.AnError
		loggerWithError := logger.With("error", err)
		loggerWithError.Error("Message with error")
	})
}

func TestLogger_Sync(t *testing.T) {
	logger := NewForTesting()

	// Test Sync method (should not panic)
	assert.NotPanics(t, func() {
		logger.Sync()
	})
}

func TestLogger_ConcurrentUsage(t *testing.T) {
	logger := NewForTesting()

	// Test concurrent usage
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(i int) {
			defer func() { done <- true }()

			assert.NotPanics(t, func() {
				logger.Infow("Concurrent log message",
					"goroutine", i,
					"message", "test",
				)
			})
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestLogger_TypeAssertion(t *testing.T) {
	logger := NewForTesting()

	// Test that we can access the underlying zap.SugaredLogger
	assert.IsType(t, &zap.SugaredLogger{}, logger.SugaredLogger)
}

func TestLogger_NewVsNewForTesting(t *testing.T) {
	// Test that both methods return valid loggers
	prodLogger := New()
	testLogger := NewForTesting()

	assert.NotNil(t, prodLogger)
	assert.NotNil(t, testLogger)
	assert.NotNil(t, prodLogger.SugaredLogger)
	assert.NotNil(t, testLogger.SugaredLogger)

	// Both should be usable
	assert.NotPanics(t, func() {
		prodLogger.Info("Production logger test")
		testLogger.Info("Test logger test")
	})
}

func TestLogger_EdgeCases(t *testing.T) {
	logger := NewForTesting()

	// Test with nil values
	assert.NotPanics(t, func() {
		logger.Infow("Test with nil", "nil_value", nil)
	})

	// Test with empty strings
	assert.NotPanics(t, func() {
		logger.Infow("Test with empty", "empty_string", "")
	})

	// Test with special characters
	assert.NotPanics(t, func() {
		logger.Infow("Test with special chars", "special", "!@#$%^&*()")
	})

	// Test with very long strings
	longString := string(make([]byte, 1000))
	assert.NotPanics(t, func() {
		logger.Infow("Test with long string", "long", longString)
	})
}

func TestLogger_StructuredLoggingWithComplexTypes(t *testing.T) {
	logger := NewForTesting()

	// Test with maps
	assert.NotPanics(t, func() {
		logger.Infow("Test with map",
			"map", map[string]interface{}{
				"string": "value",
				"number": 42,
				"bool":   true,
			},
		)
	})

	// Test with slices
	assert.NotPanics(t, func() {
		logger.Infow("Test with slice",
			"slice", []string{"item1", "item2", "item3"},
		)
	})

	// Test with structs
	type TestStruct struct {
		Field1 string
		Field2 int
	}

	assert.NotPanics(t, func() {
		logger.Infow("Test with struct",
			"struct", TestStruct{Field1: "value", Field2: 42},
		)
	})
}
