// Package logger provides structured JSON logging helpers built on top of
// the standard library's log/slog package.
//
// It offers:
//   - New: creates a JSON slog.Logger with a pre-set "service" attribute.
//   - FromContext: retrieves a logger stored in a context, falling back to slog.Default().
//   - WithLogger: stores a logger in a context.
//   - WithTraceID: enriches the logger in context with a "trace_id" attribute and
//     stores the enriched logger back into the context.
package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

// contextKey is an unexported type used as the key for logger values stored in
// a context.Context. Using a dedicated type prevents collisions with keys from
// other packages.
type contextKey struct{}

// New creates a JSON-format slog.Logger with the given service name pre-set as
// a log attribute. The level parameter accepts "debug", "info", "warn", or
// "error" (case-insensitive); any other value defaults to info.
//
// Example:
//
//	log := logger.New("ingress", os.Getenv("LOG_LEVEL"))
//	slog.SetDefault(log)
func New(serviceName, level string) *slog.Logger {
	return slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: parseLevel(level),
		}),
	).With("service", serviceName)
}

// FromContext returns the slog.Logger stored in ctx by WithLogger or
// WithTraceID. If no logger is found in the context, it returns slog.Default().
func FromContext(ctx context.Context) *slog.Logger {
	if log, ok := ctx.Value(contextKey{}).(*slog.Logger); ok && log != nil {
		return log
	}
	return slog.Default()
}

// WithLogger stores log in ctx and returns the updated context. Subsequent
// calls to FromContext with the returned context will retrieve this logger.
func WithLogger(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, log)
}

// WithTraceID enriches the logger currently stored in ctx (or slog.Default()
// if none is stored) with a "trace_id" attribute, stores the enriched logger
// back into the context, and returns the updated context.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	log := FromContext(ctx).With("trace_id", traceID)
	return WithLogger(ctx, log)
}

// parseLevel converts a log level string to the corresponding slog.Level.
// Accepted values (case-insensitive): "debug", "info", "warn", "error".
// Any other value defaults to slog.LevelInfo.
func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		// "info" and any unknown value both map to LevelInfo.
		return slog.LevelInfo
	}
}
