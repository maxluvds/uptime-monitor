package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	HTTPPort         string
	WorkerCount      int
}

func Load() *Config {
	err := godotenv.Load("C:\\Users\\1\\projects\\New Uptime Monitor\\.env")
	if err != nil {
		fmt.Println(".env file not found at path, trying default:", err)
		if err2 := godotenv.Load(); err2 != nil {
			fmt.Println(".env file not found in current directory:", err2)
		} else {
			fmt.Println(".env file loaded from current directory")
		}
	} else {
		fmt.Println(".env file loaded from full path")
	}

	fmt.Println("POSTGRES_HOST from env:", os.Getenv("POSTGRES_HOST"))
	fmt.Println("POSTGRES_PASSWORD from env:", os.Getenv("POSTGRES_PASSWORD"))

	return &Config{
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:     getEnv("POSTGRES_USER", "uptime"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "postgres"),
		PostgresDB:       getEnv("POSTGRES_DB", "uptime"),
		HTTPPort:         getEnv("HTTP_PORT", "8080"),
		WorkerCount:      getEnvInt("WORKER_COUNT", 3),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
