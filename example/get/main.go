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

	users := []User{
		{ID: 1, Name: "Bob"},
		{ID: 2, Name: "Charlie"},
		{ID: 3, Name: "Jenny"},
	}

	app := httpserver.New()
	// app.Use(httpserver.Logger())
	// app.Use(httpserver.Recover())

	app.Get("/get/users", func(ctx *httpserver.Context) {
		if err := ctx.WriteJSON(http.StatusOK, users); err != nil {
			log.Printf("Users: %v", err)
		}
	})

	// 127.0.0.1:8080 or :8080
	log.Fatal(app.Run("127.0.0.1:8080"))

}
