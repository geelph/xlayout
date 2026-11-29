package main

import (
	"embed"
	"log"

	"github.com/geelph/xsnow/internal/app"
)

// The frontend build output is embedded here. `go:embed` cannot reference paths outside
// the package directory, which is why the entrypoint stays at the module root instead of
// moving into `cmd/`. See https://pkg.go.dev/embed for more information.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := app.Run(assets); err != nil {
		log.Fatal(err)
	}
}
