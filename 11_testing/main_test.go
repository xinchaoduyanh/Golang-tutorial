package main

import (
	"errors"
	"testing"
)

// ============================================
// 1. BASIC TEST
// ============================================

// Test function names MUST start with "Test"
// Parameter MUST be *testing.T
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5

	if result != expected {
		t.Errorf("Add(2, 3) = %d; expected %d", result, expected)
	}
}

// ============================================
// 2. TABLE-DRIVEN TESTS (Go idiom)
// ============================================

func TestAddTableDriven(t *testing.T) {
	// Define test cases
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed numbers", -2, 3, 1},
		{"zero", 0, 0, 0},
		{"large numbers", 1000000, 2000000, 3000000},
	}

	// Run all test cases
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Add(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Add(%d, %d) = %d; expected %d",
					tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// ============================================
// 3. ERROR TESTING
// ============================================

func TestDivide(t *testing.T) {
	tests := []struct {
		name        string
		a, b        float64
		expected    float64
		expectError bool
	}{
		{"normal division", 10, 2, 5, false},
		{"division by zero", 10, 0, 0, true},
		{"negative numbers", -10, 2, -5, false},
		{"float result", 7, 2, 3.5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Divide(tt.a, tt.b)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("Divide(%f, %f) = %f; expected %f",
						tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}

// ============================================
// 4. TESTING STRUCTS
// ============================================

func TestUserValidate(t *testing.T) {
	tests := []struct {
		name        string
		user        User
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid user",
			user:        User{Name: "John", Email: "john@test.com", Age: 25},
			expectError: false,
		},
		{
			name:        "empty name",
			user:        User{Name: "", Email: "john@test.com", Age: 25},
			expectError: true,
			errorMsg:    "name is required",
		},
		{
			name:        "empty email",
			user:        User{Name: "John", Email: "", Age: 25},
			expectError: true,
			errorMsg:    "email is required",
		},
		{
			name:        "negative age",
			user:        User{Name: "John", Email: "john@test.com", Age: -1},
			expectError: true,
			errorMsg:    "invalid age",
		},
		{
			name:        "age too high",
			user:        User{Name: "John", Email: "john@test.com", Age: 200},
			expectError: true,
			errorMsg:    "invalid age",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"radar", true},
		{"level", true},
		{"hello", false},
		{"A", true},
		{"", true},
		{"Radar", true}, // case insensitive
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := IsPalindrome(tt.input)
			if result != tt.expected {
				t.Errorf("IsPalindrome(%s) = %v; expected %v",
					tt.input, result, tt.expected)
			}
		})
	}
}

// ============================================
// 5. MOCKING
// ============================================

// Mock implementation of UserRepository
type MockUserRepository struct {
	users       map[int]*User
	createError error
	findError   error
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[int]*User),
	}
}

func (m *MockUserRepository) FindByID(id int) (*User, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	user, ok := m.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) Create(user *User) error {
	if m.createError != nil {
		return m.createError
	}
	user.ID = len(m.users) + 1
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Update(user *User) error {
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Delete(id int) error {
	delete(m.users, id)
	return nil
}

// Test with mock
func TestUserService_GetUser(t *testing.T) {
	// Setup mock
	mockRepo := NewMockUserRepository()
	mockRepo.users[1] = &User{ID: 1, Name: "John", Email: "john@test.com"}

	service := NewUserService(mockRepo)

	t.Run("valid id", func(t *testing.T) {
		user, err := service.GetUser(1)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if user.Name != "John" {
			t.Errorf("Expected name 'John', got '%s'", user.Name)
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		_, err := service.GetUser(0)
		if err == nil {
			t.Error("Expected error for invalid id")
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, err := service.GetUser(999)
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})
}

func TestUserService_CreateUser(t *testing.T) {
	mockRepo := NewMockUserRepository()
	service := NewUserService(mockRepo)

	t.Run("valid user", func(t *testing.T) {
		user, err := service.CreateUser("Jane", "jane@test.com", 25)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if user.ID == 0 {
			t.Error("Expected user ID to be set")
		}
	})

	t.Run("invalid user - empty name", func(t *testing.T) {
		_, err := service.CreateUser("", "jane@test.com", 25)
		if err == nil {
			t.Error("Expected validation error")
		}
	})

	t.Run("repository error", func(t *testing.T) {
		mockRepo.createError = errors.New("database error")
		_, err := service.CreateUser("Jane", "jane@test.com", 25)
		if err == nil {
			t.Error("Expected repository error")
		}
		mockRepo.createError = nil // reset
	})
}

// ============================================
// 6. BENCHMARK TESTS
// ============================================

func BenchmarkAdd(b *testing.B) {
	// b.N is set by the testing framework
	for i := 0; i < b.N; i++ {
		Add(100, 200)
	}
}

func BenchmarkIsPalindrome(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsPalindrome("racecar")
	}
}

// Benchmark with different inputs
func BenchmarkIsPalindromeShort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsPalindrome("aba")
	}
}

func BenchmarkIsPalindromeLong(b *testing.B) {
	long := "abcdefghijklmnopqrstuvwxyzzyxwvutsrqponmlkjihgfedcba"
	for i := 0; i < b.N; i++ {
		IsPalindrome(long)
	}
}

// ============================================
// 7. TEST HELPERS
// ============================================

// Helper function (not a test - doesn't start with Test)
func assertEqual(t *testing.T, got, want interface{}) {
	t.Helper() // marks this as helper - errors show caller's line
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWithHelper(t *testing.T) {
	assertEqual(t, Add(1, 2), 3)
	assertEqual(t, Add(-1, 1), 0)
}

// ============================================
// 8. SETUP AND TEARDOWN
// ============================================

func TestMain(m *testing.M) {
	// Setup before all tests
	// fmt.Println("Setting up...")

	// Run all tests
	m.Run()

	// Teardown after all tests
	// fmt.Println("Cleaning up...")
}

// Per-test setup/teardown using t.Cleanup
func TestWithCleanup(t *testing.T) {
	// Setup
	resource := "some resource"
	_ = resource

	// Register cleanup - runs after test completes
	t.Cleanup(func() {
		// Cleanup code here
		// fmt.Println("Cleaning up resource")
	})

	// Test code
	t.Log("Running test with cleanup")
}

// ============================================
// 9. SKIP TESTS
// ============================================

func TestSkipExample(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}
	// Long running test here
}

// ============================================
// 10. PARALLEL TESTS
// ============================================

func TestParallel(t *testing.T) {
	t.Parallel() // Mark as parallel

	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"test1", 1, 2, 3},
		{"test2", 2, 3, 5},
		{"test3", 3, 4, 7},
	}

	for _, tt := range tests {
		tt := tt // Capture range variable
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // Each subtest runs in parallel
			got := Add(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
