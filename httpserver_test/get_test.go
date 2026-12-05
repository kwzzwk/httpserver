package httpserver_test

import (
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/kwzzwk/httpserver"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func TestGet(t *testing.T) {

	users := []User{
		{ID: 1, Name: "Bob"},
		{ID: 2, Name: "Charlie"},
		{ID: 3, Name: "Jenny"},
	}

	app := httpserver.New()
	app.Use(httpserver.Logger())
	app.Use(httpserver.Recover())

	app.Get("/get/users/{id}", func(ctx *httpserver.Context) {
		id, err := strconv.Atoi(ctx.Request.PathValue("id"))
		if err != nil {
			ctx.String(httpserver.StatusBadRequest, "User id must be a number")
			return
		}

		for _, user := range users {
			if user.ID == id {
				if err := ctx.WriteJSON(http.StatusOK, user); err != nil {
					log.Printf("Writing user response: %v", err)
				}
				return
			}
		}
		ctx.String(http.StatusNotFound, "User not found")
	})

	req := httptest.NewRequest(http.MethodGet, "/get/users/1", nil)
	res := httptest.NewRecorder()

	app.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Errorf("Expected status 200 got %d", res.Code)
	}

	if got, want := strings.TrimSpace(res.Body.String()), `{"id":1,"name":"Bob"}`; got != want {
		t.Errorf("GET body = %q, want %q", got, want)
	}
}
