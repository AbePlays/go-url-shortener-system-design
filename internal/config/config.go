package config

import (
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	BaseUrl          string
	DatabaseUrl      string
	Port             string
	RedisUrl         string
	TrustedProxyHops int
}

func requireEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("%s environment variable not set", key)
	}

	return value
}

func optionalNonNegativeInt(key string) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return 0
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		log.Fatalf("%s must be a non-negative integer, got %q", key, value)
	}
	return n
}

func GetConfig() Config {
	baseUrl := requireEnv("BASE_URL")
	databaseUrl := requireEnv("DATABASE_URL")
	port := requireEnv("PORT")
	redisUrl := requireEnv("REDIS_URL")

	config := Config{
		BaseUrl:          baseUrl,
		DatabaseUrl:      databaseUrl,
		Port:             port,
		RedisUrl:         redisUrl,
		TrustedProxyHops: optionalNonNegativeInt("TRUSTED_PROXY_HOPS"),
	}

	return config
}
