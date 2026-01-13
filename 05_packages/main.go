package main

import (
	"fmt"

	// Import local packages
	"packages/mathutil"
	"packages/models"
	"packages/stringutil"
)

func main() {
	fmt.Println("=== GO PACKAGES & MODULES ===")
	fmt.Println()

	// Sử dụng package mathutil
	fmt.Println("📌 MATH UTILITIES")
	fmt.Printf("Add(5, 3) = %d\n", mathutil.Add(5, 3))
	fmt.Printf("Subtract(10, 4) = %d\n", mathutil.Subtract(10, 4))
	fmt.Printf("Multiply(6, 7) = %d\n", mathutil.Multiply(6, 7))
	fmt.Printf("Divide(20, 4) = %.2f\n", mathutil.Divide(20, 4))
	fmt.Printf("Max(15, 23) = %d\n", mathutil.Max(15, 23))
	fmt.Printf("Min(15, 23) = %d\n", mathutil.Min(15, 23))
	fmt.Println()

	// Sử dụng package stringutil
	fmt.Println("📌 STRING UTILITIES")
	fmt.Printf("Reverse('hello') = %s\n", stringutil.Reverse("hello"))
	fmt.Printf("IsPalindrome('radar') = %t\n", stringutil.IsPalindrome("radar"))
	fmt.Printf("IsPalindrome('hello') = %t\n", stringutil.IsPalindrome("hello"))
	fmt.Printf("Capitalize('hello world') = %s\n", stringutil.Capitalize("hello world"))
	fmt.Printf("WordCount('hello world foo') = %d\n", stringutil.WordCount("hello world foo"))
	fmt.Println()

	// Sử dụng package models
	fmt.Println("📌 MODELS")
	user := models.NewUser(1, "John Doe", "john@example.com")
	fmt.Printf("User: %+v\n", user)
	fmt.Printf("User.FullInfo() = %s\n", user.FullInfo())

	// Private field không access được từ bên ngoài package
	// user.password = "123" // ❌ Compile error!

	user.SetPassword("secret123")
	fmt.Printf("Password valid: %t\n", user.CheckPassword("secret123"))
	fmt.Printf("Password valid: %t\n", user.CheckPassword("wrong"))
	fmt.Println()

	// Product model
	product := models.Product{
		ID:    1,
		Name:  "Laptop",
		Price: 999.99,
		Stock: 10,
	}
	fmt.Printf("Product: %s\n", product.String())
	fmt.Printf("IsAvailable: %t\n", product.IsAvailable())
	fmt.Println()

	fmt.Println("=== KEY TAKEAWAYS ===")
	fmt.Println("1. Package name = folder name")
	fmt.Println("2. Exported = Viết hoa chữ cái đầu (Public)")
	fmt.Println("3. unexported = viết thường chữ cái đầu (private)")
	fmt.Println("4. go mod init <module-name> để tạo module")
	fmt.Println("5. Import bằng module-path/package-name")
}
