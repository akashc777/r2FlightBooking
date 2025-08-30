package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PostgresURL   string
	RedisURL      string
	OpensearchURL string
	JWTSecret     string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}

	return &Config{
		PostgresURL:   os.Getenv("POSTGRES_URL"),
		RedisURL:      os.Getenv("REDIS_URL"),
		OpensearchURL: os.Getenv("OPENSEARCH_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
	}, nil
}
