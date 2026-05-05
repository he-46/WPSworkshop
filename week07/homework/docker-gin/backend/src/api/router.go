package api

import (
	"github.com/gin-gonic/gin"

	"english-learning/src/controller"
	"english-learning/src/middleware"
)

// SetupRouter initializes the Gin router with all routes.
// IMPORTANT: No CORS middleware is added. CORS should be handled by the
// frontend reverse proxy (Nginx) in production.
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Public routes - no authentication required
	api := r.Group("/api")
	{
		api.POST("/register", controller.Register)
		api.POST("/login", controller.Login)
	}

	// Private routes - require JWT authentication
	private := r.Group("/api")
	private.Use(middleware.AuthMiddleware())
	{
		private.GET("/word/query", controller.QueryWord)
		private.POST("/word/save", controller.SaveWord)
		private.GET("/words", controller.ListWords)
		private.DELETE("/word/:id", controller.DeleteWord)
	}

	return r
}
