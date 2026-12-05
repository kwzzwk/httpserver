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
    "log"
    "net/http"

    "github.com/kwzzwk/httpserver"
)

func main() {
    app := httpserver.New()

    app.Get("/", func(ctx *httpserver.Context) {
        ctx.String(http.StatusOK, "Hello, world!")
    })

    log.Fatal(app.Run(":8080"))
}
```
See the [examples](https://github.com/kwzzwk/httpserver/tree/main/example) for more.

## License

[MIT](./LICENSE)