package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server
	Storage
}

type Server struct {
	Port int `env:"PORT"`
}

type Storage struct {
	ConnStr string `env:"CONN_STR"`
}

func Read() (*Config, error) {
	godotenv.Load()

	config := new(Config)

	portStr := getEnv("PORT", "8080")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("failed to atoi port str: %w", err)
	}
	config.Server.Port = port

	config.Storage.ConnStr = getEnv("CONN_STR", "")
	if config.Storage.ConnStr == "" {
		return nil, errors.New("CONN_STR is required")
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
