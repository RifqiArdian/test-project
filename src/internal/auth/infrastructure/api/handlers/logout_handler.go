package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/user/auth-service/src/internal/auth/application/dto"
	"github.com/user/auth-service/src/internal/auth/application/usecases"
	"github.com/user/auth-service/src/pkg/response"
)

// LogoutHandler handles POST /auth/logout
type LogoutHandler struct {
	logoutUseCase *usecases.LogoutUserUseCase
}

// NewLogoutHandler creates a new logout handler
func NewLogoutHandler(logoutUseCase *usecases.LogoutUserUseCase) *LogoutHandler {
	return &LogoutHandler{
		logoutUseCase: logoutUseCase,
	}
}

// ServeHTTP implements http.Handler interface
func (h *LogoutHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

	var req dto.LogoutRequest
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

	err = h.logoutUseCase.Execute(ctx, req.RefreshToken)
	if err != nil {
		response.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to logout", nil)
		return
	}

	// Write success response
	logoutResp := dto.LogoutResponse{
		Success: true,
		Message: "Logged out successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(logoutResp)
}
