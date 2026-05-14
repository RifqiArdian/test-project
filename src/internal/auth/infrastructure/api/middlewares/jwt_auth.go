package middlewares

import (
	"context"
	"net/http"
	"strings"

	"github.com/user/auth-service/src/internal/auth/domain"
	"github.com/user/auth-service/src/pkg/response"
)

// JWTAuthMiddleware validates JWT tokens
type JWTAuthMiddleware struct {
	tokenManager domain.TokenManager
	next         http.Handler
}

// NewJWTAuthMiddleware creates a new JWT auth middleware
func NewJWTAuthMiddleware(tokenManager domain.TokenManager, next http.Handler) *JWTAuthMiddleware {
	return &JWTAuthMiddleware{
		tokenManager: tokenManager,
		next:         next,
	}
}

// ServeHTTP implements http.Handler interface
func (m *JWTAuthMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Extract token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		response.WriteErrorResponse(w, http.StatusUnauthorized, "Missing authorization header", nil)
		return
	}

	// Validate Bearer scheme
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		response.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid authorization header format", nil)
		return
	}

	token := parts[1]

	// Validate token
	ctx := r.Context()
	userID, err := m.tokenManager.ValidateAccessToken(ctx, token)
	if err != nil {
		response.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid or expired token", nil)
		return
	}

	// Add user ID to request context
	ctx = context.WithValue(ctx, "user_id", userID.String())
	r = r.WithContext(ctx)

	m.next.ServeHTTP(w, r)
}

// ExtractUserID extracts the user ID from the request context
func ExtractUserID(r *http.Request) (string, error) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		return "", nil
	}
	return userID, nil
}

// ChainMiddleware chains multiple middleware functions
func ChainMiddleware(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
