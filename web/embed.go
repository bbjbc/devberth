// Package web holds the browser screen, embedded into the binary.
// It is plain HTML and JavaScript on purpose: no build step, easy to contribute to.
package web

import _ "embed"

//go:embed index.html
var Index []byte
