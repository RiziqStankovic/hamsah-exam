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

type TeacherHandler struct{ service *identity.Service }

func NewTeacherHandler(service *identity.Service) *TeacherHandler {
	return &TeacherHandler{service: service}
}

func (h *TeacherHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	page, err := h.service.ListTeachers(c, identity.ParticipantFilter{Search: strings.TrimSpace(c.Query("search")), Status: c.Query("status"), Limit: limit, Offset: offset})
	if err != nil {
		teacherError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
func (h *TeacherHandler) Create(c *gin.Context) {
	var body struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		FullName string `json:"full_name" binding:"required"`
		Locale   string `json:"locale"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Nama, email, dan password wajib diisi.")
		return
	}
	user, err := h.service.CreateTeacher(c, body.Email, body.Password, body.FullName, body.Locale)
	if err != nil {
		teacherError(c, err)
		return
	}
	c.JSON(http.StatusCreated, user)
}
func (h *TeacherHandler) UpdateStatus(c *gin.Context) {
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
	user, err := h.service.UpdateTeacherStatus(c, c.Param("id"), body.Status)
	if err != nil {
		teacherError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}
func teacherError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, identity.ErrEmailExists):
		problem(c, http.StatusConflict, "email_exists", "Email guru sudah terdaftar.")
	case errors.Is(err, identity.ErrNotFound):
		problem(c, http.StatusNotFound, "not_found", "Guru tidak ditemukan.")
	case strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "must"):
		problem(c, http.StatusBadRequest, "validation_error", err.Error())
	default:
		slog.Error("teacher handler error", "error", err)
		problem(c, http.StatusInternalServerError, "internal_error", "Server error.")
	}
}
