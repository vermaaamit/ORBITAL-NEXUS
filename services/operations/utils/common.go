package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const CorrelationIDHeader = "X-Correlation-ID"

type ctxKey string

const correlationCtxKey ctxKey = "correlation_id"

// EnvOr returns an environment variable or fallback default.
func EnvOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// NewLogger builds a structured JSON logger with service metadata.
func NewLogger(service string) *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToLower(EnvOr("LOG_LEVEL", "info")) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return slog.New(h).With("service", service)
}

// CorrelationIDFromContext reads the correlation ID from context.
func CorrelationIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(correlationCtxKey).(string); ok && v != "" {
		return v
	}
	return uuid.NewString()
}

// WithCorrelationID stores a correlation ID in context.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationCtxKey, id)
}

// Metrics tracks basic HTTP counters for Prometheus text exposition.
type Metrics struct {
	RequestsTotal atomic.Uint64
	ErrorsTotal   atomic.Uint64
	ServiceName   string
}

// NewMetrics creates a lightweight Metrics registry.
func NewMetrics(service string) *Metrics {
	return &Metrics{ServiceName: service}
}

// Handler serves /metrics in Prometheus exposition format.
func (m *Metrics) Handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		body := fmt.Sprintf(
			"# HELP orbital_http_requests_total Total HTTP requests handled.\n"+
				"# TYPE orbital_http_requests_total counter\n"+
				"orbital_http_requests_total{service=%q} %d\n"+
				"# HELP orbital_http_errors_total Total HTTP 5xx/4xx errors.\n"+
				"# TYPE orbital_http_errors_total counter\n"+
				"orbital_http_errors_total{service=%q} %d\n",
			m.ServiceName, m.RequestsTotal.Load(),
			m.ServiceName, m.ErrorsTotal.Load(),
		)
		return c.String(http.StatusOK, body)
	}
}

// CorrelationMiddleware injects X-Correlation-ID and records request logs/metrics.
func CorrelationMiddleware(logger *slog.Logger, m *Metrics) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cid := strings.TrimSpace(c.Request().Header.Get(CorrelationIDHeader))
			if cid == "" {
				cid = uuid.NewString()
			}
			c.Response().Header().Set(CorrelationIDHeader, cid)
			req := c.Request().WithContext(WithCorrelationID(c.Request().Context(), cid))
			c.SetRequest(req)

			start := time.Now()
			err := next(c)
			status := c.Response().Status
			if err != nil {
				if he, ok := err.(*echo.HTTPError); ok {
					status = he.Code
				} else {
					status = http.StatusInternalServerError
				}
			}
			m.RequestsTotal.Add(1)
			if status >= 400 {
				m.ErrorsTotal.Add(1)
			}
			logger.Info("http_request",
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", status,
				"duration_ms", time.Since(start).Milliseconds(),
				"correlation_id", cid,
			)
			return err
		}
	}
}

// ErrorEnvelope formats a consistent API error payload.
func ErrorEnvelope(code, message, correlationID string) map[string]any {
	return map[string]any{
		"error": map[string]any{
			"code":           code,
			"message":        message,
			"correlation_id": correlationID,
		},
	}
}

// HTTPError returns an Echo HTTP error carrying the standard error envelope.
func HTTPError(status int, code, message, correlationID string) error {
	return echo.NewHTTPError(status, ErrorEnvelope(code, message, correlationID))
}

// JSONPersister saves/loads embedded JSON state snapshots safely.
type JSONPersister struct {
	path string
	mu   sync.Mutex
}

// NewJSONPersister prepares a file path for snapshot persistence.
func NewJSONPersister(dataDir, filename string) *JSONPersister {
	return &JSONPersister{path: filepath.Join(dataDir, filename)}
}

// Load populates target if the snapshot file exists.
func (p *JSONPersister) Load(target any) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	b, err := os.ReadFile(p.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(b, target)
}

// Save atomically writes a JSON snapshot to disk.
func (p *JSONPersister) Save(src any) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(p.path), 0o750); err != nil {
		return err
	}
	b, err := json.MarshalIndent(src, "", "  ")
	if err != nil {
		return err
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, p.path)
}

// NowRFC3339 returns current UTC time formatted as RFC3339.
func NowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// Ptr returns a pointer to v.
func Ptr[T any](v T) *T {
	return &v
}

// Deref safely dereferences a pointer with a fallback zero value.
func Deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
