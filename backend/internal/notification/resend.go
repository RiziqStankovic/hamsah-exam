package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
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
	if r.apiKey == "" {
		return errors.New("resend api key is not configured")
	}
	subject := "Kode OTP Hamasah Exam"
	title := "Verifikasi Email"
	description := "Gunakan kode ini untuk memverifikasi email akun Hamasah Exam Anda."
	if purpose == "reset_password" {
		title = "Reset Password"
		description = "Gunakan kode ini untuk mengatur ulang password akun Hamasah Exam Anda."
	}
	name := html.EscapeString(fullName)
	if name == "" {
		name = "Peserta Hamasah"
	}
	emailHTML := fmt.Sprintf(`
		<div style="margin:0;padding:32px;background:#f5f7f9;font-family:Arial,sans-serif;color:#122f40">
			<div style="max-width:520px;margin:0 auto;background:#ffffff;border-radius:18px;overflow:hidden;border:1px solid #e2e8f0">
				<div style="background:#0876a6;padding:24px 28px;color:#ffffff">
					<div style="font-size:18px;font-weight:800">Hamasah International</div>
					<div style="margin-top:6px;font-size:13px;opacity:.85">Exam Platform</div>
				</div>
				<div style="padding:28px">
					<p style="margin:0 0 12px;line-height:1.7;color:#536779">Assalamu'alaikum %s,</p>
					<h2 style="margin:0;font-size:26px;line-height:1.2;color:#112f3f">%s</h2>
					<p style="margin:14px 0 0;line-height:1.7;color:#536779">%s</p>
					<div style="margin:24px 0;padding:18px;border-radius:14px;background:#d7f0ff;text-align:center">
						<div style="font-size:34px;font-weight:800;letter-spacing:10px;color:#07567c">%s</div>
					</div>
					<p style="margin:0;line-height:1.7;color:#536779">Kode berlaku terbatas dan maksimal 5 percobaan. Jika kode salah 5 kali, tunggu 1 jam sebelum mencoba lagi.</p>
					<p style="margin:12px 0 0;line-height:1.7;color:#536779">Abaikan email ini jika Anda tidak meminta kode.</p>
				</div>
			</div>
		</div>
	`, name, title, description, code)
	body := map[string]any{"from": r.from, "to": []string{email}, "subject": subject, "html": emailHTML}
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
		bytes, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		if len(bytes) == 0 {
			return fmt.Errorf("resend returned status %d", response.StatusCode)
		}
		return fmt.Errorf("resend returned status %d: %s", response.StatusCode, string(bytes))
	}
	return nil
}
