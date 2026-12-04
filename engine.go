package httpserver

import (
	"net/http"
)

type Engine struct {
	router     *Router
	middleware []middlewareFunc
}

func (e *Engine) Run(addr string) error {
	return http.ListenAndServe(addr, e.router.mux)
}

func New() *Engine {
	engine := Engine{
		router: NewRouter(),
	}
	return &engine
}
