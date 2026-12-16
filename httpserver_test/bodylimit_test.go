package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpserver "github.com/kwzzwk/httpserver"
)

func TestBodylimitSuccess(t *testing.T) {

	app := httpserver.New()

	app.Use(httpserver.BodyLimit(10 * httpserver.MB))

	app.Post("/users", func(ctx *httpserver.Context) {
		var body map[string]any

		if err := ctx.BindJSON(&body); err != nil {
			return
		}
		ctx.WriteJSON(httpserver.StatusOK, body)
	})

	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"test guy"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", res.Code)
	}
}

func TestBodylimitFail(t *testing.T) {

	app := httpserver.New()

	app.Use(httpserver.BodyLimit(10))

	app.Post("/users", func(ctx *httpserver.Context) {
		var body map[string]any

		if err := ctx.BindJSON(&body); err != nil {
			return
		}
		ctx.WriteJSON(httpserver.StatusOK, body)
	})

	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"test guy"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 got %d", res.Code)
	}
}
