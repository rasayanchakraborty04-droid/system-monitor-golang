package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rasayanchakraborty/system-monitor-api/internal/models"
)

// HealthHandler handles the GET /health endpoint
// It returns a simple health check response indicating the API is running
func HealthHandler(c *gin.Context) {
	response := models.HealthResponse{
		Status: "healthy",
	}
	c.JSON(http.StatusOK, response)
}
