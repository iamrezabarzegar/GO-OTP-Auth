package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	AppPort     string
	JWTSecret   string
	PostgresDSN string
	RedisAddr   string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{
		AppPort:     getEnv("APP_PORT", "8080"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
		PostgresDSN: getEnv("POSTGRES_DSN", ""),
		RedisAddr:   getEnv("REDIS_ADDR", ""),
	}
	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
