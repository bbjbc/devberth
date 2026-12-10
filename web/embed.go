// Package web holds the browser screen. The React app in this folder is built into
// dist/ (pnpm build) and embedded into the binary. A build without it still works:
// the server then shows a short page explaining how to build the screen.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// FS returns the built screen files.
func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

// Built reports whether dist/ holds a built screen.
func Built() bool {
	_, err := fs.Stat(FS(), "index.html")
	return err == nil
}
