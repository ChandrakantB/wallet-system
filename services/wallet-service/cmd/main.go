package main

import (
	"fmt"
	"log"
	"os"

	"wallet-service/internal/database"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"wallet-service/internal/handler"

	"wallet-service/internal/middleware"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	database.ConnectPostgres()
	database.ConnectRedis()

	router := gin.Default()

	

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "wallet service running",
		})
	})
	router.POST("/signup", handler.Signup)

	router.POST("/login", handler.Login)

	protected := router.Group("/api")

protected.Use(middleware.AuthMiddleware())

protected.GET("/profile", handler.Profile)

protected.GET("/wallet/balance", handler.GetBalance)
protected.POST("/wallet/deposit", handler.Deposit)

	port := os.Getenv("PORT")

	fmt.Println("Wallet service running on port", port)

	router.Run(":" + port)
}