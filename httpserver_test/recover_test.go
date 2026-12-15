package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httpserver "github.com/kwzzwk/httpserver"
)

func TestRecover(t *testing.T) {

	app := httpserver.New()

	app.Use(httpserver.Recover())

	app.Get("/panic", func(ctx *httpserver.Context) {
		panic("test panic")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	res := httptest.NewRecorder()
	app.ServeHTTP(res, req)

	if res.Code != httpserver.StatusInternalServerError {
		t.Errorf("Status = %d, want %d", res.Code, httpserver.StatusInternalServerError)
	}

	if got, want := res.Body.String(), "{\"error\":\"Internal Server Error\"}\n"; got != want {
		t.Errorf("Body = %q, want %q", got, want)
	}

}
