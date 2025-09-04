package handlers

import (
	"net/http"
	"myproject/models"
	"myproject/database"
	"github.com/gin-gonic/gin"
)

func GetAccessLogs(c *gin.Context) {
	var logs []models.AccessLog

	// Ambil data dari database
	if err := database.DB.Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve access logs"})
		return
	}

	// Berikan response dalam format JSON
	c.JSON(http.StatusOK, logs)
}