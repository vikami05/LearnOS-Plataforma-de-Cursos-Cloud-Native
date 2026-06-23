package routes

import (
	"log/slog"

	"learning-service/internal/handlers"
	"learning-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	ProgressHandler    *handlers.ProgressHandler
	QuizHandler        *handlers.QuizHandler
	CertificateHandler *handlers.CertificateHandler
	HealthHandler      *handlers.HealthHandler
	MetricsHandler     gin.HandlerFunc
	MetricsMiddleware  gin.HandlerFunc
	Logger             *slog.Logger
	JWTMiddleware      gin.HandlerFunc
}

func NewRouter(deps Dependencies) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(deps.MetricsMiddleware)
	router.Use(middleware.RequestLogger(deps.Logger))

	router.GET("/metrics", deps.MetricsHandler)
	router.GET("/healthz", deps.HealthHandler.Health)

	api := router.Group("/api/v1")
	{
		progress := api.Group("/progress")
		progress.Use(deps.JWTMiddleware)
		{
			progress.GET("/:courseId", deps.ProgressHandler.GetProgress)
			progress.GET("/:courseId/completions", deps.ProgressHandler.ListCompletions)
			progress.POST("/:courseId/lessons/:lessonId/complete", deps.ProgressHandler.CompleteLesson)
		}

		instructor := api.Group("/instructor")
		instructor.Use(deps.JWTMiddleware)
		{
			instructor.GET("/courses/:courseId/progress", deps.ProgressHandler.ListAllProgress)
		}

		courseQuizzes := api.Group("/courses/:courseId/quizzes")
		courseQuizzes.GET("", deps.QuizHandler.List)
		courseQuizzes.Use(deps.JWTMiddleware)
		courseQuizzes.POST("", deps.QuizHandler.Create)

		quizzes := api.Group("/quizzes/:quizId")
		quizzes.GET("", deps.QuizHandler.GetByID)
		quizzes.Use(deps.JWTMiddleware)
		quizzes.PUT("", deps.QuizHandler.Update)
		quizzes.DELETE("", deps.QuizHandler.Delete)
		quizzes.POST("/attempts", deps.QuizHandler.SubmitAttempt)
		quizzes.GET("/attempts", deps.QuizHandler.ListAttempts)
		quizzes.GET("/questions", deps.QuizHandler.ListQuestions)
		quizzes.POST("/questions", deps.QuizHandler.CreateQuestion)

		questions := api.Group("/questions/:questionId")
		questions.Use(deps.JWTMiddleware)
		questions.DELETE("", deps.QuizHandler.DeleteQuestion)
		questions.GET("/options", deps.QuizHandler.ListOptions)
		questions.POST("/options", deps.QuizHandler.CreateOption)

		certificates := api.Group("/certificates")
		certificates.Use(deps.JWTMiddleware)
		{
			certificates.GET("", deps.CertificateHandler.ListMyCertificates)
			certificates.GET("/:id", deps.CertificateHandler.GetCertificate)
			certificates.POST("/courses/:courseId", deps.CertificateHandler.IssueCertificate)
			certificates.GET("/courses/:courseId/download", deps.CertificateHandler.DownloadCertificate)
		}
	}

	return router
}
