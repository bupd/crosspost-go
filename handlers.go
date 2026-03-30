package main

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"

	"github.com/bupd/crosspost/platform"
)

type App struct {
	platforms []platform.Platform
}

func (a *App) handleGetPlatforms(w http.ResponseWriter, r *http.Request) {
	type platformInfo struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}

	var platforms []platformInfo
	for _, p := range a.platforms {
		platforms = append(platforms, platformInfo{
			Name:    p.Name(),
			Enabled: p.Enabled(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(platforms)
}

func (a *App) handlePost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	if text == "" {
		http.Error(w, "text is required", http.StatusBadRequest)
		return
	}

	selectedPlatforms := r.Form["platforms"]
	if len(selectedPlatforms) == 0 {
		http.Error(w, "select at least one platform", http.StatusBadRequest)
		return
	}

	// Read image if present
	var imageData []byte
	var imageName, imageMIME string
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		imageData, _ = io.ReadAll(file)
		imageName = header.Filename
		imageMIME = header.Header.Get("Content-Type")
	}

	req := platform.PostRequest{
		Text:      text,
		ImageData: imageData,
		ImageName: imageName,
		ImageMIME: imageMIME,
	}

	// Find selected platforms
	selected := make(map[string]bool)
	for _, name := range selectedPlatforms {
		selected[name] = true
	}

	var targets []platform.Platform
	for _, p := range a.platforms {
		if selected[p.Name()] && p.Enabled() {
			targets = append(targets, p)
		}
	}

	if len(targets) == 0 {
		http.Error(w, "no valid platforms selected", http.StatusBadRequest)
		return
	}

	// Fan out to all platforms concurrently
	results := make([]platform.PostResult, len(targets))
	var wg sync.WaitGroup
	for i, p := range targets {
		wg.Add(1)
		go func(idx int, plat platform.Platform) {
			defer wg.Done()
			results[idx] = plat.Post(r.Context(), req)
		}(i, p)
	}
	wg.Wait()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
