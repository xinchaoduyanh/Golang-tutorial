package main

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// ============================================
// CUSTOM VALIDATORS
// ============================================

// Register custom validators
func registerCustomValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// Vietnamese phone number
		v.RegisterValidation("vnphone", validateVNPhone)

		// No spaces
		v.RegisterValidation("nospace", validateNoSpace)

		// Strong password
		v.RegisterValidation("strongpassword", validateStrongPassword)

		// Valid username
		v.RegisterValidation("username", validateUsername)
	}
}

func validateVNPhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// Vietnam phone: starts with 0, 10 digits
	matched, _ := regexp.MatchString(`^0[0-9]{9}$`, phone)
	return matched
}

func validateNoSpace(fl validator.FieldLevel) bool {
	return !strings.Contains(fl.Field().String(), " ")
}

func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(password)

	return hasUpper && hasLower && hasDigit && hasSpecial
}

func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	// Only letters, numbers, underscore, 3-20 chars
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]{3,20}$`, username)
	return matched
}

// ============================================
// REQUEST DTOs
// ============================================

type RegisterRequest struct {
	Username string `json:"username" binding:"required,username"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,strongpassword"`
	Phone    string `json:"phone" binding:"omitempty,vnphone"`
	Age      int    `json:"age" binding:"required,gte=18,lte=120"`
}

type UpdateProfileRequest struct {
	Name     string `json:"name" binding:"omitempty,min=2,max=100"`
	Bio      string `json:"bio" binding:"omitempty,max=500"`
	Website  string `json:"website" binding:"omitempty,url"`
	Birthday string `json:"birthday" binding:"omitempty,datetime=2006-01-02"`
}

type CreateProductRequest struct {
	Name        string   `json:"name" binding:"required,min=2,max=200"`
	Description string   `json:"description" binding:"max=1000"`
	Price       float64  `json:"price" binding:"required,gt=0"`
	Stock       int      `json:"stock" binding:"gte=0"`
	SKU         string   `json:"sku" binding:"required,alphanum,len=10"`
	Categories  []string `json:"categories" binding:"required,min=1,max=5,dive,min=2"`
	Tags        []string `json:"tags" binding:"omitempty,max=10,dive,min=1,max=30"`
}

type SearchRequest struct {
	Query    string `form:"q" binding:"required,min=1,max=100"`
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PerPage  int    `form:"per_page" binding:"omitempty,min=1,max=100"`
	SortBy   string `form:"sort_by" binding:"omitempty,oneof=created_at price name"`
	SortDir  string `form:"sort_dir" binding:"omitempty,oneof=asc desc"`
}

type TransferRequest struct {
	FromAccount string  `json:"from_account" binding:"required,len=10,numeric"`
	ToAccount   string  `json:"to_account" binding:"required,len=10,numeric,nefield=FromAccount"`
	Amount      float64 `json:"amount" binding:"required,gt=0,lte=1000000"`
	Note        string  `json:"note" binding:"omitempty,max=200"`
}

// ============================================
// ERROR RESPONSE HELPERS
// ============================================

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func formatValidationErrors(err error) []ValidationError {
	var errors []ValidationError

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			errors = append(errors, ValidationError{
				Field:   toSnakeCase(e.Field()),
				Message: getErrorMessage(e),
			})
		}
	}

	return errors
}

func getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is too short (min: " + e.Param() + ")"
	case "max":
		return "Value is too long (max: " + e.Param() + ")"
	case "gte":
		return "Value must be greater than or equal to " + e.Param()
	case "lte":
		return "Value must be less than or equal to " + e.Param()
	case "gt":
		return "Value must be greater than " + e.Param()
	case "len":
		return "Length must be exactly " + e.Param()
	case "oneof":
		return "Value must be one of: " + e.Param()
	case "url":
		return "Invalid URL format"
	case "alphanum":
		return "Only alphanumeric characters allowed"
	case "numeric":
		return "Only numeric characters allowed"
	case "datetime":
		return "Invalid date format (expected: " + e.Param() + ")"
	case "nefield":
		return "Value must be different from " + e.Param()
	case "vnphone":
		return "Invalid Vietnam phone number"
	case "strongpassword":
		return "Password must be at least 8 chars with uppercase, lowercase, number and special char"
	case "username":
		return "Username must be 3-20 chars, only letters, numbers and underscore"
	case "nospace":
		return "Spaces are not allowed"
	default:
		return "Invalid value"
	}
}

func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return strings.ToLower(string(result))
}

// ============================================
// MAIN
// ============================================

func main() {
	// Register custom validators
	registerCustomValidators()

	r := gin.Default()

	// ============================================
	// EXAMPLES
	// ============================================

	// Register user
	r.POST("/register", func(c *gin.Context) {
		var req RegisterRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"errors":  formatValidationErrors(err),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "User registered",
			"user": gin.H{
				"username": req.Username,
				"email":    req.Email,
			},
		})
	})

	// Update profile
	r.PUT("/profile", func(c *gin.Context) {
		var req UpdateProfileRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"errors":  formatValidationErrors(err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Profile updated",
		})
	})

	// Create product
	r.POST("/products", func(c *gin.Context) {
		var req CreateProductRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"errors":  formatValidationErrors(err),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Product created",
			"product": req,
		})
	})

	// Search with query params
	r.GET("/search", func(c *gin.Context) {
		var req SearchRequest

		if err := c.ShouldBindQuery(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"errors":  formatValidationErrors(err),
			})
			return
		}

		// Set defaults
		if req.Page == 0 {
			req.Page = 1
		}
		if req.PerPage == 0 {
			req.PerPage = 20
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"query":   req,
		})
	})

	// Money transfer
	r.POST("/transfer", func(c *gin.Context) {
		var req TransferRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"errors":  formatValidationErrors(err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Transfer completed",
		})
	})

	// Test page
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, htmlPage)
	})

	r.Run(":8080")
}

const htmlPage = `
<!DOCTYPE html>
<html>
<head>
    <title>Validation Demo</title>
    <style>
        body { font-family: Arial; max-width: 600px; margin: 50px auto; padding: 20px; }
        .form-group { margin: 15px 0; }
        label { display: block; margin-bottom: 5px; }
        input, textarea { width: 100%; padding: 8px; box-sizing: border-box; }
        button { padding: 10px 20px; background: #4CAF50; color: white; border: none; cursor: pointer; }
        .result { margin-top: 20px; padding: 15px; background: #f5f5f5; border-radius: 4px; }
        .error { color: red; }
        pre { background: #263238; color: #aed581; padding: 15px; overflow-x: auto; }
    </style>
</head>
<body>
    <h1>Validation Demo</h1>

    <h2>Register</h2>
    <form id="registerForm">
        <div class="form-group">
            <label>Username (3-20 chars, letters/numbers/_)</label>
            <input name="username" value="john_doe">
        </div>
        <div class="form-group">
            <label>Email</label>
            <input name="email" type="email" value="john@example.com">
        </div>
        <div class="form-group">
            <label>Password (8+ chars, upper, lower, number, special)</label>
            <input name="password" type="password" value="Test@123">
        </div>
        <div class="form-group">
            <label>Phone (VN format: 0xxxxxxxxx)</label>
            <input name="phone" value="0901234567">
        </div>
        <div class="form-group">
            <label>Age (18-120)</label>
            <input name="age" type="number" value="25">
        </div>
        <button type="submit">Register</button>
    </form>

    <div class="result" id="result"></div>

    <script>
        document.getElementById('registerForm').onsubmit = async (e) => {
            e.preventDefault();
            const form = e.target;
            const data = {
                username: form.username.value,
                email: form.email.value,
                password: form.password.value,
                phone: form.phone.value,
                age: parseInt(form.age.value)
            };

            const res = await fetch('/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(data)
            });
            const result = await res.json();
            document.getElementById('result').innerHTML = '<pre>' + JSON.stringify(result, null, 2) + '</pre>';
        };
    </script>
</body>
</html>
`
