# Clean Architecture - Go + Gin

## Project Structure

```
09_clean_architecture/
├── cmd/
│   └── api/
│       └── main.go           # Entry point, DI, routes
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration & DB setup
│   ├── models/
│   │   ├── user.go           # User entity
│   │   └── product.go        # Product entity
│   ├── dto/
│   │   ├── user_dto.go       # User DTOs (request/response)
│   │   └── product_dto.go    # Product DTOs
│   ├── repository/
│   │   ├── user_repository.go    # User data access
│   │   └── product_repository.go # Product data access
│   ├── service/
│   │   ├── auth_service.go   # Auth business logic
│   │   ├── user_service.go   # User business logic
│   │   └── product_service.go # Product business logic
│   ├── handler/
│   │   ├── auth_handler.go   # Auth HTTP handlers
│   │   ├── user_handler.go   # User HTTP handlers
│   │   └── product_handler.go # Product HTTP handlers
│   └── middleware/
│       ├── auth.go           # JWT auth middleware
│       └── error.go          # Error handling, CORS
├── pkg/
│   ├── errors/
│   │   └── errors.go         # Custom error types
│   └── response/
│       └── response.go       # Standard response helpers
├── go.mod
└── README.md
```

## Run

```bash
cd 09_clean_architecture
go mod tidy
go run cmd/api/main.go
```

## API Endpoints

### Auth (Public)
- `POST /auth/register` - Register new user
- `POST /auth/login` - Login
- `POST /auth/refresh` - Refresh token

### Users (Protected)
- `GET /api/v1/users` - List users
- `GET /api/v1/users/:id` - Get user
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user
- `GET /api/v1/profile` - Get current user profile
- `PUT /api/v1/profile` - Update profile

### Products (Protected)
- `GET /api/v1/products` - List products
- `GET /api/v1/products/:id` - Get product
- `POST /api/v1/products` - Create product
- `PUT /api/v1/products/:id` - Update product
- `DELETE /api/v1/products/:id` - Delete product

## Clean Architecture Layers

```
┌─────────────────────────────────────────┐
│              HTTP Layer                  │
│  (Handlers - parse request, call service)│
└────────────────────┬────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────┐
│            Service Layer                 │
│  (Business Logic - validation, rules)   │
└────────────────────┬────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────┐
│          Repository Layer                │
│  (Data Access - CRUD operations)         │
└────────────────────┬────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────┐
│              Database                    │
└─────────────────────────────────────────┘
```

## Dependency Flow

```
main.go
  │
  ├── config.Load()
  │
  ├── config.InitDB()
  │
  ├── repository.NewUserRepository(db)
  │     │
  │     └── service.NewUserService(repo)
  │           │
  │           └── handler.NewUserHandler(service)
  │
  └── router.Run()
```

## Key Concepts

| Layer | Responsibility | Dependencies |
|-------|---------------|--------------|
| Handler | HTTP request/response, validation | Service |
| Service | Business logic, rules | Repository |
| Repository | Data access, queries | Database |
| Model | Data structure | None |
| DTO | Data transfer objects | None |

## Benefits

1. **Testability** - Each layer can be tested independently
2. **Maintainability** - Clear separation of concerns
3. **Flexibility** - Easy to swap database, framework, etc.
4. **Scalability** - Easy to add new features
