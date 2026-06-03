package config_test

import (
	"testing"
	"time"

	"github.com/cjunior1/billing/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helpers ---------------------------------------------------------------

// setenv sets env vars from a map and returns a cleanup function that
// unsets them all.
func setenv(t *testing.T, vars map[string]string) {
	t.Helper()
	for k, v := range vars {
		t.Setenv(k, v)
	}
}

// tests -----------------------------------------------------------------

func TestLoad_AllRequiredVarsPresent(t *testing.T) {
	type Config struct {
		NATSURL     string `env:"NATS_URL"      required:"true"`
		DatabaseURL string `env:"DATABASE_URL"  required:"true"`
		RedisAddr   string `env:"REDIS_ADDR"    required:"true"`
	}

	setenv(t, map[string]string{
		"NATS_URL":     "nats://localhost:4222",
		"DATABASE_URL": "postgres://billing:billing@localhost:5432/billing",
		"REDIS_ADDR":   "localhost:6379",
	})

	cfg := &Config{}
	err := config.Load(cfg)

	require.NoError(t, err)
	assert.Equal(t, "nats://localhost:4222", cfg.NATSURL)
	assert.Equal(t, "postgres://billing:billing@localhost:5432/billing", cfg.DatabaseURL)
	assert.Equal(t, "localhost:6379", cfg.RedisAddr)
}

func TestLoad_MissingRequiredVar_ReturnsErrorWithVarName(t *testing.T) {
	type Config struct {
		NATSURL     string `env:"NATS_URL"     required:"true"`
		DatabaseURL string `env:"DATABASE_URL" required:"true"`
	}

	// Only set one of the two required vars.
	setenv(t, map[string]string{
		"NATS_URL": "nats://localhost:4222",
	})

	cfg := &Config{}
	err := config.Load(cfg)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_URL")
}

func TestLoad_MissingMultipleRequiredVars_ListsAllInError(t *testing.T) {
	type Config struct {
		NATSURL     string `env:"NATS_URL_MULTI"     required:"true"`
		DatabaseURL string `env:"DATABASE_URL_MULTI" required:"true"`
	}

	cfg := &Config{}
	err := config.Load(cfg)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "NATS_URL_MULTI")
	assert.Contains(t, err.Error(), "DATABASE_URL_MULTI")
}

func TestLoad_DefaultAppliedWhenEnvVarAbsent(t *testing.T) {
	type Config struct {
		HTTPPort    int    `env:"HTTP_PORT_DEFAULT_TEST"  default:"8080"`
		ServiceName string `env:"SERVICE_NAME_DEFAULT_TEST" default:"billing"`
		Debug       bool   `env:"DEBUG_DEFAULT_TEST"      default:"false"`
	}

	// Ensure the vars are not set.
	cfg := &Config{}
	err := config.Load(cfg)

	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.HTTPPort)
	assert.Equal(t, "billing", cfg.ServiceName)
	assert.Equal(t, false, cfg.Debug)
}

func TestLoad_EnvVarOverridesDefault(t *testing.T) {
	type Config struct {
		HTTPPort int `env:"HTTP_PORT_OVERRIDE_TEST" default:"8080"`
	}

	setenv(t, map[string]string{
		"HTTP_PORT_OVERRIDE_TEST": "9090",
	})

	cfg := &Config{}
	err := config.Load(cfg)

	require.NoError(t, err)
	assert.Equal(t, 9090, cfg.HTTPPort)
}

func TestLoad_InvalidIntValue_ReturnsParseError(t *testing.T) {
	type Config struct {
		HTTPPort int `env:"HTTP_PORT_INVALID_TEST"`
	}

	setenv(t, map[string]string{
		"HTTP_PORT_INVALID_TEST": "not-a-number",
	})

	cfg := &Config{}
	err := config.Load(cfg)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP_PORT_INVALID_TEST")
	assert.Contains(t, err.Error(), "not-a-number")
}

func TestLoad_BoolField(t *testing.T) {
	type Config struct {
		Enabled bool `env:"FEATURE_ENABLED_TEST"`
	}

	tests := []struct {
		name     string
		raw      string
		expected bool
	}{
		{"true", "true", true},
		{"1", "1", true},
		{"false", "false", false},
		{"0", "0", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FEATURE_ENABLED_TEST", tc.raw)

			cfg := &Config{}
			err := config.Load(cfg)

			require.NoError(t, err)
			assert.Equal(t, tc.expected, cfg.Enabled)
		})
	}
}

func TestLoad_InvalidBoolValue_ReturnsParseError(t *testing.T) {
	type Config struct {
		Enabled bool `env:"FEATURE_ENABLED_INVALID_TEST"`
	}

	setenv(t, map[string]string{
		"FEATURE_ENABLED_INVALID_TEST": "yes-please",
	})

	cfg := &Config{}
	err := config.Load(cfg)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "FEATURE_ENABLED_INVALID_TEST")
}

func TestLoad_DurationField(t *testing.T) {
	type Config struct {
		Timeout time.Duration `env:"TIMEOUT_TEST" default:"30s"`
	}

	tests := []struct {
		name     string
		raw      string
		expected time.Duration
	}{
		{"seconds", "10s", 10 * time.Second},
		{"minutes", "5m", 5 * time.Minute},
		{"milliseconds", "500ms", 500 * time.Millisecond},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TIMEOUT_TEST", tc.raw)

			cfg := &Config{}
			err := config.Load(cfg)

			require.NoError(t, err)
			assert.Equal(t, tc.expected, cfg.Timeout)
		})
	}
}

func TestLoad_DurationDefault(t *testing.T) {
	type Config struct {
		Timeout time.Duration `env:"TIMEOUT_DEFAULT_TEST" default:"1m"`
	}

	cfg := &Config{}
	err := config.Load(cfg)

	require.NoError(t, err)
	assert.Equal(t, time.Minute, cfg.Timeout)
}

func TestLoad_InvalidDurationValue_ReturnsParseError(t *testing.T) {
	type Config struct {
		Timeout time.Duration `env:"TIMEOUT_INVALID_TEST"`
	}

	setenv(t, map[string]string{
		"TIMEOUT_INVALID_TEST": "not-a-duration",
	})

	cfg := &Config{}
	err := config.Load(cfg)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "TIMEOUT_INVALID_TEST")
}

func TestLoad_OptionalFieldWithNoDefault_LeftAtZeroValue(t *testing.T) {
	type Config struct {
		Optional string `env:"OPTIONAL_FIELD_TEST"`
		Port     int    `env:"OPTIONAL_PORT_TEST"`
	}

	cfg := &Config{}
	err := config.Load(cfg)

	require.NoError(t, err)
	assert.Equal(t, "", cfg.Optional)
	assert.Equal(t, 0, cfg.Port)
}

func TestLoad_FieldWithoutEnvTag_Ignored(t *testing.T) {
	type Config struct {
		WithTag    string `env:"WITH_TAG_TEST" default:"hello"`
		WithoutTag string // no env tag — should be ignored
	}

	cfg := &Config{}
	err := config.Load(cfg)

	require.NoError(t, err)
	assert.Equal(t, "hello", cfg.WithTag)
	assert.Equal(t, "", cfg.WithoutTag)
}

func TestLoad_NilPointer_ReturnsError(t *testing.T) {
	type Config struct {
		Port int `env:"PORT_NIL_TEST"`
	}

	err := config.Load[Config](nil)
	require.Error(t, err)
}

func TestLoad_RealWorldEngineConfig(t *testing.T) {
	// Mirrors the engine Config struct from the design doc.
	type Config struct {
		HTTPPort       int           `env:"ENGINE_HTTP_PORT"        default:"8081"`
		ServiceName    string        `env:"ENGINE_SERVICE_NAME"     default:"engine"`
		NATSUrl        string        `env:"ENGINE_NATS_URL"         required:"true"`
		NATSStream     string        `env:"ENGINE_NATS_STREAM"      default:"EVENTS"`
		NATSConsumer   string        `env:"ENGINE_NATS_CONSUMER"    default:"pricing-engine"`
		RedisAddr      string        `env:"ENGINE_REDIS_ADDR"       required:"true"`
		DatabaseURL    string        `env:"ENGINE_DATABASE_URL"     required:"true"`
		WorkerPoolSize int           `env:"ENGINE_WORKER_POOL_SIZE" default:"50"`
		LogLevel       string        `env:"ENGINE_LOG_LEVEL"        default:"info"`
		CacheTTL       time.Duration `env:"ENGINE_CACHE_TTL"        default:"5m"`
	}

	setenv(t, map[string]string{
		"ENGINE_NATS_URL":     "nats://localhost:4222",
		"ENGINE_REDIS_ADDR":   "localhost:6379",
		"ENGINE_DATABASE_URL": "postgres://billing:billing@localhost:5432/billing",
	})

	cfg := &Config{}
	err := config.Load(cfg)

	require.NoError(t, err)
	assert.Equal(t, 8081, cfg.HTTPPort)
	assert.Equal(t, "engine", cfg.ServiceName)
	assert.Equal(t, "nats://localhost:4222", cfg.NATSUrl)
	assert.Equal(t, "EVENTS", cfg.NATSStream)
	assert.Equal(t, "pricing-engine", cfg.NATSConsumer)
	assert.Equal(t, "localhost:6379", cfg.RedisAddr)
	assert.Equal(t, 50, cfg.WorkerPoolSize)
	assert.Equal(t, "info", cfg.LogLevel)
	assert.Equal(t, 5*time.Minute, cfg.CacheTTL)
}
