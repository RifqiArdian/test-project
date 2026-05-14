package unit

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/user/auth-service/src/internal/auth/application/dto"
	"github.com/user/auth-service/src/internal/auth/application/usecases"
	"github.com/user/auth-service/src/internal/auth/domain"
	pkgerrors "github.com/user/auth-service/src/pkg/errors"
)

// Mock implementations for testing
type mockUserRepository struct {
	mock.Mock
}

func (m *mockUserRepository) Create(ctx context.Context, user *domain.User, passwordHash string) (uuid.UUID, error) {
	args := m.Called(ctx, user, passwordHash)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *mockUserRepository) FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepository) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *mockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type mockPasswordHasher struct {
	mock.Mock
}

func (m *mockPasswordHasher) Hash(ctx context.Context, password domain.Password) (string, error) {
	args := m.Called(ctx, password)
	return args.String(0), args.Error(1)
}

func (m *mockPasswordHasher) Verify(ctx context.Context, hash string, password domain.Password) (bool, error) {
	args := m.Called(ctx, hash, password)
	return args.Bool(0), args.Error(1)
}

type mockTokenManager struct {
	mock.Mock
}

func (m *mockTokenManager) GenerateAccessToken(ctx context.Context, userID uuid.UUID) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}

func (m *mockTokenManager) GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}

func (m *mockTokenManager) ValidateAccessToken(ctx context.Context, token string) (uuid.UUID, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *mockTokenManager) ValidateRefreshToken(ctx context.Context, token string) (uuid.UUID, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *mockTokenManager) GetTokenClaims(ctx context.Context, token string) (map[string]interface{}, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

type mockRefreshTokenRepository struct {
	mock.Mock
}

func (m *mockRefreshTokenRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *mockRefreshTokenRepository) FindByToken(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	args := m.Called(ctx, tokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RefreshToken), args.Error(1)
}

func (m *mockRefreshTokenRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.RefreshToken, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*domain.RefreshToken), args.Error(1)
}

func (m *mockRefreshTokenRepository) DeleteByToken(ctx context.Context, tokenHash string) error {
	args := m.Called(ctx, tokenHash)
	return args.Error(0)
}

func (m *mockRefreshTokenRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *mockRefreshTokenRepository) DeleteExpired(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestRegisterUserUseCase_Execute_Success(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}

	// Create use case
	useCase := usecases.NewRegisterUserUseCase(mockUserRepo, mockPasswordHasher)

	// Test data
	request := &dto.UserRegisterRequest{
		Email:       "user@example.com",
		Password:    "SecurePass123!",
		FullName:    "John Doe",
		PhoneNumber: "+1234567890",
	}

	hashedPassword := "hashed_password_123"

	// Setup expectations
	mockUserRepo.On("FindByEmail", ctx, domain.Email(request.Email)).Return(nil, fmt.Errorf("user not found"))
	mockPasswordHasher.On("Hash", ctx, domain.Password(request.Password)).Return(hashedPassword, nil)
	mockUserRepo.On("Create", ctx, mock.MatchedBy(func(user *domain.User) bool {
		return user.Email == domain.Email(request.Email) &&
			user.FullName == request.FullName &&
			user.PhoneNumber == request.PhoneNumber &&
			user.PasswordHash == hashedPassword
	}), hashedPassword).Return(uuid.New(), nil)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, request.Email, response.Email)
	assert.Equal(t, request.FullName, response.FullName)
	assert.Equal(t, request.PhoneNumber, response.PhoneNumber)
	assert.NotZero(t, response.CreatedAt)

	mockUserRepo.AssertExpectations(t)
	mockPasswordHasher.AssertExpectations(t)
}

func TestRegisterUserUseCase_Execute_DuplicateEmail(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}

	// Create use case
	useCase := usecases.NewRegisterUserUseCase(mockUserRepo, mockPasswordHasher)

	// Test data
	request := &dto.UserRegisterRequest{
		Email:       "existing@example.com",
		Password:    "SecurePass123!",
		FullName:    "John Doe",
		PhoneNumber: "+1234567890",
	}

	existingUser := &domain.User{
		ID:    uuid.New(),
		Email: domain.Email(request.Email),
	}

	// Setup expectations
	mockUserRepo.On("FindByEmail", ctx, domain.Email(request.Email)).Return(existingUser, nil)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "Email already registered")

	mockUserRepo.AssertExpectations(t)
	mockPasswordHasher.AssertNotCalled(t, "Hash", mock.Anything, mock.Anything)
	mockUserRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestRegisterUserUseCase_Execute_InvalidEmail(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}

	// Create use case
	useCase := usecases.NewRegisterUserUseCase(mockUserRepo, mockPasswordHasher)

	// Test data with invalid email
	request := &dto.UserRegisterRequest{
		Email:       "invalid-email",
		Password:    "SecurePass123!",
		FullName:    "John Doe",
		PhoneNumber: "+1234567890",
	}

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "invalid email")

	mockUserRepo.AssertNotCalled(t, "FindByEmail", mock.Anything)
	mockPasswordHasher.AssertNotCalled(t, "Hash", mock.Anything, mock.Anything)
	mockUserRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestRegisterUserUseCase_Execute_InvalidPassword(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}

	// Create use case
	useCase := usecases.NewRegisterUserUseCase(mockUserRepo, mockPasswordHasher)

	// Test data with invalid password
	request := &dto.UserRegisterRequest{
		Email:       "user@example.com",
		Password:    "weak",
		FullName:    "John Doe",
		PhoneNumber: "+1234567890",
	}

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "password must be at least 8 characters")

	mockUserRepo.AssertNotCalled(t, "FindByEmail", mock.Anything)
	mockPasswordHasher.AssertNotCalled(t, "Hash", mock.Anything, mock.Anything)
	mockUserRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestRegisterUserUseCase_Execute_HashError(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}

	// Create use case
	useCase := usecases.NewRegisterUserUseCase(mockUserRepo, mockPasswordHasher)

	// Test data
	request := &dto.UserRegisterRequest{
		Email:       "user@example.com",
		Password:    "SecurePass123!",
		FullName:    "John Doe",
		PhoneNumber: "+1234567890",
	}

	hashError := errors.New("hashing failed")

	// Setup expectations
	mockUserRepo.On("FindByEmail", ctx, domain.Email(request.Email)).Return(nil, fmt.Errorf("user not found"))
	mockPasswordHasher.On("Hash", ctx, domain.Password(request.Password)).Return("", hashError)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	// The error gets wrapped in DomainError, so check the underlying error
	domainErr, ok := err.(*pkgerrors.DomainError)
	assert.True(t, ok)
	assert.Equal(t, "Failed to hash password", domainErr.Message)
	assert.Equal(t, hashError, domainErr.Err)

	mockUserRepo.AssertExpectations(t)
	mockPasswordHasher.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestRegisterUserUseCase_Execute_DatabaseError(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}

	// Create use case
	useCase := usecases.NewRegisterUserUseCase(mockUserRepo, mockPasswordHasher)

	// Test data
	request := &dto.UserRegisterRequest{
		Email:       "user@example.com",
		Password:    "SecurePass123!",
		FullName:    "John Doe",
		PhoneNumber: "+1234567890",
	}

	dbError := errors.New("database connection failed")

	// Setup expectations
	mockUserRepo.On("FindByEmail", ctx, domain.Email(request.Email)).Return(nil, dbError)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	// The error gets wrapped in DomainError
	domainErr, ok := err.(*pkgerrors.DomainError)
	assert.True(t, ok)
	assert.Equal(t, "Database error", domainErr.Message)
	assert.Equal(t, dbError, domainErr.Err)

	mockUserRepo.AssertExpectations(t)
	mockPasswordHasher.AssertNotCalled(t, "Hash", mock.Anything, mock.Anything)
	mockUserRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestLoginUserUseCase_Execute_Success(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewLoginUserUseCase(mockUserRepo, mockPasswordHasher, mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.UserLoginRequest{
		Email:    "user@example.com",
		Password: "SecurePass123!",
	}

	userID := uuid.New()
	hashedPassword := "hashed_password_123"
	existingUser := &domain.User{
		ID:           userID,
		Email:        domain.Email(request.Email),
		PasswordHash: hashedPassword,
		FullName:     "John Doe",
		PhoneNumber:  "+1234567890",
		CreatedAt:    time.Now(),
	}

	accessToken := "access_token_123"
	refreshToken := "refresh_token_123"

	// Setup expectations
	mockUserRepo.On("FindByEmail", ctx, domain.Email(request.Email)).Return(existingUser, nil)
	mockPasswordHasher.On("Verify", ctx, hashedPassword, domain.Password(request.Password)).Return(true, nil)
	mockTokenManager.On("GenerateAccessToken", ctx, userID).Return(accessToken, nil)
	mockTokenManager.On("GenerateRefreshToken", ctx, userID).Return(refreshToken, nil)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, accessToken, response.AccessToken)
	assert.Equal(t, refreshToken, response.RefreshToken)
	assert.Equal(t, request.Email, response.User.Email)
	assert.Equal(t, existingUser.FullName, response.User.FullName)
	assert.Equal(t, existingUser.PhoneNumber, response.User.PhoneNumber)

	mockUserRepo.AssertExpectations(t)
	mockPasswordHasher.AssertExpectations(t)
	mockTokenManager.AssertExpectations(t)
	mockRefreshTokenRepo.AssertExpectations(t)
}

func TestLoginUserUseCase_Execute_InvalidCredentials(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewLoginUserUseCase(mockUserRepo, mockPasswordHasher, mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.UserLoginRequest{
		Email:    "user@example.com",
		Password: "WrongPassword123!",
	}

	hashedPassword := "hashed_password_123"
	existingUser := &domain.User{
		ID:           uuid.New(),
		Email:        domain.Email(request.Email),
		PasswordHash: hashedPassword,
	}

	// Setup expectations
	mockUserRepo.On("FindByEmail", ctx, domain.Email(request.Email)).Return(existingUser, nil)
	mockPasswordHasher.On("Verify", ctx, hashedPassword, domain.Password(request.Password)).Return(false, nil)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "Invalid credentials")

	mockUserRepo.AssertExpectations(t)
	mockPasswordHasher.AssertExpectations(t)
	mockTokenManager.AssertNotCalled(t, "GenerateAccessToken", mock.Anything)
	mockTokenManager.AssertNotCalled(t, "GenerateRefreshToken", mock.Anything)
	mockRefreshTokenRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestLoginUserUseCase_Execute_UserNotFound(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockUserRepo := &mockUserRepository{}
	mockPasswordHasher := &mockPasswordHasher{}
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewLoginUserUseCase(mockUserRepo, mockPasswordHasher, mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.UserLoginRequest{
		Email:    "nonexistent@example.com",
		Password: "SecurePass123!",
	}

	// Setup expectations
	mockUserRepo.On("FindByEmail", ctx, domain.Email(request.Email)).Return(nil, pkgerrors.ErrUserNotFound)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "Invalid credentials")

	mockUserRepo.AssertExpectations(t)
	mockPasswordHasher.AssertNotCalled(t, "Verify", mock.Anything, mock.Anything, mock.Anything)
	mockTokenManager.AssertNotCalled(t, "GenerateAccessToken", mock.Anything)
	mockTokenManager.AssertNotCalled(t, "GenerateRefreshToken", mock.Anything)
	mockRefreshTokenRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestRefreshTokenUseCase_Execute_Success(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewRefreshTokenUseCase(mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.RefreshTokenRequest{
		RefreshToken: "refresh_token_123",
	}

	userID := uuid.New()

	newAccessToken := "new_access_token_456"
	newRefreshToken := "new_refresh_token_789"

	// Setup expectations
	mockTokenManager.On("ValidateRefreshToken", ctx, request.RefreshToken).Return(userID, nil)
	mockTokenManager.On("GenerateAccessToken", ctx, userID).Return(newAccessToken, nil)
	mockTokenManager.On("GenerateRefreshToken", ctx, userID).Return(newRefreshToken, nil)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, newAccessToken, response.AccessToken)
	assert.Equal(t, newRefreshToken, response.RefreshToken)

	mockTokenManager.AssertExpectations(t)
	mockRefreshTokenRepo.AssertExpectations(t)
}

func TestRefreshTokenUseCase_Execute_InvalidToken(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewRefreshTokenUseCase(mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.RefreshTokenRequest{
		RefreshToken: "invalid_token",
	}

	// Setup expectations
	mockTokenManager.On("ValidateRefreshToken", ctx, request.RefreshToken).Return(uuid.Nil, pkgerrors.ErrInvalidToken)

	// Execute
	response, err := useCase.Execute(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	domainErr, ok := err.(*pkgerrors.DomainError)
	assert.True(t, ok)
	assert.Equal(t, "Invalid or expired refresh token", domainErr.Message)
	assert.Equal(t, 401, domainErr.StatusCode)

	mockTokenManager.AssertExpectations(t)
	mockRefreshTokenRepo.AssertNotCalled(t, "FindByToken", mock.Anything)
	mockTokenManager.AssertNotCalled(t, "GenerateAccessToken", mock.Anything)
	mockTokenManager.AssertNotCalled(t, "GenerateRefreshToken", mock.Anything)
	mockRefreshTokenRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestLogoutUserUseCase_Execute_Success(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewLogoutUserUseCase(mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.LogoutRequest{
		RefreshToken: "refresh_token_123",
	}

	userID := uuid.New()

	// Setup expectations
	mockTokenManager.On("ValidateRefreshToken", ctx, request.RefreshToken).Return(userID, nil)
	mockRefreshTokenRepo.On("DeleteByUserID", ctx, userID).Return(nil)

	// Execute
	err := useCase.Execute(ctx, request.RefreshToken)

	// Assert
	assert.NoError(t, err)

	mockTokenManager.AssertExpectations(t)
	mockRefreshTokenRepo.AssertExpectations(t)
}

func TestLogoutUserUseCase_Execute_InvalidToken(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewLogoutUserUseCase(mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.LogoutRequest{
		RefreshToken: "invalid_token",
	}

	// Setup expectations
	mockTokenManager.On("ValidateRefreshToken", ctx, request.RefreshToken).Return(uuid.Nil, pkgerrors.ErrInvalidToken)

	// Execute
	err := useCase.Execute(ctx, request.RefreshToken)

	// Assert - logout is idempotent, should succeed even with invalid token
	assert.NoError(t, err)

	mockTokenManager.AssertExpectations(t)
	mockRefreshTokenRepo.AssertNotCalled(t, "DeleteByUserID", mock.Anything)
}

func TestLogoutUserUseCase_Execute_Idempotent(t *testing.T) {
	ctx := context.Background()

	// Setup mocks
	mockTokenManager := &mockTokenManager{}
	mockRefreshTokenRepo := &mockRefreshTokenRepository{}

	// Create use case
	useCase := usecases.NewLogoutUserUseCase(mockTokenManager, mockRefreshTokenRepo)

	// Test data
	request := &dto.LogoutRequest{
		RefreshToken: "already_deleted_token",
	}

	userID := uuid.New()

	// Setup expectations - token validation succeeds but deletion fails (already deleted)
	mockTokenManager.On("ValidateRefreshToken", ctx, request.RefreshToken).Return(userID, nil)
	mockRefreshTokenRepo.On("DeleteByUserID", ctx, userID).Return(pkgerrors.ErrUserNotFound)

	// Execute
	err := useCase.Execute(ctx, request.RefreshToken)

	// Assert - should still succeed (idempotent)
	assert.NoError(t, err)

	mockTokenManager.AssertExpectations(t)
	mockRefreshTokenRepo.AssertExpectations(t)
}