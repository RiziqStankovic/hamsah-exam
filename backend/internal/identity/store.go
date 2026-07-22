package identity

import (
	"context"
	"errors"
	"time"
)

var (
	ErrEmailExists         = errors.New("email already registered")
	ErrNotFound            = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrEmailUnverified     = errors.New("email not verified")
	ErrAccountSuspended    = errors.New("account suspended")
	ErrInvalidOTP          = errors.New("invalid or expired otp")
	ErrOTPAttemptsExceeded = errors.New("otp attempts exceeded")
	ErrInvalidToken        = errors.New("invalid token")
	ErrOTPRateLimited      = errors.New("otp request rate limited")
)

type RegistrationProfile struct {
	PhoneNumber string
	Gender      string
	BirthDate   string
	Address     string
}

type ProfileInput struct {
	FullName    string
	PhoneNumber string
	Gender      string
	BirthDate   string
	Address     string
}

type Store interface {
	CreateUser(ctx context.Context, email, passwordHash, fullName, locale string, profile RegistrationProfile) (User, error)
	UserByEmail(ctx context.Context, email string) (User, error)
	UserByID(ctx context.Context, id string) (User, error)
	UpdateProfile(ctx context.Context, id string, input ProfileInput) (User, error)
	ListParticipants(ctx context.Context, filter ParticipantFilter) (ParticipantPage, error)
	ParticipantByID(ctx context.Context, id string) (ParticipantDetail, error)
	UpdateUserStatus(ctx context.Context, id, status string) (User, error)
	ListTeachers(ctx context.Context, filter ParticipantFilter) (ParticipantPage, error)
	CreateTeacher(ctx context.Context, email, passwordHash, fullName, locale string) (User, error)
	UpdateTeacherStatus(ctx context.Context, id, status string) (User, error)
	AdminStats(ctx context.Context) (AdminStats, error)
	RunningAttempts(ctx context.Context, limit int) ([]RunningAttempt, error)
	ExamReports(ctx context.Context, viewerID string, viewerRole Role) ([]ExamReportRow, error)
	VerifyEmail(ctx context.Context, id string) (User, error)
	UpdatePassword(ctx context.Context, id, passwordHash string) error
	CreateRefreshToken(ctx context.Context, id, userID, tokenHash string, expiresAt time.Time, userAgent, ip string) error
	RotateRefreshToken(ctx context.Context, oldID, newID, userID, tokenHash string, expiresAt time.Time, userAgent, ip string) error
	RefreshToken(ctx context.Context, tokenHash string) (id, userID string, expiresAt time.Time, revokedAt *time.Time, err error)
	RevokeRefreshToken(ctx context.Context, id, replacedBy string) error
	RevokeAllUserTokens(ctx context.Context, userID string) error
}

type OTPStore interface {
	Put(ctx context.Context, purpose, userID, codeHash string, ttl time.Duration, maxAttempts int) error
	Consume(ctx context.Context, purpose, userID, codeHash string) error
}
