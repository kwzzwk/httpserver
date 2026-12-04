package httpserver

import (
	"encoding/json"
	"net/http"
)

type Context struct {
	Write   http.ResponseWriter
	Request *http.Request
}

type HandleFunc func(*Context)

func newContext(w http.ResponseWriter, r *http.Request) *Context {
	ctx := Context{
		Write:   w,
		Request: r,
	}
	return &ctx
}

func (ctx *Context) String(status int, message string) {
	ctx.Write.Header().Set("Content-Type", "text/plain; charset=utf-8")
	ctx.Write.WriteHeader(status)
	_, _ = ctx.Write.Write([]byte(message))
}

func (ctx *Context) BindJSON(target any) error {
	return json.NewDecoder(ctx.Request.Body).Decode(target)
}

func (ctx *Context) WriteJSON(statusCode int, target any) error {
	ctx.Write.Header().Set("Content-Type", "application/json")
	ctx.Write.WriteHeader(statusCode)
	return json.NewEncoder(ctx.Write).Encode(target)
}
