package main

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
)

//go:embed web/static
var staticFiles embed.FS

// The distroless image has no MIME database: register every file type that the site serves.
func init() {
	for ext, typ := range map[string]string{
		".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
		".svg": "image/svg+xml", ".webp": "image/webp", ".html": "text/html; charset=utf-8",
	} {
		mime.AddExtensionType(ext, typ)
	}
}

func staticHandler() http.Handler {
	sub, err := fs.Sub(staticFiles, "web/static")
	if err != nil {
		panic(err)
	}
	files := http.StripPrefix("/static/", http.FileServer(http.FS(sub)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
}
