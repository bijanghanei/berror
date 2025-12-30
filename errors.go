package berror

import (
	"errors"
)

type AppError struct {
    Code       ErrorCode
    Message    string
    StatusCode int
    Cause      error // wrapped original error (never exposed to client)
}

func (e *AppError) Error() string {
    return e.Message
}

func (e *AppError) Unwrap() error {
    return e.Cause
}

// Constructors
func BadRequest(code ErrorCode, msg string, cause error) *AppError {
    if msg == "" {
        msg = "bad request"
    }
    return &AppError{Code: code, Message: msg, StatusCode: 400, Cause: cause}
}

func Unauthorized(msg string) *AppError {
    if msg == "" {
        msg = "unauthorized"
    }
    return &AppError{Code: ErrUnauthorized, Message: msg, StatusCode: 401}
}

func Forbidden(msg string) *AppError {
    if msg == "" {
        msg = "forbidden"
    }
    return &AppError{Code: ErrForbidden, Message: msg, StatusCode: 403}
}

func NotFound(msg string) *AppError {
    if msg == "" {
        msg = "resource not found"
    }
    return &AppError{Code: ErrNotFound, Message: msg, StatusCode: 404}
}

func Conflict(msg string) *AppError {
    if msg == "" {
        msg = "conflict"
    }
    return &AppError{Code: ErrConflict, Message: msg, StatusCode: 409}
}

func Internal(msg string, cause error) *AppError {
    if msg == "" {
        msg = "internal server error"
    }
    return &AppError{Code: ErrInternal, Message: msg, StatusCode: 500, Cause: cause}
}

// Helper to check type
func IsAppError(err error) bool {
    var appErr *AppError
    return errors.As(err, &appErr)
}

func AsAppError(err error) (*AppError, bool) {
    var appErr *AppError
    ok := errors.As(err, &appErr)
    return appErr, ok
}