# 🎯 Golang Backend Learning Plan với Gin Framework

## Tổng quan
- **Backend**: Golang + Gin Framework
- **Frontend**: Next.js 16 (sử dụng cơ bản)
- **Focus chính**: Golang Backend

---

## Phase 1: Golang Fundamentals (Nền tảng)

### 1.1 Cơ bản Go
- [ ] Cài đặt Go, setup GOPATH, Go Modules
- [ ] Variables, Constants, Data Types
- [ ] Control Flow: if/else, switch, for loops
- [ ] Functions, Multiple Return Values
- [ ] Pointers và Memory Management

### 1.2 Data Structures
- [ ] Arrays và Slices
- [ ] Maps
- [ ] Structs
- [ ] Interfaces

### 1.3 Go Patterns
- [ ] Error Handling (error interface)
- [ ] Defer, Panic, Recover
- [ ] Goroutines và Channels (Concurrency)
- [ ] Context package
- [ ] Go Modules và Dependency Management

---

## Phase 2: Gin Framework Basics

### 2.1 Setup & Routing
- [ ] Cài đặt Gin: `go get -u github.com/gin-gonic/gin`
- [ ] Tạo server đầu tiên
- [ ] Routing: GET, POST, PUT, DELETE
- [ ] Route Groups
- [ ] URL Parameters và Query Strings

### 2.2 Request & Response
- [ ] Binding JSON/Form data
- [ ] Validation với `binding` tags
- [ ] Response formats (JSON, XML, HTML)
- [ ] Custom Response structures

### 2.3 Middleware
- [ ] Hiểu Middleware trong Gin
- [ ] Logger, Recovery middleware (built-in)
- [ ] Custom Middleware
- [ ] CORS middleware

---

## Phase 3: Database Integration

### 3.1 GORM (Go ORM)
- [ ] Setup GORM với PostgreSQL/MySQL
- [ ] Models và Migrations
- [ ] CRUD operations
- [ ] Relationships: HasOne, HasMany, BelongsTo, ManyToMany
- [ ] Transactions

### 3.2 Database Patterns
- [ ] Repository Pattern
- [ ] Connection Pooling
- [ ] Query Optimization
- [ ] Database seeding

---

## Phase 4: Authentication & Authorization

### 4.1 JWT Authentication
- [ ] JWT concepts
- [ ] Implement JWT với `golang-jwt/jwt`
- [ ] Access Token & Refresh Token
- [ ] Auth Middleware

### 4.2 Authorization
- [ ] Role-based Access Control (RBAC)
- [ ] Permission middleware
- [ ] Password hashing với bcrypt

---

## Phase 5: Project Structure & Best Practices

### 5.1 Clean Architecture
```
project/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── handlers/      # HTTP handlers
│   ├── services/      # Business logic
│   ├── repositories/  # Database access
│   ├── models/        # Data models
│   ├── middleware/    # Custom middleware
│   └── config/        # Configuration
├── pkg/               # Shared packages
├── migrations/        # Database migrations
├── go.mod
└── go.sum
```

### 5.2 Best Practices
- [ ] Environment Variables với Viper
- [ ] Logging với Zap hoặc Logrus
- [ ] Configuration management
- [ ] Graceful shutdown
- [ ] Health checks

---

## Phase 6: Error Handling Chuẩn (QUAN TRỌNG) ⚠️

### 6.1 Custom Error Types

```go
// internal/errors/errors.go
package errors

import "net/http"

type AppError struct {
    Code       int    `json:"code"`
    Message    string `json:"message"`
    Details    string `json:"details,omitempty"`
    InternalErr error `json:"-"` // Không expose ra client
}

func (e *AppError) Error() string {
    return e.Message
}

// Predefined errors
var (
    ErrNotFound = &AppError{
        Code:    http.StatusNotFound,
        Message: "Resource not found",
    }
    ErrUnauthorized = &AppError{
        Code:    http.StatusUnauthorized,
        Message: "Unauthorized access",
    }
    ErrBadRequest = &AppError{
        Code:    http.StatusBadRequest,
        Message: "Invalid request",
    }
    ErrInternal = &AppError{
        Code:    http.StatusInternalServerError,
        Message: "Internal server error",
    }
    ErrValidation = &AppError{
        Code:    http.StatusUnprocessableEntity,
        Message: "Validation failed",
    }
    ErrConflict = &AppError{
        Code:    http.StatusConflict,
        Message: "Resource already exists",
    }
)

// Helper functions
func NewBadRequest(details string) *AppError {
    return &AppError{
        Code:    http.StatusBadRequest,
        Message: "Invalid request",
        Details: details,
    }
}

func NewNotFound(resource string) *AppError {
    return &AppError{
        Code:    http.StatusNotFound,
        Message: resource + " not found",
    }
}

func NewValidationError(details string) *AppError {
    return &AppError{
        Code:    http.StatusUnprocessableEntity,
        Message: "Validation failed",
        Details: details,
    }
}

func WrapInternal(err error) *AppError {
    return &AppError{
        Code:        http.StatusInternalServerError,
        Message:     "Internal server error",
        InternalErr: err, // Log này, không gửi cho client
    }
}
```

### 6.2 Error Handling Middleware

```go
// internal/middleware/error_handler.go
package middleware

import (
    "log"
    "github.com/gin-gonic/gin"
    "myapp/internal/errors"
)

func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()

        // Kiểm tra có error không
        if len(c.Errors) > 0 {
            err := c.Errors.Last().Err

            // Type assertion để check AppError
            if appErr, ok := err.(*errors.AppError); ok {
                // Log internal error nếu có
                if appErr.InternalErr != nil {
                    log.Printf("Internal error: %v", appErr.InternalErr)
                }

                c.JSON(appErr.Code, gin.H{
                    "success": false,
                    "error": gin.H{
                        "code":    appErr.Code,
                        "message": appErr.Message,
                        "details": appErr.Details,
                    },
                })
                return
            }

            // Unknown error -> 500
            log.Printf("Unknown error: %v", err)
            c.JSON(500, gin.H{
                "success": false,
                "error": gin.H{
                    "code":    500,
                    "message": "Internal server error",
                },
            })
        }
    }
}
```

### 6.3 Recovery Middleware (Panic Handler)

```go
// internal/middleware/recovery.go
package middleware

import (
    "log"
    "runtime/debug"
    "github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if err := recover(); err != nil {
                // Log stack trace
                log.Printf("Panic recovered: %v\n%s", err, debug.Stack())

                c.AbortWithStatusJSON(500, gin.H{
                    "success": false,
                    "error": gin.H{
                        "code":    500,
                        "message": "Internal server error",
                    },
                })
            }
        }()
        c.Next()
    }
}
```

### 6.4 Sử dụng trong Handler

```go
// internal/handlers/user_handler.go
package handlers

import (
    "github.com/gin-gonic/gin"
    "myapp/internal/errors"
    "myapp/internal/services"
)

type UserHandler struct {
    userService *services.UserService
}

func (h *UserHandler) GetUser(c *gin.Context) {
    id := c.Param("id")

    user, err := h.userService.GetByID(id)
    if err != nil {
        // Attach error để middleware xử lý
        c.Error(err)
        return
    }

    c.JSON(200, gin.H{
        "success": true,
        "data":    user,
    })
}

func (h *UserHandler) CreateUser(c *gin.Context) {
    var input CreateUserInput

    // Validation error
    if err := c.ShouldBindJSON(&input); err != nil {
        c.Error(errors.NewValidationError(err.Error()))
        return
    }

    user, err := h.userService.Create(input)
    if err != nil {
        c.Error(err)
        return
    }

    c.JSON(201, gin.H{
        "success": true,
        "data":    user,
    })
}
```

### 6.5 Standard Response Format

```go
// internal/response/response.go
package response

import "github.com/gin-gonic/gin"

type Response struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type Meta struct {
    Page       int   `json:"page"`
    PerPage    int   `json:"per_page"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
}

func OK(c *gin.Context, data interface{}) {
    c.JSON(200, Response{
        Success: true,
        Data:    data,
    })
}

func Created(c *gin.Context, data interface{}) {
    c.JSON(201, Response{
        Success: true,
        Data:    data,
    })
}

func Paginated(c *gin.Context, data interface{}, meta *Meta) {
    c.JSON(200, Response{
        Success: true,
        Data:    data,
        Meta:    meta,
    })
}
```

---

## Phase 7: Advanced Features 🚀

### 7.1 Cron Jobs với `robfig/cron`

```go
// internal/cron/scheduler.go
package cron

import (
    "log"
    "github.com/robfig/cron/v3"
)

type Scheduler struct {
    cron *cron.Cron
}

func NewScheduler() *Scheduler {
    return &Scheduler{
        cron: cron.New(cron.WithSeconds()), // Hỗ trợ seconds
    }
}

func (s *Scheduler) Start() {
    // Chạy mỗi ngày lúc 00:00
    s.cron.AddFunc("0 0 0 * * *", func() {
        log.Println("Running daily cleanup job...")
        // cleanupOldRecords()
    })

    // Chạy mỗi 5 phút
    s.cron.AddFunc("0 */5 * * * *", func() {
        log.Println("Running health check...")
        // checkExternalServices()
    })

    // Chạy mỗi giờ
    s.cron.AddFunc("0 0 * * * *", func() {
        log.Println("Running hourly report...")
        // generateHourlyReport()
    })

    s.cron.Start()
    log.Println("Cron scheduler started")
}

func (s *Scheduler) Stop() {
    s.cron.Stop()
    log.Println("Cron scheduler stopped")
}
```

```go
// Sử dụng trong main.go
func main() {
    // ... setup router ...

    // Start cron scheduler
    scheduler := cron.NewScheduler()
    scheduler.Start()
    defer scheduler.Stop()

    // Start server
    router.Run(":8080")
}
```

### 7.2 Background Jobs với Worker Pool

```go
// internal/worker/pool.go
package worker

import (
    "context"
    "log"
    "sync"
)

type Job struct {
    ID      string
    Payload interface{}
    Handler func(interface{}) error
}

type WorkerPool struct {
    jobs    chan Job
    results chan error
    wg      sync.WaitGroup
}

func NewWorkerPool(numWorkers int, queueSize int) *WorkerPool {
    pool := &WorkerPool{
        jobs:    make(chan Job, queueSize),
        results: make(chan error, queueSize),
    }

    // Spawn workers
    for i := 0; i < numWorkers; i++ {
        pool.wg.Add(1)
        go pool.worker(i)
    }

    return pool
}

func (p *WorkerPool) worker(id int) {
    defer p.wg.Done()

    for job := range p.jobs {
        log.Printf("Worker %d processing job %s", id, job.ID)
        err := job.Handler(job.Payload)
        if err != nil {
            log.Printf("Job %s failed: %v", job.ID, err)
        }
        p.results <- err
    }
}

func (p *WorkerPool) Submit(job Job) {
    p.jobs <- job
}

func (p *WorkerPool) Shutdown() {
    close(p.jobs)
    p.wg.Wait()
}
```

### 7.3 Rate Limiting

```go
// internal/middleware/rate_limiter.go
package middleware

import (
    "net/http"
    "sync"
    "time"
    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"
)

type IPRateLimiter struct {
    ips map[string]*rate.Limiter
    mu  *sync.RWMutex
    r   rate.Limit
    b   int
}

func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
    return &IPRateLimiter{
        ips: make(map[string]*rate.Limiter),
        mu:  &sync.RWMutex{},
        r:   r,
        b:   b,
    }
}

func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
    i.mu.Lock()
    defer i.mu.Unlock()

    limiter, exists := i.ips[ip]
    if !exists {
        limiter = rate.NewLimiter(i.r, i.b)
        i.ips[ip] = limiter
    }

    return limiter
}

func RateLimiter(limiter *IPRateLimiter) gin.HandlerFunc {
    return func(c *gin.Context) {
        ip := c.ClientIP()
        l := limiter.GetLimiter(ip)

        if !l.Allow() {
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
                "success": false,
                "error": gin.H{
                    "code":    429,
                    "message": "Too many requests",
                },
            })
            return
        }

        c.Next()
    }
}

// Sử dụng: 10 requests per second, burst 20
// limiter := NewIPRateLimiter(10, 20)
// router.Use(RateLimiter(limiter))
```

### 7.4 File Upload với Validation

```go
// internal/handlers/upload_handler.go
package handlers

import (
    "path/filepath"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "myapp/internal/errors"
)

var allowedExtensions = map[string]bool{
    ".jpg":  true,
    ".jpeg": true,
    ".png":  true,
    ".gif":  true,
    ".pdf":  true,
}

const maxFileSize = 10 << 20 // 10MB

func (h *UploadHandler) Upload(c *gin.Context) {
    file, err := c.FormFile("file")
    if err != nil {
        c.Error(errors.NewBadRequest("No file uploaded"))
        return
    }

    // Check file size
    if file.Size > maxFileSize {
        c.Error(errors.NewBadRequest("File too large (max 10MB)"))
        return
    }

    // Check extension
    ext := filepath.Ext(file.Filename)
    if !allowedExtensions[ext] {
        c.Error(errors.NewBadRequest("File type not allowed"))
        return
    }

    // Generate unique filename
    filename := uuid.New().String() + ext
    path := filepath.Join("uploads", filename)

    if err := c.SaveUploadedFile(file, path); err != nil {
        c.Error(errors.WrapInternal(err))
        return
    }

    c.JSON(200, gin.H{
        "success":  true,
        "filename": filename,
        "url":      "/uploads/" + filename,
    })
}
```

### 7.5 Caching với Redis

```go
// internal/cache/redis.go
package cache

import (
    "context"
    "encoding/json"
    "time"
    "github.com/redis/go-redis/v9"
)

type RedisCache struct {
    client *redis.Client
}

func NewRedisCache(addr string) *RedisCache {
    client := redis.NewClient(&redis.Options{
        Addr: addr,
    })
    return &RedisCache{client: client}
}

func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    data, err := json.Marshal(value)
    if err != nil {
        return err
    }
    return c.client.Set(ctx, key, data, ttl).Err()
}

func (c *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
    data, err := c.client.Get(ctx, key).Bytes()
    if err != nil {
        return err
    }
    return json.Unmarshal(data, dest)
}

func (c *RedisCache) Delete(ctx context.Context, key string) error {
    return c.client.Del(ctx, key).Err()
}

// Cache middleware
func CacheMiddleware(cache *RedisCache, ttl time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        if c.Request.Method != "GET" {
            c.Next()
            return
        }

        key := "cache:" + c.Request.URL.String()

        var cachedResponse gin.H
        if err := cache.Get(c, key, &cachedResponse); err == nil {
            c.JSON(200, cachedResponse)
            c.Abort()
            return
        }

        c.Next()
    }
}
```

### 7.6 WebSocket Support

```go
// internal/handlers/websocket_handler.go
package handlers

import (
    "log"
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true // Customize in production
    },
}

func (h *WSHandler) HandleWebSocket(c *gin.Context) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Printf("WebSocket upgrade error: %v", err)
        return
    }
    defer conn.Close()

    for {
        messageType, message, err := conn.ReadMessage()
        if err != nil {
            log.Printf("WebSocket read error: %v", err)
            break
        }

        // Echo message back
        if err := conn.WriteMessage(messageType, message); err != nil {
            log.Printf("WebSocket write error: %v", err)
            break
        }
    }
}
```

### 7.7 Email Service

```go
// internal/services/email_service.go
package services

import (
    "gopkg.in/gomail.v2"
)

type EmailService struct {
    dialer *gomail.Dialer
    from   string
}

func NewEmailService(host string, port int, username, password, from string) *EmailService {
    return &EmailService{
        dialer: gomail.NewDialer(host, port, username, password),
        from:   from,
    }
}

func (s *EmailService) Send(to, subject, body string) error {
    m := gomail.NewMessage()
    m.SetHeader("From", s.from)
    m.SetHeader("To", to)
    m.SetHeader("Subject", subject)
    m.SetBody("text/html", body)

    return s.dialer.DialAndSend(m)
}

func (s *EmailService) SendWithTemplate(to, subject, templateName string, data interface{}) error {
    // Render template và gửi
    // ...
}
```

### 7.8 Graceful Shutdown

```go
// cmd/api/main.go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

func main() {
    router := setupRouter()

    srv := &http.Server{
        Addr:    ":8080",
        Handler: router,
    }

    // Start server in goroutine
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Server error: %v", err)
        }
    }()

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Println("Shutting down server...")

    // Timeout context for shutdown
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("Server forced to shutdown: %v", err)
    }

    log.Println("Server exited gracefully")
}
```

---

## 📦 Recommended Boilerplates

### 1. **go-gin-boilerplate** (Recommended ⭐)
```bash
git clone https://github.com/vsouza/go-gin-boilerplate
```
- Clean architecture
- JWT auth ready
- GORM integration
- Structured error handling

### 2. **go-clean-arch**
```bash
git clone https://github.com/bxcodec/go-clean-arch
```
- Uncle Bob's Clean Architecture
- Repository pattern
- Testable structure

### 3. **golang-standards/project-layout**
```bash
# Xem structure chuẩn
https://github.com/golang-standards/project-layout
```
- Go community standard
- Không phải boilerplate, chỉ là guide

### 4. **Create your own (Recommended cho học)**
```bash
mkdir myapp && cd myapp
go mod init myapp

# Structure
mkdir -p cmd/api
mkdir -p internal/{config,handlers,services,repositories,models,middleware,errors}
mkdir -p pkg
mkdir -p migrations
```

---

## 📚 Essential Packages

```go
// go.mod dependencies
require (
    github.com/gin-gonic/gin v1.9.1
    gorm.io/gorm v1.25.0
    gorm.io/driver/postgres v1.5.0
    github.com/golang-jwt/jwt/v5 v5.0.0
    github.com/spf13/viper v1.16.0        // Config
    go.uber.org/zap v1.24.0               // Logging
    github.com/robfig/cron/v3 v3.0.1      // Cron jobs
    github.com/redis/go-redis/v9 v9.0.5   // Redis
    github.com/gorilla/websocket v1.5.0   // WebSocket
    golang.org/x/crypto v0.11.0           // bcrypt
    github.com/google/uuid v1.3.0         // UUID
    github.com/go-playground/validator/v10 v10.14.1 // Validation
)
```

---

## 🎯 Mini Project: Complete Example

Tạo 1 project nhỏ để practice tất cả:

**User Management API với:**
- [x] CRUD users
- [x] JWT authentication
- [x] Role-based authorization
- [x] Custom error handling
- [x] Cron job cleanup inactive users
- [x] Rate limiting
- [x] Redis caching
- [x] Email verification

---

*Focus vào Error Handling và Project Structure trước - đây là foundation quan trọng nhất! 💪*
