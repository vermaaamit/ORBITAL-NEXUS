package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/orbital-nexus/gateway/api"
	"github.com/orbital-nexus/gateway/dto"
	"github.com/orbital-nexus/gateway/handlers"
	"github.com/orbital-nexus/gateway/services"
	"github.com/orbital-nexus/gateway/utils"
	"golang.org/x/time/rate"
)

func main() {
	logger := utils.NewLogger("gateway")
	cfg := dto.GatewayConfig{
		ListenAddr:       utils.EnvOr("GATEWAY_ADDR", ":8080"),
		DataOrigin:       utils.EnvOr("DATA_ORIGIN", "SIMULATED"),
		PlatformCoreURL:  utils.EnvOr("PLATFORM_CORE_URL", "http://localhost:8081"),
		NetworkDomainURL: utils.EnvOr("NETWORK_DOMAIN_URL", "http://localhost:8082"),
		IntelligenceURL:  utils.EnvOr("INTELLIGENCE_URL", "http://localhost:8083"),
		OperationsURL:    utils.EnvOr("OPERATIONS_URL", "http://localhost:8084"),
		RateLimitRPS:     utils.EnvFloat("RATE_LIMIT_RPS", 40),
	}

	svc, err := services.NewGatewayService(cfg)
	if err != nil {
		logger.Error("failed_to_init_gateway", "error", err)
		os.Exit(1)
	}

	e := echo.New()
	e.HideBanner = true
	metrics := utils.NewMetrics("gateway")
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(rate.Limit(cfg.RateLimitRPS))))
	e.Use(utils.GatewayMiddleware(logger, metrics))

	e.GET("/", handlers.ConsoleHTML)
	e.GET("/metrics", metrics.Handler())
	strict := api.NewStrictHandler(handlers.NewStrictHandler(svc, cfg.DataOrigin), nil)
	api.RegisterHandlers(e, strict)

	e.Any("/api/v1/*", func(c echo.Context) error {
		rp := svc.ProxyForPath(c.Request().URL.Path)
		if rp == nil {
			return c.JSON(http.StatusNotFound, map[string]any{
				"error": map[string]any{
					"code":    "ROUTE_NOT_FOUND",
					"message": "no downstream route registered for " + c.Request().URL.Path,
				},
			})
		}
		rp.ServeHTTP(c.Response(), c.Request())
		return nil
	})

	go func() {
		logger.Info("gateway_starting", "addr", cfg.ListenAddr, "data_origin", cfg.DataOrigin)
		if err := e.Start(cfg.ListenAddr); err != nil && err != http.ErrServerClosed {
			logger.Error("gateway_error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = e.Shutdown(ctx)
	logger.Info("gateway_stopped")
}
