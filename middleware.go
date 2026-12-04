package httpserver

import (
	"log"
	"net/http"
)

type middlewareFunc func(HandleFunc) HandleFunc

func (e *Engine) Use(m middlewareFunc) {
	e.middleware = append(e.middleware, m)
}

func Logger() middlewareFunc {
	return func(next HandleFunc) HandleFunc {
		return func(ctx *Context) {
			log.Println(ctx.Request.Method, ctx.Request.URL.Path)
			next(ctx)
		}
	}
}

func Recover() middlewareFunc {
	return func(next HandleFunc) HandleFunc {
		return func(ctx *Context) {
			defer func() {
				if err := recover(); err != nil {
					ctx.String(
						http.StatusInternalServerError,
						"Internal Server Error",
					)
				}
			}()
			next(ctx)
		}
	}
}
