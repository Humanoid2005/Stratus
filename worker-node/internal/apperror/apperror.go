// Package apperror defines errors that carry an HTTP status and code.
package apperror

import "net/http"

// Error is returned to callers as {"error": Code, "message": Message} with Status.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func NotFound(msg string) *Error {
	return &Error{Status: http.StatusNotFound, Code: "not_found", Message: msg}
}

func BadRequest(msg string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "invalid_request", Message: msg}
}

func Conflict(msg string) *Error {
	return &Error{Status: http.StatusConflict, Code: "conflict", Message: msg}
}

func InsufficientStorage(msg string) *Error {
	return &Error{Status: http.StatusInsufficientStorage, Code: "insufficient_storage", Message: msg}
}
