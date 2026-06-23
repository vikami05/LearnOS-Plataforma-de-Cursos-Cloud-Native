package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		requestID := c.GetString("request_id")
		if requestID == "" {
			requestID = c.Writer.Header().Get("X-Request-Id")
		}

		attrs := []slog.Attr{
			slog.Int("status", status),
			slog.String("method", c.Request.Method),
			slog.String("path", path),
			slog.String("query", query),
			slog.Duration("latency", latency),
			slog.String("ip", c.ClientIP()),
			slog.String("request_id", requestID),
		}

		if len(c.Errors) > 0 {
			for _, e := range c.Errors {
				errAttrs := make([]slog.Attr, len(attrs)+1)
				copy(errAttrs, attrs)
				errAttrs[len(attrs)] = slog.String("error", e.Err.Error())
				logger.LogAttrs(c.Request.Context(), slog.LevelError, "request_error", errAttrs...)
			}
		}

		level := slog.LevelInfo
		if status >= 500 {
			level = slog.LevelError
		} else if status >= 400 {
			level = slog.LevelWarn
		}
		logger.LogAttrs(c.Request.Context(), level, "request", attrs...)
	}
}
