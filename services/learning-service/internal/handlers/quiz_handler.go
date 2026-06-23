package handlers

import (
	"net/http"

	"learning-service/internal/models"
	"learning-service/internal/services"

	"github.com/gin-gonic/gin"
)

type QuizHandler struct {
	service services.LearningService
}

func NewQuizHandler(service services.LearningService) *QuizHandler {
	return &QuizHandler{service: service}
}

func (h *QuizHandler) List(c *gin.Context) {
	quizzes, err := h.service.ListQuizzes(c.Request.Context(), c.Param("courseId"))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, quizzes)
}

func (h *QuizHandler) GetByID(c *gin.Context) {
	quiz, err := h.service.GetQuizByID(c.Request.Context(), c.Param("quizId"))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, quiz)
}

func (h *QuizHandler) Create(c *gin.Context) {
	var req models.CreateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	quiz, err := h.service.CreateQuiz(c.Request.Context(), userID, role, c.Param("courseId"), req)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, quiz)
}

func (h *QuizHandler) Update(c *gin.Context) {
	var req models.UpdateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	quiz, err := h.service.UpdateQuiz(c.Request.Context(), userID, role, c.Param("quizId"), req)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, quiz)
}

func (h *QuizHandler) Delete(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	if err := h.service.DeleteQuiz(c.Request.Context(), userID, role, c.Param("quizId")); err != nil {
		writeLearningError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *QuizHandler) SubmitAttempt(c *gin.Context) {
	var req models.SubmitAttemptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))

	attempt, err := h.service.SubmitAttempt(c.Request.Context(), userID, c.Param("quizId"), req)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, attempt)
}

func (h *QuizHandler) ListAttempts(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))

	attempts, err := h.service.ListAttempts(c.Request.Context(), userID, c.Param("quizId"))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, attempts)
}

func (h *QuizHandler) ListQuestions(c *gin.Context) {
	questions, err := h.service.ListQuestions(c.Request.Context(), c.Param("quizId"))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, questions)
}

func (h *QuizHandler) CreateQuestion(c *gin.Context) {
	var req models.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	question, err := h.service.CreateQuestion(c.Request.Context(), userID, role, c.Param("quizId"), req)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, question)
}

func (h *QuizHandler) DeleteQuestion(c *gin.Context) {
	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	if err := h.service.DeleteQuestion(c.Request.Context(), userID, role, c.Param("questionId")); err != nil {
		writeLearningError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *QuizHandler) ListOptions(c *gin.Context) {
	options, err := h.service.ListOptions(c.Request.Context(), c.Param("questionId"))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusOK, options)
}

func (h *QuizHandler) CreateOption(c *gin.Context) {
	var req models.CreateOptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := toString(mustGet(c, "user_id"))
	role := toString(mustGet(c, "user_role"))

	option, err := h.service.CreateOption(c.Request.Context(), userID, role, c.Param("questionId"), req)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, option)
}
