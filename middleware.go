package httpserver

import (
	"log"
	"net/http"
	"time"
)

type middlewareFunc func(HandleFunc) HandleFunc

func (e *Engine) Use(m middlewareFunc) {
	e.middleware = append(e.middleware, m)
}

func Logger() middlewareFunc {
	return func(next HandleFunc) HandleFunc {
		return func(ctx *Context) {
			start := time.Now()
			defer func() {
				log.Printf("%s %s took: %s",
					ctx.Request.Method,
					ctx.Request.URL.Path,
					time.Since(start),
				)
			}()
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
