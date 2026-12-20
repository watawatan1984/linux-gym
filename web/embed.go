// Package web embeds the built single-page app (web/static/app, produced by
// `npm run build`). The directory is git-ignored; a fresh checkout embeds
// only a placeholder and the server shows a "UI not built" page.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:static
var static embed.FS

// App returns the built SPA file system, or nil when the UI was not built.
func App() fs.FS {
	sub, err := fs.Sub(static, "static/app")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}
