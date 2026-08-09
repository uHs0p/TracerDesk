package config

import (
	"fmt"
	"os"
)

type Config struct {
	DBUser          string
	DBPassword      string
	DBHost          string
	DBPort          string
	DBName          string
	MLServiceURL    string
	RedisHost       string
	RedisPort       string
	EtherscanAPIKey string
}

func LoadConfig() (Config, error) {
	cfg := Config{
		DBUser:          os.Getenv("POSTGRES_USER"),
		DBPassword:      os.Getenv("POSTGRES_PASSWORD"),
		DBHost:          os.Getenv("POSTGRES_HOST"),
		DBPort:          os.Getenv("POSTGRES_PORT"),
		DBName:          os.Getenv("POSTGRES_DB"),
		MLServiceURL:    os.Getenv("ML_SERVICE_URL"),
		RedisHost:       os.Getenv("REDIS_HOST"),
		RedisPort:       os.Getenv("REDIS_PORT"),
		EtherscanAPIKey: os.Getenv("ETHERSCAN_API_KEY"),
	}

	if cfg.DBUser == "" || cfg.DBPassword == "" || cfg.DBHost == "" || cfg.DBPort == "" || cfg.DBName == "" {
		return cfg, fmt.Errorf("database environment variables are not fully configured")
	}
	if cfg.MLServiceURL == "" {
		return cfg, fmt.Errorf("ML_SERVICE_URL environment variable is not configured")
	}
	if cfg.RedisHost == "" || cfg.RedisPort == "" {
		return cfg, fmt.Errorf("REDIS_HOST and REDIS_PORT environment variables are not configured")
	}
	if cfg.EtherscanAPIKey == "" {
		return cfg, fmt.Errorf("ETHERSCAN_API_KEY environment variable is not configured")
	}

	return cfg, nil
}
