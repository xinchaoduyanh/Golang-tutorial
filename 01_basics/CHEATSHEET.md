# Go Types Cheat Sheet cho Node.js Developer

## Quick Comparison: JS vs Go

| JavaScript | Go | Notes |
|------------|-----|-------|
| `let x = 5` | `x := 5` | Short declaration |
| `const x = 5` | `const x = 5` | Constants |
| `let x` | `var x int` | Zero value = 0 |
| `undefined` | ❌ Không có | Go dùng zero values |
| `null` | `nil` | Chỉ cho pointers, maps, slices, channels, functions, interfaces |

## Variable Declarations

```go
// 3 cách khai báo
var name string = "John"   // Đầy đủ
var name = "John"          // Type inference
name := "John"             // Short (chỉ trong function)

// Multiple
var a, b, c int = 1, 2, 3
x, y, z := 1, "hello", true
```

## Zero Values (thay vì undefined/null)

```go
var s string  // ""
var i int     // 0
var f float64 // 0.0
var b bool    // false
var p *int    // nil
```

## Basic Types

```go
// Strings
s := "hello"
multi := `multi
line`

// Numbers
var i int = 42           // Platform dependent (32/64 bit)
var i64 int64 = 100      // Explicit 64-bit
var f float64 = 3.14     // Thường dùng float64

// Boolean
var b bool = true

// Byte & Rune
var b byte = 'A'         // = uint8
var r rune = '世'        // = int32 (Unicode)
```

## Type Conversions (PHẢI thủ công!)

```go
// ❌ JS: "5" + 3 = "53" (tự động)
// ✅ Go: Phải convert

i := 42
f := float64(i)          // int -> float64

// String <-> Number: dùng strconv
import "strconv"
s := strconv.Itoa(42)    // int -> string = "42"
n, _ := strconv.Atoi("42") // string -> int = 42

// ⚠️ CẢNH BÁO
string(65) = "A"         // Unicode char, KHÔNG phải "65"!
```

## Arrays vs Slices

```go
// ARRAY: Fixed size
arr := [3]int{1, 2, 3}
arr := [...]int{1, 2, 3}  // Auto count

// SLICE: Dynamic (dùng nhiều hơn!)
slice := []int{1, 2, 3}
slice := make([]int, 5)      // length = 5
slice := make([]int, 0, 10)  // length = 0, capacity = 10

// Operations
slice = append(slice, 4, 5)  // Push
sub := slice[1:3]            // Slice [index 1, 2]
copy(dest, src)              // Copy
len(slice)                   // Length
cap(slice)                   // Capacity
```

## Maps (giống Object/Map)

```go
// Create
m := make(map[string]int)
m := map[string]int{"a": 1, "b": 2}

// CRUD
m["key"] = 100              // Set
val := m["key"]             // Get
delete(m, "key")            // Delete

// Check exists (QUAN TRỌNG!)
val, exists := m["key"]
if exists {
    // key tồn tại
}

// Iterate
for key, val := range m {
    fmt.Println(key, val)
}
```

## Structs (giống Class)

```go
// Define
type User struct {
    ID    int
    Name  string
    Email string
}

// Create
u := User{ID: 1, Name: "John", Email: "john@test.com"}
u := User{1, "John", "john@test.com"}  // Không recommended

// Access
u.Name = "Jane"

// Methods
func (u User) GetName() string {
    return u.Name
}

func (u *User) SetName(name string) {  // Pointer receiver
    u.Name = name
}
```

## Pointers (JS không có!)

```go
x := 10
ptr := &x       // & = lấy địa chỉ
val := *ptr     // * = lấy giá trị (dereference)
*ptr = 20       // Thay đổi giá trị qua pointer

// Tại sao cần?
func modify(x int) { x = 10 }      // ❌ Không thay đổi original
func modify(x *int) { *x = 10 }    // ✅ Thay đổi original

// nil check
if ptr != nil {
    // safe to use *ptr
}
```

## Constants & iota

```go
const Pi = 3.14

const (
    StatusPending = "pending"
    StatusActive  = "active"
)

// iota = auto-increment
const (
    Sunday = iota  // 0
    Monday         // 1
    Tuesday        // 2
)

// iota with expression
const (
    KB = 1 << (10 * iota)  // 1024
    MB                      // 1048576
    GB                      // 1073741824
)
```

## Printf Format Verbs

```go
%v   // value (default format)
%+v  // value với field names (struct)
%#v  // Go syntax representation
%T   // type
%d   // integer
%f   // float
%s   // string
%t   // boolean
%p   // pointer
%c   // character
```

## Common Patterns

```go
// Iterate slice
for i, val := range slice {
    fmt.Println(i, val)
}

// Iterate map
for key, val := range myMap {
    fmt.Println(key, val)
}

// Ignore index/value with _
for _, val := range slice {
    fmt.Println(val)
}

// Check type (type assertion)
val, ok := x.(string)
if ok {
    // x is string
}
```

## Key Differences from JS

| Concept | JavaScript | Go |
|---------|------------|-----|
| Type system | Dynamic | Static |
| Null/undefined | `null`, `undefined` | `nil` (only pointers) |
| Zero values | `undefined` | Type-specific (0, "", false) |
| Arrays | Dynamic, mixed types | Fixed size, same type |
| Type coercion | Automatic | Manual only |
| Pass by | Reference (objects) | Value (use pointers for reference) |
| Classes | `class` | `struct` + methods |
| Inheritance | Prototype chain | Composition (embedding) |
