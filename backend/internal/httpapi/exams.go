package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hamasah-international/hamasah-exam/backend/internal/exambuilder"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
)

type ExamHandler struct{ service *exambuilder.Service }

func NewExamHandler(service *exambuilder.Service) *ExamHandler { return &ExamHandler{service: service} }
func (h *ExamHandler) List(c *gin.Context) {
	claims := mustClaims(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	f := exambuilder.Filter{Search: strings.TrimSpace(c.Query("search")), Status: c.Query("status"), Limit: limit, Offset: offset}
	if !examManageAll(claims.Role) {
		f.CreatedBy = claims.UserID
	}
	page, err := h.service.List(c, f)
	if err != nil {
		examError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
func (h *ExamHandler) Create(c *gin.Context) {
	var input exambuilder.Input
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid exam payload.")
		return
	}
	exam, err := h.service.Create(c, input, mustClaims(c).UserID)
	if err != nil {
		examError(c, err)
		return
	}
	c.JSON(http.StatusCreated, exam)
}
func (h *ExamHandler) Delete(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	claims := mustClaims(c)
	if err := h.service.Delete(c, c.Param("id"), claims.UserID, examManageAll(claims.Role)); err != nil {
		examError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *ExamHandler) Get(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	claims := mustClaims(c)
	exam, questions, err := h.service.Get(c, c.Param("id"), claims.UserID, examManageAll(claims.Role))
	if err != nil {
		examError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"exam": exam, "questions": questions})
}
func (h *ExamHandler) Preview(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	claims := mustClaims(c)
	preview, err := h.service.Preview(c, c.Param("id"), claims.UserID, examManageAll(claims.Role))
	if err != nil {
		examError(c, err)
		return
	}
	c.JSON(http.StatusOK, preview)
}
func (h *ExamHandler) Update(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	var input exambuilder.Input
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid exam payload.")
		return
	}
	claims := mustClaims(c)
	exam, err := h.service.Update(c, c.Param("id"), input, claims.UserID, examManageAll(claims.Role))
	if err != nil {
		examError(c, err)
		return
	}
	c.JSON(http.StatusOK, exam)
}
func (h *ExamHandler) Duplicate(c *gin.Context) {
	claims := mustClaims(c)
	exam, err := h.service.Duplicate(c, c.Param("id"), claims.UserID, examManageAll(claims.Role))
	if err != nil {
		examError(c, err)
		return
	}
	c.JSON(http.StatusCreated, exam)
}
func (h *ExamHandler) SetStatus(c *gin.Context) {
	var input struct {
		Status exambuilder.Status `json:"status"`
	}
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid status payload.")
		return
	}
	claims := mustClaims(c)
	exam, err := h.service.SetStatus(c, c.Param("id"), input.Status, claims.UserID, examManageAll(claims.Role))
	if err != nil {
		examError(c, err)
		return
	}
	c.JSON(http.StatusOK, exam)
}
func examManageAll(role identity.Role) bool {
	return role == identity.RoleSuperAdmin || role == identity.RoleAdmin || role == identity.RoleProctor
}
func examError(c *gin.Context, err error) {
	if errors.Is(err, exambuilder.ErrNotFound) {
		problem(c, http.StatusNotFound, "not_found", "Exam not found.")
		return
	}
	if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "must") || strings.Contains(err.Error(), "requires") || strings.Contains(err.Error(), "not enough") {
		problem(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	slog.Error("exam handler error", "error", err)
	problem(c, http.StatusInternalServerError, "internal_error", "Server error.")
}
