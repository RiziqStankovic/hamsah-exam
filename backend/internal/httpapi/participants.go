package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
)

type ParticipantHandler struct{ service *identity.Service }

func NewParticipantHandler(service *identity.Service) *ParticipantHandler {
	return &ParticipantHandler{service: service}
}

func (h *ParticipantHandler) Stats(c *gin.Context) {
	stats, err := h.service.AdminStats(c)
	if err != nil {
		participantError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}
func (h *ParticipantHandler) RunningAttempts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	items, err := h.service.RunningAttempts(c, limit)
	if err != nil {
		participantError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *ParticipantHandler) ExamReports(c *gin.Context) {
	claims := mustClaims(c)
	items, err := h.service.ExamReports(c, claims.UserID, claims.Role)
	if err != nil {
		participantError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *ParticipantHandler) Settings(c *gin.Context) {
	c.JSON(http.StatusOK, identity.SettingsSummary{AppName: "Hamasah Exam", Storage: "Local storage", PaymentMode: "Simulasi local", AutoMigrate: true, UploadEnabled: true})
}

func (h *ParticipantHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	page, err := h.service.ListParticipants(c, identity.ParticipantFilter{Search: strings.TrimSpace(c.Query("search")), Status: c.Query("status"), Limit: limit, Offset: offset})
	if err != nil {
		participantError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ParticipantHandler) Get(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	participant, err := h.service.Participant(c, c.Param("id"))
	if err != nil {
		participantError(c, err)
		return
	}
	c.JSON(http.StatusOK, participant)
}

func (h *ParticipantHandler) UpdateStatus(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Status wajib diisi.")
		return
	}
	user, err := h.service.UpdateUserStatus(c, c.Param("id"), body.Status)
	if err != nil {
		participantError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

func participantError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, identity.ErrNotFound):
		problem(c, http.StatusNotFound, "not_found", "Peserta tidak ditemukan.")
	case strings.Contains(err.Error(), "invalid"):
		problem(c, http.StatusBadRequest, "validation_error", err.Error())
	default:
		slog.Error("participant handler error", "error", err)
		problem(c, http.StatusInternalServerError, "internal_error", "Server error.")
	}
}
