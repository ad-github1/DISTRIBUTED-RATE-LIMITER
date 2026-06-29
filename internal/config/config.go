package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr       string
	Backend    string
	RedisAddr  string
	Window     time.Duration
	UserLimit  int64
	RouteLimit int64
}

func Load() Config {
	return Config{
		Addr:       envString("ADDR", ":8080"),
		Backend:    envString("BACKEND", "local"),
		RedisAddr:  envString("REDIS_ADDR", "127.0.0.1:6379"),
		Window:     time.Duration(envInt("WINDOW_MS", 1000)) * time.Millisecond,
		UserLimit:  int64(envInt("USER_LIMIT", 50)),
		RouteLimit: int64(envInt("ROUTE_LIMIT", 200)),
	}
}

func envString(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
