package main

import "fmt"

func main() {
	fmt.Println("=== GO BASICS CHO NODEJS DEVELOPER ===")
	fmt.Println()

	// Chạy từng phần để học
	variableDeclarations()
	basicTypes()
	typeConversions()
	arraysAndSlices()
	mapsExample()
	structsExample()
	pointersExample()
	constantsExample()
}

// ============================================
// 1. VARIABLE DECLARATIONS
// ============================================
func variableDeclarations() {
	fmt.Println("📌 1. VARIABLE DECLARATIONS")
	fmt.Println("----------------------------")

	// ❌ JavaScript:
	// let name = "John"
	// const age = 25
	// var city = "Hanoi"

	// ✅ Go - Cách 1: var keyword (giống let/const của JS)
	var name string = "John"
	var age int = 25

	// ✅ Go - Cách 2: Type inference (Go tự suy ra type)
	var city = "Hanoi" // Go biết đây là string

	// ✅ Go - Cách 3: Short declaration := (THƯỜNG DÙNG NHẤT)
	// Chỉ dùng được TRONG function, không dùng ở global scope
	country := "Vietnam" // Tương đương: var country string = "Vietnam"

	// ✅ Go - Khai báo nhiều biến cùng lúc
	var x, y, z int = 1, 2, 3
	a, b, c := "hello", 42, true

	// ✅ Go - Zero values (khác JS undefined/null)
	var uninitString string // = "" (empty string, KHÔNG PHẢI undefined)
	var uninitInt int       // = 0
	var uninitBool bool     // = false

	fmt.Printf("name: %s, age: %d, city: %s, country: %s\n", name, age, city, country)
	fmt.Printf("x=%d, y=%d, z=%d\n", x, y, z)
	fmt.Printf("a=%s, b=%d, c=%t\n", a, b, c)
	fmt.Printf("Zero values -> string: '%s', int: %d, bool: %t\n", uninitString, uninitInt, uninitBool)
	fmt.Println()
}

// ============================================
// 2. BASIC TYPES
// ============================================
func basicTypes() {
	fmt.Println("📌 2. BASIC TYPES")
	fmt.Println("----------------------------")

	// JS chỉ có: number, string, boolean, null, undefined, symbol, bigint
	// Go có nhiều type cụ thể hơn:

	// STRING
	var str string = "Hello, Go!"
	multiLine := `
		This is a
		multi-line string
		giống template literal của JS
	`

	// INTEGERS - Go có nhiều loại int
	var i int = 42         // int tự động (32 hoặc 64 bit tùy hệ thống)
	var i8 int8 = 127      // -128 đến 127
	var i16 int16 = 32767  // -32768 đến 32767
	var i32 int32 = 100000 // khoảng ±2 tỷ
	var i64 int64 = 999999999999

	// UNSIGNED INTEGERS (chỉ số dương)
	var ui uint = 100
	var ui8 uint8 = 255 // 0 đến 255 (byte)

	// FLOATING POINT
	var f32 float32 = 3.14
	var f64 float64 = 3.141592653589793 // Thường dùng float64

	// BOOLEAN
	var isActive bool = true

	// BYTE và RUNE
	var b byte = 'A'  // = uint8, đại diện ASCII
	var r rune = '世' // = int32, đại diện Unicode code point

	fmt.Printf("String: %s\n", str)
	fmt.Printf("Multi-line: %s\n", multiLine)
	fmt.Printf("Integers: i=%d, i8=%d, i16=%d, i32=%d, i64=%d\n", i, i8, i16, i32, i64)
	fmt.Printf("Unsigned: ui=%d, ui8=%d\n", ui, ui8)
	fmt.Printf("Floats: f32=%f, f64=%.15f\n", f32, f64)
	fmt.Printf("Boolean: %t\n", isActive)
	fmt.Printf("Byte: %c (ASCII: %d)\n", b, b)
	fmt.Printf("Rune: %c (Unicode: %d)\n", r, r)
	fmt.Println()
}

// ============================================
// 3. TYPE CONVERSIONS
// ============================================
func typeConversions() {
	fmt.Println("📌 3. TYPE CONVERSIONS")
	fmt.Println("----------------------------")

	// ❌ JS: tự động convert (type coercion)
	// "5" + 3 = "53"
	// "5" - 3 = 2

	// ✅ Go: PHẢI convert thủ công, KHÔNG có implicit conversion
	var intNum int = 42
	var floatNum float64 = float64(intNum) // int -> float64

	var bigNum int64 = 1000
	var smallNum int32 = int32(bigNum) // int64 -> int32 (cẩn thận overflow!)

	// String conversions - dùng package strconv
	// import "strconv"
	// str := strconv.Itoa(42)        // int -> string = "42"
	// num, _ := strconv.Atoi("42")   // string -> int = 42

	// Convert int to string trực tiếp sẽ ra Unicode character!
	wrongWay := string(65) // = "A" (Unicode 65), KHÔNG PHẢI "65"

	fmt.Printf("int %d -> float64 %f\n", intNum, floatNum)
	fmt.Printf("int64 %d -> int32 %d\n", bigNum, smallNum)
	fmt.Printf("string(65) = '%s' (Unicode char, không phải '65'!)\n", wrongWay)
	fmt.Println()
}

// ============================================
// 4. ARRAYS và SLICES
// ============================================
func arraysAndSlices() {
	fmt.Println("📌 4. ARRAYS và SLICES")
	fmt.Println("----------------------------")

	// ❌ JS Array: dynamic, có thể chứa mixed types
	// const arr = [1, "two", true, {name: "John"}]

	// ✅ Go ARRAY: fixed size, same type
	var arr1 [3]int = [3]int{1, 2, 3}
	arr2 := [5]string{"a", "b", "c", "d", "e"}
	arr3 := [...]int{10, 20, 30} // ... = tự đếm số phần tử

	fmt.Printf("Array 1: %v (length: %d)\n", arr1, len(arr1))
	fmt.Printf("Array 2: %v\n", arr2)
	fmt.Printf("Array 3: %v\n", arr3)

	// ✅ Go SLICE: dynamic size (THƯỜNG DÙNG HƠN ARRAY)
	// Giống JS Array hơn
	slice1 := []int{1, 2, 3, 4, 5}
	slice2 := make([]string, 3)    // tạo slice với 3 empty strings
	slice3 := make([]int, 0, 10)   // length=0, capacity=10

	fmt.Printf("\nSlice 1: %v (len: %d, cap: %d)\n", slice1, len(slice1), cap(slice1))
	fmt.Printf("Slice 2: %v\n", slice2)
	fmt.Printf("Slice 3: %v (len: %d, cap: %d)\n", slice3, len(slice3), cap(slice3))

	// Slice operations
	// append - giống JS push()
	slice1 = append(slice1, 6, 7, 8)
	fmt.Printf("After append: %v\n", slice1)

	// Slicing - giống JS slice()
	subSlice := slice1[1:4] // index 1, 2, 3 (không bao gồm 4)
	fmt.Printf("slice1[1:4]: %v\n", subSlice)

	// Copy slice
	copySlice := make([]int, len(slice1))
	copy(copySlice, slice1)
	fmt.Printf("Copied: %v\n", copySlice)
	fmt.Println()
}

// ============================================
// 5. MAPS
// ============================================
func mapsExample() {
	fmt.Println("📌 5. MAPS (giống Object/Map của JS)")
	fmt.Println("----------------------------")

	// ❌ JS Object:
	// const user = { name: "John", age: 25 }

	// ✅ Go Map: key và value phải cùng type
	// Cách 1: make
	user := make(map[string]string)
	user["name"] = "John"
	user["city"] = "Hanoi"

	// Cách 2: literal
	scores := map[string]int{
		"math":    95,
		"english": 88,
		"science": 92,
	}

	fmt.Printf("User: %v\n", user)
	fmt.Printf("Scores: %v\n", scores)

	// Truy cập value
	fmt.Printf("Math score: %d\n", scores["math"])

	// Check key exists (QUAN TRỌNG - khác JS!)
	// JS: if (obj.key !== undefined)
	// Go: comma ok idiom
	value, exists := scores["physics"]
	if exists {
		fmt.Printf("Physics: %d\n", value)
	} else {
		fmt.Println("Physics score not found!")
	}

	// Delete
	delete(scores, "english")
	fmt.Printf("After delete: %v\n", scores)

	// Iterate map
	fmt.Println("Iterating map:")
	for key, val := range scores {
		fmt.Printf("  %s: %d\n", key, val)
	}
	fmt.Println()
}

// ============================================
// 6. STRUCTS (giống Class/Object của JS)
// ============================================

// Define struct (thường ở ngoài function)
type User struct {
	ID        int
	Name      string
	Email     string
	Age       int
	IsActive  bool
	CreatedAt string
}

// Method cho struct (giống method trong class JS)
func (u User) FullInfo() string {
	return fmt.Sprintf("%s (%s) - Age: %d", u.Name, u.Email, u.Age)
}

// Method với pointer receiver (có thể modify struct)
func (u *User) Deactivate() {
	u.IsActive = false
}

func structsExample() {
	fmt.Println("📌 6. STRUCTS")
	fmt.Println("----------------------------")

	// ❌ JS Class:
	// class User {
	//   constructor(name, email) {
	//     this.name = name
	//     this.email = email
	//   }
	// }

	// ✅ Go Struct
	// Cách 1: Khai báo từng field
	var user1 User
	user1.ID = 1
	user1.Name = "John"
	user1.Email = "john@example.com"
	user1.Age = 25
	user1.IsActive = true

	// Cách 2: Literal với field names (RECOMMENDED)
	user2 := User{
		ID:       2,
		Name:     "Jane",
		Email:    "jane@example.com",
		Age:      30,
		IsActive: true,
	}

	// Cách 3: Literal theo thứ tự (không khuyến khích)
	user3 := User{3, "Bob", "bob@example.com", 28, false, "2024-01-01"}

	fmt.Printf("User 1: %+v\n", user1) // %+v hiển thị field names
	fmt.Printf("User 2: %+v\n", user2)
	fmt.Printf("User 3: %+v\n", user3)

	// Gọi method
	fmt.Printf("User 2 info: %s\n", user2.FullInfo())

	// Modify với pointer receiver
	user2.Deactivate()
	fmt.Printf("User 2 after deactivate: IsActive=%t\n", user2.IsActive)

	// Anonymous struct (inline, giống object literal JS)
	config := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("Config: %+v\n", config)

	// Nested struct
	type Address struct {
		City    string
		Country string
	}
	type Employee struct {
		Name    string
		Address Address // nested
	}
	emp := Employee{
		Name: "Alice",
		Address: Address{
			City:    "Hanoi",
			Country: "Vietnam",
		},
	}
	fmt.Printf("Employee: %+v\n", emp)
	fmt.Printf("Employee city: %s\n", emp.Address.City)
	fmt.Println()
}

// ============================================
// 7. POINTERS (JS không có!)
// ============================================
func pointersExample() {
	fmt.Println("📌 7. POINTERS (Mới với JS developer!)")
	fmt.Println("----------------------------")

	// JS: tất cả objects đều pass by reference
	// Go: mặc định pass by value, dùng pointer để pass by reference

	x := 10
	fmt.Printf("x = %d, địa chỉ: %p\n", x, &x)

	// & = lấy địa chỉ (address of)
	// * = lấy giá trị tại địa chỉ (dereference)

	ptr := &x // ptr là pointer trỏ đến x
	fmt.Printf("ptr = %p, giá trị tại ptr: %d\n", ptr, *ptr)

	// Thay đổi giá trị thông qua pointer
	*ptr = 20
	fmt.Printf("Sau khi *ptr = 20: x = %d\n", x)

	// Tại sao cần pointer?
	fmt.Println("\n-- Ví dụ: Pass by value vs Pass by reference --")
	num := 100

	// Pass by value (copy giá trị)
	modifyValue(num)
	fmt.Printf("Sau modifyValue: num = %d (không đổi)\n", num)

	// Pass by reference (truyền pointer)
	modifyPointer(&num)
	fmt.Printf("Sau modifyPointer: num = %d (đã đổi!)\n", num)

	// Pointer to struct
	user := &User{Name: "John", Age: 25}
	user.Age = 26 // Go tự động dereference, không cần (*user).Age
	fmt.Printf("User: %+v\n", user)

	// nil pointer (giống null của JS)
	var nilPtr *int = nil
	fmt.Printf("Nil pointer: %v\n", nilPtr)
	// *nilPtr sẽ panic! Luôn check nil trước khi dereference
	fmt.Println()
}

func modifyValue(n int) {
	n = 999 // chỉ modify copy, không ảnh hưởng original
}

func modifyPointer(n *int) {
	*n = 999 // modify giá trị tại địa chỉ -> ảnh hưởng original
}

// ============================================
// 8. CONSTANTS
// ============================================
func constantsExample() {
	fmt.Println("📌 8. CONSTANTS")
	fmt.Println("----------------------------")

	// ❌ JS: const name = "value"
	// ✅ Go: const (compile-time constant)

	const Pi = 3.14159
	const AppName = "MyApp"

	// Grouped constants
	const (
		StatusPending  = "pending"
		StatusActive   = "active"
		StatusInactive = "inactive"
	)

	// iota - auto-increment (rất hữu ích cho enums)
	const (
		Sunday    = iota // 0
		Monday           // 1
		Tuesday          // 2
		Wednesday        // 3
		Thursday         // 4
		Friday           // 5
		Saturday         // 6
	)

	// iota với expression
	const (
		_  = iota             // 0 (bỏ qua)
		KB = 1 << (10 * iota) // 1 << 10 = 1024
		MB                    // 1 << 20 = 1048576
		GB                    // 1 << 30
		TB                    // 1 << 40
	)

	fmt.Printf("Pi: %f\n", Pi)
	fmt.Printf("AppName: %s\n", AppName)
	fmt.Printf("Days: Sun=%d, Mon=%d, Tue=%d\n", Sunday, Monday, Tuesday)
	fmt.Printf("Sizes: KB=%d, MB=%d, GB=%d\n", KB, MB, GB)
	fmt.Println()

	fmt.Println("🎉 HOÀN THÀNH BASICS!")
	fmt.Println("Tiếp theo: Functions, Error Handling, Interfaces...")
}
