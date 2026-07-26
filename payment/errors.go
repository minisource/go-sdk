package payment

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// APIError represents a structured error returned by the Payment backend.
type APIError struct {
	StatusCode    int         `json:"-"`
	Code          string      `json:"code"`
	Message       string      `json:"message"`
	UserMessage   string      `json:"user_message"`
	Category      string      `json:"category"`
	Details       map[string]any `json:"details,omitempty"`
	FieldErrors   []FieldError `json:"field_errors,omitempty"`
	RequestID     string      `json:"request_id,omitempty"`
	CorrelationID string      `json:"correlation_id,omitempty"`
}

// FieldError represents a validation error for a specific field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func (e *APIError) Error() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("payment: %s", e.Code))
	if e.Message != "" {
		b.WriteString(fmt.Sprintf(": %s", e.Message))
	}
	if e.UserMessage != "" {
		b.WriteString(fmt.Sprintf(" (user: %s)", e.UserMessage))
	}
	return b.String()
}

// errorPayload matches the Payment backend error envelope:
//
//	{ "error": { "code": "...", "message": "...", ... } }
type errorPayload struct {
	Error *APIError `json:"error"`
}

// parseError reads the response body and returns an APIError.
func parseError(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Code:       "read_error",
			Message:    err.Error(),
		}
	}

	var payload errorPayload
	if err := json.Unmarshal(body, &payload); err != nil || payload.Error == nil {
		// Fallback: unknown error shape
		return &APIError{
			StatusCode: resp.StatusCode,
			Code:       fmt.Sprintf("http_%d", resp.StatusCode),
			Message:    strings.TrimSpace(string(body)),
		}
	}

	apiErr := payload.Error
	apiErr.StatusCode = resp.StatusCode
	return apiErr
}

// IsAPIError checks if an error is an APIError with the given code.
func IsAPIError(err error, code string) bool {
	var apiErr *APIError
	if !AsAPIError(err, &apiErr) {
		return false
	}
	return apiErr.Code == code
}

// AsAPIError checks if an error is an APIError.
func AsAPIError(err error, target **APIError) bool {
	if err == nil {
		return false
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		return false
	}
	*target = apiErr
	return true
}
