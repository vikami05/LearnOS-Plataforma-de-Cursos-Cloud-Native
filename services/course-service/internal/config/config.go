package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppName        string
	AppEnv         string
	HTTPPort       string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBSSLMode      string
	JWTSecret      string
	RequestTimeout time.Duration
}

func Load() (*Config, error) {
	requestTimeout, err := time.ParseDuration(getenv("REQUEST_TIMEOUT", "5s"))
	if err != nil {
		return nil, fmt.Errorf("parse REQUEST_TIMEOUT: %w", err)
	}

	cfg := &Config{
		AppName:        getenv("APP_NAME", "course-service"),
		AppEnv:         getenv("APP_ENV", "development"),
		HTTPPort:       getenv("HTTP_PORT", "8081"),
		DBHost:         getenv("DB_HOST", "postgres"),
		DBPort:         getenv("DB_PORT", "5432"),
		DBUser:         getenv("DB_USER", "auth_user"),
		DBPassword:     getenv("DB_PASSWORD", "auth_password"),
		DBName:         getenv("DB_NAME", "course_db"),
		DBSSLMode:      getenv("DB_SSLMODE", "disable"),
		JWTSecret:      getenv("JWT_SECRET", "change-me-to-a-long-random-secret-at-least-32-chars"),
		RequestTimeout: requestTimeout,
	}

	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	return cfg, nil
}

func (c *Config) DatabaseDSN() string {
	u := &url.URL{
		Scheme: "postgres",
		Host:   fmt.Sprintf("%s:%s", c.DBHost, c.DBPort),
		Path:   c.DBName,
		User:   url.UserPassword(c.DBUser, c.DBPassword),
	}
	q := u.Query()
	q.Set("sslmode", c.DBSSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
