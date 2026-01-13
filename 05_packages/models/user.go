// Package models contains data models
package models

import "fmt"

// User represents a user in the system
type User struct {
	ID       int
	Name     string
	Email    string
	password string // unexported - private field
	IsActive bool
}

// NewUser creates a new User (constructor pattern)
func NewUser(id int, name, email string) *User {
	return &User{
		ID:       id,
		Name:     name,
		Email:    email,
		IsActive: true,
	}
}

// FullInfo returns formatted user information
func (u *User) FullInfo() string {
	status := "Active"
	if !u.IsActive {
		status = "Inactive"
	}
	return fmt.Sprintf("%s <%s> [%s]", u.Name, u.Email, status)
}

// SetPassword sets the user's password
func (u *User) SetPassword(password string) {
	// Trong thực tế sẽ hash password
	u.password = password
}

// CheckPassword verifies the password
func (u *User) CheckPassword(password string) bool {
	return u.password == password
}

// Deactivate deactivates the user
func (u *User) Deactivate() {
	u.IsActive = false
}

// Activate activates the user
func (u *User) Activate() {
	u.IsActive = true
}
