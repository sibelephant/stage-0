package router

import (
	"stage-0/internal/config"
	"stage-0/internal/handler"
	"stage-0/internal/middleware"
	"stage-0/internal/service"

	"github.com/gin-gonic/gin"
)

// Setup configures and returns the Gin router with all routes
func Setup(cfg *config.Config) *gin.Engine {
	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	router := gin.Default()

	// Apply middleware
	router.Use(middleware.CORS())

	// Initialize services
	catFactService := service.NewCatFactService()

	// Initialize handlers
	profileHandler := handler.NewProfileHandler(catFactService, cfg)
	healthHandler := handler.NewHealthHandler()

	// Register routes
	router.GET("/me", profileHandler.GetProfile)
	router.GET("/health", healthHandler.CheckHealth)

	return router
}
