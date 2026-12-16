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

// String writes message as a plaintext text with given status code
func (ctx *Context) String(status int, message string) {
	ctx.Write.Header().Set("Content-Type", "text/plain; charset=utf-8")
	ctx.Write.WriteHeader(status)
	_, _ = ctx.Write.Write([]byte(message))
}

// BindJSON decodes the request body as json
// it writes a 400 response for invalid json and a 413 response if the body is too large
// if it returns error the handler should return without writing another response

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

// WriteJSON writes target as a json response with the given status code
// it returns an error if encoding the response fails
func (ctx *Context) WriteJSON(statusCode int, target any) error {
	ctx.Write.Header().Set("Content-Type", "application/json")
	ctx.Write.Header().Set("X-Content-Type-Options", "nosniff")
	ctx.Write.WriteHeader(statusCode)
	return json.NewEncoder(ctx.Write).Encode(target)
}

// Error writes a json error response with the given status code and message
func (ctx *Context) Error(statusCode int, message string) {
	ctx.WriteJSON(statusCode, ErrorResponse{
		Error: message,
	})
}
