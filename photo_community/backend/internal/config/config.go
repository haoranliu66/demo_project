package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv    string
	HTTPAddr  string
	MySQL     MySQLConfig
	Redis     RedisConfig
	Kafka     KafkaConfig
	JWTSecret string
}

type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type KafkaConfig struct {
	Brokers []string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	mysqlPort, err := envInt("MYSQL_PORT", 3306)
	if err != nil {
		return nil, err
	}
	redisDB, err := envInt("REDIS_DB", 0)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		AppEnv:   env("APP_ENV", "dev"),
		HTTPAddr: env("HTTP_ADDR", ":8080"),
		MySQL: MySQLConfig{
			Host:     env("MYSQL_HOST", "localhost:3307"),
			Port:     mysqlPort,
			User:     env("MYSQL_USER", "photo"),
			Password: os.Getenv("MYSQL_PASSWORD"),
			Database: env("MYSQL_DATABASE", "photo_community"),
		},
		Redis: RedisConfig{
			Addr:     env("REDIS_ADDR", "localhost:6379"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       redisDB,
		},
		Kafka: KafkaConfig{
			Brokers: splitCSV(env("KAFKA_BROKERS", "localhost:9092")),
		},
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

	return cfg, nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return parsed, nil
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if broker := strings.TrimSpace(part); broker != "" {
			result = append(result, broker)
		}
	}
	return result
}
