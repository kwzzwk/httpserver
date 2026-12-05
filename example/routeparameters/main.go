package main

import (
	"log"
	"strconv"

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

	app.Get("/get/users/{id}", func(ctx *httpserver.Context) {
		id, err := strconv.Atoi(ctx.Request.PathValue("id"))
		if err != nil {
			ctx.String(httpserver.StatusBadRequest, "user id must be a number")
			return
		}

		for _, user := range users {
			if user.ID == id {
				if err := ctx.WriteJSON(httpserver.StatusOK, user); err != nil {
					log.Printf("writing user response: %v", err)
				}
				return
			}
		}

		ctx.String(httpserver.StatusNotFound, "user not found")
	})

	// 127.0.0.1:8080 or :8080
	log.Fatal(app.Run("127.0.0.1:8080"))

}
