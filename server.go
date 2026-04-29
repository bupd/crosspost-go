package main

import (
	"io/fs"
	"log"
	"net/http"

	"github.com/bupd/crosspost/platform"
)

func NewServer(cfg Config, platforms []platform.Platform) *http.Server {
	app := &App{platforms: platforms}

	mux := http.NewServeMux()

	// Serve embedded static files
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatalf("failed to create sub filesystem: %v", err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve index.html at root
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	// API routes
	mux.HandleFunc("GET /api/platforms", app.handleGetPlatforms)
	mux.HandleFunc("POST /api/post", app.handlePost)

	return &http.Server{Addr: cfg.Port, Handler: mux}
}
