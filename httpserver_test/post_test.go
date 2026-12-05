package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpserver "github.com/kwzzwk/httpserver"
)

type PostUser struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func TestPost(t *testing.T) {

	var user PostUser

	app := httpserver.New()

	app.Use(httpserver.Logger())
	app.Use(httpserver.Recover())

	app.Post("/post", func(ctx *httpserver.Context) {
		if err := ctx.BindJSON(&user); err != nil {
			ctx.String(httpserver.StatusBadRequest, "invalid json")
			return
		}
		ctx.String(httpserver.StatusCreated, "Hello "+user.Name)
	})

	req := httptest.NewRequest(http.MethodPost, "/post", strings.NewReader(`{"name":"Test user", "age":50}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != httpserver.StatusCreated {
		t.Errorf("expected status 201 got %d", res.Code)
	}
}
