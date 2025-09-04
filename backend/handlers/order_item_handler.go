package handlers

import (
	"net/http"
	"myproject/models"
	"myproject/database"
	"github.com/gin-gonic/gin"
)

func GetOrderItems(c *gin.Context) {
	var items []models.OrderItem
	database.DB.Find(&items)
	c.JSON(http.StatusOK, items)
}

func GetOrderItemByID(c *gin.Context) {
	id := c.Param("id")
	var item models.OrderItem
	if err := database.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order item not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func CreateOrderItem(c *gin.Context) {
	var item models.OrderItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&item)
	c.JSON(http.StatusCreated, item)
}

func UpdateOrderItem(c *gin.Context) {
	id := c.Param("id")
	var item models.OrderItem
	if err := database.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order item not found"})
		return
	}
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Save(&item)
	c.JSON(http.StatusOK, item)
}

func DeleteOrderItem(c *gin.Context) {
	id := c.Param("id")
	var item models.OrderItem
	if err := database.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order item not found"})
		return
	}
	database.DB.Delete(&item)
	c.JSON(http.StatusOK, gin.H{"message": "Order item deleted"})
}