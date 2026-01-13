package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// ============================================
// REDIS CLIENT
// ============================================

var rdb *redis.Client
var ctx = context.Background()

func initRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // No password
		DB:       0,  // Default DB
	})

	// Test connection
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Printf("⚠️  Redis not available: %v", err)
		log.Println("📝 Run: docker run -d -p 6379:6379 redis:alpine")
	} else {
		log.Println("✅ Redis connected")
	}
}

// ============================================
// CACHE SERVICE
// ============================================

type CacheService struct {
	client *redis.Client
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{client: client}
}

// Set value with expiration
func (c *CacheService) Set(key string, value interface{}, expiration time.Duration) error {
	json, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, json, expiration).Err()
}

// Get value
func (c *CacheService) Get(key string, dest interface{}) error {
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), dest)
}

// Delete key
func (c *CacheService) Delete(key string) error {
	return c.client.Del(ctx, key).Err()
}

// Delete by pattern
func (c *CacheService) DeleteByPattern(pattern string) error {
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}
	return nil
}

// Check if key exists
func (c *CacheService) Exists(key string) bool {
	val, _ := c.client.Exists(ctx, key).Result()
	return val > 0
}

// Set with "Get or Set" pattern
func (c *CacheService) GetOrSet(key string, dest interface{}, ttl time.Duration, fn func() (interface{}, error)) error {
	// Try get from cache
	err := c.Get(key, dest)
	if err == nil {
		return nil // Cache hit
	}

	// Cache miss - get from source
	value, err := fn()
	if err != nil {
		return err
	}

	// Store in cache
	if err := c.Set(key, value, ttl); err != nil {
		log.Printf("Failed to cache: %v", err)
	}

	// Copy to dest
	bytes, _ := json.Marshal(value)
	return json.Unmarshal(bytes, dest)
}

// ============================================
// CACHE MIDDLEWARE
// ============================================

func CacheMiddleware(cache *CacheService, ttl time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only cache GET requests
		if c.Request.Method != "GET" {
			c.Next()
			return
		}

		// Generate cache key from URL
		cacheKey := "http:" + c.Request.URL.String()

		// Try to get from cache
		var cachedResponse map[string]interface{}
		if err := cache.Get(cacheKey, &cachedResponse); err == nil {
			c.Header("X-Cache", "HIT")
			c.JSON(http.StatusOK, cachedResponse)
			c.Abort()
			return
		}

		// Cache miss - continue to handler
		c.Header("X-Cache", "MISS")
		c.Next()
	}
}

// ============================================
// MODELS
// ============================================

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
}

// Simulated database
var products = []Product{
	{ID: 1, Name: "Laptop", Price: 999.99, Description: "Powerful laptop"},
	{ID: 2, Name: "Phone", Price: 699.99, Description: "Smart phone"},
	{ID: 3, Name: "Tablet", Price: 499.99, Description: "Tablet device"},
}

// ============================================
// HANDLERS
// ============================================

var cache *CacheService

func getProducts(c *gin.Context) {
	cacheKey := "products:all"

	var result []Product
	err := cache.GetOrSet(cacheKey, &result, 5*time.Minute, func() (interface{}, error) {
		// Simulate slow database query
		time.Sleep(100 * time.Millisecond)
		log.Println("📦 Fetching from database...")
		return products, nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
		"cached":  cache.Exists(cacheKey),
	})
}

func getProduct(c *gin.Context) {
	id := c.Param("id")
	cacheKey := fmt.Sprintf("products:%s", id)

	var result Product
	err := cache.GetOrSet(cacheKey, &result, 5*time.Minute, func() (interface{}, error) {
		log.Printf("📦 Fetching product %s from database...", id)
		time.Sleep(50 * time.Millisecond)

		for _, p := range products {
			if fmt.Sprintf("%d", p.ID) == id {
				return p, nil
			}
		}
		return nil, fmt.Errorf("product not found")
	})

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

func clearCache(c *gin.Context) {
	// Clear all product cache
	err := cache.DeleteByPattern("products:*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Cache cleared",
	})
}

// ============================================
// RATE LIMITER WITH REDIS
// ============================================

func RateLimiter(rdb *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("ratelimit:%s", ip)

		// Increment counter
		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		// Set expiration on first request
		if count == 1 {
			rdb.Expire(ctx, key, window)
		}

		// Check limit
		if count > int64(limit) {
			ttl, _ := rdb.TTL(ctx, key).Result()
			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", int(ttl.Seconds())))

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"retry_after": int(ttl.Seconds()),
			})
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", limit-int(count)))

		c.Next()
	}
}

// ============================================
// SESSION WITH REDIS
// ============================================

type Session struct {
	UserID    int       `json:"user_id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func createSession(c *gin.Context) {
	// Create session
	session := Session{
		UserID:    123,
		Email:     "user@example.com",
		CreatedAt: time.Now(),
	}

	// Generate session ID
	sessionID := fmt.Sprintf("sess_%d", time.Now().UnixNano())

	// Store in Redis
	err := cache.Set("session:"+sessionID, session, 24*time.Hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"session_id": sessionID,
		"expires_in": "24h",
	})
}

func getSession(c *gin.Context) {
	sessionID := c.Param("id")

	var session Session
	err := cache.Get("session:"+sessionID, &session)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"session": session,
	})
}

// ============================================
// MAIN
// ============================================

func main() {
	initRedis()
	cache = NewCacheService(rdb)

	r := gin.Default()

	// Rate limiter: 10 requests per minute
	r.Use(RateLimiter(rdb, 100, time.Minute))

	// Products (with caching)
	r.GET("/products", getProducts)
	r.GET("/products/:id", getProduct)
	r.DELETE("/cache", clearCache)

	// Sessions
	r.POST("/session", createSession)
	r.GET("/session/:id", getSession)

	// Redis operations demo
	r.GET("/redis/demo", func(c *gin.Context) {
		// String
		rdb.Set(ctx, "key1", "value1", time.Minute)
		val1, _ := rdb.Get(ctx, "key1").Result()

		// Hash
		rdb.HSet(ctx, "user:1", map[string]interface{}{
			"name":  "John",
			"email": "john@test.com",
		})
		user, _ := rdb.HGetAll(ctx, "user:1").Result()

		// List
		rdb.RPush(ctx, "queue", "task1", "task2", "task3")
		queue, _ := rdb.LRange(ctx, "queue", 0, -1).Result()

		// Set
		rdb.SAdd(ctx, "tags", "go", "redis", "api")
		tags, _ := rdb.SMembers(ctx, "tags").Result()

		c.JSON(http.StatusOK, gin.H{
			"string": val1,
			"hash":   user,
			"list":   queue,
			"set":    tags,
		})
	})

	log.Println("🚀 Server running on http://localhost:8080")
	log.Println("📝 Make sure Redis is running: docker run -d -p 6379:6379 redis:alpine")
	r.Run(":8080")
}
