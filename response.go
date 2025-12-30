package berror

import (
    "encoding/json"
    "net/http"
    "time"
)

type APIError struct {
    Status    int       `json:"status"`
    Code      string    `json:"code"`
    Message   string    `json:"message"`
    Details   any       `json:"details,omitempty"` // string or map for validation
    Timestamp string    `json:"timestamp"`
    TraceID   string    `json:"trace_id,omitempty"`
}

func (e *AppError) Response(traceID string) APIError {
    return APIError{
        Status:    e.StatusCode,
        Code:      string(e.Code),
        Message:   e.Message,
        Timestamp: time.Now().UTC().Format(time.RFC3339),
        TraceID:   traceID,
    }
}

func (e *AppError) WithDetails(details any) APIError {
    resp := e.Response("")
    resp.Details = details
    return resp
}

// Write writes JSON response (used by adapters)
func WriteJSON(w http.ResponseWriter, status int, body any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(body)
}