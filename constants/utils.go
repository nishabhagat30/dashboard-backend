package constants

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	_ "github.com/joho/godotenv/autoload"
)

func GetEnv(key, fallback string) string {
	if (os.Getenv("DEPLOYMENT_ENV") == "dev") || (os.Getenv("DEPLOYMENT_ENV") == "") {
		err := godotenv.Load(".env")
		if err != nil {
			log.Printf("Error loading .env file")
		}
		if (os.Getenv(key) == "") && (fallback == "") {
			log.Printf("Warning: %s is not set", key)
			return fallback
		}
		if os.Getenv(key) == "" {
			return fallback
		}
		return os.Getenv(key)
	}
	if (os.Getenv(key) == "") && (fallback == "") {
		log.Fatalf("Error: %s is not set", key)
	}
	if os.Getenv(key) == "" {
		return fallback
	}
	return os.Getenv(key)
}

func GetEnvInt(key string, fallback int) int {
	envVar := GetEnv(key, "FALLBACK")
	if envVar == "FALLBACK" {
		return fallback
	}
	intVal, err := strconv.Atoi(envVar)
	if err != nil {
		log.Printf("Error converting %s to int, defaulting to %d", key, fallback)
		return fallback
	}
	return intVal
}

func ArrayContains(array []string, str string) bool {
	for _, a := range array {
		if a == str {
			return true
		}
	}
	return false
}
