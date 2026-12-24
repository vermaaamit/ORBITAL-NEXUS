package utils

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const CorrelationIDHeader = "X-Correlation-ID"

func EnvOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func EnvFloat(key string, fallback float64) float64 {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func NewLogger(service string) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})).With("service", service)
}

type Metrics struct {
	RequestsTotal atomic.Uint64
	ServiceName   string
}

func NewMetrics(service string) *Metrics { return &Metrics{ServiceName: service} }

func (m *Metrics) Handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		return c.String(http.StatusOK, fmt.Sprintf(
			"# HELP orbital_http_requests_total Total HTTP requests handled.\n# TYPE orbital_http_requests_total counter\norbital_http_requests_total{service=%q} %d\n",
			m.ServiceName, m.RequestsTotal.Load(),
		))
	}
}

func GatewayMiddleware(logger *slog.Logger, m *Metrics) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cid := strings.TrimSpace(c.Request().Header.Get(CorrelationIDHeader))
			if cid == "" {
				cid = uuid.NewString()
				c.Request().Header.Set(CorrelationIDHeader, cid)
			}
			c.Response().Header().Set(CorrelationIDHeader, cid)
			c.Response().Header().Set("X-Content-Type-Options", "nosniff")
			c.Response().Header().Set("X-Frame-Options", "DENY")
			c.Response().Header().Set("Referrer-Policy", "no-referrer")

			start := time.Now()
			err := next(c)
			m.RequestsTotal.Add(1)
			logger.Info("gateway_request",
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", c.Response().Status,
				"duration_ms", time.Since(start).Milliseconds(),
				"correlation_id", cid,
			)
			return err
		}
	}
}

func NowRFC3339() string { return time.Now().UTC().Format(time.RFC3339) }
func Ptr[T any](v T) *T  { return &v }
