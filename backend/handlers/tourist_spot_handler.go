package handlers

import (
	"net/http"
	"myproject/models"
	"myproject/database"
	"github.com/gin-gonic/gin"
)

func GetTouristSpots(c *gin.Context) {
	var spots []models.TouristSpot
	database.DB.Find(&spots)
	c.JSON(http.StatusOK, spots)
}

func GetTouristSpotByID(c *gin.Context) {
	id := c.Param("id")
	var spot models.TouristSpot
	if err := database.DB.First(&spot, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tourist spot not found"})
		return
	}
	c.JSON(http.StatusOK, spot)
}

func CreateTouristSpot(c *gin.Context) {
	var spot models.TouristSpot
	if err := c.ShouldBindJSON(&spot); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&spot)
	c.JSON(http.StatusCreated, spot)
}

func UpdateTouristSpot(c *gin.Context) {
	id := c.Param("id")
	var spot models.TouristSpot
	if err := database.DB.First(&spot, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tourist spot not found"})
		return
	}
	if err := c.ShouldBindJSON(&spot); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Save(&spot)
	c.JSON(http.StatusOK, spot)
}

func DeleteTouristSpot(c *gin.Context) {
	id := c.Param("id")
	var spot models.TouristSpot
	if err := database.DB.First(&spot, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tourist spot not found"})
		return
	}
	database.DB.Delete(&spot)
	c.JSON(http.StatusOK, gin.H{"message": "Tourist spot deleted"})
}