package yuque

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Response represents an API response.
type Response struct {
	*http.Response
	rawBody *RawBody
}

func (r *Response) meta() *Meta {
	if r.rawBody == nil {
		return nil
	}
	return r.rawBody.Meta
}

type Meta struct {
	Total    int `json:"total,omitempty"`
	PageNo   int `json:"pageNo,omitempty"`
	PageSize int `json:"pageSize,omitempty"`
}

// RawBody represents a raw body.
type RawBody struct {
	Status  int             `json:"status,omitempty"`
	Success *bool           `json:"success,omitempty"`
	Meta    *Meta           `json:"meta,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
	Message string          `json:"info,omitempty"`
}

func decodeErrorResponse(resp *http.Response, rawBody *RawBody) *ErrorResponse {
	var envelope struct {
		RawBody
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return &ErrorResponse{response: resp, err: err}
	}

	*rawBody = envelope.RawBody
	if rawBody.Status == 0 {
		rawBody.Status = resp.StatusCode
	}
	if rawBody.Message == "" {
		rawBody.Message = envelope.Message
	}
	if rawBody.Message == "" {
		rawBody.Message = http.StatusText(resp.StatusCode)
	}

	return &ErrorResponse{
		response: resp,
		rawBody:  rawBody,
		err:      errors.New(rawBody.Message),
	}
}

// ErrorResponse represents a yuque error response.
type ErrorResponse struct {
	response *http.Response
	rawBody  *RawBody
	err      error
}

func (e *ErrorResponse) Error() string {
	if e.rawBody != nil {
		return fmt.Sprintf("code: %d, info: %s", e.rawBody.Status, e.rawBody.Message)
	}

	if e.response != nil {
		return fmt.Sprintf("status code: %d, err: %v", e.response.StatusCode, e.err)
	}

	return e.err.Error()
}

func (e *ErrorResponse) Unwrap() error {
	return e.err
}

func IsErrorResponse(err error) bool {
	var e *ErrorResponse
	return errors.As(err, &e)
}
