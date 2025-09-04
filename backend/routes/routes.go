package routes

import (
	"myproject/handlers"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// Set up CORS using the gin-contrib/cors package
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://192.168.1.1", "https://192.168.1.1"}, // Perbaiki format AllowOrigins
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Define routes
	router.POST("/login", handlers.LoginHandler)
	router.GET("/users", handlers.GetUsersHandler)
	router.OPTIONS("/login", func(c *gin.Context) {
		c.Status(http.StatusOK) // Tanggapi request OPTIONS dengan status 200 OK
	})

	// Tambahkan route lain jika diperlukan
	// router.GET("/api/users", handlers.GetUsersHandler)
	// router.GET("/api/orders", handlers.GetOrdersHandler)
}
