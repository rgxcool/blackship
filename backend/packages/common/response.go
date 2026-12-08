package common

import "net/http"

type Envelope[T any] struct {
	Success bool       `json:"success"`
	Data    T          `json:"data"`
	Error   *ErrorBody `json:"error,omitempty"`
}

type ErrorBody struct {
	Status  int          `json:"status" doc:"HTTP-equivalent status; the transport status is always 200"`
	Code    string       `json:"code" doc:"Stable machine-readable error code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

type FieldError struct {
	Location string `json:"location,omitempty"`
	Message  string `json:"message"`
	Value    any    `json:"value,omitempty"`
}

// ErrorResponse is the error envelope; it satisfies huma.StatusError.
type ErrorResponse struct {
	Success bool      `json:"success"`
	Data    any       `json:"data"`
	Err     ErrorBody `json:"error"`
}

func (e *ErrorResponse) Error() string { return e.Err.Message }

func (e *ErrorResponse) GetStatus() int { return http.StatusOK }

type Response[T any] struct {
	Body Envelope[T]
}

func OK[T any](data T) *Response[T] {
	return &Response[T]{Body: Envelope[T]{Success: true, Data: data}}
}

type Empty struct{}

type PaginatedResult[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}
