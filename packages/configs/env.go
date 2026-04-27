package configs

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type GeminiConfig struct {
	APIKEY    string
	Model     string
	FastModel string
	LiveModel string
}

type EnvironmentVariables struct {
	Port           string
	DatabasePath   string
	AllowedOrigins []string
	Gemini         *GeminiConfig
}

func loadEnv() {
	rootPath := GetRootPath()
	err := godotenv.Load(rootPath + `/.env`)

	if err != nil {
		log.Printf("Error loading .env file, falling back to system environment variables: %v", err)
	}
}

func LoadEnvironment() *EnvironmentVariables {
	loadEnv()
	return &EnvironmentVariables{
		Port:           getEnv("PORT", ":5000"),
		AllowedOrigins: strings.Split(getEnvOrError("ALLOWED_ORIGINS"), ","),
		Gemini: &GeminiConfig{
			APIKEY:    getEnvOrError("GEMINI_API_KEY"),
			Model:     getEnvOrError("GEMINI_MODEL"),
			FastModel: getEnvOrError("GEMINI_FAST_MODEL"),
		},
	}
}

func getEnvOrError(key string) string {
	value, exists := os.LookupEnv(key)
	if exists {
		return value
	}
	panic("Environment variable " + key + " not set")
}

func getEnv(key string, fallback string) string {
	value, exists := os.LookupEnv(key)
	if exists {
		return value
	}
	return fallback
}

func getEnvIntOrError(key string) int {
	value, exists := os.LookupEnv(key)
	if exists {
		valueInt, err := strconv.Atoi(value)
		if err != nil {
			log.Panicf("Environment variable \"%v\" not set properly", key)
		}
		return valueInt
	}
	errMsg := fmt.Sprintf("Environment variable \"%v\" not set", key)
	panic(errMsg)
}

func getEnvAsInt(key string, fallback int) int {
	value, exist := os.LookupEnv(key)
	if exist {
		valueInt, err := strconv.Atoi(value)
		if err != nil {
			log.Panicf("Environment variable \"%v\" not set properly", key)
		}
		return valueInt
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	value, exist := os.LookupEnv(key)
	if exist {
		valueBool, err := strconv.ParseBool(value)
		if err != nil {
			log.Panicf("Environment variable \"%v\" not set properly", key)
		}
		return valueBool
	}
	return fallback
}
