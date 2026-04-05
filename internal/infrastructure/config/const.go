package config

import "time"

const (
	LOCAL = "local"
	DEV   = "development"
	PROD  = "production"
)

// Config holds all environment-based configuration for the app
type Config struct {
	AppEnv string

	// AppPort: port where the server will run
	AppPort string

	// AllowOrigins: list of allow origins
	AllowOrigins string

	// MongoURI: MongoDB connection string
	MongoURI string
	// DBName: Database name
	DBName string

	// JWTSecret: Secret key for JWT signing
	JWTSecret string
	// JWTExpireTime: Duration for JWT expiration
	JWTExpireTime time.Duration
}
