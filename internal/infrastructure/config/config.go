package config

import (
	"os"
	"strings"
	"time"
)

// LoadConfig reads environment variables (or uses defaults) and returns a Config
func LoadConfig() *Config {
	var cfg Config
	
	cfg.AppPort = getEnv("APP_PORT")
	cfg.AppEnv = getEnv("APP_ENV")
	cfg.MongoURI = getEnv("MONGO_URI")
	cfg.DBName = getEnv("DB_NAME")
	cfg.JWTSecret = getEnv("JWT_SECRET")
	cfg.JWTExpireTime = getEnvDuration("JWT_EXPIRE")

	// CORS
	cfg.AllowOrigins = getEnv("ALLOW_ORIGINS")

	return &cfg
}

// getEnv returns environment variable or fallback if not set
func getEnv(key string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		panic("missing required env: " + key)
	}
	return val
}

// getEnvDuration reads an environment variable as duration or fallback if invalid
func getEnvDuration(key string) time.Duration {
	val := getEnv(key)

	d, err := time.ParseDuration(val)
	if err != nil {
		panic("invalid duration for " + key + ": " + val)
	}

	return d
}
