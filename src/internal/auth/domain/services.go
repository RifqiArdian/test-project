package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserRepository defines the interface for user persistence
type UserRepository interface {
	// Create inserts a new user and returns their ID
	Create(ctx context.Context, user *User, passwordHash string) (uuid.UUID, error)

	// FindByEmail retrieves a user by their email
	FindByEmail(ctx context.Context, email Email) (*User, error)

	// FindByID retrieves a user by their ID
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *User) error

	// Delete deletes a user by ID
	Delete(ctx context.Context, id uuid.UUID) error
}

// RefreshTokenRepository defines the interface for refresh token persistence
type RefreshTokenRepository interface {
	// Create inserts a new refresh token
	Create(ctx context.Context, token *RefreshToken) error

	// FindByToken retrieves a refresh token by its hash
	FindByToken(ctx context.Context, tokenHash string) (*RefreshToken, error)

	// FindByUserID retrieves all refresh tokens for a user
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*RefreshToken, error)

	// DeleteByToken deletes a refresh token by its hash
	DeleteByToken(ctx context.Context, tokenHash string) error

	// DeleteByUserID deletes all refresh tokens for a user (logout all)
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error

	// DeleteExpired deletes all expired tokens (cleanup job)
	DeleteExpired(ctx context.Context) error
}

// PasswordHasher defines the interface for password hashing and verification
type PasswordHasher interface {
	// Hash generates a hash of the password
	Hash(ctx context.Context, password Password) (string, error)

	// Verify checks if the password matches the hash
	Verify(ctx context.Context, hash string, password Password) (bool, error)
}

// TokenManager defines the interface for JWT token management
type TokenManager interface {
	// GenerateAccessToken generates a new access token
	GenerateAccessToken(ctx context.Context, userID uuid.UUID) (string, error)

	// GenerateRefreshToken generates a new refresh token
	GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error)

	// ValidateAccessToken validates an access token and returns the user ID
	ValidateAccessToken(ctx context.Context, token string) (uuid.UUID, error)

	// ValidateRefreshToken validates a refresh token and returns the user ID
	ValidateRefreshToken(ctx context.Context, token string) (uuid.UUID, error)

	// GetTokenClaims extracts claims from a token
	GetTokenClaims(ctx context.Context, token string) (map[string]interface{}, error)
}

// RateLimiter defines the interface for rate limiting
type RateLimiter interface {
	// IsAllowed checks if the client is allowed to make a request
	IsAllowed(ctx context.Context, clientID string) (bool, error)

	// GetRemaining returns the remaining requests for a client
	GetRemaining(ctx context.Context, clientID string) (int, error)

	// Reset resets the rate limit for a client
	Reset(ctx context.Context, clientID string) error
}
