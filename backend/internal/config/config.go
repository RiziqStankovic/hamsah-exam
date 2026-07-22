package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv               string
	HTTPAddr             string
	FrontendURL          string
	DatabaseURL          string
	RedisAddr            string
	RedisPassword        string
	RedisDB              int
	UseRedis             bool
	JWTSecret            string
	AccessTokenTTL       time.Duration
	RefreshTokenTTL      time.Duration
	OTPTTL               time.Duration
	OTPMaxAttempts       int
	ExposeDevOTP         bool
	ResendAPIKey         string
	EmailFrom            string
	MidtransServerKey    string
	MidtransClientKey    string
	MidtransSnapBaseURL  string
	MidtransAPIBaseURL   string
	MidtransIsProduction bool
	MigrationsDir        string
	AutoMigrate          bool
	UploadDir            string
	MaxUploadBytes       int64
}

func Load() (Config, error) {
	_ = godotenv.Load(".env", "../.env")
	redisDB, err := strconv.Atoi(value("REDIS_DB", "0"))
	if err != nil {
		return Config{}, fmt.Errorf("REDIS_DB must be a number: %w", err)
	}
	otpAttempts, err := strconv.Atoi(value("OTP_MAX_ATTEMPTS", "5"))
	if err != nil || otpAttempts < 1 {
		return Config{}, errors.New("OTP_MAX_ATTEMPTS must be a positive number")
	}
	accessTTL, err := time.ParseDuration(value("ACCESS_TOKEN_TTL", "15m"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid ACCESS_TOKEN_TTL: %w", err)
	}
	refreshTTL, err := time.ParseDuration(value("REFRESH_TOKEN_TTL", "168h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid REFRESH_TOKEN_TTL: %w", err)
	}
	otpTTL, err := time.ParseDuration(value("OTP_TTL", "10m"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid OTP_TTL: %w", err)
	}
	maxUploadBytes, err := strconv.ParseInt(value("MAX_UPLOAD_BYTES", "5242880"), 10, 64)
	if err != nil || maxUploadBytes < 1 {
		return Config{}, errors.New("MAX_UPLOAD_BYTES must be a positive number")
	}
	cfg := Config{
		AppEnv: value("APP_ENV", "development"), HTTPAddr: value("HTTP_ADDR", ":8080"),
		FrontendURL: value("FRONTEND_URL", "http://localhost:3000"), DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisAddr: value("REDIS_ADDR", "localhost:6379"), RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB: redisDB, UseRedis: value("USE_REDIS", "false") == "true", JWTSecret: os.Getenv("JWT_SECRET"),
		AccessTokenTTL: accessTTL, RefreshTokenTTL: refreshTTL, OTPTTL: otpTTL,
		OTPMaxAttempts: otpAttempts, ExposeDevOTP: value("EXPOSE_DEV_OTP", "false") == "true",
		ResendAPIKey: os.Getenv("RESEND_API_KEY"), EmailFrom: value("EMAIL_FROM", "Hamasah Exam <exam@hamasah.id>"),
		MidtransServerKey: os.Getenv("MIDTRANS_SERVER_KEY"), MidtransClientKey: os.Getenv("MIDTRANS_CLIENT_KEY"),
		MidtransSnapBaseURL: strings.TrimRight(value("MIDTRANS_SNAP_BASE_URL", ""), "/"), MidtransAPIBaseURL: strings.TrimRight(value("MIDTRANS_API_BASE_URL", ""), "/"),
		MidtransIsProduction: value("MIDTRANS_IS_PRODUCTION", "false") == "true",
		MigrationsDir:        value("MIGRATIONS_DIR", "migrations"), AutoMigrate: value("AUTO_MIGRATE", "false") == "true",
		UploadDir: value("UPLOAD_DIR", "uploads"), MaxUploadBytes: maxUploadBytes,
	}
	if cfg.JWTSecret == "" && cfg.AppEnv != "production" {
		cfg.JWTSecret = "development-secret-change-before-production"
	}
	if strings.EqualFold(cfg.AppEnv, "production") {
		if cfg.DatabaseURL == "" {
			return Config{}, errors.New("DATABASE_URL is required in production")
		}
		if len(cfg.JWTSecret) < 32 {
			return Config{}, errors.New("JWT_SECRET must contain at least 32 characters in production")
		}
		if cfg.ResendAPIKey == "" {
			return Config{}, errors.New("RESEND_API_KEY is required in production")
		}
	}
	return cfg, nil
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
