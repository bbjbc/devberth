// Package recipes holds the built-in app detection recipes.
// Each YAML file describes how to recognize one kind of dev server and how to run it.
// Files are applied in name order, so the numeric prefix sets priority.
package recipes

import "embed"

//go:embed *.yaml
var FS embed.FS
