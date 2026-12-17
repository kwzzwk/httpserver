# An experimental, minimal http framework for Go


## Requirements

Go Version 1.27.1 or later (see [go.mod](./go.mod)).

## Installation

Install [Go](https://go.dev/), then run this in your Go module:

```sh
go get github.com/kwzzwk/httpserver
```

## Usage

```go
package main

import (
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
    
    app.Get("/", func(ctx *httpserver.Context) {
        ctx.String(httpserver.StatusOK, "Hello, world!")
    })

    app.Run(":8080")
}
```
See the [examples](https://github.com/kwzzwk/httpserver/tree/main/examples) for more.

## License

[MIT](./LICENSE)