package main

import (
	"log"

	"car_inventory/config"
	"car_inventory/handlers"
	"car_inventory/middlewares"
	"car_inventory/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to DB (no return value expected)
	config.ConnectDB()

	// Run migrations
	if err := config.GetDB().AutoMigrate(&models.Car{}); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	// Initialize Gin
	r := gin.Default()

	// Global middlewares
	r.Use(middlewares.SecurityMiddleware())
	r.Use(middlewares.LoggerMiddleware())
	r.Use(middlewares.AuthMiddleware())

	// Health check route
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Cars CRUD routes
	r.GET("/cars", handlers.GetCars)
	r.POST("/cars", handlers.AddCar)
	r.GET("/cars/:id", handlers.GetCar)
	r.PUT("/cars/:id", handlers.UpdateCar)
	r.DELETE("/cars/:id", handlers.DeleteCar)

	// Start server
	log.Println("Server running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
