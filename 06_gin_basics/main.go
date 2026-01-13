package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================
// DATA MODELS
// ============================================

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name" binding:"required,min=2"`
	Email     string    `json:"email" binding:"required,email"`
	Age       int       `json:"age" binding:"gte=0,lte=150"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateUserInput struct {
	Name  string `json:"name" binding:"required,min=2"`
	Email string `json:"email" binding:"required,email"`
	Age   int    `json:"age" binding:"gte=0,lte=150"`
}

type UpdateUserInput struct {
	Name  string `json:"name" binding:"omitempty,min=2"`
	Email string `json:"email" binding:"omitempty,email"`
	Age   int    `json:"age" binding:"omitempty,gte=0,lte=150"`
}

// In-memory database (demo)
var users = []User{
	{ID: 1, Name: "John Doe", Email: "john@example.com", Age: 25, CreatedAt: time.Now()},
	{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Age: 30, CreatedAt: time.Now()},
}
var nextID = 3

// ============================================
// MAIN
// ============================================

func main() {
	// Tạo Gin router
	// gin.Default() = có Logger và Recovery middleware
	r := gin.Default()

	// ============================================
	// BASIC ROUTING
	// ============================================

	// GET request
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to Go + Gin API!",
			"version": "1.0.0",
		})
	})

	// GET với path parameter
	r.GET("/hello/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name + "!",
		})
	})

	// GET với query parameters
	// /search?q=golang&page=1&limit=10
	r.GET("/search", func(c *gin.Context) {
		query := c.Query("q")                      // Required
		page := c.DefaultQuery("page", "1")        // With default
		limit := c.DefaultQuery("limit", "10")

		c.JSON(http.StatusOK, gin.H{
			"query": query,
			"page":  page,
			"limit": limit,
		})
	})

	// ============================================
	// RESTful API - CRUD Users
	// ============================================

	// Route Group
	api := r.Group("/api/v1")
	{
		// GET /api/v1/users - List all users
		api.GET("/users", getUsers)

		// GET /api/v1/users/:id - Get user by ID
		api.GET("/users/:id", getUser)

		// POST /api/v1/users - Create user
		api.POST("/users", createUser)

		// PUT /api/v1/users/:id - Update user
		api.PUT("/users/:id", updateUser)

		// DELETE /api/v1/users/:id - Delete user
		api.DELETE("/users/:id", deleteUser)
	}

	// ============================================
	// MIDDLEWARE DEMO
	// ============================================

	// Route group với middleware
	protected := r.Group("/protected")
	protected.Use(AuthMiddleware())
	{
		protected.GET("/secret", func(c *gin.Context) {
			userID := c.GetString("userID")
			c.JSON(http.StatusOK, gin.H{
				"message": "Secret data!",
				"user_id": userID,
			})
		})
	}

	// ============================================
	// FORM DATA
	// ============================================

	r.POST("/login", func(c *gin.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")

		// Demo - don't do this in production!
		if username == "admin" && password == "password" {
			c.JSON(http.StatusOK, gin.H{"status": "logged in"})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		}
	})

	// ============================================
	// FILE UPLOAD
	// ============================================

	r.POST("/upload", func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Save file
		// c.SaveUploadedFile(file, "./uploads/" + file.Filename)

		c.JSON(http.StatusOK, gin.H{
			"filename": file.Filename,
			"size":     file.Size,
		})
	})

	// Start server
	r.Run(":8080") // Default: localhost:8080
}

// ============================================
// HANDLER FUNCTIONS
// ============================================

// GET /api/v1/users
func getUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    users,
		"total":   len(users),
	})
}

// GET /api/v1/users/:id
func getUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid ID format",
		})
		return
	}

	// Find user
	for _, user := range users {
		if user.ID == id {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    user,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   "User not found",
	})
}

// POST /api/v1/users
func createUser(c *gin.Context) {
	var input CreateUserInput

	// Bind và validate JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// Create user
	user := User{
		ID:        nextID,
		Name:      input.Name,
		Email:     input.Email,
		Age:       input.Age,
		CreatedAt: time.Now(),
	}
	nextID++
	users = append(users, user)

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    user,
		"message": "User created successfully",
	})
}

// PUT /api/v1/users/:id
func updateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid ID format",
		})
		return
	}

	var input UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// Find and update user
	for i, user := range users {
		if user.ID == id {
			if input.Name != "" {
				users[i].Name = input.Name
			}
			if input.Email != "" {
				users[i].Email = input.Email
			}
			if input.Age != 0 {
				users[i].Age = input.Age
			}

			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    users[i],
				"message": "User updated successfully",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   "User not found",
	})
}

// DELETE /api/v1/users/:id
func deleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid ID format",
		})
		return
	}

	// Find and delete user
	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"message": "User deleted successfully",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   "User not found",
	})
}

// ============================================
// MIDDLEWARE
// ============================================

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Authorization header required",
			})
			return
		}

		// Demo: check token
		if token != "Bearer secret-token" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid token",
			})
			return
		}

		// Set user info for handlers
		c.Set("userID", "123")

		c.Next() // Continue to next handler
	}
}

// Custom Logger Middleware
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// After request
		duration := time.Since(start)
		status := c.Writer.Status()

		// Log
		println(c.Request.Method, c.Request.URL.Path, status, duration.String())
	}
}
