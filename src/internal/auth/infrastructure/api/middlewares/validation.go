package middlewares

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/user/auth-service/src/pkg/response"
)

// ValidationMiddleware validates incoming requests
type ValidationMiddleware struct {
	next http.Handler
}

// NewValidationMiddleware creates a new validation middleware
func NewValidationMiddleware(next http.Handler) *ValidationMiddleware {
	return &ValidationMiddleware{
		next: next,
	}
}

// ServeHTTP implements http.Handler interface
func (m *ValidationMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Set maximum request body size (1MB)
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	// Validate Content-Type for POST requests
	if r.Method == http.MethodPost {
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" && contentType != "" {
			response.WriteErrorResponse(w, http.StatusBadRequest, "Content-Type must be application/json", nil)
			return
		}
	}

	// Check if body is valid JSON (for POST requests)
	if r.Method == http.MethodPost {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			response.WriteErrorResponse(w, http.StatusBadRequest, "Failed to read request body", nil)
			return
		}

		// Validate JSON
		if len(body) > 0 {
			var data interface{}
			err := json.Unmarshal(body, &data)
			if err != nil {
				response.WriteErrorResponse(w, http.StatusBadRequest, "Invalid JSON format", nil)
				return
			}
		}

		// Restore body for handler
		r.Body = io.NopCloser(bytes.NewBuffer(body))
	}

	m.next.ServeHTTP(w, r)
}

// ValidateRequestBody validates a request body against a schema
func ValidateRequestBody(body []byte, requiredFields []string) map[string]interface{} {
	var data map[string]interface{}
	err := json.Unmarshal(body, &data)
	if err != nil {
		return nil
	}

	errors := make(map[string]interface{})
	for _, field := range requiredFields {
		if _, exists := data[field]; !exists || data[field] == "" {
			errors[field] = "This field is required"
		}
	}

	if len(errors) > 0 {
		return errors
	}

	return nil
}
