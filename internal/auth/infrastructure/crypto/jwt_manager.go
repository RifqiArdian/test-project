package crypto

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/user/auth-service/internal/auth/domain"
)

// CustomClaims represents JWT claims
type CustomClaims struct {
	UserID    string `json:"user_id"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

// JWTTokenManager implements domain.TokenManager using JWT
type JWTTokenManager struct {
	secret              string
	accessDuration      time.Duration
	refreshDuration     time.Duration
}

// NewJWTTokenManager creates a new JWT token manager
func NewJWTTokenManager() *JWTTokenManager {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-super-secret-key-at-least-32-characters-long-here"
	}

	accessDuration := 15 * time.Minute
	refreshDuration := 7 * 24 * time.Hour

	return &JWTTokenManager{
		secret:          secret,
		accessDuration:  accessDuration,
		refreshDuration: refreshDuration,
	}
}

// GenerateAccessToken generates a new access token
func (tm *JWTTokenManager) GenerateAccessToken(ctx context.Context, userID uuid.UUID) (string, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(tm.accessDuration)

	claims := &CustomClaims{
		UserID:    userID.String(),
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(tm.secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// GenerateRefreshToken generates a new refresh token
func (tm *JWTTokenManager) GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(tm.refreshDuration)

	claims := &CustomClaims{
		UserID:    userID.String(),
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(tm.secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateAccessToken validates an access token and returns the user ID
func (tm *JWTTokenManager) ValidateAccessToken(ctx context.Context, tokenString string) (uuid.UUID, error) {
	claims := &CustomClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(tm.secret), nil
	})

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token")
	}

	if claims.TokenType != "access" {
		return uuid.Nil, fmt.Errorf("invalid token type")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user id in token: %w", err)
	}

	return userID, nil
}

// ValidateRefreshToken validates a refresh token and returns the user ID
func (tm *JWTTokenManager) ValidateRefreshToken(ctx context.Context, tokenString string) (uuid.UUID, error) {
	claims := &CustomClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(tm.secret), nil
	})

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token")
	}

	if claims.TokenType != "refresh" {
		return uuid.Nil, fmt.Errorf("invalid token type")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user id in token: %w", err)
	}

	return userID, nil
}

// GetTokenClaims extracts claims from a token
func (tm *JWTTokenManager) GetTokenClaims(ctx context.Context, tokenString string) (map[string]interface{}, error) {
	claims := &CustomClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(tm.secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return map[string]interface{}{
		"user_id":    claims.UserID,
		"token_type": claims.TokenType,
		"expires_at": claims.ExpiresAt,
		"issued_at":  claims.IssuedAt,
		"jti":        claims.ID,
	}, nil
}
