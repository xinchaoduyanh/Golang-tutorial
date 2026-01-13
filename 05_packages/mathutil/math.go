// Package mathutil provides basic math utility functions
package mathutil

// Add returns the sum of two integers
// Exported function (viết hoa chữ cái đầu)
func Add(a, b int) int {
	return a + b
}

// Subtract returns the difference of two integers
func Subtract(a, b int) int {
	return a - b
}

// Multiply returns the product of two integers
func Multiply(a, b int) int {
	return a * b
}

// Divide returns the quotient of two floats
func Divide(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// Max returns the larger of two integers
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Min returns the smaller of two integers
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// helper function - unexported (viết thường chữ cái đầu)
// Chỉ có thể dùng trong package này
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
