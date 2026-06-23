package observability

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	requestsTotal    *prometheus.CounterVec
	requestDuration  *prometheus.HistogramVec
	authFailures     prometheus.Counter
}

func NewMetrics() *Metrics {
	return &Metrics{
		requestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "learning_service_requests_total",
				Help: "Total requests to learning-service",
			},
			[]string{"method", "path", "status"},
		),
		requestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "learning_service_request_duration_seconds",
				Help:    "Request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),
		authFailures: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "learning_service_auth_failures_total",
				Help: "Total authentication failures",
			},
		),
	}
}

func (m *Metrics) IncAuthFailure() {
	m.authFailures.Inc()
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.Handler()
}

func (m *Metrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "" {
			path = "unknown"
		}
		timer := prometheus.NewTimer(m.requestDuration.WithLabelValues(c.Request.Method, path))
		defer timer.ObserveDuration()

		c.Next()

		status := c.Writer.Status()
		m.requestsTotal.WithLabelValues(c.Request.Method, path, http.StatusText(status)).Inc()
	}
}
