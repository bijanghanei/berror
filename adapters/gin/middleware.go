package ginmiddleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/bijanghanei/berror/adapters/core"
)

// ginContext wraps gin.Context to satisfy core.Context
type ginContext struct{ *gin.Context }

func (g *ginContext) RequestMethod() string           { return g.Request.Method }
func (g *ginContext) RequestPath() string             { return g.Request.URL.Path }
func (g *ginContext) RequestContext() context.Context { return g.Request.Context() }
func (g *ginContext) GetHeader(key string) string     { return g.GetHeader(key) }
func (g *ginContext) Abort()                          { g.Abort() }
func (g *ginContext) SetHeader(k, v string)           { g.Writer.Header().Set(k, v) }
func (g *ginContext) WriteHeader(code int)            { /* Gin handles this in JSON */ }
func (g *ginContext) WriteJSON(code int, body any)     { g.JSON(code, body) }

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer core.RecoverAndRespond(&ginContext{c})

		c.Next() // process route

		// After c.Next(), check for errors collected with c.Error()
		if len(c.Errors) > 0 {
			last := c.Errors.Last()
			core.Respond(&ginContext{c}, last.Err)
		}
	}
}