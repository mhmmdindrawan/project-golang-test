package main

import (
	"log"
	"myproject/database"
	"myproject/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Inisialisasi koneksi database
	database.InitDB()

	// Buat router Gin
	router := gin.Default()

	// Setup routes
	routes.SetupRoutes(router)

	// Jalankan server
	log.Println("Server is running on port 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
