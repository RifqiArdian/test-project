package dto

import (
	"time"

	"github.com/google/uuid"
)

// User DTOs

// UserRegisterRequest is the request body for user registration
type UserRegisterRequest struct {
	Email       string `json:"email" binding:"required"`
	Password    string `json:"password" binding:"required"`
	FullName    string `json:"fullName" binding:"required"`
	PhoneNumber string `json:"phoneNumber" binding:"required"`
}

// UserLoginRequest is the request body for user login
type UserLoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UserDTO is the response body for user information
type UserDTO struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	FullName    string    `json:"fullName"`
	PhoneNumber string    `json:"phoneNumber"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Auth DTOs

// RegisterResponse is the response body for user registration
type RegisterResponse struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	FullName    string    `json:"fullName"`
	PhoneNumber string    `json:"phoneNumber"`
	CreatedAt   time.Time `json:"createdAt"`
}

// LoginResponse is the response body for user login
type LoginResponse struct {
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	User         UserDTO  `json:"user"`
	ExpiresIn    int      `json:"expiresIn"` // in seconds
}

// RefreshTokenRequest is the request body for token refresh
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// RefreshTokenResponse is the response body for token refresh
type RefreshTokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int    `json:"expiresIn"` // in seconds
}

// LogoutRequest is the request body for logout
type LogoutRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// LogoutResponse is the response body for logout
type LogoutResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// Error DTOs

// ValidationErrorField represents a single field validation error
type ValidationErrorField struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrorResponse is the response body for validation errors
type ValidationErrorResponse struct {
	Message    string                    `json:"message"`
	StatusCode int                       `json:"statusCode"`
	Errors     []ValidationErrorField    `json:"errors"`
}

// ErrorResponse is the response body for errors
type ErrorResponse struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
}
