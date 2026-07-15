package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	DBSSLMode        string
	JWTAccessSecret  string
	JWTRefreshSecret string
	SMSProvider      string
	TwilioAccountSid string
	TwilioAuthToken  string
	TwilioPhoneNumber string
	Fast2SMSAPIKey   string
}

func LoadConfig() *Config {
	// Load .env file if it exists, otherwise rely on system env variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		Port:              getEnv("PORT", "8080"),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPassword:        getEnv("DB_PASSWORD", "postgres"),
		DBName:            getEnv("DB_NAME", "s_auth_db"),
		DBSSLMode:         getEnv("DB_SSLMODE", "disable"),
		JWTAccessSecret:   getEnv("JWT_ACCESS_SECRET", "access_secret"),
		JWTRefreshSecret:  getEnv("JWT_REFRESH_SECRET", "refresh_secret"),
		SMSProvider:       getEnv("SMS_PROVIDER", "mock"),
		TwilioAccountSid:  getEnv("TWILIO_ACCOUNT_SID", ""),
		TwilioAuthToken:   getEnv("TWILIO_AUTH_TOKEN", ""),
		TwilioPhoneNumber: getEnv("TWILIO_PHONE_NUMBER", ""),
		Fast2SMSAPIKey:    getEnv("FAST2SMS_API_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvAsInt(name string, defaultVal int) int {
	valueStr := getEnv(name, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultVal
}
