package unit

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/user/auth-service/src/internal/auth/domain"
)

func TestNewEmail(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		wantErr  bool
		errMsg   string
		expected string
	}{
		{
			name:     "valid email",
			email:    "user@example.com",
			wantErr:  false,
			expected: "user@example.com",
		},
		{
			name:    "empty email",
			email:   "",
			wantErr: true,
			errMsg:  "email cannot be empty",
		},
		{
			name:    "invalid format - no @",
			email:   "userexample.com",
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name:    "invalid format - no domain",
			email:   "user@",
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name:     "email with uppercase",
			email:    "User@Example.COM",
			wantErr:  false,
			expected: "User@Example.COM", // Should preserve case
		},
		{
			name:    "email with spaces",
			email:   "user @ example.com",
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name:     "email with subdomain",
			email:    "user@sub.example.com",
			wantErr:  false,
			expected: "user@sub.example.com",
		},
		{
			name:     "email with plus sign",
			email:    "user+tag@example.com",
			wantErr:  false,
			expected: "user+tag@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, err := domain.NewEmail(tt.email)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Empty(t, string(email))
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, string(email))
				assert.Equal(t, tt.expected, email.String())
			}
		})
	}
}

func TestNewPassword(t *testing.T) {
	tests := []struct {
		name    string
		password string
		wantErr bool
		errMsg  string
	}{
		{
			name:     "valid password",
			password: "SecurePass123!",
			wantErr:  false,
		},
		{
			name:    "empty password",
			password: "",
			wantErr: true,
			errMsg:  "password cannot be empty",
		},
		{
			name:    "too short",
			password: "Short1!",
			wantErr: true,
			errMsg:  "must be at least 8 characters long",
		},
		{
			name:    "no uppercase",
			password: "securepass123!",
			wantErr: true,
			errMsg:  "must contain at least one uppercase letter",
		},
		{
			name:    "no number",
			password: "SecurePass!",
			wantErr: true,
			errMsg:  "must contain at least one number",
		},
		{
			name:    "no special character",
			password: "SecurePass123",
			wantErr: true,
			errMsg:  "must contain at least one special character",
		},
		{
			name:     "valid with various special chars",
			password: "SecurePass123@#$%^&*()",
			wantErr:  false,
		},
		{
			name:     "exactly 8 characters",
			password: "SecureP1!",
			wantErr:  false,
		},
		{
			name:     "very long password",
			password: "VeryLongSecurePasswordWithUppercaseAndNumbers123!@#",
			wantErr:  false,
		},
		{
			name:    "only special characters",
			password: "!@#$%^&*()",
			wantErr: true,
			errMsg:  "must contain at least one uppercase letter",
		},
		{
			name:    "only numbers",
			password: "12345678",
			wantErr: true,
			errMsg:  "must contain at least one uppercase letter",
		},
		{
			name:    "only letters",
			password: "SecurePass",
			wantErr: true,
			errMsg:  "must contain at least one number",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			password, err := domain.NewPassword(tt.password)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Empty(t, string(password))
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.password, string(password))
				assert.Equal(t, tt.password, password.String())
			}
		})
	}
}

func TestNewUser(t *testing.T) {
	validEmail, _ := domain.NewEmail("user@example.com")

	tests := []struct {
		name        string
		email       domain.Email
		fullName    string
		phoneNumber string
		wantErr     bool
		errMsg      string
	}{
		{
			name:        "valid user",
			email:       validEmail,
			fullName:    "John Doe",
			phoneNumber: "+1234567890",
			wantErr:     false,
		},
		{
			name:        "valid user without phone",
			email:       validEmail,
			fullName:    "Jane Smith",
			phoneNumber: "",
			wantErr:     false,
		},
		{
			name:        "empty full name",
			email:       validEmail,
			fullName:    "",
			phoneNumber: "+1234567890",
			wantErr:     true,
			errMsg:      "full name cannot be empty",
		},
		{
			name:        "full name too long",
			email:       validEmail,
			fullName:    strings.Repeat("A", 256),
			phoneNumber: "+1234567890",
			wantErr:     true,
			errMsg:      "full name cannot exceed 255 characters",
		},
		{
			name:        "phone number too long",
			email:       validEmail,
			fullName:    "John Doe",
			phoneNumber: strings.Repeat("1", 21),
			wantErr:     true,
			errMsg:      "phone number cannot exceed 20 characters",
		},
		{
			name:        "exactly 255 chars full name",
			email:       validEmail,
			fullName:    strings.Repeat("A", 255),
			phoneNumber: "+1234567890",
			wantErr:     false,
		},
		{
			name:        "exactly 20 chars phone",
			email:       validEmail,
			fullName:    "John Doe",
			phoneNumber: strings.Repeat("1", 20),
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := domain.NewUser(tt.email, tt.fullName, tt.phoneNumber)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, user)
				assert.Equal(t, tt.email, user.Email)
				assert.Equal(t, tt.fullName, user.FullName)
				assert.Equal(t, tt.phoneNumber, user.PhoneNumber)
				assert.NotEqual(t, uuid.Nil, user.ID)
				assert.False(t, user.CreatedAt.IsZero())
				assert.False(t, user.UpdatedAt.IsZero())
				assert.Equal(t, user.CreatedAt, user.UpdatedAt)
			}
		})
	}
}

func TestNewRefreshToken(t *testing.T) {
	userID := uuid.New()
	validTokenHash := "hashed_token_123"
	futureExpiry := time.Now().UTC().Add(24 * time.Hour)

	tests := []struct {
		name      string
		userID    uuid.UUID
		tokenHash string
		expiresAt time.Time
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "valid refresh token",
			userID:    userID,
			tokenHash: validTokenHash,
			expiresAt: futureExpiry,
			wantErr:   false,
		},
		{
			name:      "nil user ID",
			userID:    uuid.Nil,
			tokenHash: validTokenHash,
			expiresAt: futureExpiry,
			wantErr:   true,
			errMsg:    "user id cannot be nil",
		},
		{
			name:      "empty token hash",
			userID:    userID,
			tokenHash: "",
			expiresAt: futureExpiry,
			wantErr:   true,
			errMsg:    "token hash cannot be empty",
		},
		{
			name:      "expired token",
			userID:    userID,
			tokenHash: validTokenHash,
			expiresAt: time.Now().UTC().Add(-1 * time.Hour),
			wantErr:   true,
			errMsg:    "token expiry must be in the future",
		},
		{
			name:      "exactly now expiry",
			userID:    userID,
			tokenHash: validTokenHash,
			expiresAt: time.Now().UTC(),
			wantErr:   true,
			errMsg:    "token expiry must be in the future",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := domain.NewRefreshToken(tt.userID, tt.tokenHash, tt.expiresAt)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Nil(t, token)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, tt.userID, token.UserID)
				assert.Equal(t, tt.tokenHash, token.TokenHash)
				assert.Equal(t, tt.expiresAt, token.ExpiresAt)
				assert.NotEqual(t, uuid.Nil, token.ID)
				assert.False(t, token.CreatedAt.IsZero())
			}
		})
	}
}

func TestRefreshToken_IsExpired(t *testing.T) {
	userID := uuid.New()
	tokenHash := "test_hash"

	tests := []struct {
		name      string
		expiresAt time.Time
		expected  bool
	}{
		{
			name:      "not expired - future",
			expiresAt: time.Now().UTC().Add(1 * time.Hour),
			expected:  false,
		},
		{
			name:      "not expired - far future",
			expiresAt: time.Now().UTC().Add(24 * time.Hour),
			expected:  false,
		},
		{
			name:      "expired - past",
			expiresAt: time.Now().UTC().Add(-1 * time.Hour),
			expected:  true,
		},
		{
			name:      "expired - far past",
			expiresAt: time.Now().UTC().Add(-24 * time.Hour),
			expected:  true,
		},
		{
			name:      "exactly now - considered expired",
			expiresAt: time.Now().UTC(),
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := domain.NewRefreshToken(userID, tokenHash, tt.expiresAt)
			if tt.expected { // If we expect it to be expired, creation should fail
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, tt.expected, token.IsExpired())
			}
		})
	}
}

func TestRefreshToken_IsValid(t *testing.T) {
	userID := uuid.New()
	tokenHash := "test_hash"
	futureExpiry := time.Now().UTC().Add(1 * time.Hour)

	tests := []struct {
		name      string
		tokenHash string
		expiresAt time.Time
		expected  bool
	}{
		{
			name:      "valid token",
			tokenHash: tokenHash,
			expiresAt: futureExpiry,
			expected:  true,
		},
		{
			name:      "empty token hash",
			tokenHash: "",
			expiresAt: futureExpiry,
			expected:  false,
		},
		{
			name:      "expired token",
			tokenHash: tokenHash,
			expiresAt: time.Now().UTC().Add(-1 * time.Hour),
			expected:  false,
		},
		{
			name:      "empty hash and expired",
			tokenHash: "",
			expiresAt: time.Now().UTC().Add(-1 * time.Hour),
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := domain.NewRefreshToken(userID, tt.tokenHash, tt.expiresAt)
			if !tt.expected { // If we expect invalid, creation should fail
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, token)
				assert.Equal(t, tt.expected, token.IsValid())
			}
		})
	}
}

func TestUser_IDGeneration(t *testing.T) {
	email, _ := domain.NewEmail("user@example.com")
	user1, err := domain.NewUser(email, "John Doe", "+1234567890")
	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, user1.ID)

	user2, err := domain.NewUser(email, "Jane Smith", "+0987654321")
	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, user2.ID)

	// IDs should be unique
	assert.NotEqual(t, user1.ID, user2.ID)
}

func TestRefreshToken_IDGeneration(t *testing.T) {
	userID := uuid.New()
	tokenHash := "test_hash"
	expiresAt := time.Now().UTC().Add(1 * time.Hour)

	token1, err := domain.NewRefreshToken(userID, tokenHash, expiresAt)
	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, token1.ID)

	token2, err := domain.NewRefreshToken(userID, "different_hash", expiresAt)
	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, token2.ID)

	// IDs should be unique
	assert.NotEqual(t, token1.ID, token2.ID)
}