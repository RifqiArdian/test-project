package handlers

import (
	"database/sql"
	"net/http"

	"github.com/user/auth-service/src/internal/auth/application/usecases"
	"github.com/user/auth-service/src/internal/auth/infrastructure/api/middlewares"
	"github.com/user/auth-service/src/internal/auth/infrastructure/crypto"
	"github.com/user/auth-service/src/internal/auth/infrastructure/repository"
)

// RegisterAuthRoutes registers all authentication routes
func RegisterAuthRoutes(mux *http.ServeMux, db interface{}) error {
	// Initialize repositories
	userRepo := repository.NewPostgresUserRepository(db.(*sql.DB))
	refreshTokenRepo := repository.NewPostgresRefreshTokenRepository(db.(*sql.DB))

	// Initialize crypto services
	passwordHasher := crypto.NewBcryptPasswordHasher()
	tokenManager := crypto.NewJWTTokenManager()

	// Initialize use cases
	registerUC := usecases.NewRegisterUserUseCase(userRepo, passwordHasher)
	loginUC := usecases.NewLoginUserUseCase(userRepo, passwordHasher, tokenManager, refreshTokenRepo)
	refreshUC := usecases.NewRefreshTokenUseCase(tokenManager, refreshTokenRepo)
	logoutUC := usecases.NewLogoutUserUseCase(tokenManager, refreshTokenRepo)

	// Create handlers
	registerHandler := NewRegisterHandler(registerUC)
	loginHandler := NewLoginHandler(loginUC)
	refreshHandler := NewRefreshHandler(refreshUC)
	logoutHandler := NewLogoutHandler(logoutUC)

	// Apply middleware and register routes
	rateLimiter := middlewares.NewRateLimiter(10, 60) // 10 requests per 60 seconds

	mux.Handle("POST /auth/register", middlewares.ChainMiddleware(
		registerHandler,
		middlewares.RateLimitMiddleware(rateLimiter),
	))

	mux.Handle("POST /auth/login", middlewares.ChainMiddleware(
		loginHandler,
		middlewares.RateLimitMiddleware(rateLimiter),
	))

	mux.Handle("POST /auth/refresh", refreshHandler)
	mux.Handle("POST /auth/logout", logoutHandler)

	return nil
}
