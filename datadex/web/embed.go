// Package web embarque les templates et le CSS dans le programme.
package web

import "embed"

//go:embed templates static
var Files embed.FS
