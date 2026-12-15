package httpserver

import "net/http"

type Router struct {
	mux *http.ServeMux
}

type Engine struct {
	router     *Router
	middleware []middlewareFunc
}

type Context struct {
	Write   http.ResponseWriter
	Request *http.Request
}

type HandleFunc func(*Context)

type middlewareFunc func(HandleFunc) HandleFunc

type CorsOptions struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
}

type ErrorResponse struct {
	Error string `json:"error"`
}
