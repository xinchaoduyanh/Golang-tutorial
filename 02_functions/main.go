package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("=== GO FUNCTIONS & ERROR HANDLING ===")
	fmt.Println()

	basicFunctions()
	multipleReturns()
	namedReturns()
	variadicFunctions()
	anonymousFunctions()
	closures()
	errorHandling()
	deferExample()
	panicRecoverExample()
}

// ============================================
// 1. BASIC FUNCTIONS
// ============================================
func basicFunctions() {
	fmt.Println("📌 1. BASIC FUNCTIONS")
	fmt.Println("----------------------------")

	// ❌ JavaScript:
	// function add(a, b) { return a + b; }
	// const add = (a, b) => a + b;

	// ✅ Go: func name(params) returnType { }
	result := add(5, 3)
	fmt.Printf("add(5, 3) = %d\n", result)

	// Gọi function với same type params
	result2 := multiply(4, 5)
	fmt.Printf("multiply(4, 5) = %d\n", result2)

	fmt.Println()
}

// Cách viết đầy đủ
func add(a int, b int) int {
	return a + b
}

// Shorthand khi params cùng type
func multiply(a, b int) int {
	return a * b
}

// ============================================
// 2. MULTIPLE RETURN VALUES (Đặc trưng Go!)
// ============================================
func multipleReturns() {
	fmt.Println("📌 2. MULTIPLE RETURN VALUES")
	fmt.Println("----------------------------")

	// ❌ JS: Phải return object hoặc array
	// function divide(a, b) { return { result: a/b, error: null }; }

	// ✅ Go: Native support multiple returns
	result, remainder := divide(17, 5)
	fmt.Printf("17 / 5 = %d, remainder = %d\n", result, remainder)

	// Swap values
	a, b := 10, 20
	a, b = swap(a, b)
	fmt.Printf("After swap: a=%d, b=%d\n", a, b)

	// Ignore return value với _
	onlyQuotient, _ := divide(10, 3)
	fmt.Printf("10 / 3 = %d (bỏ qua remainder)\n", onlyQuotient)

	fmt.Println()
}

func divide(a, b int) (int, int) {
	return a / b, a % b
}

func swap(a, b int) (int, int) {
	return b, a
}

// ============================================
// 3. NAMED RETURN VALUES
// ============================================
func namedReturns() {
	fmt.Println("📌 3. NAMED RETURN VALUES")
	fmt.Println("----------------------------")

	area, perimeter := rectangleInfo(5, 3)
	fmt.Printf("Rectangle 5x3: area=%d, perimeter=%d\n", area, perimeter)

	fmt.Println()
}

// Named returns - tự động khởi tạo với zero value
func rectangleInfo(width, height int) (area int, perimeter int) {
	area = width * height
	perimeter = 2 * (width + height)
	return // naked return - trả về các named values
}

// ============================================
// 4. VARIADIC FUNCTIONS (giống rest params JS)
// ============================================
func variadicFunctions() {
	fmt.Println("📌 4. VARIADIC FUNCTIONS")
	fmt.Println("----------------------------")

	// ❌ JS: function sum(...numbers) { }
	// ✅ Go: func sum(numbers ...int) { }

	total := sum(1, 2, 3, 4, 5)
	fmt.Printf("sum(1,2,3,4,5) = %d\n", total)

	// Pass slice vào variadic function
	numbers := []int{10, 20, 30}
	total2 := sum(numbers...) // ... spread operator
	fmt.Printf("sum([]int{10,20,30}...) = %d\n", total2)

	// Mix regular params với variadic
	printAll("Numbers:", 1, 2, 3)

	fmt.Println()
}

func sum(numbers ...int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total
}

func printAll(prefix string, numbers ...int) {
	fmt.Printf("%s %v\n", prefix, numbers)
}

// ============================================
// 5. ANONYMOUS FUNCTIONS (giống arrow functions)
// ============================================
func anonymousFunctions() {
	fmt.Println("📌 5. ANONYMOUS FUNCTIONS")
	fmt.Println("----------------------------")

	// ❌ JS: const double = (x) => x * 2;
	// ✅ Go: Assign function to variable

	double := func(x int) int {
		return x * 2
	}
	fmt.Printf("double(5) = %d\n", double(5))

	// Immediately Invoked Function Expression (IIFE)
	result := func(a, b int) int {
		return a + b
	}(3, 4) // Gọi ngay
	fmt.Printf("IIFE result = %d\n", result)

	// Function as parameter (callback)
	apply := func(x int, operation func(int) int) int {
		return operation(x)
	}

	triple := func(x int) int { return x * 3 }
	fmt.Printf("apply(5, triple) = %d\n", apply(5, triple))

	fmt.Println()
}

// ============================================
// 6. CLOSURES
// ============================================
func closures() {
	fmt.Println("📌 6. CLOSURES")
	fmt.Println("----------------------------")

	// Closure = function + environment (captured variables)
	// Giống JS closures

	counter := makeCounter()
	fmt.Printf("counter() = %d\n", counter())
	fmt.Printf("counter() = %d\n", counter())
	fmt.Printf("counter() = %d\n", counter())

	// Mỗi closure có state riêng
	counter2 := makeCounter()
	fmt.Printf("counter2() = %d (separate state)\n", counter2())

	// Closure với parameter
	adder := makeAdder(10)
	fmt.Printf("adder(5) = %d\n", adder(5))
	fmt.Printf("adder(20) = %d\n", adder(20))

	fmt.Println()
}

func makeCounter() func() int {
	count := 0 // captured variable
	return func() int {
		count++
		return count
	}
}

func makeAdder(base int) func(int) int {
	return func(x int) int {
		return base + x
	}
}

// ============================================
// 7. ERROR HANDLING (QUAN TRỌNG!)
// ============================================
func errorHandling() {
	fmt.Println("📌 7. ERROR HANDLING")
	fmt.Println("----------------------------")

	// ❌ JS: try/catch
	// try {
	//   const result = mightFail();
	// } catch (err) {
	//   console.error(err);
	// }

	// ✅ Go: Return error as value (convention: error là return cuối cùng)
	// Go KHÔNG có try/catch!

	// Pattern 1: Check error ngay
	result, err := safeDivide(10, 2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	// Pattern 2: Error case
	result2, err := safeDivide(10, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10 / 0 = %.2f\n", result2)
	}

	// Pattern 3: Parse với error handling
	parseAndDouble("42")
	parseAndDouble("abc")

	// Pattern 4: Custom error
	err = validateAge(-5)
	if err != nil {
		fmt.Printf("Validation error: %v\n", err)
	}

	fmt.Println()
}

func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func parseAndDouble(s string) {
	num, err := strconv.Atoi(s)
	if err != nil {
		fmt.Printf("Cannot parse '%s': %v\n", s, err)
		return // early return
	}
	fmt.Printf("Double of %s = %d\n", s, num*2)
}

// Custom error
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func validateAge(age int) error {
	if age < 0 {
		return ValidationError{
			Field:   "age",
			Message: "must be non-negative",
		}
	}
	if age > 150 {
		return ValidationError{
			Field:   "age",
			Message: "must be less than 150",
		}
	}
	return nil
}

// ============================================
// 8. DEFER (Cleanup pattern)
// ============================================
func deferExample() {
	fmt.Println("📌 8. DEFER")
	fmt.Println("----------------------------")

	// defer = chạy function khi function hiện tại kết thúc
	// Giống finally trong JS, nhưng flexible hơn

	// Thứ tự: LIFO (Last In, First Out)
	fmt.Println("Counting:")
	for i := 1; i <= 3; i++ {
		defer fmt.Printf("  deferred: %d\n", i)
	}
	fmt.Println("  normal execution done")

	// Use case phổ biến: cleanup resources
	// file, _ := os.Open("file.txt")
	// defer file.Close()  // Đảm bảo file được close

	// database connection
	// defer db.Close()

	// mutex unlock
	// mutex.Lock()
	// defer mutex.Unlock()

	fmt.Println()
}

// ============================================
// 9. PANIC & RECOVER (giống throw/catch)
// ============================================
func panicRecoverExample() {
	fmt.Println("📌 9. PANIC & RECOVER")
	fmt.Println("----------------------------")

	// panic = runtime error, dừng chương trình
	// recover = bắt panic trong defer

	// Ví dụ với recover
	safeFunction()
	fmt.Println("Program continues after recover")

	// ⚠️ QUAN TRỌNG:
	// - KHÔNG dùng panic/recover như try/catch
	// - Chỉ dùng panic cho unrecoverable errors
	// - Prefer returning errors

	fmt.Println()
	fmt.Println("🎉 HOÀN THÀNH FUNCTIONS & ERROR HANDLING!")
	fmt.Println("Tiếp theo: Interfaces, Goroutines, Channels...")
}

func safeFunction() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic: %v\n", r)
		}
	}()

	fmt.Println("About to panic...")
	panic("something went wrong!")
	// Code sau panic không chạy
	fmt.Println("This won't print")
}
