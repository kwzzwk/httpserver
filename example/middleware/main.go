package main

import (
	"log"

	"github.com/kwzzwk/httpserver"
)

func main() {

	app := httpserver.New()
	app.Use(httpserver.Cors(httpserver.CorsOptions{
		AllowedOrigins: []string{"http://localhost:3000"},
		AllowedMethods: []string{"GET", "POST"},
		AllowedHeaders: []string{"Content-Type"},
	}))
	app.Use(httpserver.Logger())
	app.Use(httpserver.Recover())
	app.Use(httpserver.BodyLimit(20 * httpserver.MB))

	// 127.0.0.1:8080 or :8080
	log.Fatal(app.Run("127.0.0.1:8080"))

}
