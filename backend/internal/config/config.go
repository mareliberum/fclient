package config

import (
	"os"
)

type Config struct {
	DatabaseDSN string
	JWTSecret   string
	ServerPort  string
}

func Load() *Config {
	cfg := &Config{
		DatabaseDSN: getEnv("DATABASE_DSN", "/data/transport_cards.db"),
		JWTSecret:   getEnv("JWT_SECRET", "super-secret-jwt-key-change-in-production"),
		ServerPort:  getEnv("SERVER_PORT", "8080"),
	}
	return cfg
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
