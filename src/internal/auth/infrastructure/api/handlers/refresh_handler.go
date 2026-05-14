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

// RefreshHandler handles POST /auth/refresh
type RefreshHandler struct {
	refreshUseCase *usecases.RefreshTokenUseCase
}

// NewRefreshHandler creates a new refresh handler
func NewRefreshHandler(refreshUseCase *usecases.RefreshTokenUseCase) *RefreshHandler {
	return &RefreshHandler{
		refreshUseCase: refreshUseCase,
	}
}

// ServeHTTP implements http.Handler interface
func (h *RefreshHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

	var req dto.RefreshTokenRequest
	err = json.Unmarshal(body, &req)
	if err != nil {
		response.WriteErrorResponse(w, http.StatusBadRequest, "Invalid JSON format", nil)
		return
	}

	// Validate required fields
	if req.RefreshToken == "" {
		validationErrors := map[string]interface{}{
			"refreshToken": "Refresh token is required",
		}
		response.WriteErrorResponse(w, http.StatusBadRequest, "Validation error", validationErrors)
		return
	}

	// Execute use case
	ctx := r.Context()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	refreshResp, err := h.refreshUseCase.Execute(ctx, &req)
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
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(refreshResp)
}
