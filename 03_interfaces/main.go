package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("=== GO INTERFACES ===")
	fmt.Println("Khác với JS - Go dùng implicit interface implementation")
	fmt.Println()

	basicInterface()
	multipleInterfaces()
	emptyInterface()
	typeAssertions()
	typeSwitches()
	interfaceComposition()
	commonInterfaces()
}

// ============================================
// 1. BASIC INTERFACE
// ============================================

// ❌ JS/TS:
// interface Shape {
//   area(): number;
// }
// class Circle implements Shape { ... }

// ✅ Go: Interface = tập hợp method signatures
// KHÔNG có keyword "implements" - implicit implementation!

type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle "implements" Shape bằng cách có đủ methods
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Rectangle cũng "implements" Shape
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func basicInterface() {
	fmt.Println("📌 1. BASIC INTERFACE")
	fmt.Println("----------------------------")

	// Có thể dùng Shape type cho cả Circle và Rectangle
	var s1 Shape = Circle{Radius: 5}
	var s2 Shape = Rectangle{Width: 4, Height: 3}

	fmt.Printf("Circle: Area=%.2f, Perimeter=%.2f\n", s1.Area(), s1.Perimeter())
	fmt.Printf("Rectangle: Area=%.2f, Perimeter=%.2f\n", s2.Area(), s2.Perimeter())

	// Function nhận interface type
	printShapeInfo(Circle{Radius: 10})
	printShapeInfo(Rectangle{Width: 5, Height: 8})

	// Slice of interfaces
	shapes := []Shape{
		Circle{Radius: 2},
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 5},
	}

	totalArea := 0.0
	for _, shape := range shapes {
		totalArea += shape.Area()
	}
	fmt.Printf("Total area of all shapes: %.2f\n", totalArea)

	fmt.Println()
}

func printShapeInfo(s Shape) {
	fmt.Printf("Shape info: Area=%.2f, Perimeter=%.2f\n", s.Area(), s.Perimeter())
}

// ============================================
// 2. MULTIPLE INTERFACES
// ============================================

type Printer interface {
	Print() string
}

type Scanner interface {
	Scan() string
}

// Document implements cả 2 interfaces
type Document struct {
	Content string
}

func (d Document) Print() string {
	return "Printing: " + d.Content
}

func (d Document) Scan() string {
	return "Scanning: " + d.Content
}

func multipleInterfaces() {
	fmt.Println("📌 2. MULTIPLE INTERFACES")
	fmt.Println("----------------------------")

	doc := Document{Content: "Hello World"}

	// doc có thể được dùng như Printer hoặc Scanner
	var p Printer = doc
	var s Scanner = doc

	fmt.Println(p.Print())
	fmt.Println(s.Scan())

	fmt.Println()
}

// ============================================
// 3. EMPTY INTERFACE (interface{} hoặc any)
// ============================================

func emptyInterface() {
	fmt.Println("📌 3. EMPTY INTERFACE (any)")
	fmt.Println("----------------------------")

	// interface{} = không có method nào
	// Mọi type đều implement empty interface
	// Giống "any" trong TypeScript

	// Go 1.18+: có thể dùng "any" thay cho interface{}
	var anything interface{}

	anything = 42
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)

	anything = "hello"
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)

	anything = Circle{Radius: 5}
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)

	// Slice chứa mixed types
	mixed := []interface{}{
		42,
		"hello",
		true,
		Circle{Radius: 3},
	}

	fmt.Println("Mixed slice:")
	for i, v := range mixed {
		fmt.Printf("  [%d] %v (type: %T)\n", i, v, v)
	}

	// Function nhận any type
	printAnything(100)
	printAnything("Go is awesome")
	printAnything([]int{1, 2, 3})

	fmt.Println()
}

func printAnything(v interface{}) {
	fmt.Printf("Value: %v, Type: %T\n", v, v)
}

// ============================================
// 4. TYPE ASSERTIONS
// ============================================

func typeAssertions() {
	fmt.Println("📌 4. TYPE ASSERTIONS")
	fmt.Println("----------------------------")

	// Khi có interface{}, cần "assert" về concrete type để dùng

	var i interface{} = "hello"

	// Cách 1: Direct assertion (panic nếu sai type!)
	s := i.(string)
	fmt.Printf("String value: %s\n", s)

	// Cách 2: Safe assertion với comma-ok (RECOMMENDED)
	s2, ok := i.(string)
	if ok {
		fmt.Printf("Is string: %s\n", s2)
	}

	// Check type không match
	n, ok := i.(int)
	if ok {
		fmt.Printf("Is int: %d\n", n)
	} else {
		fmt.Println("Not an int!")
	}

	// Type assertion với custom types
	var shape Shape = Circle{Radius: 5}

	// Assert về Circle để access Radius
	if circle, ok := shape.(Circle); ok {
		fmt.Printf("Circle radius: %.2f\n", circle.Radius)
	}

	fmt.Println()
}

// ============================================
// 5. TYPE SWITCHES
// ============================================

func typeSwitches() {
	fmt.Println("📌 5. TYPE SWITCHES")
	fmt.Println("----------------------------")

	// switch trên type thay vì value

	checkType(42)
	checkType("hello")
	checkType(3.14)
	checkType(true)
	checkType([]int{1, 2, 3})
	checkType(Circle{Radius: 5})

	fmt.Println()
}

func checkType(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Printf("Integer: %d (doubled: %d)\n", v, v*2)
	case string:
		fmt.Printf("String: %s (length: %d)\n", v, len(v))
	case float64:
		fmt.Printf("Float: %.2f\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	case Circle:
		fmt.Printf("Circle with radius: %.2f\n", v.Radius)
	case Shape:
		fmt.Printf("Some Shape with area: %.2f\n", v.Area())
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

// ============================================
// 6. INTERFACE COMPOSITION (Embedding)
// ============================================

// Nhỏ, focused interfaces (Go convention)
type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}

type Closer interface {
	Close() error
}

// Compose interfaces
type ReadWriter interface {
	Reader
	Writer
}

type ReadWriteCloser interface {
	Reader
	Writer
	Closer
}

// Custom composed interface
type Describable interface {
	Describe() string
}

type Valuable interface {
	Value() float64
}

type Asset interface {
	Describable
	Valuable
}

// Product implements Asset
type Product struct {
	Name  string
	Price float64
}

func (p Product) Describe() string {
	return fmt.Sprintf("Product: %s", p.Name)
}

func (p Product) Value() float64 {
	return p.Price
}

func interfaceComposition() {
	fmt.Println("📌 6. INTERFACE COMPOSITION")
	fmt.Println("----------------------------")

	product := Product{Name: "Laptop", Price: 999.99}

	// Product là Asset vì implement cả Describable và Valuable
	var asset Asset = product

	fmt.Println(asset.Describe())
	fmt.Printf("Value: $%.2f\n", asset.Value())

	// Cũng có thể dùng như từng interface riêng
	var d Describable = product
	var v Valuable = product
	fmt.Println(d.Describe())
	fmt.Printf("Value: $%.2f\n", v.Value())

	fmt.Println()
}

// ============================================
// 7. COMMON INTERFACES trong Go stdlib
// ============================================

// Stringer - giống toString() trong JS
type User struct {
	Name  string
	Email string
}

func (u User) String() string {
	return fmt.Sprintf("User{name: %s, email: %s}", u.Name, u.Email)
}

// error interface
type CustomError struct {
	Code    int
	Message string
}

func (e CustomError) Error() string {
	return fmt.Sprintf("Error %d: %s", e.Code, e.Message)
}

func commonInterfaces() {
	fmt.Println("📌 7. COMMON INTERFACES")
	fmt.Println("----------------------------")

	// fmt.Stringer - tự động gọi khi print
	user := User{Name: "John", Email: "john@example.com"}
	fmt.Println(user) // Tự động gọi String()

	// error interface
	err := CustomError{Code: 404, Message: "Not found"}
	fmt.Printf("Error: %v\n", err)

	// io.Reader, io.Writer - đọc/ghi data
	// sort.Interface - custom sorting
	// json.Marshaler, json.Unmarshaler - custom JSON

	fmt.Println()
	fmt.Println("=== KEY TAKEAWAYS ===")
	fmt.Println("1. Interface = method signatures, không có data")
	fmt.Println("2. Implicit implementation - không cần 'implements' keyword")
	fmt.Println("3. Prefer small, focused interfaces")
	fmt.Println("4. interface{} / any = accept any type")
	fmt.Println("5. Use type assertions/switches để access concrete types")
	fmt.Println()
	fmt.Println("🎉 HOÀN THÀNH INTERFACES!")
}
