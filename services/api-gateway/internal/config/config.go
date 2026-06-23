package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppName            string
	AppEnv             string
	HTTPPort           string
	AuthServiceURL     string
	CourseServiceURL   string
	LearningServiceURL string
	JWTSecret          string
	AllowedOrigins     []string
	RateLimitRequests  int
	RateLimitWindow    time.Duration
	RequestTimeout     time.Duration
}

func Load() (*Config, error) {
	requestTimeout, err := time.ParseDuration(getenv("REQUEST_TIMEOUT", "5s"))
	if err != nil {
		return nil, fmt.Errorf("parse REQUEST_TIMEOUT: %w", err)
	}

	rateLimitRequests, err := strconv.Atoi(getenv("RATE_LIMIT_REQUESTS", "60"))
	if err != nil {
		return nil, fmt.Errorf("parse RATE_LIMIT_REQUESTS: %w", err)
	}
	if rateLimitRequests < 0 {
		return nil, fmt.Errorf("RATE_LIMIT_REQUESTS must be zero or positive")
	}

	rateLimitWindow, err := time.ParseDuration(getenv("RATE_LIMIT_WINDOW", "1m"))
	if err != nil {
		return nil, fmt.Errorf("parse RATE_LIMIT_WINDOW: %w", err)
	}
	if rateLimitWindow <= 0 {
		return nil, fmt.Errorf("RATE_LIMIT_WINDOW must be greater than zero")
	}

	cfg := &Config{
		AppName:            getenv("APP_NAME", "api-gateway"),
		AppEnv:             getenv("APP_ENV", "development"),
		HTTPPort:           getenv("HTTP_PORT", "8080"),
		AuthServiceURL:     getenv("AUTH_SERVICE_URL", "http://auth-service:8080"),
		CourseServiceURL:   getenv("COURSE_SERVICE_URL", "http://course-service:8081"),
		LearningServiceURL: getenv("LEARNING_SERVICE_URL", "http://learning-service:8082"),
		JWTSecret:          getenv("JWT_SECRET", "change-me-to-a-long-random-secret-at-least-32-chars"),
		AllowedOrigins:     splitAndTrim(getenv("ALLOWED_ORIGINS", "")),
		RateLimitRequests:  rateLimitRequests,
		RateLimitWindow:    rateLimitWindow,
		RequestTimeout:     requestTimeout,
	}

	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if _, err := url.ParseRequestURI(cfg.AuthServiceURL); err != nil {
		return nil, fmt.Errorf("parse AUTH_SERVICE_URL: %w", err)
	}
	if _, err := url.ParseRequestURI(cfg.CourseServiceURL); err != nil {
		return nil, fmt.Errorf("parse COURSE_SERVICE_URL: %w", err)
	}
	if _, err := url.ParseRequestURI(cfg.LearningServiceURL); err != nil {
		return nil, fmt.Errorf("parse LEARNING_SERVICE_URL: %w", err)
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitAndTrim(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}
