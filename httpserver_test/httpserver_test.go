package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httpserver "github.com/kwzzwk/httpserver"
)

func TestGet(t *testing.T) {
	app := httpserver.New()

	app.Use(httpserver.Logger())

	app.Use(httpserver.Recover())

	app.Get("/", func(ctx *httpserver.Context) {
		ctx.String(http.StatusOK, "get working")
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Errorf("expected status 200 got %d", res.Code)
	}

	if res.Body.String() != "get is working" {
		t.Errorf("unexpected body: %s", res.Body.String())
	}
}
