package usecases

import (
	"context"

	"github.com/user/auth-service/src/internal/auth/application/dto"
	"github.com/user/auth-service/src/internal/auth/domain"
	"github.com/user/auth-service/src/pkg/errors"
)

// RegisterUserUseCase handles user registration
type RegisterUserUseCase struct {
	userRepo       domain.UserRepository
	passwordHasher domain.PasswordHasher
}

// NewRegisterUserUseCase creates a new register use case
func NewRegisterUserUseCase(
	userRepo domain.UserRepository,
	passwordHasher domain.PasswordHasher,
) *RegisterUserUseCase {
	return &RegisterUserUseCase{
		userRepo:       userRepo,
		passwordHasher: passwordHasher,
	}
}

// Execute registers a new user
func (uc *RegisterUserUseCase) Execute(ctx context.Context, req *dto.UserRegisterRequest) (*dto.RegisterResponse, error) {
	// Validate email
	email, err := domain.NewEmail(req.Email)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    err.Error(),
			StatusCode: 400,
		}
	}

	// Validate password
	password, err := domain.NewPassword(req.Password)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    err.Error(),
			StatusCode: 400,
		}
	}

	// Check if email already exists
	existingUser, err := uc.userRepo.FindByEmail(ctx, email)
	if err != nil && err.Error() != "user not found" {
		return nil, &errors.DomainError{
			Message:    "Database error",
			StatusCode: 500,
			Err:        err,
		}
	}

	if existingUser != nil {
		return nil, &errors.DomainError{
			Message:    "Email already registered",
			StatusCode: 409,
		}
	}

	// Create new user
	user, err := domain.NewUser(email, req.FullName, req.PhoneNumber)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    err.Error(),
			StatusCode: 400,
		}
	}

	// Hash password
	passwordHash, err := uc.passwordHasher.Hash(ctx, password)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Failed to hash password",
			StatusCode: 500,
			Err:        err,
		}
	}

	user.PasswordHash = passwordHash

	// Save user to repository
	userID, err := uc.userRepo.Create(ctx, user, passwordHash)
	if err != nil {
		return nil, &errors.DomainError{
			Message:    "Failed to create user",
			StatusCode: 500,
			Err:        err,
		}
	}

	return &dto.RegisterResponse{
		ID:          userID,
		Email:       user.Email.String(),
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
		CreatedAt:   user.CreatedAt,
	}, nil
}
