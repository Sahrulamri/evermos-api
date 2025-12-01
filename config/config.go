package config

import (
	"log"
	"os"
	"fmt"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv string
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret string
	JWTExpire int // dalam jam

	UploadPath string
}

var cfg *Config

func LoadConfig() *Config {
	// Load .env jika file ada
	_ = godotenv.Load()

	cfg = &Config{
		AppEnv:  getEnv("APP_ENV", "local"),
		AppPort: getEnv("APP_PORT", "8080"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "evermos"),

		JWTSecret: getEnv("JWT_SECRET", "defaultsecret"),
		JWTExpire: getEnvInt("JWT_EXPIRE", 24),

		UploadPath: getEnv("UPLOAD_PATH", "uploads"),
	}

	log.Println("[CONFIG] Loaded configuration")
	return cfg
}

func GetConfig() *Config {
	if cfg == nil {
		log.Fatal("Config not loaded. Call LoadConfig() first.")
	}
	return cfg
}

// Helpers =====================================================

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		var out int
		_, err := fmt.Sscanf(val, "%d", &out)
		if err == nil {
			return out
		}
	}
	return defaultVal
}
