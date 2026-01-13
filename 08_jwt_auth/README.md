# JWT Authentication

## Run

```bash
cd 08_jwt_auth
go mod tidy
go run main.go
```

## Test với cURL

### 1. Register

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123",
    "name": "John Doe"
  }'
```

### 2. Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

Response:
```json
{
  "message": "Login successful",
  "user": {...},
  "tokens": {
    "access_token": "eyJhbG...",
    "refresh_token": "eyJhbG...",
    "expires_in": 900
  }
}
```

### 3. Access Protected Route

```bash
# Copy access_token from login response
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### 4. Refresh Token

```bash
curl -X POST http://localhost:8080/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "YOUR_REFRESH_TOKEN"
  }'
```

## JWT Flow

```
┌─────────┐         ┌─────────┐         ┌─────────┐
│  Client │         │  Server │         │   DB    │
└────┬────┘         └────┬────┘         └────┬────┘
     │                   │                   │
     │  POST /login      │                   │
     │──────────────────>│                   │
     │                   │  Verify user      │
     │                   │──────────────────>│
     │                   │<──────────────────│
     │                   │                   │
     │  {access_token,   │                   │
     │   refresh_token}  │                   │
     │<──────────────────│                   │
     │                   │                   │
     │  GET /api/profile │                   │
     │  Auth: Bearer xxx │                   │
     │──────────────────>│                   │
     │                   │  Validate JWT     │
     │                   │  (no DB call!)    │
     │  {user data}      │                   │
     │<──────────────────│                   │
     │                   │                   │
```

## Key Concepts

| Concept | Description |
|---------|-------------|
| Access Token | Short-lived (15 min), used for API calls |
| Refresh Token | Long-lived (7 days), used to get new access token |
| bcrypt | Password hashing algorithm |
| Claims | Data stored in JWT (userID, email, role) |
| Middleware | Validates token on every protected request |
