package routes

import (
	"log/slog"

	"api-gateway/internal/handlers"
	"api-gateway/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	HealthHandler     *handlers.HealthHandler
	MetricsHandler    gin.HandlerFunc
	MetricsMiddleware gin.HandlerFunc
	Logger            *slog.Logger
	JWTMiddleware     gin.HandlerFunc
	CORS              gin.HandlerFunc
	RateLimiter       gin.HandlerFunc
	PublicProxy       gin.HandlerFunc
	ProtectedProxy    gin.HandlerFunc
	CourseProxy       gin.HandlerFunc
	LearningProxy     gin.HandlerFunc
}

func NewRouter(deps Dependencies) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(deps.CORS)
	router.Use(deps.MetricsMiddleware)
	router.Use(middleware.RequestLogger(deps.Logger))

	_ = router.SetTrustedProxies(nil)

	router.GET("/metrics", deps.MetricsHandler)
	router.GET("/healthz", deps.HealthHandler.Health)

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.Any("", deps.PublicProxy)
			auth.Any("/*path", deps.PublicProxy)
		}

		courses := api.Group("/courses")
		{
			courses.GET("", deps.CourseProxy)
			courses.GET("/:id", deps.CourseProxy)
			courses.GET("/:id/modules", deps.CourseProxy)
			courses.GET("/:id/modules/:moduleId", deps.CourseProxy)
			courses.Use(deps.RateLimiter)
			courses.Use(deps.JWTMiddleware)
			courses.POST("", deps.CourseProxy)
			courses.PUT("/:id", deps.CourseProxy)
			courses.DELETE("/:id", deps.CourseProxy)
			courses.POST("/:id/modules", deps.CourseProxy)
			courses.PUT("/:id/modules/:moduleId", deps.CourseProxy)
			courses.DELETE("/:id/modules/:moduleId", deps.CourseProxy)
		}

		modules := api.Group("/modules")
		{
			modules.GET("/:id/lessons", deps.CourseProxy)
			modules.GET("/:id/lessons/:lessonId", deps.CourseProxy)
			modules.Use(deps.RateLimiter)
			modules.Use(deps.JWTMiddleware)
			modules.POST("/:id/lessons", deps.CourseProxy)
			modules.PUT("/:id/lessons/:lessonId", deps.CourseProxy)
			modules.DELETE("/:id/lessons/:lessonId", deps.CourseProxy)
		}

		lessons := api.Group("/lessons")
		{
			lessons.GET("/:id/materials", deps.CourseProxy)
			lessons.GET("/:id/materials/:materialId", deps.CourseProxy)
			lessons.Use(deps.RateLimiter)
			lessons.Use(deps.JWTMiddleware)
			lessons.POST("/:id/materials", deps.CourseProxy)
			lessons.PUT("/:id/materials/:materialId", deps.CourseProxy)
			lessons.DELETE("/:id/materials/:materialId", deps.CourseProxy)
		}

		me := api.Group("")
		me.Use(deps.RateLimiter)
		me.Use(deps.JWTMiddleware)
		{
			me.GET("/me", deps.ProtectedProxy)
			me.GET("/users/:id", deps.ProtectedProxy)
		}

		progress := api.Group("/progress")
		progress.Use(deps.RateLimiter)
		progress.Use(deps.JWTMiddleware)
		{
			progress.GET("/:courseId", deps.LearningProxy)
			progress.GET("/:courseId/completions", deps.LearningProxy)
			progress.POST("/:courseId/lessons/:lessonId/complete", deps.LearningProxy)
		}

		courseQuizzes := api.Group("/courses/:id/quizzes")
		courseQuizzes.GET("", deps.LearningProxy)
		courseQuizzes.Use(deps.RateLimiter)
		courseQuizzes.Use(deps.JWTMiddleware)
		courseQuizzes.POST("", deps.LearningProxy)

		quizzes := api.Group("/quizzes/:quizId")
		quizzes.GET("", deps.LearningProxy)
		quizzes.Use(deps.RateLimiter)
		quizzes.Use(deps.JWTMiddleware)
		{
			quizzes.PUT("", deps.LearningProxy)
			quizzes.DELETE("", deps.LearningProxy)
			quizzes.POST("/attempts", deps.LearningProxy)
			quizzes.GET("/attempts", deps.LearningProxy)
			quizzes.GET("/questions", deps.LearningProxy)
			quizzes.POST("/questions", deps.LearningProxy)
		}

		instructor := api.Group("/instructor")
		instructor.Use(deps.RateLimiter)
		instructor.Use(deps.JWTMiddleware)
		{
			instructor.GET("/courses/:courseId/progress", deps.LearningProxy)
		}

		questions := api.Group("/questions/:questionId")
		questions.Use(deps.RateLimiter)
		questions.Use(deps.JWTMiddleware)
		{
			questions.DELETE("", deps.LearningProxy)
			questions.GET("/options", deps.LearningProxy)
			questions.POST("/options", deps.LearningProxy)
		}

		certificates := api.Group("/certificates")
		certificates.Use(deps.RateLimiter)
		certificates.Use(deps.JWTMiddleware)
		{
			certificates.GET("", deps.LearningProxy)
			certificates.GET("/:id", deps.LearningProxy)
			certificates.POST("/courses/:courseId", deps.LearningProxy)
			certificates.GET("/courses/:courseId/download", deps.LearningProxy)
		}

		protected := api.Group("/private")
		protected.Use(deps.RateLimiter)
		protected.Use(deps.JWTMiddleware)
		{
			protected.Any("", deps.ProtectedProxy)
			protected.Any("/*path", deps.ProtectedProxy)
		}
	}

	return router
}
