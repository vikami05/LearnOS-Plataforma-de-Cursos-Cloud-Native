package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"learning-service/internal/config"
	"learning-service/internal/database"
	"learning-service/internal/handlers"
	"learning-service/internal/middleware"
	"learning-service/internal/observability"
	pgrepo "learning-service/internal/repositories/postgres"
	"learning-service/internal/routes"
	"learning-service/internal/services"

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

	ctx := context.Background()
	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseDSN())
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	metrics := observability.NewMetrics()
	learningRepo := pgrepo.NewLearningRepository(pool)
	learningService := services.NewLearningService(learningRepo, logger, cfg.CourseServiceURL, cfg.MinIOEndpoint, cfg.MinIOAccessKey, cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.OllamaURL)
	progressHandler := handlers.NewProgressHandler(learningService)
	quizHandler := handlers.NewQuizHandler(learningService)
	certificateHandler := handlers.NewCertificateHandler(learningService)
	healthHandler := handlers.NewHealthHandler(pool, cfg.RequestTimeout)
	jwtMiddleware := middleware.RequireJWT(cfg.JWTSecret, metrics)

	router := routes.NewRouter(routes.Dependencies{
		ProgressHandler:    progressHandler,
		QuizHandler:        quizHandler,
		CertificateHandler: certificateHandler,
		HealthHandler:      healthHandler,
		MetricsHandler:     gin.WrapH(metrics.Handler()),
		MetricsMiddleware:  metrics.Middleware(),
		Logger:             logger,
		JWTMiddleware:      jwtMiddleware,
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
		logger.Info("learning-service starting", "port", cfg.HTTPPort)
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
	logger.Info("learning-service stopped")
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
