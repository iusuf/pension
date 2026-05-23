package config

import "os"

type Config struct {
	DatabaseURL       string
	AuthServiceURL    string
	FrontendURL       string
	Port              string
	EncryptionKey     string
	TemporalHostPort  string
	TemporalNamespace string
}

var AppConfig Config

func LoadConfig() {
	AppConfig = Config{
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5436/pensiondb?sslmode=disable"),
		AuthServiceURL:    getEnv("AUTH_SERVICE_URL", "http://localhost:8080"),
		FrontendURL:       getEnv("FRONTEND_URL", "http://localhost:3001"),
		Port:              getEnv("PORT", "8081"),
		EncryptionKey:     getEnv("ENCRYPTION_KEY", ""),
		TemporalHostPort:  getEnv("TEMPORAL_HOST_PORT", "localhost:7233"),
		TemporalNamespace: getEnv("TEMPORAL_NAMESPACE", "default"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
