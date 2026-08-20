package config

import "os"

type Config struct {
	DatabaseURL  string
	APIPort      string
	APIHost      string
	FrontendURL  string
	JWTSecret    string
	OpenAIAPIKey string
	OpenAIModel  string
	AppEnv       string
}

func Load() *Config {
	return &Config{
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://simubiz:simubiz_secret@localhost:5432/simubiz?sslmode=disable"),
		APIPort:      getEnv("API_PORT", "8080"),
		APIHost:      getEnv("API_HOST", "0.0.0.0"),
		FrontendURL:  getEnv("FRONTEND_URL", "http://localhost:5173"),
		JWTSecret:    getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		OpenAIAPIKey: getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:  getEnv("OPENAI_MODEL", "gpt-4o"),
		AppEnv:       getEnv("APP_ENV", "development"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
