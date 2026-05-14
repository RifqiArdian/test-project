package usecases

import (
	"context"

	"github.com/user/auth-service/src/internal/auth/application/dto"
	"github.com/user/auth-service/src/internal/auth/domain"
	"github.com/user/auth-service/src/pkg/errors"
)

// RefreshTokenUseCase handles token refresh
type RefreshTokenUseCase struct {
	tokenManager     domain.TokenManager
	refreshTokenRepo domain.RefreshTokenRepository
}

// NewRefreshTokenUseCase creates a new refresh token use case
func NewRefreshTokenUseCase(
	tokenManager domain.TokenManager,
	refreshTokenRepo domain.RefreshTokenRepository,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		tokenManager:     tokenManager,
		refreshTokenRepo: refreshTokenRepo,
	}
}

// Execute refreshes the access token
func (uc *RefreshTokenUseCase) Execute(ctx context.Context, req *dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	// Validate refresh token
	userID, err := uc.tokenManager.ValidateRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Invalid or expired refresh token",
			StatusCode: 401,
		}
	}

	// Generate new access token
	accessToken, err := uc.tokenManager.GenerateAccessToken(ctx, userID)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Failed to generate new access token",
			StatusCode: 500,
			Err:        err,
		}
	}

	// Generate new refresh token
	newRefreshToken, err := uc.tokenManager.GenerateRefreshToken(ctx, userID)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Failed to generate new refresh token",
			StatusCode: 500,
			Err:        err,
		}
	}

	return &dto.RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    15 * 60, // 15 minutes in seconds
	}, nil
}
