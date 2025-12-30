package httpmiddleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/bijanghanei/berror/adapters/core"
)

type httpContext struct {
	w       http.ResponseWriter
	r       *http.Request
	aborted bool
}

func (h *httpContext) RequestMethod() string { return h.r.Method }
func (h *httpContext) RequestPath() string   { return h.r.URL.Path }
func (h *httpContext) RequestContext() context.Context { return h.r.Context() }
func (h *httpContext) GetHeader(key string) string      { return h.r.Header.Get(key) }
func (h *httpContext) Abort()                           { h.aborted = true }
func (h *httpContext) SetHeader(k, v string)            { h.w.Header().Set(k, v) }
func (h *httpContext) WriteHeader(code int)             { h.w.WriteHeader(code) }
func (h *httpContext) WriteJSON(code int, body any) {
	if h.aborted {
		return
	}
	json.NewEncoder(h.w).Encode(body)
}

func ErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := &httpContext{w: w, r: r}
		defer core.RecoverAndRespond(ctx)
		next.ServeHTTP(w, r)
	})
}