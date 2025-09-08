package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type Config struct {
	Port         string `env:"PORT" envDefault:"8080"`
	DatabaseURL  string `env:"DATABASE_URL" envDefault:"postgres://user:password@localhost:5432/scrapuncle?sslmode=disable"`
	JWTSecret    string `env:"JWT_SECRET" envDefault:"your-secret-key"`
	RedisURL     string `env:"REDIS_URL" envDefault:"redis://localhost:6379"`
	NATSURL      string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	Environment  string `env:"ENVIRONMENT" envDefault:"development"`
	Database     DatabaseConfig
	JWT          JWTConfig
	NATS         NATSConfig
	GRPC         GRPCConfig
	HTTP         HTTPConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret     string
	Expiration int // hours
}

type NATSConfig struct {
	URL       string
	ClusterID string
	ClientID  string
}

type GRPCConfig struct {
	AuthPort  string `env:"GRPC_AUTH_PORT" envDefault:"9080"`
	ChatPort  string `env:"GRPC_CHAT_PORT" envDefault:"9081"`
	GroupPort string `env:"GRPC_GROUP_PORT" envDefault:"9082"`
}

type HTTPConfig struct {
	AuthPort  string
	ChatPort  string
	GroupPort string
}

func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))
	jwtExp, _ := strconv.Atoi(getEnv("JWT_EXPIRATION", "24"))

	return &Config{
		Port:         getEnv("PORT", "8080"),
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/scrapuncle?sslmode=disable"),
		JWTSecret:    getEnv("JWT_SECRET", "your-secret-key"),
		RedisURL:     getEnv("REDIS_URL", "redis://localhost:6379"),
		NATSURL:      getEnv("NATS_URL", "nats://localhost:4222"),
		Environment:  getEnv("ENVIRONMENT", "development"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			DBName:   getEnv("DB_NAME", "scrapuncle"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "your-secret-key"),
			Expiration: jwtExp,
		},
		NATS: NATSConfig{
			URL:       getEnv("NATS_URL", "nats://localhost:4222"),
			ClusterID: getEnv("NATS_CLUSTER_ID", "scrapuncle-cluster"),
			ClientID:  getEnv("NATS_CLIENT_ID", "scrapuncle-client"),
		},
		GRPC: GRPCConfig{
			AuthPort:  getEnv("GRPC_AUTH_PORT", "50051"),
			ChatPort:  getEnv("GRPC_CHAT_PORT", "50052"),
			GroupPort: getEnv("GRPC_GROUP_PORT", "50053"),
		},
		HTTP: HTTPConfig{
			AuthPort:  getEnv("HTTP_AUTH_PORT", "8080"),
			ChatPort:  getEnv("HTTP_CHAT_PORT", "8081"),
			GroupPort: getEnv("HTTP_GROUP_PORT", "8082"),
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}