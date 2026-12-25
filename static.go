package passport

import "embed"

// StaticFS embeds the dual frontend build outputs (web/dist/experience and web/dist/console).
// The all: prefix ensures files starting with underscores or dots are included; web/dist/.gitkeep must stay committed so go build / go test pass without building the frontend.
//
//go:embed all:web/dist
var StaticFS embed.FS
