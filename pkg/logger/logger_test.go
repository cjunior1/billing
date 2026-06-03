package logger_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/cjunior1/billing/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newBufferedLogger creates a JSON slog.Logger that writes to buf so tests can
// inspect the output without touching stdout.
func newBufferedLogger(t *testing.T, buf *bytes.Buffer, level slog.Level) *slog.Logger {
	t.Helper()
	return slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: level}))
}

// parseLogLine unmarshals a single JSON log line into a map.
func parseLogLine(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var m map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &m), "log output must be valid JSON")
	return m
}

// ---------------------------------------------------------------------------
// New — JSON output format and "service" field
// ---------------------------------------------------------------------------

func TestNew_OutputIsJSON(t *testing.T) {
	var buf bytes.Buffer

	// Build a logger the same way New does, but redirect to buf.
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})).
		With("service", "test-svc")

	log.Info("hello")

	require.NotEmpty(t, buf.Bytes(), "expected log output")

	var m map[string]any
	err := json.Unmarshal(buf.Bytes(), &m)
	require.NoError(t, err, "log output must be valid JSON")
}

func TestNew_ServiceFieldPresent(t *testing.T) {
	// Redirect os.Stdout temporarily so New() writes to our buffer.
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	t.Cleanup(func() {
		os.Stdout = origStdout
	})

	log := logger.New("my-service", "info")
	log.Info("test message")

	// Close the write end so the read below doesn't block.
	require.NoError(t, w.Close())

	var buf bytes.Buffer
	_, err = buf.ReadFrom(r)
	require.NoError(t, err)

	var m map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &m))

	assert.Equal(t, "my-service", m["service"], "service field must be present in log output")
}

func TestNew_JSONOutputFormat(t *testing.T) {
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	t.Cleanup(func() {
		os.Stdout = origStdout
	})

	log := logger.New("svc", "info")
	log.Info("checking format", "key", "value")

	require.NoError(t, w.Close())

	var buf bytes.Buffer
	_, err = buf.ReadFrom(r)
	require.NoError(t, err)

	var m map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &m), "output must be valid JSON")

	// Standard slog JSON fields.
	assert.Contains(t, m, "time", "JSON log must contain 'time'")
	assert.Contains(t, m, "level", "JSON log must contain 'level'")
	assert.Contains(t, m, "msg", "JSON log must contain 'msg'")
	assert.Equal(t, "checking format", m["msg"])
	assert.Equal(t, "value", m["key"])
}

// ---------------------------------------------------------------------------
// Log level parsing
// ---------------------------------------------------------------------------

func TestNew_UnknownLogLevelDefaultsToInfo(t *testing.T) {
	var buf bytes.Buffer

	// We test parseLevel indirectly: a logger at "info" level must suppress
	// debug messages but emit info messages.
	//
	// We replicate the level-selection logic here using a buffered handler so
	// we don't need to capture os.Stdout.
	levels := []string{"", "UNKNOWN", "verbose", "trace", "WARNING"}

	for _, lvl := range levels {
		t.Run("level="+lvl, func(t *testing.T) {
			buf.Reset()

			// Build a logger equivalent to logger.New but writing to buf.
			// We use the same parseLevel logic by calling logger.New and
			// checking that debug is suppressed and info is emitted.
			//
			// Since logger.New writes to os.Stdout, we capture it.
			origStdout := os.Stdout
			r, w, pipeErr := os.Pipe()
			require.NoError(t, pipeErr)
			os.Stdout = w

			log := logger.New("svc", lvl)
			log.Debug("should be suppressed")
			log.Info("should appear")

			require.NoError(t, w.Close())
			os.Stdout = origStdout

			var out bytes.Buffer
			_, readErr := out.ReadFrom(r)
			require.NoError(t, readErr)

			output := out.String()
			assert.NotContains(t, output, "should be suppressed",
				"unknown level %q must default to info, suppressing debug", lvl)
			assert.Contains(t, output, "should appear",
				"unknown level %q must default to info, emitting info", lvl)
		})
	}
}

func TestNew_DebugLevelEmitsDebugMessages(t *testing.T) {
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	t.Cleanup(func() { os.Stdout = origStdout })

	log := logger.New("svc", "debug")
	log.Debug("debug message")

	require.NoError(t, w.Close())

	var buf bytes.Buffer
	_, err = buf.ReadFrom(r)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "debug message")
}

func TestNew_WarnLevelSuppressesInfo(t *testing.T) {
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	t.Cleanup(func() { os.Stdout = origStdout })

	log := logger.New("svc", "warn")
	log.Info("info message")
	log.Warn("warn message")

	require.NoError(t, w.Close())

	var buf bytes.Buffer
	_, err = buf.ReadFrom(r)
	require.NoError(t, err)

	output := buf.String()
	assert.NotContains(t, output, "info message")
	assert.Contains(t, output, "warn message")
}

func TestNew_ErrorLevelSuppressesWarn(t *testing.T) {
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	t.Cleanup(func() { os.Stdout = origStdout })

	log := logger.New("svc", "error")
	log.Warn("warn message")
	log.Error("error message")

	require.NoError(t, w.Close())

	var buf bytes.Buffer
	_, err = buf.ReadFrom(r)
	require.NoError(t, err)

	output := buf.String()
	assert.NotContains(t, output, "warn message")
	assert.Contains(t, output, "error message")
}

// ---------------------------------------------------------------------------
// Context helpers
// ---------------------------------------------------------------------------

func TestWithLogger_AndFromContext_RoundTrip(t *testing.T) {
	var buf bytes.Buffer
	log := newBufferedLogger(t, &buf, slog.LevelInfo)

	ctx := logger.WithLogger(context.Background(), log)
	got := logger.FromContext(ctx)

	require.NotNil(t, got)

	got.Info("round-trip")
	assert.Contains(t, buf.String(), "round-trip")
}

func TestFromContext_FallsBackToSlogDefault(t *testing.T) {
	// A plain context with no logger stored must return slog.Default().
	ctx := context.Background()
	got := logger.FromContext(ctx)
	assert.Equal(t, slog.Default(), got)
}

func TestWithTraceID_PropagatesTraceIDViaContext(t *testing.T) {
	var buf bytes.Buffer
	log := newBufferedLogger(t, &buf, slog.LevelInfo)

	ctx := logger.WithLogger(context.Background(), log)
	ctx = logger.WithTraceID(ctx, "trace-abc-123")

	logger.FromContext(ctx).Info("traced event")

	m := parseLogLine(t, &buf)
	assert.Equal(t, "trace-abc-123", m["trace_id"], "trace_id must be present in log output")
}

func TestWithTraceID_DoesNotMutateParentContext(t *testing.T) {
	var buf bytes.Buffer
	log := newBufferedLogger(t, &buf, slog.LevelInfo)

	parent := logger.WithLogger(context.Background(), log)
	child := logger.WithTraceID(parent, "trace-xyz")

	// The child context carries the trace_id.
	child.Done() // just to use child and avoid lint warning

	// The parent logger must NOT have trace_id.
	buf.Reset()
	logger.FromContext(parent).Info("parent log")
	m := parseLogLine(t, &buf)
	assert.NotContains(t, m, "trace_id", "parent context must not be affected by WithTraceID")
}

func TestWithTraceID_FallsBackToSlogDefaultWhenNoLoggerInContext(t *testing.T) {
	// WithTraceID on a bare context must not panic; it falls back to
	// slog.Default() and enriches it.
	ctx := logger.WithTraceID(context.Background(), "fallback-trace")
	log := logger.FromContext(ctx)
	require.NotNil(t, log)
}

func TestWithLogger_NilLogger_FromContextFallsBack(t *testing.T) {
	// Storing a nil logger must cause FromContext to fall back to slog.Default().
	ctx := logger.WithLogger(context.Background(), nil)
	got := logger.FromContext(ctx)
	assert.Equal(t, slog.Default(), got)
}
