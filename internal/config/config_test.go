package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name           string
		envVars        map[string]string
		expectedConfig *Config
	}{
		{
			name:    "default configuration",
			envVars: map[string]string{},
			expectedConfig: &Config{
				Environment: "development",
				Port:        "8080",
				DatabaseURL: "postgres://user:password@localhost/taskdb?sslmode=disable",
				Jaeger: JaegerConfig{
					Enabled:     true,
					ServiceName: "task-manager",
					Endpoint:    "http://localhost:14268/api/traces",
				},
			},
		},
		{
			name: "custom configuration",
			envVars: map[string]string{
				"ENVIRONMENT":         "production",
				"PORT":                "9090",
				"DATABASE_URL":        "postgres://prod:secret@prod-host:5432/proddb?sslmode=require",
				"JAEGER_ENABLED":      "false",
				"JAEGER_SERVICE_NAME": "task-manager-prod",
				"JAEGER_ENDPOINT":     "http://jaeger-prod:14268/api/traces",
			},
			expectedConfig: &Config{
				Environment: "production",
				Port:        "9090",
				DatabaseURL: "postgres://prod:secret@prod-host:5432/proddb?sslmode=require",
				Jaeger: JaegerConfig{
					Enabled:     false,
					ServiceName: "task-manager-prod",
					Endpoint:    "http://jaeger-prod:14268/api/traces",
				},
			},
		},
		{
			name: "partial custom configuration",
			envVars: map[string]string{
				"ENVIRONMENT": "staging",
				"PORT":        "3000",
			},
			expectedConfig: &Config{
				Environment: "staging",
				Port:        "3000",
				DatabaseURL: "postgres://user:password@localhost/taskdb?sslmode=disable",
				Jaeger: JaegerConfig{
					Enabled:     true,
					ServiceName: "task-manager",
					Endpoint:    "http://localhost:14268/api/traces",
				},
			},
		},
		{
			name: "boolean values",
			envVars: map[string]string{
				"JAEGER_ENABLED": "true",
			},
			expectedConfig: &Config{
				Environment: "development",
				Port:        "8080",
				DatabaseURL: "postgres://user:password@localhost/taskdb?sslmode=disable",
				Jaeger: JaegerConfig{
					Enabled:     true,
					ServiceName: "task-manager",
					Endpoint:    "http://localhost:14268/api/traces",
				},
			},
		},
		{
			name: "invalid boolean values",
			envVars: map[string]string{
				"JAEGER_ENABLED": "invalid",
			},
			expectedConfig: &Config{
				Environment: "development",
				Port:        "8080",
				DatabaseURL: "postgres://user:password@localhost/taskdb?sslmode=disable",
				Jaeger: JaegerConfig{
					Enabled:     true, // Should fallback to default
					ServiceName: "task-manager",
					Endpoint:    "http://localhost:14268/api/traces",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original environment variables
			originalEnv := make(map[string]string)
			for key, value := range tt.envVars {
				if originalValue, exists := os.LookupEnv(key); exists {
					originalEnv[key] = originalValue
				}
				os.Setenv(key, value)
			}

			// Clean up environment variables after test
			defer func() {
				// Remove test environment variables
				for key := range tt.envVars {
					os.Unsetenv(key)
				}
				// Restore original environment variables
				for key, value := range originalEnv {
					os.Setenv(key, value)
				}
			}()

			// Execute
			config, err := Load()

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, config)
			assert.Equal(t, tt.expectedConfig.Environment, config.Environment)
			assert.Equal(t, tt.expectedConfig.Port, config.Port)
			assert.Equal(t, tt.expectedConfig.DatabaseURL, config.DatabaseURL)
			assert.Equal(t, tt.expectedConfig.Jaeger.Enabled, config.Jaeger.Enabled)
			assert.Equal(t, tt.expectedConfig.Jaeger.ServiceName, config.Jaeger.ServiceName)
			assert.Equal(t, tt.expectedConfig.Jaeger.Endpoint, config.Jaeger.Endpoint)
		})
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "environment variable exists",
			key:          "TEST_VAR",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "environment variable does not exist",
			key:          "NON_EXISTENT_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
		{
			name:         "environment variable is empty",
			key:          "EMPTY_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original environment variable
			originalValue, originalExists := os.LookupEnv(tt.key)

			// Clean up after test
			defer func() {
				if originalExists {
					os.Setenv(tt.key, originalValue)
				} else {
					os.Unsetenv(tt.key)
				}
			}()

			// Set test environment variable
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}

			// Execute
			result := getEnv(tt.key, tt.defaultValue)

			// Assert
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue bool
		envValue     string
		expected     bool
	}{
		{
			name:         "valid true value",
			key:          "BOOL_VAR",
			defaultValue: false,
			envValue:     "true",
			expected:     true,
		},
		{
			name:         "valid false value",
			key:          "BOOL_VAR",
			defaultValue: true,
			envValue:     "false",
			expected:     false,
		},
		{
			name:         "valid 1 value",
			key:          "BOOL_VAR",
			defaultValue: false,
			envValue:     "1",
			expected:     true,
		},
		{
			name:         "valid 0 value",
			key:          "BOOL_VAR",
			defaultValue: true,
			envValue:     "0",
			expected:     false,
		},
		{
			name:         "invalid value",
			key:          "BOOL_VAR",
			defaultValue: true,
			envValue:     "invalid",
			expected:     true, // Should return default
		},
		{
			name:         "empty value",
			key:          "BOOL_VAR",
			defaultValue: false,
			envValue:     "",
			expected:     false, // Should return default
		},
		{
			name:         "environment variable does not exist",
			key:          "NON_EXISTENT_BOOL_VAR",
			defaultValue: true,
			envValue:     "",
			expected:     true, // Should return default
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original environment variable
			originalValue, originalExists := os.LookupEnv(tt.key)

			// Clean up after test
			defer func() {
				if originalExists {
					os.Setenv(tt.key, originalValue)
				} else {
					os.Unsetenv(tt.key)
				}
			}()

			// Set test environment variable
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}

			// Execute
			result := getEnvBool(tt.key, tt.defaultValue)

			// Assert
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConfig_Structure(t *testing.T) {
	// Test that Config struct has all expected fields
	config := &Config{
		Environment: "test",
		Port:        "8080",
		DatabaseURL: "test://url",
		Jaeger: JaegerConfig{
			Enabled:     true,
			ServiceName: "test-service",
			Endpoint:    "http://test:14268/api/traces",
		},
	}

	// Verify Config fields
	assert.Equal(t, "test", config.Environment)
	assert.Equal(t, "8080", config.Port)
	assert.Equal(t, "test://url", config.DatabaseURL)

	// Verify JaegerConfig fields
	assert.True(t, config.Jaeger.Enabled)
	assert.Equal(t, "test-service", config.Jaeger.ServiceName)
	assert.Equal(t, "http://test:14268/api/traces", config.Jaeger.Endpoint)
}

func TestJaegerConfig_Structure(t *testing.T) {
	// Test that JaegerConfig struct has all expected fields
	jaegerConfig := &JaegerConfig{
		Enabled:     true,
		ServiceName: "test-service",
		Endpoint:    "http://test:14268/api/traces",
	}

	// Verify JaegerConfig fields
	assert.True(t, jaegerConfig.Enabled)
	assert.Equal(t, "test-service", jaegerConfig.ServiceName)
	assert.Equal(t, "http://test:14268/api/traces", jaegerConfig.Endpoint)
}
