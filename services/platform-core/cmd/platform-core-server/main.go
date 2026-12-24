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
	"github.com/orbital-nexus/platform-core/api"
	"github.com/orbital-nexus/platform-core/dto"
	"github.com/orbital-nexus/platform-core/handlers"
	"github.com/orbital-nexus/platform-core/services"
	"github.com/orbital-nexus/platform-core/store"
	"github.com/orbital-nexus/platform-core/utils"
)

func main() {
	logger := utils.NewLogger("platform-core")
	cfg := dto.ServiceConfig{
		ListenAddr:           utils.EnvOr("PLATFORM_CORE_ADDR", ":8081"),
		StoreMode:            utils.EnvOr("STORE_MODE", "embedded"),
		DataDir:              utils.EnvOr("DATA_DIR", "./data"),
		DataOrigin:           utils.EnvOr("DATA_ORIGIN", "SIMULATED"),
		JWTSecret:            utils.EnvOr("JWT_SECRET", "dev-only-change-me-orbital-nexus-jwt-secret-key-2026"),
		InternalServiceToken: utils.EnvOr("INTERNAL_SERVICE_TOKEN", "dev-only-internal-service-token-change-me"),
		SeedAdminEmail:       utils.EnvOr("SEED_ADMIN_EMAIL", "admin@orbital-nexus.local"),
		SeedAdminPassword:    utils.EnvOr("SEED_ADMIN_PASSWORD", "OrbitalAdmin!2026"),
		SeedApproverEmail:    utils.EnvOr("SEED_APPROVER_EMAIL", "engineer@orbital-nexus.local"),
		SeedApproverPassword: utils.EnvOr("SEED_APPROVER_PASSWORD", "OrbitalEng!2026"),
		SeedViewerEmail:      utils.EnvOr("SEED_VIEWER_EMAIL", "viewer@orbital-nexus.local"),
		SeedViewerPassword:   utils.EnvOr("SEED_VIEWER_PASSWORD", "OrbitalView!2026"),
	}

	st, err := store.NewEmbeddedStore(cfg.DataDir)
	if err != nil {
		logger.Error("failed_to_init_store", "error", err)
		os.Exit(1)
	}
	svc, err := services.NewPlatformService(st, cfg)
	if err != nil {
		logger.Error("failed_to_init_service", "error", err)
		os.Exit(1)
	}

	e := echo.New()
	e.HideBanner = true
	metrics := utils.NewMetrics("platform-core")
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(utils.CorrelationMiddleware(logger, metrics))
	e.Use(utils.AuthMiddleware(cfg.JWTSecret, svc.IsSessionRevoked))

	e.GET("/metrics", metrics.Handler())
	strict := api.NewStrictHandler(handlers.NewStrictHandler(svc, cfg.StoreMode, cfg.DataOrigin), nil)
	api.RegisterHandlers(e, strict)

	go func() {
		logger.Info("service_starting", "addr", cfg.ListenAddr, "store_mode", cfg.StoreMode, "data_origin", cfg.DataOrigin)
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
