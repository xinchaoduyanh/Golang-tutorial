package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Get port from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Get environment
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// Set Gin mode
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
			"env":       env,
		})
	})

	// API endpoint
	r.GET("/", func(c *gin.Context) {
		hostname, _ := os.Hostname()
		c.JSON(http.StatusOK, gin.H{
			"message":  "Hello from Docker!",
			"hostname": hostname,
			"env":      env,
		})
	})

	r.GET("/api/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"app":     "Go Docker Demo",
			"version": "1.0.0",
			"go":      "1.21",
		})
	})

	log.Printf("🚀 Server starting on port %s (env: %s)", port, env)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
	fmt.Println("Server stopped")
}
