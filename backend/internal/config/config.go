package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port    int
	Env     string
	DBHost  string
	DBPort  int
	DBUser  string
	DBPass  string
	DBName  string
	RedisURL string
}

func Load() *Config {
	return &Config{
		Port:     getEnvInt("PORT", 8080),
		Env:      getEnv("ENV", "development"),
		DBHost:   getEnv("DB_HOST", "localhost"),
		DBPort:   getEnvInt("DB_PORT", 5432),
		DBUser:   getEnv("DB_USER", "postgres"),
		DBPass:   getEnv("DB_PASS", "postgres"),
		DBName:   getEnv("DB_NAME", "visual_novel"),
		RedisURL: getEnv("REDIS_URL", "localhost:6379"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return fallback
}
