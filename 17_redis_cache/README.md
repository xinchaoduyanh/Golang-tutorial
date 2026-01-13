# Redis Caching

## Prerequisites

```bash
# Start Redis with Docker
docker run -d -p 6379:6379 --name redis redis:alpine

# Or with docker-compose (see docker-compose.yml)
docker-compose up -d
```

## Run

```bash
cd 17_redis_cache
go mod tidy
go run main.go
```

## Test Endpoints

```bash
# Get products (first time - cache miss)
curl http://localhost:8080/products
# Response header: X-Cache: MISS

# Get products again (cache hit)
curl http://localhost:8080/products
# Response header: X-Cache: HIT

# Clear cache
curl -X DELETE http://localhost:8080/cache

# Session management
curl -X POST http://localhost:8080/session
curl http://localhost:8080/session/sess_xxx

# Redis demo
curl http://localhost:8080/redis/demo
```

## Redis Data Types

| Type | Commands | Use Case |
|------|----------|----------|
| String | SET, GET, INCR | Cache, counters |
| Hash | HSET, HGET, HGETALL | Objects, user profiles |
| List | LPUSH, RPUSH, LRANGE | Queues, recent items |
| Set | SADD, SMEMBERS, SINTER | Tags, unique values |
| Sorted Set | ZADD, ZRANGE, ZRANK | Leaderboards, rankings |

## Caching Patterns

### 1. Cache-Aside (Lazy Loading)
```go
func getData(key string) Data {
    // Try cache first
    data := cache.Get(key)
    if data != nil {
        return data
    }

    // Cache miss - get from DB
    data = db.Get(key)
    cache.Set(key, data, TTL)
    return data
}
```

### 2. Write-Through
```go
func saveData(data Data) {
    // Save to DB
    db.Save(data)
    // Update cache
    cache.Set(key, data, TTL)
}
```

### 3. Cache Invalidation
```go
func updateData(data Data) {
    db.Update(data)
    cache.Delete(key)  // Invalidate
}
```

## Rate Limiting with Redis

```go
func RateLimiter(limit int, window time.Duration) {
    key := fmt.Sprintf("ratelimit:%s", ip)
    count := redis.Incr(key)

    if count == 1 {
        redis.Expire(key, window)
    }

    if count > limit {
        // Rate limited!
    }
}
```

## Session Storage

```go
// Create session
redis.Set("session:"+id, userData, 24*time.Hour)

// Get session
userData := redis.Get("session:" + id)

// Delete session (logout)
redis.Del("session:" + id)
```

## Best Practices

1. **Set TTL** - Always set expiration to avoid memory issues
2. **Use namespaces** - Prefix keys (e.g., `user:123`, `cache:products`)
3. **Serialize properly** - Use JSON for complex objects
4. **Handle failures** - Redis down shouldn't crash your app
5. **Monitor memory** - Use `INFO memory` to check usage
