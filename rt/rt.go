// Package rt holds the C runtime that every compiled Cool program links.
package rt

import _ "embed"

//go:embed c/runtime.c
var Source string
