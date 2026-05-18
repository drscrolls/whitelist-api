package main

import (
	"log"
	"os"

	"whitelist/config"
	"whitelist/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Notice: Running application configuration without custom local .env file settings")
	}

	// 1. Connect to MongoDB
	config.ConnectDB()

	// 2. Start the background routine thread
	config.StartExpiredCleaner()

	router := gin.Default()
	routes.SetupRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// log.Printf("Microservice engine ru nning smoothly on Port %s", port)
	router.Run(":" + port)
}
