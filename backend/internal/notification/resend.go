package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"time"
)

type Resend struct {
	apiKey, from string
	client       *http.Client
}

func NewResend(apiKey, from string) *Resend {
	return &Resend{apiKey: apiKey, from: from, client: &http.Client{Timeout: 15 * time.Second}}
}

func (r *Resend) SendOTP(ctx context.Context, email, fullName, purpose, code string) error {
	subject := "Verifikasi akun Hamasah Exam"
	action := "verifikasi akun"
	if purpose == "reset_password" {
		subject = "Reset password Hamasah Exam"
		action = "reset password"
	}
	body := map[string]any{"from": r.from, "to": []string{email}, "subject": subject, "html": fmt.Sprintf(`<div style="font-family:Arial,sans-serif;color:#112f3f"><h2>Hamasah Exam</h2><p>Assalamu'alaikum %s,</p><p>Kode %s Anda:</p><p style="font-size:28px;font-weight:700;letter-spacing:8px">%s</p><p>Kode berlaku terbatas dan tidak boleh diberikan kepada siapa pun.</p></div>`, html.EscapeString(fullName), action, code)}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("Content-Type", "application/json")
	response, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("resend returned status %d", response.StatusCode)
	}
	return nil
}
