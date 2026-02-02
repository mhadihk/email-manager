package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL                 string
	GRPCPort                    int
	DefaultSMTPHost             string
	DefaultSMTPPort             int
	DefaultSMTPUsername         string
	DefaultSMTPEncryptionMethod string
	DefaultSMTPPassword         string
	DefaultSMTPFromEmail        string
	DefaultSMTPFromName         string
}

func Load() (*Config, error) {
	cfg := &Config{
		DatabaseURL:                 getEnv("DATABASE_URL", "postgres://email_user:email_password@localhost:5432/email_manager?sslmode=disable"),
		GRPCPort:                    getEnvAsInt("GRPC_PORT", 50051),
		DefaultSMTPHost:             getEnv("DEFAULT_SMTP_HOST", "localhost"),
		DefaultSMTPPort:             getEnvAsInt("DEFAULT_SMTP_PORT", 1025),
		DefaultSMTPUsername:         getEnv("DEFAULT_SMTP_USERNAME", ""),
		DefaultSMTPPassword:         getEnv("DEFAULT_SMTP_PASSWORD", ""),
		DefaultSMTPEncryptionMethod: getEnv("DEFAULT_SMTP_ENCRYPTION_METHOD", "none"),
		DefaultSMTPFromEmail:        getEnv("DEFAULT_SMTP_FROM_EMAIL", "noreply@example.com"),
		DefaultSMTPFromName:         getEnv("DEFAULT_SMTP_FROM_NAME", "Email Service"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
