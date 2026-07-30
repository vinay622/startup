package config

import (
	"os"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	SMTPHost        string
	SMTPPort        string
	SMTPUser        string
	SMTPPass        string
	GoogleClientID  string
	AppleClientID   string
	FrontendURL     string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/giveandget?sslmode=disable"),
		JWTSecret:      getEnv("JWT_SECRET", "giveandget-secret-key-change-in-production"),
		SMTPHost:       getEnv("SMTP_HOST", "smtp.mailtrap.io"),
		SMTPPort:       getEnv("SMTP_PORT", "587"),
		SMTPUser:       getEnv("SMTP_USER", ""),
		SMTPPass:       getEnv("SMTP_PASS", ""),
		GoogleClientID: getEnv("GOOGLE_CLIENT_ID", ""),
		AppleClientID:  getEnv("APPLE_CLIENT_ID", ""),
		FrontendURL:    getEnv("FRONTEND_URL", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
