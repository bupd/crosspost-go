package main

import (
	"io/fs"
	"net/http"

	"github.com/bupd/crosspost/platform"
)

func NewServer(cfg Config, platforms []platform.Platform) *http.Server {
	app := &App{platforms: platforms}

	mux := http.NewServeMux()

	// Serve embedded static files
	staticFS, _ := fs.Sub(staticFiles, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve index.html at root
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data, _ := staticFiles.ReadFile("static/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	// API routes
	mux.HandleFunc("GET /api/platforms", app.handleGetPlatforms)
	mux.HandleFunc("POST /api/post", app.handlePost)

	return &http.Server{Addr: cfg.Port, Handler: mux}
}
