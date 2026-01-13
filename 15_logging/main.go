package main

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ============================================
// GLOBAL LOGGER
// ============================================

var logger *zap.Logger
var sugar *zap.SugaredLogger

func initLogger(env string) {
	var config zap.Config

	if env == "production" {
		// Production: JSON format, no debug
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		// Development: colored console output
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("15:04:05")
	}

	// Build logger
	var err error
	logger, err = config.Build()
	if err != nil {
		panic(err)
	}

	// Sugared logger for simpler API
	sugar = logger.Sugar()
}

// ============================================
// GIN LOGGER MIDDLEWARE
// ============================================

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Log after request
		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method
		userAgent := c.Request.UserAgent()

		// Get error if any
		var errMsg string
		if len(c.Errors) > 0 {
			errMsg = c.Errors.String()
		}

		// Log with structured fields
		logger.Info("HTTP Request",
			zap.String("method", method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("client_ip", clientIP),
			zap.String("user_agent", userAgent),
			zap.String("error", errMsg),
		)
	}
}

// ============================================
// RECOVERY MIDDLEWARE WITH LOGGING
// ============================================

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
				)

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
				})
			}
		}()
		c.Next()
	}
}

// ============================================
// MAIN
// ============================================

func main() {
	// Get environment
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// Initialize logger
	initLogger(env)
	defer logger.Sync() // Flush any buffered log entries

	logger.Info("Starting application",
		zap.String("env", env),
		zap.String("version", "1.0.0"),
	)

	// Setup Gin
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New() // Don't use Default() - we'll add our own middleware

	// Add middleware
	r.Use(LoggerMiddleware())
	r.Use(RecoveryMiddleware())

	// Routes
	r.GET("/", func(c *gin.Context) {
		// Using structured logger
		logger.Info("Home page accessed",
			zap.String("user_agent", c.Request.UserAgent()),
		)

		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, World!",
			"env":     env,
		})
	})

	r.GET("/user/:id", func(c *gin.Context) {
		userID := c.Param("id")

		// Using sugared logger (simpler API)
		sugar.Infow("Fetching user",
			"user_id", userID,
			"ip", c.ClientIP(),
		)

		// Simulate user lookup
		if userID == "0" {
			sugar.Warnw("User not found",
				"user_id", userID,
			)
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"id":   userID,
			"name": "John Doe",
		})
	})

	r.POST("/order", func(c *gin.Context) {
		var order struct {
			ProductID int     `json:"product_id"`
			Quantity  int     `json:"quantity"`
			Total     float64 `json:"total"`
		}

		if err := c.ShouldBindJSON(&order); err != nil {
			logger.Error("Failed to parse order",
				zap.Error(err),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Log business event
		logger.Info("Order created",
			zap.Int("product_id", order.ProductID),
			zap.Int("quantity", order.Quantity),
			zap.Float64("total", order.Total),
		)

		c.JSON(http.StatusCreated, gin.H{
			"message":  "Order created",
			"order_id": 12345,
		})
	})

	// Panic route for testing recovery
	r.GET("/panic", func(c *gin.Context) {
		panic("something went wrong!")
	})

	// Different log levels demo
	r.GET("/logs", func(c *gin.Context) {
		// Different log levels
		logger.Debug("Debug message - only in development")
		logger.Info("Info message - normal operation")
		logger.Warn("Warning message - something might be wrong")
		logger.Error("Error message - something went wrong")
		// logger.Fatal("Fatal - will exit program")
		// logger.Panic("Panic - will panic")

		// With structured fields
		logger.Info("User action",
			zap.String("action", "login"),
			zap.Int("user_id", 123),
			zap.Bool("success", true),
			zap.Time("timestamp", time.Now()),
		)

		// Sugared logger - printf style
		sugar.Infof("User %d logged in", 123)

		// Sugared logger - key-value pairs
		sugar.Infow("Payment processed",
			"amount", 99.99,
			"currency", "USD",
			"user_id", 123,
		)

		c.JSON(http.StatusOK, gin.H{"message": "Check console for logs"})
	})

	logger.Info("Server starting",
		zap.String("port", "8080"),
	)

	if err := r.Run(":8080"); err != nil {
		logger.Fatal("Failed to start server",
			zap.Error(err),
		)
	}
}
