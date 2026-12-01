package glinetlens

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var rawDist embed.FS

// WebDistFS returns the embedded frontend build assets.
func WebDistFS() (fs.FS, error) {
	return fs.Sub(rawDist, "web/dist")
}
