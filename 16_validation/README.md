# Input Validation with Gin

## Run

```bash
cd 16_validation
go mod tidy
go run main.go
```

Open http://localhost:8080 to test validation.

## Built-in Validators

| Tag | Description | Example |
|-----|-------------|---------|
| `required` | Field must not be empty | `binding:"required"` |
| `email` | Valid email format | `binding:"email"` |
| `url` | Valid URL format | `binding:"url"` |
| `min` | Min length/value | `binding:"min=3"` |
| `max` | Max length/value | `binding:"max=100"` |
| `len` | Exact length | `binding:"len=10"` |
| `gte` | Greater than or equal | `binding:"gte=18"` |
| `lte` | Less than or equal | `binding:"lte=120"` |
| `gt` | Greater than | `binding:"gt=0"` |
| `lt` | Less than | `binding:"lt=100"` |
| `oneof` | Must be one of values | `binding:"oneof=admin user"` |
| `alphanum` | Only letters and numbers | `binding:"alphanum"` |
| `numeric` | Only numbers | `binding:"numeric"` |
| `alpha` | Only letters | `binding:"alpha"` |
| `datetime` | Date format | `binding:"datetime=2006-01-02"` |
| `uuid` | Valid UUID | `binding:"uuid"` |

## Combining Validators

```go
type Request struct {
    // Required, email format
    Email string `binding:"required,email"`

    // Required, min 6 chars, max 100 chars
    Password string `binding:"required,min=6,max=100"`

    // Optional, but if provided must be valid URL
    Website string `binding:"omitempty,url"`

    // Must be one of these values
    Role string `binding:"required,oneof=admin user guest"`

    // Number between 18 and 120
    Age int `binding:"required,gte=18,lte=120"`
}
```

## Array/Slice Validation

```go
type Request struct {
    // Required, 1-5 items
    Categories []string `binding:"required,min=1,max=5"`

    // Each item must be at least 2 chars
    Tags []string `binding:"dive,min=2"`

    // Required, each item validated
    Emails []string `binding:"required,dive,email"`
}
```

## Custom Validators

```go
// Register
func init() {
    if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
        v.RegisterValidation("myvalidator", myValidatorFunc)
    }
}

// Implement
func myValidatorFunc(fl validator.FieldLevel) bool {
    value := fl.Field().String()
    // Return true if valid
    return len(value) > 0
}

// Use
type Request struct {
    Field string `binding:"myvalidator"`
}
```

## Error Handling

```go
if err := c.ShouldBindJSON(&req); err != nil {
    if validationErrors, ok := err.(validator.ValidationErrors); ok {
        for _, e := range validationErrors {
            fmt.Println("Field:", e.Field())
            fmt.Println("Tag:", e.Tag())
            fmt.Println("Value:", e.Value())
        }
    }
}
```

## Response Format

```json
{
  "success": false,
  "errors": [
    {
      "field": "email",
      "message": "Invalid email format"
    },
    {
      "field": "password",
      "message": "Value is too short (min: 8)"
    }
  ]
}
```
