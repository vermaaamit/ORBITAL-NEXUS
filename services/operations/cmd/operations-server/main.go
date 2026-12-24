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
	"github.com/orbital-nexus/operations/api"
	"github.com/orbital-nexus/operations/dto"
	"github.com/orbital-nexus/operations/handlers"
	"github.com/orbital-nexus/operations/services"
	"github.com/orbital-nexus/operations/store"
	"github.com/orbital-nexus/operations/utils"
)

func main() {
	logger := utils.NewLogger("operations")
	cfg := dto.ServiceConfig{
		ListenAddr:       utils.EnvOr("OPERATIONS_ADDR", ":8084"),
		StoreMode:        utils.EnvOr("STORE_MODE", "embedded"),
		DataDir:          utils.EnvOr("DATA_DIR", "./data"),
		DataOrigin:       utils.EnvOr("DATA_ORIGIN", "SIMULATED"),
		JWTSecret:        utils.EnvOr("JWT_SECRET", "dev-only-change-me-orbital-nexus-jwt-secret-key-2026"),
		PlatformCoreURL:  utils.EnvOr("PLATFORM_CORE_URL", "http://localhost:8081"),
		NetworkDomainURL: utils.EnvOr("NETWORK_DOMAIN_URL", "http://localhost:8082"),
		IntelligenceURL:  utils.EnvOr("INTELLIGENCE_URL", "http://localhost:8083"),
	}

	st, err := store.NewEmbeddedStore(cfg.DataDir)
	if err != nil {
		logger.Error("failed_to_init_store", "error", err)
		os.Exit(1)
	}
	svc := services.NewOperationsService(st, cfg)

	e := echo.New()
	e.HideBanner = true
	metrics := utils.NewMetrics("operations")
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(utils.CorrelationMiddleware(logger, metrics))
	e.Use(utils.AuthMiddleware(cfg.JWTSecret, nil))

	e.GET("/metrics", metrics.Handler())
	strict := api.NewStrictHandler(handlers.NewStrictHandler(svc, cfg.StoreMode, cfg.DataOrigin), nil)
	api.RegisterHandlers(e, strict)

	go func() {
		logger.Info("service_starting", "addr", cfg.ListenAddr, "store_mode", cfg.StoreMode)
		if err := e.Start(cfg.ListenAddr); err != nil && err != http.ErrServerClosed {
			logger.Error("server_error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = e.Shutdown(ctx)
	logger.Info("service_stopped")
}
