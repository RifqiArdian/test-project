package domain

import (
	"fmt"
	"net/mail"
	"regexp"
	"time"

	"github.com/google/uuid"
)

// Email is a value object for email addresses
type Email string

// NewEmail creates and validates a new Email
func NewEmail(value string) (Email, error) {
	if value == "" {
		return "", fmt.Errorf("email cannot be empty")
	}

	// Validate email format
	_, err := mail.ParseAddress(value)
	if err != nil {
		return "", fmt.Errorf("invalid email format: %w", err)
	}

	// Convert to lowercase for consistency
	return Email(value), nil
}

func (e Email) String() string {
	return string(e)
}

// Password is a value object for passwords
type Password string

// NewPassword creates and validates a new Password
func NewPassword(value string) (Password, error) {
	if value == "" {
		return "", fmt.Errorf("password cannot be empty")
	}

	// Check minimum length
	if len(value) < 8 {
		return "", fmt.Errorf("password must be at least 8 characters long")
	}

	// Check for uppercase
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(value)
	if !hasUpper {
		return "", fmt.Errorf("password must contain at least one uppercase letter")
	}

	// Check for number
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(value)
	if !hasNumber {
		return "", fmt.Errorf("password must contain at least one number")
	}

	// Check for special character
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(value)
	if !hasSpecial {
		return "", fmt.Errorf("password must contain at least one special character")
	}

	return Password(value), nil
}

func (p Password) String() string {
	return string(p)
}

// User is the domain entity for a user
type User struct {
	ID        uuid.UUID
	Email     Email
	FullName  string
	PhoneNumber string
	PasswordHash string // This should not be exported, but we need it from DB
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser creates a new user entity
func NewUser(email Email, fullName, phoneNumber string) (*User, error) {
	if fullName == "" {
		return nil, fmt.Errorf("full name cannot be empty")
	}

	if len(fullName) > 255 {
		return nil, fmt.Errorf("full name cannot exceed 255 characters")
	}

	if phoneNumber != "" && len(phoneNumber) > 20 {
		return nil, fmt.Errorf("phone number cannot exceed 20 characters")
	}

	return &User{
		ID:          uuid.New(),
		Email:       email,
		FullName:    fullName,
		PhoneNumber: phoneNumber,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}, nil
}

// RefreshToken is the domain entity for refresh tokens
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// NewRefreshToken creates a new refresh token entity
func NewRefreshToken(userID uuid.UUID, tokenHash string, expiresAt time.Time) (*RefreshToken, error) {
	if userID == uuid.Nil {
		return nil, fmt.Errorf("user id cannot be nil")
	}

	if tokenHash == "" {
		return nil, fmt.Errorf("token hash cannot be empty")
	}

	if expiresAt.Before(time.Now().UTC()) {
		return nil, fmt.Errorf("token expiry must be in the future")
	}

	return &RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// IsExpired checks if the token has expired
func (rt *RefreshToken) IsExpired() bool {
	return time.Now().UTC().After(rt.ExpiresAt)
}

// IsValid checks if the token is valid (exists and not expired)
func (rt *RefreshToken) IsValid() bool {
	return rt.TokenHash != "" && !rt.IsExpired()
}

// TimeUntilExpiry returns the duration until the token expires
func (rt *RefreshToken) TimeUntilExpiry() time.Duration {
	return time.Until(rt.ExpiresAt)
}
