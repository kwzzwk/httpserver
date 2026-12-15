package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
)

func newContext(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		Write:   w,
		Request: r,
	}
}

func (ctx *Context) String(status int, message string) {
	ctx.Write.Header().Set("Content-Type", "text/plain; charset=utf-8")
	ctx.Write.WriteHeader(status)
	_, _ = ctx.Write.Write([]byte(message))
}

func (ctx *Context) BindJSON(target any) error {
	err := json.NewDecoder(ctx.Request.Body).Decode(target)

	if err != nil {
		var maxErr *http.MaxBytesError

		if errors.As(err, &maxErr) {
			ctx.Error(StatusRequestEntityTooLarge, "Request body too large")
			return err
		}

		ctx.Error(StatusBadRequest, "Invalid JSON")
		return err
	}

	return nil
}

func (ctx *Context) WriteJSON(statusCode int, target any) error {
	ctx.Write.Header().Set("Content-Type", "application/json")
	ctx.Write.Header().Set("X-Content-Type-Options", "nosniff")
	ctx.Write.WriteHeader(statusCode)
	return json.NewEncoder(ctx.Write).Encode(target)
}

func (ctx *Context) Error(statusCode int, message string) {
	ctx.WriteJSON(statusCode, ErrorResponse{
		Error: message,
	})
}
