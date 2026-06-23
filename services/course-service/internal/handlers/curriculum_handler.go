package handlers

import (
	"errors"
	"net/http"

	"course-service/internal/models"
	"course-service/internal/services"

	"github.com/gin-gonic/gin"
)

type ModuleHandler struct {
	service services.CourseService
}

type LessonHandler struct {
	service services.CourseService
}

type MaterialHandler struct {
	service services.CourseService
}

func NewModuleHandler(service services.CourseService) *ModuleHandler {
	return &ModuleHandler{service: service}
}

func NewLessonHandler(service services.CourseService) *LessonHandler {
	return &LessonHandler{service: service}
}

func NewMaterialHandler(service services.CourseService) *MaterialHandler {
	return &MaterialHandler{service: service}
}

func (h *ModuleHandler) List(c *gin.Context) {
	modules, err := h.service.ListModules(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, modules)
}

func (h *ModuleHandler) GetByID(c *gin.Context) {
	module, err := h.service.GetModuleByID(c.Request.Context(), c.Param("moduleId"))
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, module)
}

func (h *ModuleHandler) Create(c *gin.Context) {
	var req models.CreateModuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	module, err := h.service.CreateModule(c.Request.Context(), userID, role, c.Param("id"), req)
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusCreated, module)
}

func (h *ModuleHandler) Update(c *gin.Context) {
	var req models.UpdateModuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	module, err := h.service.UpdateModule(c.Request.Context(), userID, role, c.Param("moduleId"), req)
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, module)
}

func (h *ModuleHandler) Delete(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	if err := h.service.DeleteModule(c.Request.Context(), userID, role, c.Param("moduleId")); err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *LessonHandler) CountByCourse(c *gin.Context) {
	count, err := h.service.CountLessonsByCourseID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *LessonHandler) List(c *gin.Context) {
	lessons, err := h.service.ListLessons(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, lessons)
}

func (h *LessonHandler) GetByID(c *gin.Context) {
	lesson, err := h.service.GetLessonByID(c.Request.Context(), c.Param("lessonId"))
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, lesson)
}

func (h *LessonHandler) Create(c *gin.Context) {
	var req models.CreateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	lesson, err := h.service.CreateLesson(c.Request.Context(), userID, role, c.Param("id"), req)
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusCreated, lesson)
}

func (h *LessonHandler) Update(c *gin.Context) {
	var req models.UpdateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	lesson, err := h.service.UpdateLesson(c.Request.Context(), userID, role, c.Param("lessonId"), req)
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, lesson)
}

func (h *LessonHandler) Delete(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	if err := h.service.DeleteLesson(c.Request.Context(), userID, role, c.Param("lessonId")); err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *MaterialHandler) List(c *gin.Context) {
	materials, err := h.service.ListMaterials(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, materials)
}

func (h *MaterialHandler) GetByID(c *gin.Context) {
	material, err := h.service.GetMaterialByID(c.Request.Context(), c.Param("materialId"))
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, material)
}

func (h *MaterialHandler) Create(c *gin.Context) {
	var req models.CreateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	material, err := h.service.CreateMaterial(c.Request.Context(), userID, role, c.Param("id"), req)
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusCreated, material)
}

func (h *MaterialHandler) Update(c *gin.Context) {
	var req models.UpdateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	material, err := h.service.UpdateMaterial(c.Request.Context(), userID, role, c.Param("materialId"), req)
	if err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.JSON(http.StatusOK, material)
}

func (h *MaterialHandler) Delete(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	if err := h.service.DeleteMaterial(c.Request.Context(), userID, role, c.Param("materialId")); err != nil {
		writeCurriculumError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeCurriculumError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrCourseNotFound),
		errors.Is(err, services.ErrModuleNotFound),
		errors.Is(err, services.ErrLessonNotFound),
		errors.Is(err, services.ErrMaterialNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
