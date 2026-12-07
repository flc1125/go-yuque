package yuque

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Response contains HTTP metadata for a completed request.
type Response struct {
	StatusCode int
	Header     http.Header
	Meta       *Meta
}

// Meta contains pagination information returned by Yuque.
type Meta struct {
	Total    *int `json:"total,omitempty"`
	PageNo   *int `json:"pageNo,omitempty"`
	PageSize *int `json:"pageSize,omitempty"`
}

type envelope struct {
	Status  json.RawMessage `json:"status"`
	Code    json.RawMessage `json:"code"`
	Success *bool           `json:"success"`
	Meta    *Meta           `json:"meta"`
	Data    json.RawMessage `json:"data"`
	Info    string          `json:"info"`
	Message string          `json:"message"`
}

// ErrInvalidResponse indicates that a successful HTTP response did not match the API contract.
var ErrInvalidResponse = errors.New("invalid Yuque response")

// APIError describes an unsuccessful operation reported by Yuque.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	cause      error
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("yuque HTTP %d (code %s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("yuque HTTP %d: %s", e.StatusCode, e.Message)
}

func (e *APIError) Unwrap() error {
	return e.cause
}

func (e envelope) apiError(status int, cause error) *APIError {
	code := apiCode(e.Code)
	if code == "" {
		code = apiCode(e.Status)
	}
	message := e.Info
	if message == "" {
		message = e.Message
	}
	if message == "" {
		message = "operation failed"
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			if reason := http.StatusText(status); reason != "" {
				message = reason
			}
		}
	}
	return &APIError{StatusCode: status, Code: code, Message: message, cause: cause}
}

func apiCode(data json.RawMessage) string {
	var text string
	if json.Unmarshal(data, &text) == nil {
		return text
	}
	var number json.Number
	if json.Unmarshal(data, &number) == nil {
		return number.String()
	}
	return ""
}
