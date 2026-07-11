package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           int
	UserMgtURL     string
	LoggerURL      string
	JWTSecret      string
	TemplateDir    string
	AllowedOrigins []string
}

func LoadConfig() *Config {
	// Load .env file if it exists
	_ = godotenv.Load()

	port := getEnvInt("API_GATEWAY_PORT", 8000)
	userMgtURL := getEnv("USER_MGT_URL", "http://localhost:8080")
	loggerURL := getEnv("LOGGER_URL", "http://localhost:8090")
	jwtSecret := getEnv("JWT_SECRET", "change-me-in-production")
	templateDir := getEnv("TEMPLATE_DIR", "./templates")
	allowedOrigins := []string{
		"http://localhost:3000",
		"http://localhost:8000",
	}

	return &Config{
		Port:           port,
		UserMgtURL:     userMgtURL,
		LoggerURL:      loggerURL,
		JWTSecret:      jwtSecret,
		TemplateDir:    templateDir,
		AllowedOrigins: allowedOrigins,
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return fallback
}
