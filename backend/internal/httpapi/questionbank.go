package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
	"github.com/hamasah-international/hamasah-exam/backend/internal/questionbank"
)

type QuestionBankHandler struct{ service *questionbank.Service }

func NewQuestionBankHandler(service *questionbank.Service) *QuestionBankHandler {
	return &QuestionBankHandler{service: service}
}
func (h *QuestionBankHandler) ListCategories(c *gin.Context) {
	items, err := h.service.Categories(c, c.Query("include_inactive") == "true")
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *QuestionBankHandler) CreateCategory(c *gin.Context) {
	var input questionbank.CategoryInput
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid category payload.")
		return
	}
	value, err := h.service.CreateCategory(c, input, mustClaims(c).UserID)
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusCreated, value)
}
func (h *QuestionBankHandler) UpdateCategory(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	var input questionbank.CategoryInput
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid category payload.")
		return
	}
	value, err := h.service.UpdateCategory(c, c.Param("id"), input, mustClaims(c).UserID)
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *QuestionBankHandler) CreateQuestion(c *gin.Context) {
	var input questionbank.QuestionInput
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid question payload.")
		return
	}
	value, err := h.service.CreateQuestion(c, input, mustClaims(c).UserID)
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusCreated, value)
}
func (h *QuestionBankHandler) GetQuestion(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	claims := mustClaims(c)
	value, err := h.service.Question(c, c.Param("id"), claims.UserID, canManageAll(claims.Role))
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *QuestionBankHandler) ListQuestions(c *gin.Context) {
	claims := mustClaims(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filter := questionbank.Filter{Search: strings.TrimSpace(c.Query("search")), CategoryID: c.Query("category_id"), Status: c.Query("status"), Language: c.Query("language"), Type: questionbank.QuestionType(c.Query("type")), Difficulty: questionbank.Difficulty(c.Query("difficulty")), Limit: limit, Offset: offset}
	if !canManageAll(claims.Role) {
		filter.CreatedBy = claims.UserID
	}
	value, err := h.service.Questions(c, filter)
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *QuestionBankHandler) UpdateQuestion(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	var input questionbank.QuestionInput
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid question payload.")
		return
	}
	claims := mustClaims(c)
	value, err := h.service.UpdateQuestion(c, c.Param("id"), input, claims.UserID, canManageAll(claims.Role))
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *QuestionBankHandler) ArchiveQuestion(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	claims := mustClaims(c)
	if err := h.service.ArchiveQuestion(c, c.Param("id"), claims.UserID, canManageAll(claims.Role)); err != nil {
		questionBankError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *QuestionBankHandler) UnarchiveQuestion(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	claims := mustClaims(c)
	if err := h.service.UnarchiveQuestion(c, c.Param("id"), claims.UserID, canManageAll(claims.Role)); err != nil {
		questionBankError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *QuestionBankHandler) DuplicateQuestion(c *gin.Context) {
	if !validID(c.Param("id")) {
		problem(c, http.StatusBadRequest, "invalid_id", "Invalid identifier.")
		return
	}
	claims := mustClaims(c)
	value, err := h.service.DuplicateQuestion(c, c.Param("id"), claims.UserID, canManageAll(claims.Role))
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusCreated, value)
}
func (h *QuestionBankHandler) ListAuditLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	filter := questionbank.AuditFilter{EntityType: c.Query("entity_type"), EntityID: c.Query("entity_id"), Limit: limit}
	items, err := h.service.AuditLogs(c, filter)
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *QuestionBankHandler) ImportPreview(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		problem(c, http.StatusBadRequest, "invalid_file", "Excel file is required.")
		return
	}
	defer file.Close()
	preview, err := h.service.ImportPreview(c, file)
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusOK, preview)
}
func (h *QuestionBankHandler) ImportCommit(c *gin.Context) {
	var input struct {
		Rows []questionbank.ImportRow `json:"rows"`
	}
	if c.ShouldBindJSON(&input) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid import payload.")
		return
	}
	result, err := h.service.ImportCommit(c, input.Rows, mustClaims(c).UserID)
	if err != nil {
		questionBankError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func canManageAll(role identity.Role) bool {
	return role == identity.RoleSuperAdmin || role == identity.RoleAdmin || role == identity.RoleProctor
}
func validID(value string) bool { _, err := uuid.Parse(value); return err == nil }
func questionBankError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, questionbank.ErrNotFound):
		problem(c, http.StatusNotFound, "not_found", "Data not found.")
	case errors.Is(err, questionbank.ErrConflict):
		problem(c, http.StatusConflict, "conflict", "Data already exists or is currently in use.")
	default:
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "must") || strings.Contains(err.Error(), "requires") || strings.Contains(err.Error(), "options") || strings.Contains(err.Error(), "positions") {
			problem(c, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
		problem(c, http.StatusInternalServerError, "internal_error", "Server error.")
	}
}
