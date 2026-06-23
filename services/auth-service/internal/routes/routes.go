package routes

import (
	"auth-service/internal/handlers"
	"auth-service/internal/middleware"

	"log/slog"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	AuthHandler    *handlers.AuthHandler
	HealthHandler  *handlers.HealthHandler
	AuthMiddleware gin.HandlerFunc
	AllowedOrigins []string
	Logger         *slog.Logger
}

func NewRouter(deps Dependencies) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	if deps.Logger != nil {
		router.Use(middleware.RequestLogger(deps.Logger))
	}
	router.Use(middleware.CORS(deps.AllowedOrigins))

	router.GET("/healthz", deps.HealthHandler.Health)

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", deps.AuthHandler.Register)
			auth.POST("/login", deps.AuthHandler.Login)
			auth.POST("/refresh", deps.AuthHandler.Refresh)
		}

		api.GET("/me", deps.AuthMiddleware, deps.AuthHandler.Me)
		api.GET("/users/:id", deps.AuthMiddleware, deps.AuthHandler.GetUser)
	}

	return router
}
