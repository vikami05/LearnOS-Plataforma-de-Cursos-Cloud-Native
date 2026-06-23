package observability

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry        *prometheus.Registry
	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	authFailures    prometheus.Counter
}

func NewMetrics() *Metrics {
	registry := prometheus.NewRegistry()
	m := &Metrics{
		registry: registry,
		requestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{Name: "course_service_requests_total", Help: "Total number of HTTP requests handled by the course service."},
			[]string{"method", "path", "status", "status_class"},
		),
		requestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{Name: "course_service_request_duration_seconds", Help: "HTTP request duration in seconds.", Buckets: prometheus.DefBuckets},
			[]string{"method", "path"},
		),
		authFailures: prometheus.NewCounter(prometheus.CounterOpts{Name: "course_service_auth_failures_total", Help: "Total number of auth failures rejected by the course service."}),
	}
	registry.MustRegister(m.requestsTotal)
	registry.MustRegister(m.requestDuration)
	registry.MustRegister(m.authFailures)
	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		startedAt := time.Now()
		c.Next()

		status := c.Writer.Status()
		m.requestsTotal.WithLabelValues(c.Request.Method, path, fmt.Sprintf("%d", status), statusClass(status)).Inc()
		m.requestDuration.WithLabelValues(c.Request.Method, path).Observe(time.Since(startedAt).Seconds())
	}
}

func (m *Metrics) IncAuthFailure() {
	m.authFailures.Inc()
}

func statusClass(status int) string {
	switch {
	case status >= 200 && status < 300:
		return "2xx"
	case status >= 300 && status < 400:
		return "3xx"
	case status >= 400 && status < 500:
		return "4xx"
	default:
		return "5xx"
	}
}
