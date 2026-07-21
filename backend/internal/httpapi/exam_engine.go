package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hamasah-international/hamasah-exam/backend/internal/examengine"
)

type ExamEngineHandler struct{ service *examengine.Service }

func NewExamEngineHandler(service *examengine.Service) *ExamEngineHandler {
	return &ExamEngineHandler{service: service}
}
func (h *ExamEngineHandler) PublicCatalog(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	page, err := h.service.PublicCatalog(c, c.Query("search"), limit, offset)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
func (h *ExamEngineHandler) Catalog(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	page, err := h.service.Catalog(c, mustClaims(c).UserID, limit, offset)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
func (h *ExamEngineHandler) History(c *gin.Context) {
	items, err := h.service.History(c, mustClaims(c).UserID)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *ExamEngineHandler) Enroll(c *gin.Context) {
	exam, err := h.service.Enroll(c, c.Param("id"), mustClaims(c).UserID)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusCreated, exam)
}
func (h *ExamEngineHandler) Start(c *gin.Context) {
	detail, err := h.service.Start(c, c.Param("id"), mustClaims(c).UserID)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusCreated, detail)
}
func (h *ExamEngineHandler) GetAttempt(c *gin.Context) {
	detail, err := h.service.GetAttempt(c, c.Param("id"), mustClaims(c).UserID)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}
func (h *ExamEngineHandler) SaveAnswers(c *gin.Context) {
	var body struct {
		Answers json.RawMessage `json:"answers"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid answers payload.")
		return
	}
	if err := h.service.SaveAnswers(c, c.Param("id"), mustClaims(c).UserID, body.Answers); err != nil {
		engineError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *ExamEngineHandler) Submit(c *gin.Context) {
	attempt, err := h.service.Submit(c, c.Param("id"), mustClaims(c).UserID)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, attempt)
}
func engineError(c *gin.Context, err error) {
	if errors.Is(err, examengine.ErrNotFound) {
		problem(c, http.StatusNotFound, "not_found", "Attempt not found.")
		return
	}
	if strings.Contains(err.Error(), "outside schedule") || strings.Contains(err.Error(), "not enrolled") || strings.Contains(err.Error(), "no questions") {
		problem(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	slog.Error("exam engine handler error", "error", err, "path", c.Request.URL.Path)
	problem(c, http.StatusInternalServerError, "internal_error", "Server error.")
}
