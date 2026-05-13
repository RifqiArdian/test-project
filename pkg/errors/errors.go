package errors

import "fmt"

// Domain errors
type DomainError struct {
	Message    string
	StatusCode int
	Err        error
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Specific error types
var (
	// Validation errors
	ErrInvalidEmail       = &DomainError{Message: "Invalid email format", StatusCode: 400}
	ErrInvalidPassword    = &DomainError{Message: "Password must be at least 8 characters, contain uppercase, number, and special character", StatusCode: 400}
	ErrDuplicateEmail     = &DomainError{Message: "Email already registered", StatusCode: 409}
	ErrInvalidCredentials = &DomainError{Message: "Invalid email or password", StatusCode: 401}
	ErrUserNotFound       = &DomainError{Message: "User not found", StatusCode: 404}
	ErrInvalidToken       = &DomainError{Message: "Invalid or expired token", StatusCode: 401}
	ErrExpiredToken       = &DomainError{Message: "Token has expired", StatusCode: 401}
	ErrTooManyRequests    = &DomainError{Message: "Too many requests. Please try again later.", StatusCode: 429}
	ErrUnauthorized       = &DomainError{Message: "Unauthorized", StatusCode: 401}
)

// Helper functions
func NewDomainError(message string, statusCode int) *DomainError {
	return &DomainError{
		Message:    message,
		StatusCode: statusCode,
	}
}

func NewDomainErrorWithErr(message string, statusCode int, err error) *DomainError {
	return &DomainError{
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
	}
}

// Password validation helper
func ValidatePasswordStrength(password string) string {
	if len(password) < 8 {
		return "Password must be at least 8 characters"
	}

	hasUpper := false
	hasNumber := false
	hasSpecial := false

	for _, char := range password {
		if char >= 'A' && char <= 'Z' {
			hasUpper = true
		}
		if char >= '0' && char <= '9' {
			hasNumber = true
		}
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9')) {
			hasSpecial = true
		}
	}

	if !hasUpper {
		return "Password must contain at least one uppercase letter"
	}
	if !hasNumber {
		return "Password must contain at least one number"
	}
	if !hasSpecial {
		return "Password must contain at least one special character"
	}

	return ""
}
