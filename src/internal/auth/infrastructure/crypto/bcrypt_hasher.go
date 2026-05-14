package crypto

import (
	"context"

	"github.com/user/auth-service/src/internal/auth/domain"
	"golang.org/x/crypto/bcrypt"
)

// BcryptPasswordHasher implements domain.PasswordHasher using bcrypt
type BcryptPasswordHasher struct {
	cost int
}

// NewBcryptPasswordHasher creates a new bcrypt password hasher
func NewBcryptPasswordHasher() *BcryptPasswordHasher {
	return &BcryptPasswordHasher{
		cost: 12, // Recommended cost for 2024
	}
}

// Hash generates a bcrypt hash of the password
func (h *BcryptPasswordHasher) Hash(ctx context.Context, password domain.Password) (string, error) {
	if password.String() == "" {
		return "", nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password.String()), h.cost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// Verify checks if the password matches the hash
func (h *BcryptPasswordHasher) Verify(ctx context.Context, hash string, password domain.Password) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password.String()))
	if err == bcrypt.ErrMismatchedHashAndPassword {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}
