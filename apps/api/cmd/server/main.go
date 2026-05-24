package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gilraku/ecp/api/internal/audit"
	"github.com/gilraku/ecp/api/internal/auth"
	"github.com/gilraku/ecp/api/internal/authz"
	"github.com/gilraku/ecp/api/internal/inspection"
	"github.com/gilraku/ecp/api/internal/masterdata"
	"github.com/gilraku/ecp/api/internal/submission"
	"github.com/gilraku/ecp/api/pkg/config"
	"github.com/gilraku/ecp/api/pkg/database"
	"github.com/gilraku/ecp/api/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}

	logger.Init(cfg.LogLevel)

	db, err := database.Connect(cfg.Database)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer database.Close(db)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "env": cfg.AppEnv})
	})

	auditLog := audit.New(db)
	authzSvc := authz.New()

	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, auditLog, cfg.JWT)
	authHandler := auth.NewHandler(authSvc, cfg)

	mdRepo := masterdata.NewRepository(db)
	mdSvc := masterdata.NewService(mdRepo, authzSvc, auditLog)
	mdHandler := masterdata.NewHandler(mdSvc)

	inspRepo := inspection.NewRepository(db)
	inspSvc := inspection.NewService(inspRepo, authzSvc, auditLog)
	inspHandler := inspection.NewHandler(inspSvc)

	v1 := r.Group("/api/v1")
	auth.RegisterRoutes(v1, authHandler, authSvc)
	masterdata.RegisterRoutes(v1, mdHandler, authSvc)
	inspection.RegisterRoutes(v1, inspHandler, authSvc)

	submRepo := submission.NewRepository(db)
	submSvc := submission.NewService(submRepo, authzSvc, auditLog)
	submHandler := submission.NewHandler(submSvc)
	submission.RegisterRoutes(v1, submHandler, authSvc)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server starting", "port", cfg.Port, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server listen error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutdown signal received")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
	slog.Info("server stopped")
}
