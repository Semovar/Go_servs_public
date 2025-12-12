package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Server   ServerConfig
	Kafka    KafkaConfig
	MinIO    MinIOConfig
	Redis    RedisConfig
	Database DatabaseConfig
	Storage  StorageConfig
	Logging  LoggingConfig
}

type ServerConfig struct {
	Address string
}

type KafkaConfig struct {
	Brokers     []string
	TopicPrefix string
}

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	Secure    bool
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type StorageConfig struct {
	TempDir string
}

type LoggingConfig struct {
	Level  string
	Format string
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Address: getEnv("PARSER_SERVER_ADDRESS", ":8082"),
		},
		Kafka: KafkaConfig{
			Brokers:     getEnvSlice("PARSER_KAFKA_BROKERS", []string{"kafka:9092"}),
			TopicPrefix: getEnv("PARSER_KAFKA_TOPIC_PREFIX", "budget-saas"),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnv("PARSER_MINIO_ENDPOINT", "minio:9000"),
			AccessKey: getEnv("PARSER_MINIO_ACCESS_KEY", "minioadmin"),
			SecretKey: getEnv("PARSER_MINIO_SECRET_KEY", "minioadmin"),
			Bucket:    getEnv("PARSER_MINIO_BUCKET", "parser-files"),
			Secure:    getEnvBool("PARSER_MINIO_SECURE", false),
		},
		Redis: RedisConfig{
			Address:  getEnv("PARSER_REDIS_ADDRESS", "redis:6379"),
			Password: getEnv("PARSER_REDIS_PASSWORD", ""),
			DB:       getEnvInt("PARSER_REDIS_DB", 0),
		},
		Database: DatabaseConfig{
			Host:     getEnv("PARSER_DB_HOST", "pgdoorman"),
			Port:     getEnvInt("PARSER_DB_PORT", 6432),
			User:     getEnv("PARSER_DB_USER", "parser_user"),
			Password: getEnv("PARSER_DB_PASSWORD", "parser_password"),
			DBName:   getEnv("PARSER_DB_NAME", "budget_saas"),
			SSLMode:  getEnv("PARSER_DB_SSLMODE", "disable"),
		},
		Storage: StorageConfig{
			TempDir: getEnv("PARSER_TEMP_DIR", "/tmp/parser"),
		},
		Logging: LoggingConfig{
			Level:  getEnv("PARSER_LOGGING_LEVEL", "info"),
			Format: getEnv("PARSER_LOGGING_FORMAT", "json"),
		},
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		parsed, err := strconv.Atoi(value)
		if err == nil {
			return parsed
		}
	}
	return defaultValue
}

