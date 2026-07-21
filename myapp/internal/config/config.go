package config

import "os"

type Config struct {
	ListenAddr string
	LogLevel   string
	Database   string
}

func LoadFromEnv() Config {
	cfg := Config{
		ListenAddr: envOr("LISTEN_ADDR", ":8083"),
		LogLevel:   envOr("LOG_LEVEL", "INFO"),
		Database:   envOr("DATABASE_URL", "memory"),
	}
	return cfg
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
