# Structured Logging with Zap

## Run

```bash
cd 15_logging
go mod tidy
go run main.go
```

## Zap vs Standard Log

| Feature | log (stdlib) | Zap |
|---------|-------------|-----|
| Structured | No | Yes |
| Performance | Slow | Very fast |
| Log levels | No | Yes |
| JSON output | No | Yes |
| Zero allocation | No | Yes |

## Two Loggers

### 1. Logger (Structured, Fast)
```go
logger.Info("User logged in",
    zap.Int("user_id", 123),
    zap.String("email", "user@test.com"),
    zap.Duration("latency", time.Second),
)
```

### 2. SugaredLogger (Simple, Slightly Slower)
```go
// Printf style
sugar.Infof("User %d logged in", 123)

// Key-value pairs
sugar.Infow("User logged in",
    "user_id", 123,
    "email", "user@test.com",
)
```

## Log Levels

```go
logger.Debug("Debug info")      // Development only
logger.Info("Normal operation") // Default level
logger.Warn("Warning")          // Something suspicious
logger.Error("Error occurred")  // Error happened
logger.Fatal("Fatal error")     // Log then os.Exit(1)
logger.Panic("Panic!")          // Log then panic
```

## Field Types

```go
zap.String("key", "value")
zap.Int("count", 42)
zap.Float64("price", 99.99)
zap.Bool("active", true)
zap.Time("timestamp", time.Now())
zap.Duration("latency", 100*time.Millisecond)
zap.Error(err)
zap.Any("data", someStruct)
```

## Output Examples

### Development (Console)
```
10:30:45  INFO  User logged in  {"user_id": 123, "email": "user@test.com"}
```

### Production (JSON)
```json
{"level":"info","timestamp":"2024-01-15T10:30:45Z","msg":"User logged in","user_id":123,"email":"user@test.com"}
```

## Best Practices

1. **Use structured logging** - Easier to parse and query
2. **Include context** - Request ID, user ID, etc.
3. **Use appropriate levels** - Don't spam INFO
4. **Log at boundaries** - HTTP requests, DB queries
5. **Don't log sensitive data** - Passwords, tokens
