package usecases

import (
	"context"

	"github.com/user/auth-service/src/internal/auth/application/dto"
	"github.com/user/auth-service/src/internal/auth/domain"
	"github.com/user/auth-service/src/pkg/errors"
)

// LoginUserUseCase handles user login
type LoginUserUseCase struct {
	userRepo            domain.UserRepository
	passwordHasher      domain.PasswordHasher
	tokenManager        domain.TokenManager
	refreshTokenRepo    domain.RefreshTokenRepository
}

// NewLoginUserUseCase creates a new login use case
func NewLoginUserUseCase(
	userRepo domain.UserRepository,
	passwordHasher domain.PasswordHasher,
	tokenManager domain.TokenManager,
	refreshTokenRepo domain.RefreshTokenRepository,
) *LoginUserUseCase {
	return &LoginUserUseCase{
		userRepo:         userRepo,
		passwordHasher:   passwordHasher,
		tokenManager:     tokenManager,
		refreshTokenRepo: refreshTokenRepo,
	}
}

// Execute logs in a user and returns tokens
func (uc *LoginUserUseCase) Execute(ctx context.Context, req *dto.UserLoginRequest) (*dto.LoginResponse, error) {
	// Parse email
	email, err := domain.NewEmail(req.Email)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Invalid credentials",
			StatusCode: 401,
		}
	}

	// Find user by email
	user, err := uc.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Invalid credentials",
			StatusCode: 401,
		}
	}

	if user == nil {
		return nil, &errors.DomainError{
			Message:    "Invalid credentials",
			StatusCode: 401,
		}
	}

	// Verify password
	password := domain.Password(req.Password)
	valid, err := uc.passwordHasher.Verify(ctx, user.PasswordHash, password)
	if err != nil || !valid {
		return nil, &errors.DomainError{
			Message:    "Invalid credentials",
			StatusCode: 401,
		}
	}

	// Generate access token
	accessToken, err := uc.tokenManager.GenerateAccessToken(ctx, user.ID)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Failed to generate access token",
			StatusCode: 500,
			Err:        err,
		}
	}

	// Generate refresh token
	refreshToken, err := uc.tokenManager.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Failed to generate refresh token",
			StatusCode: 500,
			Err:        err,
		}
	}

	// Note: Refresh token will be hashed and stored in the repository
	// This should ideally be done in the TokenManager or a separate service

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: dto.UserDTO{
			ID:          user.ID,
			Email:       user.Email.String(),
			FullName:    user.FullName,
			PhoneNumber: user.PhoneNumber,
			CreatedAt:   user.CreatedAt,
		},
		ExpiresIn: 15 * 60, // 15 minutes in seconds
	}, nil
}
