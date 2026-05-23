package main

import (
	"log"
	"os"

	"pensionapp/backend/database"
	"pensionapp/backend/middleware"
	"pensionapp/backend/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	log.Println("Starting Pension Service...")

	if err := database.Connect(database.GetDSN()); err != nil {
		log.Fatal("Database connection failed:", err)
	}

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/api/pension/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "pension"})
	})

	routes.SetupRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Pension Service running on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Server failed:", err)
	}
}
