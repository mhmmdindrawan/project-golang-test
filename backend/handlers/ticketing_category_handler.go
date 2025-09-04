package handlers

import (
	"net/http"
	"myproject/models"
	"myproject/database"
	"github.com/gin-gonic/gin"
)

func GetTicketingCategories(c *gin.Context) {
	var categories []models.TicketingCategory
	database.DB.Find(&categories)
	c.JSON(http.StatusOK, categories)
}

func GetTicketingCategoryByID(c *gin.Context) {
	id := c.Param("id")
	var category models.TicketingCategory
	if err := database.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ticketing category not found"})
		return
	}
	c.JSON(http.StatusOK, category)
}

func CreateTicketingCategory(c *gin.Context) {
	var category models.TicketingCategory
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&category)
	c.JSON(http.StatusCreated, category)
}

func UpdateTicketingCategory(c *gin.Context) {
	id := c.Param("id")
	var category models.TicketingCategory
	if err := database.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ticketing category not found"})
		return
	}
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Save(&category)
	c.JSON(http.StatusOK, category)
}

func DeleteTicketingCategory(c *gin.Context) {
	id := c.Param("id")
	var category models.TicketingCategory
	if err := database.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ticketing category not found"})
		return
	}
	database.DB.Delete(&category)
	c.JSON(http.StatusOK, gin.H{"message": "Ticketing category deleted"})
}