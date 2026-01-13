# Todo API - Mini Project

A complete REST API built with Go + Gin + GORM.

## Features

- User authentication (Register, Login, JWT)
- CRUD operations for Todos
- Pagination, filtering, search
- Rate limiting
- CORS support
- Cron jobs
- Graceful shutdown
- Clean architecture

## Run

```bash
cd 10_mini_project
go mod tidy
go run cmd/api/main.go
```

Server will start at `http://localhost:8080`

## API Endpoints

### Auth

```bash
# Register
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123", "name": "John Doe"}'

# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123"}'

# Refresh Token
curl -X POST http://localhost:8080/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "YOUR_REFRESH_TOKEN"}'
```

### Profile

```bash
# Get Profile
curl http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Update Profile
curl -X PUT http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "New Name"}'
```

### Todos

```bash
# Create Todo
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "Learn Go", "description": "Complete the tutorial", "priority": "high"}'

# List Todos
curl "http://localhost:8080/api/v1/todos?page=1&per_page=10" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# List with filters
curl "http://localhost:8080/api/v1/todos?completed=false&priority=high&search=learn" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Get Todo by ID
curl http://localhost:8080/api/v1/todos/1 \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Update Todo
curl -X PUT http://localhost:8080/api/v1/todos/1 \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "Updated Title", "completed": true}'

# Toggle Complete
curl -X PATCH http://localhost:8080/api/v1/todos/1/toggle \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Delete Todo
curl -X DELETE http://localhost:8080/api/v1/todos/1 \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Delete All Completed
curl -X DELETE http://localhost:8080/api/v1/todos/completed \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## Project Structure

```
10_mini_project/
├── cmd/
│   └── api/
│       └── main.go           # Entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration
│   ├── models/
│   │   └── models.go         # Data models & DTOs
│   ├── repository/
│   │   ├── user_repository.go
│   │   └── todo_repository.go
│   ├── service/
│   │   ├── auth_service.go
│   │   ├── user_service.go
│   │   └── todo_service.go
│   ├── handler/
│   │   ├── auth_handler.go
│   │   ├── user_handler.go
│   │   └── todo_handler.go
│   ├── middleware/
│   │   └── middleware.go     # Auth, CORS, Rate Limiter
│   └── cron/
│       └── scheduler.go      # Cron jobs
├── go.mod
└── README.md
```

## Technologies Used

- **Gin** - Web framework
- **GORM** - ORM
- **SQLite** - Database (easily swap to PostgreSQL)
- **JWT** - Authentication
- **bcrypt** - Password hashing
- **cron** - Scheduled tasks

## What You Learned

1. **Variables & Types** - Go basics
2. **Functions** - Error handling, multiple returns
3. **Interfaces** - Abstraction, dependency injection
4. **Concurrency** - Goroutines, graceful shutdown
5. **Packages** - Project organization
6. **Gin** - HTTP routing, middleware
7. **GORM** - Database operations
8. **JWT** - Authentication
9. **Clean Architecture** - Layered structure
10. **Production Ready** - Rate limiting, CORS, cron
