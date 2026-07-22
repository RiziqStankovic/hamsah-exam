package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hamasah-international/hamasah-exam/backend/internal/config"
	"github.com/hamasah-international/hamasah-exam/backend/internal/examengine"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
)

type ExamEngineHandler struct {
	service         *examengine.Service
	identityService *identity.Service
	config          config.Config
}

func NewExamEngineHandler(service *examengine.Service, opts ...any) *ExamEngineHandler {
	h := &ExamEngineHandler{service: service}
	for _, opt := range opts {
		switch v := opt.(type) {
		case *identity.Service:
			h.identityService = v
		case config.Config:
			h.config = v
		}
	}
	return h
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
	userID := mustClaims(c).UserID
	exam, err := h.service.Enroll(c, c.Param("id"), userID)
	if err != nil {
		engineError(c, err)
		return
	}
	if exam.AmountCents <= 0 || (exam.PaymentStatus != nil && *exam.PaymentStatus == "free") {
		c.JSON(http.StatusCreated, examengine.PaymentResult{Exam: exam, RequiresPayment: false})
		return
	}
	if exam.PaymentStatus != nil && *exam.PaymentStatus == "paid" {
		c.JSON(http.StatusCreated, examengine.PaymentResult{Exam: exam, RequiresPayment: false})
		return
	}
	if exam.PaymentStatus != nil && *exam.PaymentStatus == "pending" && exam.PaymentRedirectURL != nil && *exam.PaymentRedirectURL != "" && exam.GatewayToken != nil && *exam.GatewayToken != "" {
		c.JSON(http.StatusCreated, examengine.PaymentResult{Exam: exam, RequiresPayment: true, RedirectURL: *exam.PaymentRedirectURL, Token: *exam.GatewayToken})
		return
	}
	if h.identityService == nil {
		problem(c, http.StatusInternalServerError, "internal_error", "Layanan user belum tersedia.")
		return
	}
	user, err := h.identityService.User(c, userID)
	if err != nil {
		handleAuthError(c, err)
		return
	}
	orderID := fmt.Sprintf("HMEX-%d", time.Now().UnixNano())
	snap, err := newMidtransClient(h.config).createSnapTransaction(orderID, exam.AmountCents/100, exam, user)
	if err != nil {
		problem(c, http.StatusBadGateway, "payment_gateway_error", err.Error())
		return
	}
	exam, err = h.service.SetPendingGatewayPayment(c, c.Param("id"), userID, orderID, snap.Token, snap.RedirectURL, exam.AmountCents)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusCreated, examengine.PaymentResult{Exam: exam, RequiresPayment: true, RedirectURL: snap.RedirectURL, Token: snap.Token})
}

func (h *ExamEngineHandler) PaymentStatus(c *gin.Context) {
	orderID := c.Param("orderID")
	exam, err := h.service.PaymentByGatewayOrderID(c, orderID)
	if err != nil {
		engineError(c, err)
		return
	}
	if exam.PaymentStatus != nil && *exam.PaymentStatus == "paid" {
		c.JSON(http.StatusOK, gin.H{"exam": exam, "paid": true})
		return
	}
	status, err := newMidtransClient(h.config).transactionStatus(orderID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"exam": exam, "paid": false, "gateway_status_error": err.Error()})
		return
	}
	if isMidtransPaid(status.TransactionStatus, status.FraudStatus) {
		exam, err = h.service.MarkPaidByGatewayOrderID(c, orderID)
		if err != nil {
			engineError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"exam": exam, "paid": true, "gateway_status": status.TransactionStatus})
		return
	}
	if isMidtransFailed(status.TransactionStatus) {
		if updated, updateErr := h.service.RejectPaymentByGatewayOrderID(c, orderID); updateErr == nil {
			exam = updated
		}
	}
	c.JSON(http.StatusOK, gin.H{"exam": exam, "paid": false, "gateway_status": status.TransactionStatus})
}

func (h *ExamEngineHandler) MidtransNotification(c *gin.Context) {
	var body struct {
		OrderID           string `json:"order_id"`
		TransactionStatus string `json:"transaction_status"`
		FraudStatus       string `json:"fraud_status"`
		StatusCode        string `json:"status_code"`
		GrossAmount       string `json:"gross_amount"`
		SignatureKey      string `json:"signature_key"`
	}
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Payload Midtrans tidak valid.")
		return
	}
	if !validMidtransSignature(body.OrderID, body.StatusCode, body.GrossAmount, h.config.MidtransServerKey, body.SignatureKey) {
		problem(c, http.StatusUnauthorized, "unauthorized", "Signature Midtrans tidak valid.")
		return
	}
	if body.TransactionStatus == "capture" && body.FraudStatus != "accept" {
		c.JSON(http.StatusOK, gin.H{"status": "ignored"})
		return
	}
	switch {
	case isMidtransPaid(body.TransactionStatus, body.FraudStatus):
		exam, err := h.service.MarkPaidByGatewayOrderID(c, body.OrderID)
		if err != nil {
			engineError(c, err)
			return
		}
		c.JSON(http.StatusOK, exam)
	case isMidtransFailed(body.TransactionStatus):
		exam, err := h.service.RejectPaymentByGatewayOrderID(c, body.OrderID)
		if err != nil {
			engineError(c, err)
			return
		}
		c.JSON(http.StatusOK, exam)
	default:
		c.JSON(http.StatusOK, gin.H{"status": "pending"})
	}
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

func (h *ExamEngineHandler) Certificates(c *gin.Context) {
	items, err := h.service.CertificatesByUser(c, mustClaims(c).UserID)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ExamEngineHandler) AdminCertificates(c *gin.Context) {
	claims := mustClaims(c)
	items, err := h.service.Certificates(c, claims.UserID, string(claims.Role))
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ExamEngineHandler) PublicCertificate(c *gin.Context) {
	cert, err := h.service.PublicCertificate(c, c.Param("certificateNo"))
	if err != nil {
		engineError(c, examengine.ErrNotFound)
		return
	}
	cert.VerifyURL = strings.TrimRight(h.config.FrontendURL, "/") + "/certificates/verify/" + cert.CertificateNo
	c.JSON(http.StatusOK, cert)
}

func (h *ExamEngineHandler) DownloadCertificatePDF(c *gin.Context) {
	cert, err := h.service.CertificateByID(c, c.Param("id"), mustClaims(c).UserID)
	if err != nil {
		engineError(c, examengine.ErrNotFound)
		return
	}
	verifyURL := strings.TrimRight(h.config.FrontendURL, "/") + "/certificates/verify/" + cert.CertificateNo
	filename := fmt.Sprintf("certificate-%s.pdf", cert.CertificateNo)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/pdf", examengine.CertificatePDF(cert, verifyURL))
}

func (h *ExamEngineHandler) LogViolation(c *gin.Context) {
	var body examengine.ViolationInput
	if c.ShouldBindJSON(&body) != nil {
		problem(c, http.StatusBadRequest, "invalid_request", "Invalid violation payload.")
		return
	}
	summary, err := h.service.LogViolation(c, c.Param("id"), mustClaims(c).UserID, body)
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusCreated, summary)
}
func (h *ExamEngineHandler) ViolationReports(c *gin.Context) {
	claims := mustClaims(c)
	items, err := h.service.ViolationReports(c, claims.UserID, string(claims.Role))
	if err != nil {
		engineError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func engineError(c *gin.Context, err error) {
	if errors.Is(err, examengine.ErrNotFound) {
		problem(c, http.StatusNotFound, "not_found", "Attempt not found.")
		return
	}
	if strings.Contains(err.Error(), "outside schedule") || strings.Contains(err.Error(), "not enrolled") || strings.Contains(err.Error(), "no questions") || strings.Contains(err.Error(), "payment required") || strings.Contains(err.Error(), "invalid violation") {
		problem(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	slog.Error("exam engine handler error", "error", err, "path", c.Request.URL.Path)
	problem(c, http.StatusInternalServerError, "internal_error", "Server error.")
}
