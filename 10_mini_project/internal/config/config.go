package config

import (
	"log"
	"os"
	"time"

	"todo_api/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Config struct {
	ServerPort         string
	Env                string
	DBSource           string
	JWTSecret          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
}

func Load() *Config {
	return &Config{
		ServerPort:         getEnv("PORT", "8080"),
		Env:                getEnv("ENV", "development"),
		DBSource:           getEnv("DB_SOURCE", "todo.db"),
		JWTSecret:          getEnv("JWT_SECRET", "change-this-secret-in-production"),
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func InitDB(cfg *Config) *gorm.DB {
	logLevel := logger.Info
	if cfg.Env == "production" {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(sqlite.Open(cfg.DBSource), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&models.User{}, &models.Todo{}); err != nil {
		log.Fatal("Failed to migrate:", err)
	}

	log.Println("✅ Database connected")
	return db
}
