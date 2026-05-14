package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/user/auth-service/src/internal/auth/application/dto"
	"github.com/user/auth-service/src/internal/auth/application/usecases"
	"github.com/user/auth-service/src/pkg/errors"
	"github.com/user/auth-service/src/pkg/response"
)

// RegisterHandler handles POST /auth/register
type RegisterHandler struct {
	registerUseCase *usecases.RegisterUserUseCase
}

// NewRegisterHandler creates a new register handler
func NewRegisterHandler(registerUseCase *usecases.RegisterUserUseCase) *RegisterHandler {
	return &RegisterHandler{
		registerUseCase: registerUseCase,
	}
}

// ServeHTTP implements http.Handler interface
func (h *RegisterHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		response.WriteErrorResponse(w, http.StatusBadRequest, "Failed to read request body", nil)
		return
	}
	defer r.Body.Close()

	var req dto.UserRegisterRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		response.WriteErrorResponse(w, http.StatusBadRequest, "Invalid JSON format", nil)
		return
	}

	// Validate required fields
	if req.Email == "" || req.Password == "" || req.FullName == "" {
		validationErrors := map[string]interface{}{
			"email":    "Email is required",
			"password": "Password is required",
			"fullName": "Full name is required",
		}
		response.WriteErrorResponse(w, http.StatusBadRequest, "Validation error", validationErrors)
		return
	}

	// Execute use case
	ctx := r.Context()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	registerResp, err := h.registerUseCase.Execute(ctx, &req)
	if err != nil {
		domainErr, ok := err.(*errors.DomainError)
		if ok {
			response.WriteErrorResponse(w, domainErr.StatusCode, domainErr.Message, nil)
		} else {
			response.WriteErrorResponse(w, http.StatusInternalServerError, "Internal server error", nil)
		}
		return
	}

	// Write success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(registerResp)
}
