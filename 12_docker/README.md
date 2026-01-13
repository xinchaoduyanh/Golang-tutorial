# Docker cho Go Application

## Files trong folder này

```
12_docker/
├── Dockerfile              # Single-stage build
├── Dockerfile.multi        # Multi-stage build (recommended)
├── docker-compose.yml      # Docker Compose
├── .dockerignore          # Ignore files
├── main.go                # Sample app
└── README.md
```

## Quick Start

```bash
# Build image
docker build -t my-go-app .

# Run container
docker run -p 8080:8080 my-go-app

# With docker-compose
docker-compose up -d
```

## Dockerfile Explained

### Single-stage (Simple, larger image ~300MB)
```dockerfile
FROM golang:1.21
WORKDIR /app
COPY . .
RUN go build -o main .
CMD ["./main"]
```

### Multi-stage (Production, smaller image ~15MB)
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Run stage
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
```

## Docker Commands

```bash
# Build
docker build -t app-name .
docker build -t app-name -f Dockerfile.multi .

# Run
docker run -p 8080:8080 app-name
docker run -d -p 8080:8080 --name my-app app-name
docker run -e PORT=3000 -p 3000:3000 app-name

# Logs
docker logs my-app
docker logs -f my-app  # follow

# Stop/Remove
docker stop my-app
docker rm my-app
docker rmi app-name

# Shell into container
docker exec -it my-app /bin/sh
```

## Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all
docker-compose down

# Rebuild
docker-compose up -d --build
```

## Best Practices

1. **Use multi-stage builds** - Smaller images
2. **Use Alpine base** - Minimal OS
3. **Don't run as root** - Security
4. **Use .dockerignore** - Faster builds
5. **Cache dependencies** - Copy go.mod first
6. **Set CGO_ENABLED=0** - Static binary
