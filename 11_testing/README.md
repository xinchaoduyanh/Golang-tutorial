# Go Testing Tutorial

## Run Tests

```bash
# Run all tests
go test

# Verbose output
go test -v

# Run specific test
go test -v -run TestAdd

# Run tests matching pattern
go test -v -run "TestUser.*"
```

## Coverage

```bash
# Show coverage percentage
go test -cover

# Generate coverage profile
go test -coverprofile=coverage.out

# View in browser
go tool cover -html=coverage.out

# View in terminal
go tool cover -func=coverage.out
```

## Benchmarks

```bash
# Run all benchmarks
go test -bench=.

# Run specific benchmark
go test -bench=BenchmarkAdd

# With memory allocation stats
go test -bench=. -benchmem

# Run for longer
go test -bench=. -benchtime=5s
```

## Key Concepts

| Concept | Description |
|---------|-------------|
| `Test*` | Test functions must start with "Test" |
| `*testing.T` | Test parameter type |
| `*testing.B` | Benchmark parameter type |
| `t.Run()` | Sub-tests |
| `t.Parallel()` | Run in parallel |
| `t.Helper()` | Mark as helper function |
| `t.Cleanup()` | Register cleanup function |
| `t.Skip()` | Skip test |
| `TestMain()` | Setup/teardown for all tests |

## Table-Driven Tests Pattern

```go
func TestSomething(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected int
    }{
        {"case 1", "input1", 1},
        {"case 2", "input2", 2},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Something(tt.input)
            if result != tt.expected {
                t.Errorf("got %d, want %d", result, tt.expected)
            }
        })
    }
}
```

## Mocking Pattern

1. Define interface for dependency
2. Create mock implementation
3. Inject mock in tests
