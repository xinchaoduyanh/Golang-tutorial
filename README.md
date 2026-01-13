# 🚀 Golang Backend Tutorial

Complete Golang learning path for Node.js developers.

## 📚 All Lessons (16 Bài)

### Core Golang (Bài 1-4)
| # | Folder | Topic | Description |
|---|--------|-------|-------------|
| 01 | `01_basics` | Variables & Types | var, :=, types, arrays, slices, maps, structs, pointers |
| 02 | `02_functions` | Functions & Errors | Multiple returns, error handling, defer, panic/recover |
| 03 | `03_interfaces` | Interfaces | Type assertions, composition, common patterns |
| 04 | `04_concurrency` | Concurrency | Goroutines, channels, select, mutex, WaitGroup |

### Web Development (Bài 5-8)
| # | Folder | Topic | Description |
|---|--------|-------|-------------|
| 05 | `05_packages` | Packages & Modules | Project organization, exports, imports |
| 06 | `06_gin_basics` | Gin Framework | HTTP routing, middleware, REST API |
| 07 | `07_gorm_database` | GORM Database | Models, CRUD, relationships, transactions |
| 08 | `08_jwt_auth` | JWT Authentication | Register, login, tokens, protected routes |

### Architecture (Bài 9-10)
| # | Folder | Topic | Description |
|---|--------|-------|-------------|
| 09 | `09_clean_architecture` | Clean Architecture | Layered structure, DI, best practices |
| 10 | `10_mini_project` | Todo API Project | Complete API with all features |

### Advanced Topics (Bài 11-16)
| # | Folder | Topic | Description |
|---|--------|-------|-------------|
| 11 | `11_testing` | Testing | Unit tests, table-driven, mocking, benchmarks |
| 12 | `12_docker` | Docker | Dockerfile, multi-stage, docker-compose |
| 13 | `13_websocket` | WebSocket | Real-time chat, hub pattern |
| 14 | `14_file_upload` | File Upload | Single/multiple upload, validation, chunked |
| 15 | `15_logging` | Logging | Structured logging with Zap |
| 16 | `16_validation` | Validation | Input validation, custom validators |

## 🏃 Quick Start

```bash
# Core lessons (no external dependencies)
cd 01_basics && go run main.go
cd 02_functions && go run main.go
cd 03_interfaces && go run main.go
cd 04_concurrency && go run main.go
cd 05_packages && go run main.go

# Web lessons (need go mod tidy first)
cd 06_gin_basics && go mod tidy && go run main.go
cd 07_gorm_database && go mod tidy && go run main.go
cd 08_jwt_auth && go mod tidy && go run main.go

# Project lessons
cd 09_clean_architecture && go mod tidy && go run cmd/api/main.go
cd 10_mini_project && go mod tidy && go run cmd/api/main.go

# Advanced lessons
cd 11_testing && go test -v
cd 12_docker && docker build -t myapp .
cd 13_websocket && go mod tidy && go run main.go
cd 14_file_upload && go mod tidy && go run main.go
cd 15_logging && go mod tidy && go run main.go
cd 16_validation && go mod tidy && go run main.go
```

## 🔄 JS to Go Quick Reference

| JavaScript | Go |
|------------|-----|
| `let x = 5` | `x := 5` |
| `const x = 5` | `const x = 5` |
| `null / undefined` | `nil` (pointers only) |
| `array.push(x)` | `slice = append(slice, x)` |
| `object.key` | `map["key"]` or `struct.Field` |
| `class` | `struct` + methods |
| `async/await` | goroutines + channels |
| `try/catch` | `if err != nil` |
| `Promise.all()` | `sync.WaitGroup` |
| `express()` | `gin.Default()` |
| `app.get()` | `r.GET()` |
| `req.body` | `c.ShouldBindJSON()` |
| `res.json()` | `c.JSON()` |

## 🎯 Learning Path

```
Week 1-2: Core Go
├── 01_basics      - Variables, Types
├── 02_functions   - Functions, Errors
├── 03_interfaces  - Interfaces
└── 04_concurrency - Goroutines, Channels

Week 3: Web Basics
├── 05_packages    - Project Structure
├── 06_gin_basics  - HTTP Framework
├── 07_gorm        - Database ORM
└── 08_jwt_auth    - Authentication

Week 4: Production
├── 09_clean_arch  - Architecture
├── 10_mini_project - Complete API
├── 11_testing     - Testing
└── 12_docker      - Containerization

Week 5: Advanced
├── 13_websocket   - Real-time
├── 14_file_upload - File Handling
├── 15_logging     - Structured Logs
└── 16_validation  - Input Validation
```

## 📦 Key Packages Used

| Package | Purpose |
|---------|---------|
| `github.com/gin-gonic/gin` | HTTP framework |
| `gorm.io/gorm` | Database ORM |
| `github.com/golang-jwt/jwt/v5` | JWT authentication |
| `golang.org/x/crypto/bcrypt` | Password hashing |
| `github.com/gorilla/websocket` | WebSocket |
| `go.uber.org/zap` | Structured logging |
| `github.com/robfig/cron/v3` | Cron jobs |
| `github.com/go-playground/validator` | Validation |

## ✅ Skills After Completing

- ✅ Build REST APIs with Go + Gin
- ✅ Work with databases using GORM
- ✅ Implement JWT authentication
- ✅ Structure projects with Clean Architecture
- ✅ Handle concurrency with goroutines
- ✅ Write tests and benchmarks
- ✅ Containerize with Docker
- ✅ Real-time features with WebSocket
- ✅ File upload handling
- ✅ Structured logging
- ✅ Input validation

## 📖 Resources

- [Go Official Docs](https://go.dev/doc/)
- [Go by Example](https://gobyexample.com/)
- [Gin Documentation](https://gin-gonic.com/docs/)
- [GORM Documentation](https://gorm.io/docs/)
- [Effective Go](https://go.dev/doc/effective_go)

---

Happy coding! 🎉
