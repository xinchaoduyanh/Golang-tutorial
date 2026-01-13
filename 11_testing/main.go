package main

import (
	"errors"
	"fmt"
	"strings"
)

// ============================================
// FUNCTIONS TO TEST
// ============================================

// Add returns sum of two integers
func Add(a, b int) int {
	return a + b
}

// Divide returns a/b, error if b is zero
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// IsPalindrome checks if string is palindrome
func IsPalindrome(s string) bool {
	s = strings.ToLower(s)
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}

// User struct
type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

// Validate validates user
func (u *User) Validate() error {
	if u.Name == "" {
		return errors.New("name is required")
	}
	if u.Email == "" {
		return errors.New("email is required")
	}
	if u.Age < 0 || u.Age > 150 {
		return errors.New("invalid age")
	}
	return nil
}

// ============================================
// SERVICE INTERFACE (for mocking)
// ============================================

type UserRepository interface {
	FindByID(id int) (*User, error)
	Create(user *User) error
	Update(user *User) error
	Delete(id int) error
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUser(id int) (*User, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	return s.repo.FindByID(id)
}

func (s *UserService) CreateUser(name, email string, age int) (*User, error) {
	user := &User{
		Name:  name,
		Email: email,
		Age:   age,
	}

	if err := user.Validate(); err != nil {
		return nil, err
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// ============================================
// MAIN (just for demo)
// ============================================

func main() {
	fmt.Println("=== GO TESTING TUTORIAL ===")
	fmt.Println()
	fmt.Println("Run tests with:")
	fmt.Println("  go test -v")
	fmt.Println("  go test -cover")
	fmt.Println("  go test -coverprofile=coverage.out")
	fmt.Println("  go tool cover -html=coverage.out")
	fmt.Println()
	fmt.Println("Run benchmarks with:")
	fmt.Println("  go test -bench=.")
	fmt.Println()
	fmt.Println("Check the main_test.go file for test examples!")
}
