package httpserver

import (
	"net/http"
)

func (e *Engine) Run(addr string) error {
	return http.ListenAndServe(addr, e.router.mux)
}

func New() *Engine {
	return &Engine{
		router: NewRouter(),
	}
}
