package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpserver "github.com/kwzzwk/httpserver"
)

type UserTest struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func TestGetAndPost(t *testing.T) {

	var user UserTest

	app := httpserver.New()

	app.Use(httpserver.Logger())
	app.Use(httpserver.Recover())

	app.Post("/post", func(ctx *httpserver.Context) {
		if err := ctx.BindJSON(&user); err != nil {
			ctx.String(http.StatusBadRequest, "invalid json")
			return
		}
		ctx.String(http.StatusCreated, "Hello "+user.Name)
	})

	req := httptest.NewRequest(http.MethodPost, "/post", strings.NewReader(`{"name":"Test user", "age":50}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Errorf("expected status 201 got %d", res.Code)
	}

	app.Get("/users", func(ctx *httpserver.Context) {
		ctx.WriteJSON(http.StatusOK, user)
	})

	req = httptest.NewRequest(http.MethodGet, "/users", nil)
	res = httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Errorf("expected status 200 got %d", res.Code)
	}

	t.Logf("response: %s", res.Body.String())

}
