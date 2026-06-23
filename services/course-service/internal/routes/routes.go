package routes

import (
	"log/slog"

	"course-service/internal/handlers"
	"course-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	CourseHandler     *handlers.CourseHandler
	ModuleHandler     *handlers.ModuleHandler
	LessonHandler     *handlers.LessonHandler
	MaterialHandler   *handlers.MaterialHandler
	HealthHandler     *handlers.HealthHandler
	MetricsHandler    gin.HandlerFunc
	MetricsMiddleware gin.HandlerFunc
	Logger            *slog.Logger
	JWTMiddleware     gin.HandlerFunc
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
		courses := api.Group("/courses")
		{
			courses.GET("", deps.CourseHandler.List)
			courses.GET("/:id", deps.CourseHandler.GetByID)
			courses.GET("/:id/modules", deps.ModuleHandler.List)
			courses.GET("/:id/modules/:moduleId", deps.ModuleHandler.GetByID)
			courses.GET("/:id/lessons/count", deps.LessonHandler.CountByCourse)
			courses.Use(deps.JWTMiddleware)
			courses.POST("", deps.CourseHandler.Create)
			courses.PUT("/:id", deps.CourseHandler.Update)
			courses.DELETE("/:id", deps.CourseHandler.Delete)
			courses.POST("/:id/modules", deps.ModuleHandler.Create)
			courses.PUT("/:id/modules/:moduleId", deps.ModuleHandler.Update)
			courses.DELETE("/:id/modules/:moduleId", deps.ModuleHandler.Delete)
		}

		modules := api.Group("/modules")
		{
			modules.GET("/:id/lessons", deps.LessonHandler.List)
			modules.GET("/:id/lessons/:lessonId", deps.LessonHandler.GetByID)
			modules.Use(deps.JWTMiddleware)
			modules.POST("/:id/lessons", deps.LessonHandler.Create)
			modules.PUT("/:id/lessons/:lessonId", deps.LessonHandler.Update)
			modules.DELETE("/:id/lessons/:lessonId", deps.LessonHandler.Delete)
		}

		lessons := api.Group("/lessons")
		{
			lessons.GET("/:id/materials", deps.MaterialHandler.List)
			lessons.GET("/:id/materials/:materialId", deps.MaterialHandler.GetByID)
			lessons.Use(deps.JWTMiddleware)
			lessons.POST("/:id/materials", deps.MaterialHandler.Create)
			lessons.PUT("/:id/materials/:materialId", deps.MaterialHandler.Update)
			lessons.DELETE("/:id/materials/:materialId", deps.MaterialHandler.Delete)
		}
	}

	return router
}
