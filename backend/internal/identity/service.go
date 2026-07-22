package identity

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	store          Store
	otps           OTPStore
	tokens         *TokenManager
	otpTTL         time.Duration
	otpMaxAttempts int
	delivery       OTPDelivery
}

func NewService(store Store, otps OTPStore, tokens *TokenManager, delivery OTPDelivery, otpTTL time.Duration, otpMaxAttempts int) *Service {
	return &Service{store: store, otps: otps, tokens: tokens, delivery: delivery, otpTTL: otpTTL, otpMaxAttempts: otpMaxAttempts}
}

func (s *Service) Register(ctx context.Context, email, password, fullName, locale string, profile RegistrationProfile) (User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	profile.PhoneNumber = strings.TrimSpace(profile.PhoneNumber)
	profile.Gender = strings.TrimSpace(profile.Gender)
	profile.BirthDate = strings.TrimSpace(profile.BirthDate)
	profile.Address = strings.TrimSpace(profile.Address)
	if _, err := mail.ParseAddress(email); err != nil {
		return User{}, "", fmt.Errorf("invalid email")
	}
	if len(password) < 8 || len(password) > 72 {
		return User{}, "", fmt.Errorf("password must contain 8 to 72 characters")
	}
	if len(fullName) < 2 || len(fullName) > 120 {
		return User{}, "", fmt.Errorf("full name must contain 2 to 120 characters")
	}
	if profile.PhoneNumber == "" {
		return User{}, "", fmt.Errorf("phone number is required")
	}
	if profile.Gender != "male" && profile.Gender != "female" {
		return User{}, "", fmt.Errorf("gender is required")
	}
	if _, err := time.Parse("2006-01-02", profile.BirthDate); err != nil {
		return User{}, "", fmt.Errorf("birth date is required")
	}
	if len(profile.Address) < 5 || len(profile.Address) > 500 {
		return User{}, "", fmt.Errorf("address must contain 5 to 500 characters")
	}
	if locale != "ar" && locale != "en" && locale != "id" {
		locale = "ar"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, "", err
	}
	user, err := s.store.CreateUser(ctx, email, string(hash), fullName, locale, profile)
	if err != nil {
		return user, "", err
	}
	code, err := s.issueOTP(ctx, "verify_email", user.ID)
	if err != nil {
		return user, "", err
	}
	if s.delivery != nil {
		if err = s.delivery.SendOTP(ctx, user.Email, user.FullName, "verify_email", code); err != nil {
			return user, "", err
		}
	}
	return user, code, nil
}

func (s *Service) ResendVerification(ctx context.Context, email string) (string, error) {
	user, err := s.store.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return "", nil
	}
	if user.Status != "pending_verification" {
		return "", nil
	}
	code, err := s.issueOTP(ctx, "verify_email", user.ID)
	if err != nil {
		return "", err
	}
	if s.delivery != nil {
		if err = s.delivery.SendOTP(ctx, user.Email, user.FullName, "verify_email", code); err != nil {
			return "", err
		}
	}
	return code, nil
}

func (s *Service) ForgotPassword(ctx context.Context, email string) (string, error) {
	user, err := s.store.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil || user.Status != "active" {
		return "", nil
	}
	code, err := s.issueOTP(ctx, "reset_password", user.ID)
	if err != nil {
		return "", err
	}
	if s.delivery != nil {
		if err = s.delivery.SendOTP(ctx, user.Email, user.FullName, "reset_password", code); err != nil {
			return "", err
		}
	}
	return code, nil
}

func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	if len(newPassword) < 8 || len(newPassword) > 72 {
		return fmt.Errorf("password must contain 8 to 72 characters")
	}
	user, err := s.store.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return ErrInvalidOTP
	}
	if err = s.otps.Consume(ctx, "reset_password", user.ID, Hash(strings.TrimSpace(code))); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err = s.store.UpdatePassword(ctx, user.ID, string(hash)); err != nil {
		return err
	}
	return s.store.RevokeAllUserTokens(ctx, user.ID)
}

type VerificationSession struct {
	Session
	Message string `json:"message"`
}

func (s *Service) VerifyEmail(ctx context.Context, email, code, userAgent, ip string) (VerificationSession, error) {
	user, err := s.store.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return VerificationSession{}, ErrInvalidOTP
	}
	if err := s.otps.Consume(ctx, "verify_email", user.ID, Hash(strings.TrimSpace(code))); err != nil {
		return VerificationSession{}, err
	}
	user, err = s.store.VerifyEmail(ctx, user.ID)
	if err != nil {
		return VerificationSession{}, err
	}
	session, err := s.newSession(ctx, user, userAgent, ip)
	if err != nil {
		return VerificationSession{}, err
	}
	return VerificationSession{Session: session, Message: "Email berhasil diverifikasi. Anda sudah login."}, nil
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (Session, error) {
	user, err := s.store.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return Session{}, ErrInvalidCredentials
	}
	if user.Status == "pending_verification" {
		return Session{}, ErrEmailUnverified
	}
	if user.Status != "active" {
		return Session{}, ErrAccountSuspended
	}
	return s.newSession(ctx, user, userAgent, ip)
}

func (s *Service) Refresh(ctx context.Context, raw, userAgent, ip string) (Session, error) {
	id, userID, expiresAt, revokedAt, err := s.store.RefreshToken(ctx, Hash(raw))
	if err != nil || revokedAt != nil || time.Now().After(expiresAt) {
		return Session{}, ErrInvalidToken
	}
	user, err := s.store.UserByID(ctx, userID)
	if err != nil || user.Status != "active" {
		return Session{}, ErrInvalidToken
	}
	newRaw, newHash, newID, newExpiry, err := s.tokens.NewRefresh()
	if err != nil {
		return Session{}, err
	}
	if err := s.store.RotateRefreshToken(ctx, id, newID, user.ID, newHash, newExpiry, userAgent, ip); err != nil {
		return Session{}, err
	}
	access, err := s.tokens.Access(user, newID, time.Now().UTC())
	if err != nil {
		return Session{}, err
	}
	return Session{AccessToken: access, RefreshToken: newRaw, TokenType: "Bearer", ExpiresIn: int64(s.tokens.AccessTTL().Seconds()), User: user}, nil
}

func (s *Service) Logout(ctx context.Context, raw string) error {
	id, _, _, _, err := s.store.RefreshToken(ctx, Hash(raw))
	if err != nil {
		return nil
	}
	return s.store.RevokeRefreshToken(ctx, id, "")
}
func (s *Service) User(ctx context.Context, id string) (User, error) {
	return s.store.UserByID(ctx, id)
}
func (s *Service) UpdateProfile(ctx context.Context, id string, input ProfileInput) (User, error) {
	input.FullName = strings.TrimSpace(input.FullName)
	input.PhoneNumber = strings.TrimSpace(input.PhoneNumber)
	input.Gender = strings.TrimSpace(input.Gender)
	input.BirthDate = strings.TrimSpace(input.BirthDate)
	input.Address = strings.TrimSpace(input.Address)
	if len(input.FullName) < 2 || len(input.FullName) > 120 {
		return User{}, fmt.Errorf("full name must contain 2 to 120 characters")
	}
	if input.Gender != "" && input.Gender != "male" && input.Gender != "female" {
		return User{}, fmt.Errorf("invalid gender")
	}
	if input.BirthDate != "" {
		if _, err := time.Parse("2006-01-02", input.BirthDate); err != nil {
			return User{}, fmt.Errorf("invalid birth date")
		}
	}
	if input.Address != "" && (len(input.Address) < 5 || len(input.Address) > 500) {
		return User{}, fmt.Errorf("address must contain 5 to 500 characters")
	}
	return s.store.UpdateProfile(ctx, id, input)
}
func (s *Service) ChangePassword(ctx context.Context, id, currentPassword, newPassword string) error {
	if len(newPassword) < 8 || len(newPassword) > 72 {
		return fmt.Errorf("password must contain 8 to 72 characters")
	}
	user, err := s.store.UserByID(ctx, id)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)) != nil {
		return ErrInvalidCredentials
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err = s.store.UpdatePassword(ctx, id, string(hash)); err != nil {
		return err
	}
	return s.store.RevokeAllUserTokens(ctx, id)
}
func (s *Service) ListParticipants(ctx context.Context, filter ParticipantFilter) (ParticipantPage, error) {
	filter.Search = strings.TrimSpace(filter.Search)
	if filter.Status != "" && filter.Status != "pending_verification" && filter.Status != "active" && filter.Status != "suspended" {
		return ParticipantPage{}, fmt.Errorf("invalid status")
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.store.ListParticipants(ctx, filter)
}
func (s *Service) Participant(ctx context.Context, id string) (ParticipantDetail, error) {
	return s.store.ParticipantByID(ctx, id)
}
func (s *Service) UpdateUserStatus(ctx context.Context, id, status string) (User, error) {
	if status != "pending_verification" && status != "active" && status != "suspended" {
		return User{}, fmt.Errorf("invalid status")
	}
	user, err := s.store.UpdateUserStatus(ctx, id, status)
	if err != nil {
		return User{}, err
	}
	if status != "active" {
		_ = s.store.RevokeAllUserTokens(ctx, id)
	}
	return user, nil
}
func (s *Service) ListTeachers(ctx context.Context, filter ParticipantFilter) (ParticipantPage, error) {
	filter.Search = strings.TrimSpace(filter.Search)
	if filter.Status != "" && filter.Status != "pending_verification" && filter.Status != "active" && filter.Status != "suspended" {
		return ParticipantPage{}, fmt.Errorf("invalid status")
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.store.ListTeachers(ctx, filter)
}
func (s *Service) CreateTeacher(ctx context.Context, email, password, fullName, locale string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	if _, err := mail.ParseAddress(email); err != nil {
		return User{}, fmt.Errorf("invalid email")
	}
	if len(password) < 8 || len(password) > 72 {
		return User{}, fmt.Errorf("password must contain 8 to 72 characters")
	}
	if len(fullName) < 2 || len(fullName) > 120 {
		return User{}, fmt.Errorf("full name must contain 2 to 120 characters")
	}
	if locale != "ar" && locale != "en" && locale != "id" {
		locale = "id"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	return s.store.CreateTeacher(ctx, email, string(hash), fullName, locale)
}
func (s *Service) UpdateTeacherStatus(ctx context.Context, id, status string) (User, error) {
	if status != "pending_verification" && status != "active" && status != "suspended" {
		return User{}, fmt.Errorf("invalid status")
	}
	user, err := s.store.UpdateTeacherStatus(ctx, id, status)
	if err != nil {
		return User{}, err
	}
	if status != "active" {
		_ = s.store.RevokeAllUserTokens(ctx, id)
	}
	return user, nil
}

func (s *Service) AdminStats(ctx context.Context) (AdminStats, error) { return s.store.AdminStats(ctx) }
func (s *Service) RunningAttempts(ctx context.Context, limit int) ([]RunningAttempt, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.store.RunningAttempts(ctx, limit)
}
func (s *Service) ExamReports(ctx context.Context, viewerID string, viewerRole Role) ([]ExamReportRow, error) {
	return s.store.ExamReports(ctx, viewerID, viewerRole)
}

func (s *Service) newSession(ctx context.Context, user User, userAgent, ip string) (Session, error) {
	raw, hash, id, expiry, err := s.tokens.NewRefresh()
	if err != nil {
		return Session{}, err
	}
	if err := s.store.CreateRefreshToken(ctx, id, user.ID, hash, expiry, userAgent, ip); err != nil {
		return Session{}, err
	}
	access, err := s.tokens.Access(user, id, time.Now().UTC())
	if err != nil {
		return Session{}, err
	}
	return Session{AccessToken: access, RefreshToken: raw, TokenType: "Bearer", ExpiresIn: int64(s.tokens.AccessTTL().Seconds()), User: user}, nil
}

func (s *Service) issueOTP(ctx context.Context, purpose, userID string) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	if err := s.otps.Put(ctx, purpose, userID, Hash(code), s.otpTTL, s.otpMaxAttempts); err != nil {
		return "", err
	}
	return code, nil
}
