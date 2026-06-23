package middleware

import (
	"net/http"
	"sync"
	"time"

	"api-gateway/internal/observability"

	"github.com/gin-gonic/gin"
)

type rateState struct {
	windowStart time.Time
	count       int
}

type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	clients map[string]*rateState
}

func NewRateLimiter(limit int, window time.Duration, metrics *observability.Metrics) gin.HandlerFunc {
	if limit <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	limiter := &RateLimiter{
		limit:   limit,
		window:  window,
		clients: make(map[string]*rateState),
	}

	return func(c *gin.Context) {
		if !limiter.allow(c.ClientIP()) {
			if metrics != nil {
				metrics.IncRateLimitHit()
			}
			c.Header("Retry-After", limiter.window.String())
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

func (l *RateLimiter) allow(ip string) bool {
	now := time.Now().UTC()
	l.mu.Lock()
	defer l.mu.Unlock()

	state, ok := l.clients[ip]
	if !ok || now.Sub(state.windowStart) >= l.window {
		l.clients[ip] = &rateState{windowStart: now, count: 1}
		return true
	}

	if state.count >= l.limit {
		return false
	}

	state.count++
	return true
}
