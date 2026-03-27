package config

import (
	"os"
	"strconv"
	"strings"
)

const (
	defaultHTTPPort  = "8002"
	defaultRedisAddr = "localhost:6379"
	defaultRedisDB   = 0
	defaultProtocol  = 2
)

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	Protocol int
}

func HTTPListenAddr() string {
	port := envString("APP_PORT", defaultHTTPPort)
	if strings.HasPrefix(port, ":") {
		return port
	}
	return ":" + port
}

func SQLiteDSN(defaultDSN string) string {
	return envString("SQLITE_DSN", defaultDSN)
}

func Redis() RedisConfig {
	return RedisConfig{
		Addr:     envString("REDIS_ADDR", defaultRedisAddr),
		Password: strings.TrimSpace(os.Getenv("REDIS_PASSWORD")),
		DB:       envInt("REDIS_DB", defaultRedisDB),
		Protocol: envInt("REDIS_PROTOCOL", defaultProtocol),
	}
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
