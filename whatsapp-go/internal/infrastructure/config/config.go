package config

import "os"

type Config struct {
	ApiURL string
}

func Load() *Config {
	return &Config{
		ApiURL: getEnv("API_URL"),
	}
}

func getEnv(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return ""
}
