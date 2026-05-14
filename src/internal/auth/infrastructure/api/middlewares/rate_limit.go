package middlewares

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/user/auth-service/src/pkg/response"
)

// RateLimiter implements rate limiting
type RateLimiter struct {
	maxRequests int
	windowSize  time.Duration
	clients     map[string]*clientLimit
	mu          sync.RWMutex
	ticker      *time.Ticker
}

// clientLimit tracks requests for a client
type clientLimit struct {
	requests []time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxRequests int, windowSeconds int) *RateLimiter {
	rl := &RateLimiter{
		maxRequests: maxRequests,
		windowSize:  time.Duration(windowSeconds) * time.Second,
		clients:     make(map[string]*clientLimit),
		ticker:      time.NewTicker(1 * time.Minute),
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// IsAllowed checks if a client is allowed to make a request
func (rl *RateLimiter) IsAllowed(clientID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	if _, exists := rl.clients[clientID]; !exists {
		rl.clients[clientID] = &clientLimit{
			requests: []time.Time{now},
		}
		return true
	}

	client := rl.clients[clientID]

	// Remove old requests outside the window
	var validRequests []time.Time
	for _, reqTime := range client.requests {
		if now.Sub(reqTime) < rl.windowSize {
			validRequests = append(validRequests, reqTime)
		}
	}

	client.requests = validRequests

	// Check if limit is exceeded
	if len(client.requests) >= rl.maxRequests {
		return false
	}

	// Add current request
	client.requests = append(client.requests, now)
	return true
}

// GetRemaining returns the number of remaining requests
func (rl *RateLimiter) GetRemaining(clientID string) int {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	if client, exists := rl.clients[clientID]; exists {
		now := time.Now()
		validRequests := 0

		for _, reqTime := range client.requests {
			if now.Sub(reqTime) < rl.windowSize {
				validRequests++
			}
		}

		return rl.maxRequests - validRequests
	}

	return rl.maxRequests
}

// Reset resets the rate limit for a client
func (rl *RateLimiter) Reset(clientID string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	delete(rl.clients, clientID)
}

// cleanup periodically cleans up old client entries
func (rl *RateLimiter) cleanup() {
	for range rl.ticker.C {
		rl.mu.Lock()

		now := time.Now()
		for clientID, client := range rl.clients {
			if len(client.requests) == 0 {
				delete(rl.clients, clientID)
				continue
			}

			// Remove old requests
			var validRequests []time.Time
			for _, reqTime := range client.requests {
				if now.Sub(reqTime) < rl.windowSize {
					validRequests = append(validRequests, reqTime)
				}
			}

			if len(validRequests) == 0 {
				delete(rl.clients, clientID)
			} else {
				client.requests = validRequests
			}
		}

		rl.mu.Unlock()
	}
}

// RateLimitMiddleware is an HTTP middleware for rate limiting
func RateLimitMiddleware(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientID := getClientIP(r)

			if !limiter.IsAllowed(clientID) {
				w.Header().Set("X-RateLimit-Limit", "10")
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", "60")
				w.Header().Set("Retry-After", "60")

				response.WriteErrorResponse(w, http.StatusTooManyRequests, "Too many requests. Please try again later.", nil)
				return
			}

			remaining := limiter.GetRemaining(clientID)
			w.Header().Set("X-RateLimit-Limit", "10")
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			w.Header().Set("X-RateLimit-Reset", "60")

			next.ServeHTTP(w, r)
		})
	}
}

// formatInt converts an integer to string
func formatInt(i int) string {
	return string(rune(i + 48)) // Simple conversion for single digits
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) string {
	// Try X-Forwarded-For header first (for proxies)
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}

	// Try X-Real-IP header
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}

	// Fall back to remote address
	return r.RemoteAddr
}
