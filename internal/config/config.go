package config

import (
	"os"
	"strconv"
)


type Config struct {
	LinkedInUser string
	LinkedInPass string
	Headless     bool
	DBPath       string
	RateLimit    int 
}

func LoadConfig() *Config {
	return &Config{
		LinkedInUser: getEnv("LI_USER", ""),
		LinkedInPass: getEnv("LI_PASS", ""),
		Headless:     getEnvAsBool("HEADLESS", false), 
		DBPath:       getEnv("DB_PATH", "bot_state.db"),
		RateLimit:    getEnvAsInt("RATE_LIMIT", 50),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseBool(valStr); err == nil {
		return val
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return fallback
}