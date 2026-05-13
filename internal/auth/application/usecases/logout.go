package usecases

import (
	"context"

	"github.com/user/auth-service/internal/auth/domain"
	"github.com/user/auth-service/pkg/errors"
)

// LogoutUserUseCase handles user logout
type LogoutUserUseCase struct {
	tokenManager     domain.TokenManager
	refreshTokenRepo domain.RefreshTokenRepository
}

// NewLogoutUserUseCase creates a new logout use case
func NewLogoutUserUseCase(
	tokenManager domain.TokenManager,
	refreshTokenRepo domain.RefreshTokenRepository,
) *LogoutUserUseCase {
	return &LogoutUserUseCase{
		tokenManager:     tokenManager,
		refreshTokenRepo: refreshTokenRepo,
	}
}

// Execute logs out a user by invalidating their refresh token
func (uc *LogoutUserUseCase) Execute(ctx context.Context, refreshToken string) error {
	// Validate and extract user ID from refresh token
	userID, err := uc.tokenManager.ValidateRefreshToken(ctx, refreshToken)
	if err != nil {
		// If token is invalid/expired, still allow logout (idempotent)
		return nil
	}

	// Delete the refresh token from the repository
	// In a real application, we might want to hash the token before storing/deleting
	err = uc.refreshTokenRepo.DeleteByUserID(ctx, userID)
	if err != nil {
		// Log the error but don't fail the logout
		// The token will eventually expire anyway
		return nil
	}

	return nil
}
