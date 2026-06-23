package routes

import (
	"liveness-detection/backend/internal/handler"
	"liveness-detection/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(regHandler *handler.RegistrationHandler, verHandler *handler.VerificationHandler, uploadDir string) *gin.Engine {
	r := gin.Default()

	// Global Middleware
	r.Use(middleware.CORS())

	// Serve uploaded images statically
	r.Static("/uploads", uploadDir)

	// API v1 group
	api := r.Group("/api/v1")
	{
		api.POST("/register", regHandler.Register)
		api.POST("/verification/start", verHandler.StartSession)
		api.POST("/verification", verHandler.Verify)
		api.GET("/verification/:id", verHandler.GetResult)
	}

	return r
}
