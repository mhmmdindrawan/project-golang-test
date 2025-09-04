package handlers

import (
	"net/http"
	"myproject/models"
	"myproject/database"
	"github.com/gin-gonic/gin"
)

func GetPartners(c *gin.Context) {
	var partners []models.Partner
	database.DB.Find(&partners)
	c.JSON(http.StatusOK, partners)
}

func GetPartnerByID(c *gin.Context) {
	id := c.Param("id")
	var partner models.Partner
	if err := database.DB.First(&partner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Partner not found"})
		return
	}
	c.JSON(http.StatusOK, partner)
}

func CreatePartner(c *gin.Context) {
	var partner models.Partner
	if err := c.ShouldBindJSON(&partner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&partner)
	c.JSON(http.StatusCreated, partner)
}

func UpdatePartner(c *gin.Context) {
	id := c.Param("id")
	var partner models.Partner
	if err := database.DB.First(&partner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Partner not found"})
		return
	}
	if err := c.ShouldBindJSON(&partner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Save(&partner)
	c.JSON(http.StatusOK, partner)
}

func DeletePartner(c *gin.Context) {
	id := c.Param("id")
	var partner models.Partner
	if err := database.DB.First(&partner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Partner not found"})
		return
	}
	database.DB.Delete(&partner)
	c.JSON(http.StatusOK, gin.H{"message": "Partner deleted"})
}