package media

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	UploadDir      string
	MaxUploadBytes int64
}

func NewHandler(uploadDir string, maxUploadBytes int64) *Handler {
	return &Handler{UploadDir: uploadDir, MaxUploadBytes: maxUploadBytes}
}

func (h *Handler) Upload(c *gin.Context) {
	if err := os.MkdirAll(h.UploadDir, 0o755); err != nil {
		problem(c, http.StatusInternalServerError, "upload_unavailable", "Upload storage is unavailable.")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.MaxUploadBytes)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		problem(c, http.StatusBadRequest, "invalid_file", "File is required and must fit the upload limit.")
		return
	}
	defer file.Close()

	limit := h.MaxUploadBytes + 1
	buffer, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil {
		problem(c, http.StatusBadRequest, "invalid_file", "Unable to read uploaded file.")
		return
	}
	if int64(len(buffer)) > h.MaxUploadBytes {
		problem(c, http.StatusRequestEntityTooLarge, "file_too_large", "Uploaded file is too large.")
		return
	}
	ext, ok := extensionFor(http.DetectContentType(buffer))
	if !ok {
		problem(c, http.StatusBadRequest, "unsupported_file", "Only JPEG, PNG, and WebP images are supported.")
		return
	}
	name := uuid.NewString() + ext
	path := filepath.Join(h.UploadDir, name)
	target, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		problem(c, http.StatusInternalServerError, "upload_failed", "Unable to store uploaded file.")
		return
	}
	defer target.Close()
	if _, err := target.Write(buffer); err != nil {
		problem(c, http.StatusInternalServerError, "upload_failed", "Unable to store uploaded file.")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"url": "/media/" + name, "filename": header.Filename, "size": len(buffer)})
}

func extensionFor(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}

func problem(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}
