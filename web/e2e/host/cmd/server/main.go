// Command server is plaguin with only the portfolio app, for the site's end-to-end tests.
package main

import (
	"embed"

	_ "github.com/chaanto/e-profile/portfolio"
	"github.com/chaanto/plaguin/sdk/server"
)

//go:embed all:dist
var dist embed.FS

func main() { server.Main(dist) }
