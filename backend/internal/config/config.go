package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL     string
	Port            string
	AllowOrigin     string
	ArtificialDelay time.Duration
}

func Load() Config {
	return Config{
		DatabaseURL:     getenv("DATABASE_URL", "postgres://localhost:5432/taskapp?sslmode=disable"),
		Port:            getenv("PORT", "8080"),
		AllowOrigin:     getenv("CORS_ORIGIN", "*"),
		ArtificialDelay: time.Duration(getenvInt("API_DELAY_MS", 0)) * time.Millisecond,
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
