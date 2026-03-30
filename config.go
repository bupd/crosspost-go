package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	Port string `json:"port"`

	// Twitter/X
	TwitterAPIKey       string `json:"twitter_api_key"`
	TwitterAPISecret    string `json:"twitter_api_secret"`
	TwitterAccessToken  string `json:"twitter_access_token"`
	TwitterAccessSecret string `json:"twitter_access_secret"`

	// LinkedIn
	LinkedInAccessToken string `json:"linkedin_access_token"`

	// Mastodon
	MastodonServer      string `json:"mastodon_server"`
	MastodonAccessToken string `json:"mastodon_access_token"`

	// Bluesky
	BlueskyHandle   string `json:"bluesky_handle"`
	BlueskyPassword string `json:"bluesky_password"`
}

func LoadConfig() Config {
	cfg := Config{
		Port: ":8080",
	}

	// Try loading from config file
	configPath := os.Getenv("CROSSPOST_CONFIG")
	if configPath == "" {
		configPath = "crosspost.json"
	}
	if data, err := os.ReadFile(configPath); err == nil {
		json.Unmarshal(data, &cfg)
	}

	// Env vars override file config
	if v := os.Getenv("CROSSPOST_PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("CROSSPOST_TWITTER_API_KEY"); v != "" {
		cfg.TwitterAPIKey = v
	}
	if v := os.Getenv("CROSSPOST_TWITTER_API_SECRET"); v != "" {
		cfg.TwitterAPISecret = v
	}
	if v := os.Getenv("CROSSPOST_TWITTER_ACCESS_TOKEN"); v != "" {
		cfg.TwitterAccessToken = v
	}
	if v := os.Getenv("CROSSPOST_TWITTER_ACCESS_SECRET"); v != "" {
		cfg.TwitterAccessSecret = v
	}
	if v := os.Getenv("CROSSPOST_LINKEDIN_ACCESS_TOKEN"); v != "" {
		cfg.LinkedInAccessToken = v
	}
	if v := os.Getenv("CROSSPOST_MASTODON_SERVER"); v != "" {
		cfg.MastodonServer = v
	}
	if v := os.Getenv("CROSSPOST_MASTODON_ACCESS_TOKEN"); v != "" {
		cfg.MastodonAccessToken = v
	}
	if v := os.Getenv("CROSSPOST_BLUESKY_HANDLE"); v != "" {
		cfg.BlueskyHandle = v
	}
	if v := os.Getenv("CROSSPOST_BLUESKY_PASSWORD"); v != "" {
		cfg.BlueskyPassword = v
	}

	return cfg
}
