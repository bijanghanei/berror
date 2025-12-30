package berror

type ErrorCode string

const (
    // Client errors
    ErrInvalidRequest   ErrorCode = "INVALID_REQUEST"
    ErrValidationFailed ErrorCode = "VALIDATION_FAILED"
    ErrUnauthorized     ErrorCode = "UNAUTHORIZED"
    ErrForbidden        ErrorCode = "FORBIDDEN"
    ErrNotFound         ErrorCode = "NOT_FOUND"
    ErrConflict         ErrorCode = "CONFLICT"

    // Server errors
    ErrInternal            ErrorCode = "INTERNAL_ERROR"
    ErrDatabase            ErrorCode = "DATABASE_ERROR"
    ErrExternalService     ErrorCode = "EXTERNAL_SERVICE_ERROR"
)