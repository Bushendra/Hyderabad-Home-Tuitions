package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
}

func LoadConfig() *Config {

	err := godotenv.Load()

	if err != nil {
		panic("Error loading .env file")
	}

	return &Config{
	Port:        getEnv("PORT", "8080"),
	DatabaseURL: getEnv("DATABASE_URL", ""),
}
}

func getEnv(key string, defaultValue string) string {

	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}