package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	RedisAddr     string
	RedisPassword string

	JWTAccessSecret  string
	JWTRefreshSecret string

	GoogleClientID string

	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string

	OTPExpireMinutes         int
	OTPResendCooldownSeconds int
	OTPMaxAttempts           int
	OTPMaxResendPerHour      int
}

func LoadConfig() *Config {
	err := godotenv.Load(".env.local")

	if err != nil {
		log.Fatal(".env.local not found")
	}

	return &Config{
		AppPort: os.Getenv("APP_PORT"),

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSL_MODE"),

		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),

		JWTAccessSecret:  os.Getenv("JWT_ACCESS_SECRET"),
		JWTRefreshSecret: os.Getenv("JWT_REFRESH_SECRET"),

		GoogleClientID: os.Getenv("GOOGLE_CLIENT_ID"),

		SMTPHost:     os.Getenv("SMTP_HOST"),
		SMTPPort:     os.Getenv("SMTP_PORT"),
		SMTPUsername: os.Getenv("SMTP_USERNAME"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:     os.Getenv("SMTP_FROM"),

		OTPExpireMinutes: getEnvInt(
			"OTP_EXPIRE_MINUTES",
			5,
		),

		OTPResendCooldownSeconds: getEnvInt(
			"OTP_RESEND_COOLDOWN_SECONDS",
			60,
		),

		OTPMaxAttempts: getEnvInt(
			"OTP_MAX_ATTEMPTS",
			5,
		),

		OTPMaxResendPerHour: getEnvInt(
			"OTP_MAX_RESEND_PER_HOUR",
			5,
		),
	}
}
