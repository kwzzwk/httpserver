package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kwzzwk/httpserver"
)

func TestCors(t *testing.T) {
	app := httpserver.New()
	app.Use(httpserver.Cors(httpserver.CorsOptions{
		AllowedOrigins: []string{"http://localhost:3000", "http://localhost:3002"},
		AllowedMethods: []string{"GET", "POST"},
		AllowedHeaders: []string{"Content-Type"},
	}))

	app.Options("/test", func(ctx *httpserver.Context) {})

	app.Get("/test", func(ctx *httpserver.Context) {
		ctx.String(httpserver.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	res := httptest.NewRecorder()
	app.ServeHTTP(res, req)

	if got := res.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("allow-origin = %q, want %q origin", got, "http://localhost:3000")
	}
}

func TestPreflight(t *testing.T) {
	app := httpserver.New()
	app.Use(httpserver.Cors(httpserver.CorsOptions{
		AllowedOrigins: []string{"http://localhost:3002"},
		AllowedMethods: []string{"GET", "POST"},
		AllowedHeaders: []string{"Content-Type"},
	}))

	app.Options("/test", func(ctx *httpserver.Context) {})

	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "http://localhost:3002")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "Content-Type")
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent ||
		res.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3002" ||
		res.Header().Get("Access-Control-Allow-Methods") != "GET, POST" ||
		res.Header().Get("Access-Control-Allow-Headers") != "Content-Type" {
		t.Errorf("preflight failed status=%d headers=%v", res.Code, res.Header())
	}
}

func TestCorsRejectsUnknownOrigin(t *testing.T) {
	app := httpserver.New()

	app.Use(httpserver.Cors(httpserver.CorsOptions{
		AllowedOrigins: []string{"http://localhost:3000"},
	}))

	app.Get("/test", func(ctx *httpserver.Context) {
		ctx.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://random.origin")
	res := httptest.NewRecorder()
	app.ServeHTTP(res, req)

	if got := res.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("unknown origin should not be allowed got %q", got)
	}
}
