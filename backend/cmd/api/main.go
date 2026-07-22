package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hamasah-international/hamasah-exam/backend/internal/config"
	"github.com/hamasah-international/hamasah-exam/backend/internal/exambuilder"
	"github.com/hamasah-international/hamasah-exam/backend/internal/examengine"
	"github.com/hamasah-international/hamasah-exam/backend/internal/httpapi"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
	"github.com/hamasah-international/hamasah-exam/backend/internal/media"
	"github.com/hamasah-international/hamasah-exam/backend/internal/notification"
	"github.com/hamasah-international/hamasah-exam/backend/internal/platform/cache"
	"github.com/hamasah-international/hamasah-exam/backend/internal/platform/database"
	"github.com/hamasah-international/hamasah-exam/backend/internal/questionbank"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database unavailable", "error", err)
		os.Exit(1)
	}
	if pool != nil {
		defer pool.Close()
		if cfg.AutoMigrate {
			if err := database.Migrate(ctx, pool, cfg.MigrationsDir); err != nil {
				slog.Error("automatic migration failed", "error", err)
				os.Exit(1)
			}
			slog.Info("database migrations are up to date")
		}
	}
	var otpStore identity.OTPStore
	var redisReady bool
	if pool != nil {
		otpStore = identity.NewPostgresOTPStore(pool)
	}
	if cfg.UseRedis {
		redisClient, redisErr := cache.Open(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		if redisErr != nil {
			slog.Warn("redis unavailable; using PostgreSQL OTP store", "error", redisErr)
		} else {
			defer redisClient.Close()
			otpStore = identity.NewRedisOTPStore(redisClient)
			redisReady = true
		}
	}

	var authHandler *httpapi.AuthHandler
	var questionBankHandler *httpapi.QuestionBankHandler
	var examHandler *httpapi.ExamHandler
	var engineHandler *httpapi.ExamEngineHandler
	var participantHandler *httpapi.ParticipantHandler
	var teacherHandler *httpapi.TeacherHandler
	if pool != nil {
		tokens := identity.NewTokenManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
		var delivery identity.OTPDelivery
		if cfg.ResendAPIKey != "" {
			delivery = notification.NewResend(cfg.ResendAPIKey, cfg.EmailFrom)
		}
		service := identity.NewService(identity.NewPostgresStore(pool), otpStore, tokens, delivery, cfg.OTPTTL, cfg.OTPMaxAttempts)
		authHandler = httpapi.NewAuthHandler(service, tokens, cfg.AppEnv != "production" && cfg.ExposeDevOTP)
		participantHandler = httpapi.NewParticipantHandler(service)
		teacherHandler = httpapi.NewTeacherHandler(service)
		questionBankHandler = httpapi.NewQuestionBankHandler(questionbank.NewService(questionbank.NewPostgresStore(pool)))
		examHandler = httpapi.NewExamHandler(exambuilder.NewService(exambuilder.NewPostgresStore(pool)))
		engineHandler = httpapi.NewExamEngineHandler(examengine.NewService(examengine.NewPostgresStore(pool)), service, cfg)
	}
	mediaHandler := media.NewHandler(cfg.UploadDir, cfg.MaxUploadBytes)
	router := httpapi.NewRouter(httpapi.Dependencies{Environment: cfg.AppEnv, FrontendURL: cfg.FrontendURL, PostgresReady: pool != nil, RedisReady: redisReady, Auth: authHandler, QuestionBank: questionBankHandler, Exams: examHandler, Engine: engineHandler, Participants: participantHandler, Teachers: teacherHandler, Media: mediaHandler.Upload, UploadDir: cfg.UploadDir})
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: router, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 90 * time.Second}
	go func() {
		slog.Info("API listening", "address", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server stopped", "error", err)
			os.Exit(1)
		}
	}()
	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	<-stop.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
