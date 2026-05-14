package response

import (
	"encoding/json"
	"net/http"
)

// SuccessResponse is the standard success response format
type SuccessResponse struct {
	Data      interface{} `json:"data,omitempty"`
	Message   string      `json:"message,omitempty"`
	Status    string      `json:"status"`
	Timestamp string      `json:"timestamp"`
}

// ErrorResponse is the standard error response format
type ErrorResponse struct {
	Message    string                 `json:"message"`
	StatusCode int                    `json:"statusCode"`
	Errors     map[string]interface{} `json:"errors,omitempty"`
	Timestamp  string                 `json:"timestamp"`
}

// WriteSuccessResponse writes a success response to the HTTP response writer
func WriteSuccessResponse(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := SuccessResponse{
		Data:      data,
		Message:   message,
		Status:    "success",
		Timestamp: getCurrentTimestamp(),
	}

	json.NewEncoder(w).Encode(response)
}

// WriteErrorResponse writes an error response to the HTTP response writer
func WriteErrorResponse(w http.ResponseWriter, statusCode int, message string, errors map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Message:    message,
		StatusCode: statusCode,
		Errors:     errors,
		Timestamp:  getCurrentTimestamp(),
	}

	json.NewEncoder(w).Encode(response)
}

// getCurrentTimestamp returns the current timestamp in ISO 8601 format
func getCurrentTimestamp() string {
	// TODO: Implement proper timestamp formatting
	return ""
}
