package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
)

type AuthHandler struct {
	service      *identity.Service
	tokens       *identity.TokenManager
	exposeDevOTP bool
}

func NewAuthHandler(service *identity.Service, tokens *identity.TokenManager, exposeDevOTP bool) *AuthHandler {
	return &AuthHandler{service: service, tokens: tokens, exposeDevOTP: exposeDevOTP}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var body struct {
		Email       string `json:"email" binding:"required"`
		Password    string `json:"password" binding:"required"`
		FullName    string `json:"full_name" binding:"required"`
		Locale      string `json:"locale"`
		PhoneNumber string `json:"phone_number" binding:"required"`
		Gender      string `json:"gender" binding:"required"`
		BirthDate   string `json:"birth_date" binding:"required"`
		Address     string `json:"address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Data registrasi tidak lengkap.")
		return
	}
	user, otp, err := h.service.Register(c, body.Email, body.Password, body.FullName, body.Locale, identity.RegistrationProfile{PhoneNumber: body.PhoneNumber, Gender: body.Gender, BirthDate: body.BirthDate, Address: body.Address})
	if err != nil {
		handleAuthError(c, err)
		return
	}
	response := gin.H{"user": user, "message": "Kode verifikasi telah dibuat."}
	if h.exposeDevOTP {
		response["dev_otp"] = otp
	}
	c.JSON(http.StatusCreated, response)
}
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required"`
		Code  string `json:"code" binding:"required,len=6"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Email dan kode enam digit wajib diisi.")
		return
	}
	session, err := h.service.VerifyEmail(c, body.Email, body.Code, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, session)
}
func (h *AuthHandler) ResendVerification(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Email wajib diisi.")
		return
	}
	otp, err := h.service.ResendVerification(c, body.Email)
	if err != nil {
		handleAuthError(c, err)
		return
	}
	response := gin.H{"message": "Jika akun memerlukan verifikasi, kode baru telah dikirim."}
	if h.exposeDevOTP && otp != "" {
		response["dev_otp"] = otp
	}
	c.JSON(http.StatusOK, response)
}
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Email wajib diisi.")
		return
	}
	otp, err := h.service.ForgotPassword(c, body.Email)
	if err != nil {
		handleAuthError(c, err)
		return
	}
	response := gin.H{"message": "Jika akun ditemukan, kode reset telah dikirim."}
	if h.exposeDevOTP && otp != "" {
		response["dev_otp"] = otp
	}
	c.JSON(http.StatusOK, response)
}
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var body struct {
		Email       string `json:"email" binding:"required"`
		Code        string `json:"code" binding:"required,len=6"`
		NewPassword string `json:"new_password" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Email, kode enam digit, dan password baru wajib diisi.")
		return
	}
	if err := h.service.ResetPassword(c, body.Email, body.Code, body.NewPassword); err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Password berhasil diperbarui. Silakan masuk kembali."})
}
func (h *AuthHandler) Login(c *gin.Context) {
	var body struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Email dan password wajib diisi.")
		return
	}
	session, err := h.service.Login(c, body.Email, body.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, session)
}
func (h *AuthHandler) Refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Refresh token wajib diisi.")
		return
	}
	session, err := h.service.Refresh(c, body.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, session)
}
func (h *AuthHandler) Logout(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Refresh token wajib diisi.")
		return
	}
	if err := h.service.Logout(c, body.RefreshToken); err != nil {
		problem(c, http.StatusInternalServerError, "internal_error", "Tidak dapat keluar saat ini.")
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *AuthHandler) Me(c *gin.Context) {
	claims := mustClaims(c)
	user, err := h.service.User(c, claims.UserID)
	if err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}
func (h *AuthHandler) UpdateMe(c *gin.Context) {
	var body struct {
		FullName    string `json:"full_name" binding:"required"`
		PhoneNumber string `json:"phone_number"`
		Gender      string `json:"gender"`
		BirthDate   string `json:"birth_date"`
		Address     string `json:"address"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Data profil tidak lengkap.")
		return
	}
	user, err := h.service.UpdateProfile(c, mustClaims(c).UserID, identity.ProfileInput{FullName: body.FullName, PhoneNumber: body.PhoneNumber, Gender: body.Gender, BirthDate: body.BirthDate, Address: body.Address})
	if err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var body struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Password lama dan password baru wajib diisi.")
		return
	}
	if err := h.service.ChangePassword(c, mustClaims(c).UserID, body.CurrentPassword, body.NewPassword); err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Password berhasil diperbarui. Silakan login ulang."})
}

func (h *AuthHandler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			problem(c, http.StatusUnauthorized, "unauthorized", "Token akses diperlukan.")
			c.Abort()
			return
		}
		claims, err := h.tokens.ParseAccess(parts[1])
		if err != nil {
			problem(c, http.StatusUnauthorized, "invalid_token", "Token akses tidak valid atau kedaluwarsa.")
			c.Abort()
			return
		}
		c.Set("claims", claims)
		c.Next()
	}
}
func (h *AuthHandler) RequireRoles(roles ...identity.Role) gin.HandlerFunc {
	allowed := map[identity.Role]bool{}
	for _, role := range roles {
		allowed[role] = true
	}
	return func(c *gin.Context) {
		if !allowed[mustClaims(c).Role] {
			problem(c, http.StatusForbidden, "forbidden", "Anda tidak memiliki akses ke fitur ini.")
			c.Abort()
			return
		}
		c.Next()
	}
}
func mustClaims(c *gin.Context) identity.Claims {
	value, exists := c.Get("claims")
	if !exists {
		return identity.Claims{}
	}
	claims, _ := value.(identity.Claims)
	return claims
}

func handleAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, identity.ErrEmailExists):
		problem(c, http.StatusConflict, "email_exists", "Email sudah terdaftar.")
	case errors.Is(err, identity.ErrInvalidCredentials):
		problem(c, http.StatusUnauthorized, "invalid_credentials", "Email atau password salah.")
	case errors.Is(err, identity.ErrEmailUnverified):
		problem(c, http.StatusForbidden, "email_unverified", "Email belum diverifikasi.")
	case errors.Is(err, identity.ErrAccountSuspended):
		problem(c, http.StatusForbidden, "account_suspended", "Akun sedang dinonaktifkan.")
	case errors.Is(err, identity.ErrOTPAttemptsExceeded):
		problem(c, http.StatusTooManyRequests, "otp_attempts_exceeded", "Kode OTP salah 5 kali. Silakan tunggu 1 jam sebelum mencoba lagi.")
	case errors.Is(err, identity.ErrInvalidOTP):
		problem(c, http.StatusBadRequest, "invalid_otp", "Kode OTP salah atau kedaluwarsa.")
	case errors.Is(err, identity.ErrInvalidToken):
		problem(c, http.StatusUnauthorized, "invalid_token", "Token tidak valid atau kedaluwarsa.")
	case errors.Is(err, identity.ErrOTPRateLimited):
		problem(c, http.StatusTooManyRequests, "otp_rate_limited", "Tunggu 1 menit sebelum meminta kode baru, atau 1 jam jika percobaan OTP sudah habis.")
	case errors.Is(err, identity.ErrNotFound):
		problem(c, http.StatusNotFound, "not_found", "Data tidak ditemukan.")
	default:
		if strings.Contains(err.Error(), "must") || strings.Contains(err.Error(), "invalid") {
			problem(c, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
		slog.Error("authentication request failed", "error", err, "path", c.Request.URL.Path)
		problem(c, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan pada server.")
	}
}
func problem(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}
