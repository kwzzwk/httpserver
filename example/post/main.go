package main

import (
	"log"
	"net/http"

	"github.com/kwzzwk/httpserver"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	app := httpserver.New()

	var user User

	app.Post("/post/user", func(ctx *httpserver.Context) {
		if err := ctx.BindJSON(&user); err != nil {
			ctx.String(http.StatusBadRequest, "Invalid json")
			return
		}
		ctx.String(http.StatusCreated, "Hello "+user.Name)
	})

	// 127.0.0.1:8080 or :8080
	log.Fatal(app.Run("127.0.0.1:8080"))
}
