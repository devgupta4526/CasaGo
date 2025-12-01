package config

import (
	"fmt"
	"os"
	"strconv"

	dotenv "github.com/joho/godotenv"
)

func Load() {
	if err := dotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using system environment variables")
	}
}

func GetString(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func GetInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		intValue, convErr := strconv.Atoi(value)
		if convErr != nil {
			fmt.Printf("Error converting %s to int: %v\n", key, convErr)
			return fallback
		}
		return intValue
	}
	return fallback
}

func GetBool(key string, fallback bool) bool {
	if value, ok := os.LookupEnv(key); ok {
		boolValue, convErr := strconv.ParseBool(value)
		if convErr != nil {
			fmt.Printf("Error converting %s to bool: %v\n", key, convErr)
			return fallback
		}
		return boolValue
	}
	return fallback
}
