package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"github.com/bijanghanei/berror"
)

// Context is the minimal interface every framework adapter must implement
type Context interface {
	RequestMethod() string
	RequestPath() string
	RequestContext() context.Context
	GetHeader(key string) string

	Abort()
	SetHeader(key, value string)
	WriteHeader(code int)
	WriteJSON(code int, body any)
}

// Respond is called by adapters when they have an error to return
func Respond(ctx Context, err error) {
	appErr := toAppError(err)

	traceID := ctx.GetHeader("X-Request-ID")
	if traceID == "" {
		traceID = ctx.GetHeader("X-Kong-Request-Id") // Kong default
	}

	// Structured logging – single place
	level := slog.LevelWarn
	if appErr.StatusCode >= 500 {
		level = slog.LevelError
	}

	slog.Log(ctx.RequestContext(), level, "api error",
		slog.String("code", string(appErr.Code)),
		slog.String("message", appErr.Message),
		slog.Int("status", appErr.StatusCode),
		slog.String("trace_id", traceID),
		slog.String("path", ctx.RequestPath()),
		slog.String("method", ctx.RequestMethod()),
	)

	if appErr.Cause != nil {
		slog.Log(ctx.RequestContext(), level, "error details",
			slog.Any("cause", appErr.Cause))
	}

	// Build public response
	resp := appErr.Response(traceID)
	if appErr.Code == berror.ErrValidationFailed && appErr.Cause != nil {
		resp.Details = appErr.Cause.Error() // can be enhanced later
	}

	ctx.SetHeader("Content-Type", "application/json")
	ctx.Abort()
	ctx.WriteHeader(appErr.StatusCode)
	ctx.WriteJSON(appErr.StatusCode, resp)
}

// RecoverAndRespond handles panics – called from adapters
func RecoverAndRespond(ctx Context) {
	if r := recover(); r != nil {
		err := toError(r)
		slog.ErrorContext(ctx.RequestContext(), "panic recovered",
			slog.Any("error", err),
			slog.String("stack", string(debug.Stack())),
			slog.String("path", ctx.RequestPath()),
			slog.String("method", ctx.RequestMethod()),
		)
		Respond(ctx, berror.Internal("internal server error", err))
	}
}

// Private helpers – only in core
func toAppError(err error) *berror.AppError {
	var appErr *berror.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return berror.Internal("unexpected error", err)
}

func toError(r any) error {
	switch x := r.(type) {
	case string:
		return errors.New(x)
	case error:
		return x
	default:
		return fmt.Errorf("panic: %v", x)
	}
}