package httpserver

import (
	"log"
	"net/http"
	"strings"
	"time"
)

// use adds middleware to routes registered after this call
func (e *Engine) Use(m MiddlewareFunc) {
	e.middleware = append(e.middleware, m)
}

func Logger() MiddlewareFunc {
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

func Recover() MiddlewareFunc {
	return func(next HandleFunc) HandleFunc {
		return func(ctx *Context) {
			defer func() {
				if err := recover(); err != nil {
					ctx.Error(
						StatusInternalServerError,
						"Internal Server Error",
					)
				}
			}()
			next(ctx)
		}
	}
}

func (options CorsOptions) allowsOrigin(origin string) bool {
	for _, allowedOrigin := range options.AllowedOrigins {
		if allowedOrigin == origin {
			return true
		}
	}
	return false
}

func Cors(options CorsOptions) MiddlewareFunc {
	return func(next HandleFunc) HandleFunc {
		return func(ctx *Context) {

			origin := ctx.Request.Header.Get("Origin")
			allowed := options.allowsOrigin(origin)

			if allowed {
				ctx.Write.Header().Set("Access-Control-Allow-Origin", origin)
			}

			if ctx.Request.Method == http.MethodOptions {
				if allowed {
					ctx.Write.Header().Set("Access-Control-Allow-Methods", strings.Join(options.AllowedMethods, ", "))
					ctx.Write.Header().Set("Access-Control-Allow-Headers", strings.Join(options.AllowedHeaders, ", "))
					ctx.Write.WriteHeader(http.StatusNoContent)
				} else {
					ctx.Write.WriteHeader(http.StatusForbidden)
				}
				return
			}

			ctx.Write.Header().Set("Access-Control-Allow-Methods", strings.Join(options.AllowedMethods, ", "))
			ctx.Write.Header().Set("Access-Control-Allow-Headers", strings.Join(options.AllowedHeaders, ", "))
			if options.AllowCredentials {
				ctx.Write.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			next(ctx)
		}
	}
}

const (
	KB = 1024
	MB = 1024 * KB
)

func BodyLimit(max int64) MiddlewareFunc {
	return func(next HandleFunc) HandleFunc {
		return func(ctx *Context) {
			ctx.Request.Body = http.MaxBytesReader(
				ctx.Write,
				ctx.Request.Body,
				max,
			)
			next(ctx)
		}
	}
}
