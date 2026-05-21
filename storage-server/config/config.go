package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	Env              string
	StorageJWTSecret string
	StorageRoot      string
	MaxFileSizeMB    int64
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	DBSSLMode        string
}

func Load() *Config {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	maxSize, err := strconv.ParseInt(getEnv("MAX_FILE_SIZE_MB", "500"), 10, 64)
	if err != nil {
		maxSize = 500
	}

	cfg := &Config{
		Port:             getEnv("PORT", "8081"),
		Env:              getEnv("ENV", "development"),
		StorageJWTSecret: getEnv("STORAGE_JWT_SECRET", "super_secret_storage_jwt_token_sign_key_445566"),
		StorageRoot:      getEnv("STORAGE_ROOT", "./data/storage"),
		MaxFileSizeMB:    maxSize,
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBUser:           getEnv("DB_USER", "sttar_user"),
		DBPassword:       getEnv("DB_PASSWORD", "sttar_secure_password"),
		DBName:           getEnv("DB_NAME", "sttar_db"),
		DBSSLMode:        getEnv("DB_SSLMODE", "disable"),
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func (c *Config) Validate() {
	if c.StorageJWTSecret == "" {
		log.Fatal("STORAGE_JWT_SECRET must be set")
	}
	if c.StorageRoot == "" {
		log.Fatal("STORAGE_ROOT must be set")
	}
}
