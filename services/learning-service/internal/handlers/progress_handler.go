package handlers

import (
	"errors"
	"net/http"

	"learning-service/internal/models"
	"learning-service/internal/services"

	"github.com/gin-gonic/gin"
)

type ProgressHandler struct {
	service services.LearningService
}

func NewProgressHandler(service services.LearningService) *ProgressHandler {
	return &ProgressHandler{service: service}
}

func (h *ProgressHandler) GetProgress(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	courseID := c.Param("courseId")

	progress, err := h.service.GetProgress(c.Request.Context(), userID, courseID)
	if err != nil {
		if errors.Is(err, services.ErrProgressNotFound) {
			c.JSON(http.StatusOK, models.StudentProgress{
				UserID:          userID,
				CourseID:        courseID,
				ProgressPercent: 0,
				IsCompleted:     false,
			})
			return
		}
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, progress)
}

func (h *ProgressHandler) CompleteLesson(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	courseID := c.Param("courseId")
	lessonID := c.Param("lessonId")

	result, err := h.service.CompleteLesson(c.Request.Context(), userID, courseID, lessonID)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ProgressHandler) ListAllProgress(c *gin.Context) {
	role := toString(mustGet(c, "user_role"))
	courseID := c.Param("courseId")

	progress, err := h.service.ListAllProgress(c.Request.Context(), role, courseID)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, progress)
}

func (h *ProgressHandler) ListCompletions(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	courseID := c.Param("courseId")

	completions, err := h.service.ListCompletions(c.Request.Context(), userID, courseID)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, completions)
}

func writeLearningError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrNotFound),
		errors.Is(err, services.ErrQuizNotFound),
		errors.Is(err, services.ErrProgressNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrAttemptsExhausted):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func mustGet(c *gin.Context, key string) any {
	value, _ := c.Get(key)
	return value
}
