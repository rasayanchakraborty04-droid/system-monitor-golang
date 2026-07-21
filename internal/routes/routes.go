package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rasayanchakraborty/system-monitor-api/internal/handlers"
)

// SetupRoutes configures all the API routes
// This function is called in main to register all endpoints
func SetupRoutes(router *gin.Engine) {
	// Health check endpoint - used for load balancer health checks
	router.GET("/health", handlers.HealthHandler)

	// Placeholder for root endpoint - will return project info in the next phase
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "System Monitor API - Phase 1"})
	})

	// Placeholder for system metrics endpoint - will return all metrics in the next phase
	router.GET("/system", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "System metrics endpoint - Coming soon in Phase 2"})
	})

	// Placeholder for Prometheus metrics - will be implemented with actual Prometheus integration later
	router.GET("/metrics", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Prometheus metrics - Coming later"})
	})
}
