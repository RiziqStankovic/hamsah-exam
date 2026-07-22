package httpapi

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hamasah-international/hamasah-exam/backend/internal/config"
	"github.com/hamasah-international/hamasah-exam/backend/internal/examengine"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
)

type midtransClient struct {
	serverKey   string
	snapBaseURL string
	apiBaseURL  string
}

type midtransSnapResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

type midtransStatusResponse struct {
	OrderID           string `json:"order_id"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
}

func newMidtransClient(cfg config.Config) midtransClient {
	snapBaseURL := "https://app.sandbox.midtrans.com"
	apiBaseURL := "https://api.sandbox.midtrans.com"
	if cfg.MidtransIsProduction {
		snapBaseURL = "https://app.midtrans.com"
		apiBaseURL = "https://api.midtrans.com"
	}
	if cfg.MidtransSnapBaseURL != "" {
		snapBaseURL = cfg.MidtransSnapBaseURL
	}
	if cfg.MidtransAPIBaseURL != "" {
		apiBaseURL = cfg.MidtransAPIBaseURL
	}
	return midtransClient{serverKey: cfg.MidtransServerKey, snapBaseURL: strings.TrimRight(snapBaseURL, "/"), apiBaseURL: strings.TrimRight(apiBaseURL, "/")}
}

func (c midtransClient) createSnapTransaction(orderID string, grossAmount int64, exam examengine.CatalogExam, user identity.User) (midtransSnapResponse, error) {
	if strings.TrimSpace(c.serverKey) == "" {
		return midtransSnapResponse{}, errors.New("midtrans server key belum dikonfigurasi")
	}
	title := exam.TitleID
	if title == "" {
		title = exam.TitleEN
	}
	if title == "" {
		title = exam.TitleAR
	}
	payload := map[string]any{
		"transaction_details": map[string]any{"order_id": orderID, "gross_amount": grossAmount},
		"customer_details":    map[string]any{"first_name": user.FullName, "email": user.Email},
		"item_details": []map[string]any{{
			"id":       exam.ID,
			"name":     title,
			"price":    grossAmount,
			"quantity": 1,
		}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return midtransSnapResponse{}, err
	}
	req, err := http.NewRequest(http.MethodPost, c.snapBaseURL+"/snap/v1/transactions", bytes.NewReader(body))
	if err != nil {
		return midtransSnapResponse{}, err
	}
	req.SetBasicAuth(c.serverKey, "")
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return midtransSnapResponse{}, err
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return midtransSnapResponse{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return midtransSnapResponse{}, fmt.Errorf("midtrans error: status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	var snap midtransSnapResponse
	if err := json.Unmarshal(respBytes, &snap); err != nil {
		return midtransSnapResponse{}, err
	}
	if snap.Token == "" || snap.RedirectURL == "" {
		return midtransSnapResponse{}, errors.New("midtrans response tidak lengkap")
	}
	return snap, nil
}

func (c midtransClient) transactionStatus(orderID string) (midtransStatusResponse, error) {
	if strings.TrimSpace(c.serverKey) == "" {
		return midtransStatusResponse{}, errors.New("midtrans server key belum dikonfigurasi")
	}
	req, err := http.NewRequest(http.MethodGet, c.apiBaseURL+"/v2/"+orderID+"/status", nil)
	if err != nil {
		return midtransStatusResponse{}, err
	}
	req.SetBasicAuth(c.serverKey, "")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return midtransStatusResponse{}, err
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return midtransStatusResponse{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return midtransStatusResponse{}, fmt.Errorf("midtrans status error: status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	var status midtransStatusResponse
	if err := json.Unmarshal(respBytes, &status); err != nil {
		return midtransStatusResponse{}, err
	}
	return status, nil
}

func validMidtransSignature(orderID string, statusCode string, grossAmount string, serverKey string, signature string) bool {
	if serverKey == "" || signature == "" {
		return false
	}
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return strings.EqualFold(hex.EncodeToString(sum[:]), signature)
}

func isMidtransPaid(transactionStatus string, fraudStatus string) bool {
	return transactionStatus == "settlement" || (transactionStatus == "capture" && (fraudStatus == "" || fraudStatus == "accept"))
}

func isMidtransFailed(transactionStatus string) bool {
	return transactionStatus == "deny" || transactionStatus == "cancel" || transactionStatus == "expire" || transactionStatus == "failure"
}
