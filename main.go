package main

import (
	"embed"
	"log"

	"github.com/bupd/crosspost/platform"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	cfg := LoadConfig()

	platforms := []platform.Platform{
		platform.NewBlueskyClient(cfg.BlueskyHandle, cfg.BlueskyPassword),
		platform.NewMastodonClient(cfg.MastodonServer, cfg.MastodonAccessToken),
		platform.NewTwitterClient(cfg.TwitterAPIKey, cfg.TwitterAPISecret, cfg.TwitterAccessToken, cfg.TwitterAccessSecret),
		platform.NewLinkedInClient(cfg.LinkedInAccessToken),
	}

	srv := NewServer(cfg, platforms)
	log.Printf("Crosspost server starting on %s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
