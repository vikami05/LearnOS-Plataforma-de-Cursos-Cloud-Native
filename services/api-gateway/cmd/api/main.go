package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"api-gateway/internal/config"
	"api-gateway/internal/handlers"
	"api-gateway/internal/middleware"
	"api-gateway/internal/observability"
	"api-gateway/internal/proxy"
	"api-gateway/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger := newLogger(cfg.AppEnv)
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	target, err := url.Parse(cfg.AuthServiceURL)
	if err != nil {
		logger.Error("invalid auth service url", "error", err)
		os.Exit(1)
	}
	courseTarget, err := url.Parse(cfg.CourseServiceURL)
	if err != nil {
		logger.Error("invalid course service url", "error", err)
		os.Exit(1)
	}
	learningTarget, err := url.Parse(cfg.LearningServiceURL)
	if err != nil {
		logger.Error("invalid learning service url", "error", err)
		os.Exit(1)
	}

	healthHandler := handlers.NewHealthHandler(cfg.AuthServiceURL, cfg.RequestTimeout)
	metrics := observability.NewMetrics()
	authProxy := proxy.New(target, cfg.RequestTimeout, logger)
	courseProxy := proxy.New(courseTarget, cfg.RequestTimeout, logger)
	learningProxy := proxy.New(learningTarget, cfg.RequestTimeout, logger)
	jwtMiddleware := middleware.RequireJWT(cfg.JWTSecret, metrics)
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitRequests, cfg.RateLimitWindow, metrics)

	router := routes.NewRouter(routes.Dependencies{
		HealthHandler:     healthHandler,
		MetricsHandler:    gin.WrapH(metrics.Handler()),
		MetricsMiddleware: metrics.Middleware(),
		Logger:            logger,
		JWTMiddleware:     jwtMiddleware,
		CORS:              middleware.CORS(cfg.AllowedOrigins),
		RateLimiter:       rateLimiter,
		PublicProxy:       authProxy,
		ProtectedProxy:    authProxy,
		CourseProxy:       courseProxy,
		LearningProxy:     learningProxy,
	})

	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.HTTPPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("api-gateway starting", "port", cfg.HTTPPort, "auth_service_url", cfg.AuthServiceURL, "course_service_url", cfg.CourseServiceURL)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server stopped", "error", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	logger.Info("api-gateway stopped")
}

func newLogger(env string) *slog.Logger {
	var handler slog.Handler
	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	return slog.New(handler)
}
