package httpserver

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func (e *Engine) Run(addr string) {

	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGTERM, syscall.SIGINT)
	server := http.Server{
		Addr:    addr,
		Handler: e.router.mux,
	}
	go func() {
		defer close(done)
		server.ListenAndServe()
	}()
	<-done
	server.Shutdown(context.Background())
}

func New() *Engine {
	return &Engine{
		router: NewRouter(),
	}
}
