package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	HTTPAddr string
	DatabaseURL string
	OwnerToken string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr: value("HTTP_ADDR", ":8080"),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		OwnerToken: strings.TrimSpace(os.Getenv("AGENT_OWNER_TOKEN")),
	}
	if cfg.DatabaseURL == "" { return Config{}, errors.New("DATABASE_URL is required") }
	if len(cfg.OwnerToken) < 32 { return Config{}, errors.New("AGENT_OWNER_TOKEN must be at least 32 characters") }
	return cfg, nil
}

func value(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" { return v }
	return fallback
}
