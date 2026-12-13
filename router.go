package httpserver

import "net/http"

type Router struct {
	mux *http.ServeMux
}

func NewRouter() *Router {
	router := Router{
		mux: http.NewServeMux(),
	}
	return &router
}

func (e *Engine) addRoute(method string, path string, handler HandleFunc) {

	for i := len(e.middleware) - 1; i >= 0; i-- {
		handler = e.middleware[i](handler)
	}

	e.router.mux.HandleFunc(method+" "+path, func(w http.ResponseWriter, r *http.Request) {
		ctx := newContext(w, r)
		handler(ctx)
	})
}

func (e *Engine) ServeHTTP(
	w http.ResponseWriter,
	req *http.Request,
) {
	e.router.mux.ServeHTTP(w, req)
}

func (e *Engine) Get(path string, handler HandleFunc) {
	e.addRoute(http.MethodGet, path, handler)
}

func (e *Engine) Post(path string, handler HandleFunc) {
	e.addRoute(http.MethodPost, path, handler)
}

func (e *Engine) Put(path string, handler HandleFunc) {
	e.addRoute(http.MethodPut, path, handler)
}

func (e *Engine) Delete(path string, handler HandleFunc) {
	e.addRoute(http.MethodDelete, path, handler)
}

func (e *Engine) Options(path string, handler HandleFunc) {
	e.addRoute(http.MethodOptions, path, handler)
}
