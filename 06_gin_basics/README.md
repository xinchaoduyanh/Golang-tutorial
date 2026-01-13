# Gin Framework Basics

## Cài đặt

```bash
cd 06_gin_basics
go mod tidy
go run main.go
```

## Test API với cURL

### Basic Routes

```bash
# Welcome
curl http://localhost:8080/

# Hello với path param
curl http://localhost:8080/hello/John

# Search với query params
curl "http://localhost:8080/search?q=golang&page=1&limit=10"
```

### CRUD Users

```bash
# GET all users
curl http://localhost:8080/api/v1/users

# GET user by ID
curl http://localhost:8080/api/v1/users/1

# POST create user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Bob Wilson", "email": "bob@example.com", "age": 28}'

# PUT update user
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "John Updated"}'

# DELETE user
curl -X DELETE http://localhost:8080/api/v1/users/2
```

### Protected Route

```bash
# Without token (401 Unauthorized)
curl http://localhost:8080/protected/secret

# With token (200 OK)
curl http://localhost:8080/protected/secret \
  -H "Authorization: Bearer secret-token"
```

### Form Login

```bash
curl -X POST http://localhost:8080/login \
  -d "username=admin&password=password"
```

## Key Concepts

| Concept | Gin Code | Express.js Equivalent |
|---------|----------|----------------------|
| Router | `gin.Default()` | `express()` |
| GET | `r.GET("/path", handler)` | `app.get("/path", handler)` |
| POST | `r.POST("/path", handler)` | `app.post("/path", handler)` |
| Path Param | `c.Param("id")` | `req.params.id` |
| Query Param | `c.Query("q")` | `req.query.q` |
| JSON Body | `c.ShouldBindJSON(&input)` | `req.body` |
| Response | `c.JSON(200, data)` | `res.json(data)` |
| Middleware | `r.Use(middleware)` | `app.use(middleware)` |
| Route Group | `r.Group("/api")` | `express.Router()` |
