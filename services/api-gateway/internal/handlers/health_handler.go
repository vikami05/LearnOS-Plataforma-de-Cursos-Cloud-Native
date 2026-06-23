package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	authServiceURL string
	client         *http.Client
}

func NewHealthHandler(authServiceURL string, timeout time.Duration) *HealthHandler {
	return &HealthHandler{
		authServiceURL: strings.TrimRight(authServiceURL, "/"),
		client:         &http.Client{Timeout: timeout},
	}
}

func (h *HealthHandler) Health(c *gin.Context) {
	dep := gin.H{"status": "up"}
	resp, err := h.client.Get(h.authServiceURL + "/healthz")
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "degraded",
			"service": "api-gateway",
			"dependencies": gin.H{
				"auth-service": gin.H{"status": "down"},
			},
		})
		return
	}
	_ = resp.Body.Close()
	dep["status"] = "up"

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "api-gateway",
		"dependencies": gin.H{
			"auth-service": dep,
		},
	})
}
