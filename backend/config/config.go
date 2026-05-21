package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                     string
	Env                      string
	FrontendURL              string
	BackendURL               string
	DBHost                   string
	DBPort                   string
	DBUser                   string
	DBPassword               string
	DBName                   string
	DBSSLMode                string
	JWTSecret                string
	JWTRefreshSecret         string
	JWTExpiryMinutes         int
	JWTRefreshExpiryDays     int
	StorageServerInternalURL string
	StorageServerPublicURL   string
	StorageJWTSecret         string
	RazorpayKeyID            string
	RazorpayKeySecret        string
	TwilioAccountSID         string
	TwilioAuthToken          string
	TwilioPhoneNumber        string
	SMSProvider              string
	EmailProvider            string
	SMTPHost                 string
	SMTPPort                 string
	SMTPUser                 string
	SMTPPassword             string
	SMTPFrom                 string
	SendGridAPIKey           string
}

func Load() *Config {
	// Try loading from .env file but don't fail if not present (production uses env vars directly)
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	jwtExpiry, err := strconv.Atoi(getEnv("JWT_EXPIRY_MINUTES", "15"))
	if err != nil {
		jwtExpiry = 15
	}

	jwtRefreshExpiry, err := strconv.Atoi(getEnv("JWT_REFRESH_EXPIRY_DAYS", "7"))
	if err != nil {
		jwtRefreshExpiry = 7
	}

	cfg := &Config{
		Port:                     getEnv("PORT", "8080"),
		Env:                      getEnv("ENV", "development"),
		FrontendURL:              getEnv("FRONTEND_URL", "http://localhost:3000"),
		BackendURL:               getEnv("BACKEND_URL", "http://localhost:8080"),
		DBHost:                   getEnv("DB_HOST", "localhost"),
		DBPort:                   getEnv("DB_PORT", "5432"),
		DBUser:                   getEnv("DB_USER", "sttar_user"),
		DBPassword:               getEnv("DB_PASSWORD", "sttar_secure_password"),
		DBName:                   getEnv("DB_NAME", "sttar_db"),
		DBSSLMode:                getEnv("DB_SSLMODE", "disable"),
		JWTSecret:                getEnv("JWT_SECRET", "super_secret_jwt_access_token_sign_key_998822"),
		JWTRefreshSecret:         getEnv("JWT_REFRESH_SECRET", "super_secret_jwt_refresh_token_sign_key_112233"),
		JWTExpiryMinutes:         jwtExpiry,
		JWTRefreshExpiryDays:     jwtRefreshExpiry,
		StorageServerInternalURL: getEnv("STORAGE_SERVER_INTERNAL_URL", "http://localhost:8081"),
		StorageServerPublicURL:   getEnv("STORAGE_SERVER_PUBLIC_URL", "http://localhost:8081"),
		StorageJWTSecret:         getEnv("STORAGE_JWT_SECRET", "super_secret_storage_jwt_token_sign_key_445566"),
		RazorpayKeyID:            getEnv("RAZORPAY_KEY_ID", ""),
		RazorpayKeySecret:        getEnv("RAZORPAY_KEY_SECRET", ""),
		TwilioAccountSID:         getEnv("TWILIO_ACCOUNT_SID", ""),
		TwilioAuthToken:          getEnv("TWILIO_AUTH_TOKEN", ""),
		TwilioPhoneNumber:        getEnv("TWILIO_PHONE_NUMBER", ""),
		SMSProvider:              getEnv("SMS_PROVIDER", "mock"),
		EmailProvider:            getEnv("EMAIL_PROVIDER", "mock"),
		SMTPHost:                 getEnv("SMTP_HOST", ""),
		SMTPPort:                 getEnv("SMTP_PORT", ""),
		SMTPUser:                 getEnv("SMTP_USER", ""),
		SMTPPassword:             getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:                 getEnv("SMTP_FROM", "noreply@sttar.in"),
		SendGridAPIKey:           getEnv("SENDGRID_API_KEY", ""),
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
	if c.JWTSecret == "" {
		log.Fatal("JWT_SECRET must be set")
	}
	if c.StorageJWTSecret == "" {
		log.Fatal("STORAGE_JWT_SECRET must be set")
	}
}
