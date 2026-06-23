package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"learning-service/internal/services"

	"github.com/gin-gonic/gin"
)

type CertificateHandler struct {
	service services.LearningService
}

func NewCertificateHandler(service services.LearningService) *CertificateHandler {
	return &CertificateHandler{service: service}
}

func (h *CertificateHandler) ListMyCertificates(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))

	certs, err := h.service.ListMyCertificates(c.Request.Context(), userID)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, certs)
}

func (h *CertificateHandler) GetCertificate(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	certID := c.Param("id")

	cert, err := h.service.GetCertificate(c.Request.Context(), userID, certID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "certificate not found"})
			return
		}
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, cert)
}

func (h *CertificateHandler) DownloadCertificate(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	courseID := c.Param("courseId")

	data, filename, err := h.service.DownloadCertificate(c.Request.Context(), userID, courseID)
	if err != nil {
		c.Error(err)
		writeLearningError(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Header("Content-Type", "application/pdf")
	c.Data(http.StatusOK, "application/pdf", data)
}

func (h *CertificateHandler) IssueCertificate(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	courseID := c.Param("courseId")
	firstName := toString(mustGet(c, "user_first_name"))
	lastName := toString(mustGet(c, "user_last_name"))

	cert, err := h.service.IssueCertificate(c.Request.Context(), userID, courseID, firstName, lastName)
	if err != nil {
		c.Error(err) // logs the error to the default logger
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, cert)
}
