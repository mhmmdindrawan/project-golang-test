package handlers

import (
	"net/http"
	"myproject/models"
	"myproject/database"
	"github.com/gin-gonic/gin"
)

func GetPayments(c *gin.Context) {
	var payments []models.Payment
	database.DB.Find(&payments)
	c.JSON(http.StatusOK, payments)
}

func GetPaymentByID(c *gin.Context) {
	id := c.Param("id")
	var payment models.Payment
	if err := database.DB.First(&payment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}
	c.JSON(http.StatusOK, payment)
}

func CreatePayment(c *gin.Context) {
	var payment models.Payment
	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&payment)
	c.JSON(http.StatusCreated, payment)
}

func UpdatePayment(c *gin.Context) {
	id := c.Param("id")
	var payment models.Payment
	if err := database.DB.First(&payment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}
	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Save(&payment)
	c.JSON(http.StatusOK, payment)
}

func DeletePayment(c *gin.Context) {
	id := c.Param("id")
	var payment models.Payment
	if err := database.DB.First(&payment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}
	database.DB.Delete(&payment)
	c.JSON(http.StatusOK, gin.H{"message": "Payment deleted"})
}