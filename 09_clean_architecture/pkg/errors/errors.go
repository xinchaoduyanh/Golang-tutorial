package errors

import "net/http"

type AppError struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	Details  string `json:"details,omitempty"`
	Internal error  `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

// Predefined errors
var (
	ErrNotFound = &AppError{
		Code:    http.StatusNotFound,
		Message: "Resource not found",
	}

	ErrUnauthorized = &AppError{
		Code:    http.StatusUnauthorized,
		Message: "Unauthorized",
	}

	ErrForbidden = &AppError{
		Code:    http.StatusForbidden,
		Message: "Forbidden",
	}

	ErrBadRequest = &AppError{
		Code:    http.StatusBadRequest,
		Message: "Bad request",
	}

	ErrInternal = &AppError{
		Code:    http.StatusInternalServerError,
		Message: "Internal server error",
	}

	ErrConflict = &AppError{
		Code:    http.StatusConflict,
		Message: "Resource already exists",
	}

	ErrValidation = &AppError{
		Code:    http.StatusUnprocessableEntity,
		Message: "Validation failed",
	}
)

// Error constructors
func NewBadRequest(details string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: "Bad request",
		Details: details,
	}
}

func NewNotFound(resource string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: resource + " not found",
	}
}

func NewUnauthorized(message string) *AppError {
	return &AppError{
		Code:    http.StatusUnauthorized,
		Message: message,
	}
}

func NewForbidden(message string) *AppError {
	return &AppError{
		Code:    http.StatusForbidden,
		Message: message,
	}
}

func NewValidation(details string) *AppError {
	return &AppError{
		Code:    http.StatusUnprocessableEntity,
		Message: "Validation failed",
		Details: details,
	}
}

func NewConflict(message string) *AppError {
	return &AppError{
		Code:    http.StatusConflict,
		Message: message,
	}
}

func WrapInternal(err error) *AppError {
	return &AppError{
		Code:     http.StatusInternalServerError,
		Message:  "Internal server error",
		Internal: err,
	}
}
