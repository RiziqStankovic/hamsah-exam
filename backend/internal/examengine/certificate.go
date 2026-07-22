package examengine

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

func (s *PostgresStore) EnsureCertificateForAttempt(ctx context.Context, attemptID string) (Certificate, error) {
	var cert Certificate
	for i := 0; i < 4; i++ {
		no := certificateNo()
		err := s.pool.QueryRow(ctx, `INSERT INTO exam_certificates(exam_id,attempt_id,participant_id,certificate_no,score,status)
		SELECT a.exam_id,a.id,a.participant_id,$2,COALESCE(a.score,0),'issued' FROM exam_attempts a WHERE a.id=$1 AND a.status='submitted' AND a.passed IS TRUE
		ON CONFLICT(attempt_id) DO UPDATE SET attempt_id=EXCLUDED.attempt_id
		RETURNING id::text,exam_id::text,attempt_id::text,participant_id::text,certificate_no,score::float8,status,verify_url,file_url,issued_at`, attemptID, no).
			Scan(&cert.ID, &cert.ExamID, &cert.AttemptID, &cert.ParticipantID, &cert.CertificateNo, &cert.Score, &cert.Status, &cert.VerifyURL, &cert.FileURL, &cert.IssuedAt)
		if err == nil {
			return s.certificateByNo(ctx, cert.CertificateNo, true)
		}
		if !strings.Contains(err.Error(), "duplicate key") {
			return Certificate{}, err
		}
	}
	return Certificate{}, fmt.Errorf("failed to generate unique certificate number")
}

func (s *PostgresStore) CertificateByID(ctx context.Context, id, user string) (Certificate, error) {
	return scanCertificate(s.pool.QueryRow(ctx, certificateSelect+` WHERE c.id=$1 AND c.participant_id=$2`, id, user))
}

func (s *PostgresStore) CertificatesByUser(ctx context.Context, user string) ([]Certificate, error) {
	rows, err := s.pool.Query(ctx, certificateSelect+` WHERE c.participant_id=$1 ORDER BY c.issued_at DESC`, user)
	if err != nil {
		return nil, err
	}
	return scanCertificates(rows)
}

func (s *PostgresStore) Certificates(ctx context.Context, viewerID, role string) ([]Certificate, error) {
	rows, err := s.pool.Query(ctx, certificateSelect+` WHERE ($2 <> 'teacher' OR e.created_by=$1) ORDER BY c.issued_at DESC`, viewerID, role)
	if err != nil {
		return nil, err
	}
	return scanCertificates(rows)
}

func (s *PostgresStore) PublicCertificate(ctx context.Context, no string) (Certificate, error) {
	return s.certificateByNo(ctx, no, false)
}

func (s *PostgresStore) certificateByNo(ctx context.Context, no string, includeRevoked bool) (Certificate, error) {
	query := certificateSelect + ` WHERE c.certificate_no=$1`
	if !includeRevoked {
		query += ` AND c.status='issued'`
	}
	return scanCertificate(s.pool.QueryRow(ctx, query, no))
}

const certificateSelect = `SELECT c.id::text,c.exam_id::text,c.attempt_id::text,c.participant_id::text,u.full_name,u.email,COALESCE(NULLIF(e.title_id,''),NULLIF(e.title_en,''),e.title_ar),c.score::float8,c.certificate_no,c.status,c.verify_url,c.file_url,c.issued_at FROM exam_certificates c JOIN exams e ON e.id=c.exam_id JOIN users u ON u.id=c.participant_id`

type scanner interface{ Scan(...any) error }

func scanCertificate(row scanner) (Certificate, error) {
	var c Certificate
	err := row.Scan(&c.ID, &c.ExamID, &c.AttemptID, &c.ParticipantID, &c.ParticipantName, &c.ParticipantEmail, &c.ExamTitle, &c.Score, &c.CertificateNo, &c.Status, &c.VerifyURL, &c.FileURL, &c.IssuedAt)
	return c, err
}

func scanCertificates(rows interface {
	Close()
	Next() bool
	Scan(...any) error
	Err() error
}) ([]Certificate, error) {
	defer rows.Close()
	items := []Certificate{}
	for rows.Next() {
		c, err := scanCertificate(rows)
		if err != nil {
			return items, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func certificateNo() string {
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("HMEX-CERT-%s-%s", time.Now().Format("20060102"), strings.ToUpper(hex.EncodeToString(buf)))
}

func CertificatePDF(cert Certificate, verifyURL string) []byte {
	student := cert.ParticipantName
	if student == "" {
		student = "Peserta Hamasah"
	}
	exam := cert.ExamTitle
	if exam == "" {
		exam = "Ujian Hamasah"
	}
	dateText := cert.IssuedAt.Format("02 Jan 2006")
	scoreText := fmt.Sprintf("Score %.2f", cert.Score)
	qrOps := pdfQRCode(verifyURL, 666, 124, 68)
	stream := strings.Join([]string{
		"q",
		"0.95 0.95 0.95 rg 0 0 842 595 re f",
		"0.99 0.98 0.92 rg 36 36 770 523 re f",
		"0.03 0.16 0.23 RG 6 w 52 52 738 491 re S",
		"0.84 0.68 0.18 RG 2 w 74 74 694 447 re S",
		pdfTextFit(2, 34, 474, 520, "Certificate of Completion"),
		pdfTextFit(2, 11, 450, 610, "Verified by Hamasah Examination System"),
		pdfTextFit(0, 10, 426, 620, "Certificate No. "+cert.CertificateNo),
		pdfText(0, 13, 368, scoreText),
		pdfTextFit(1, 24, 325, 560, exam),
		pdfText(0, 13, 286, "for successfully passing"),
		pdfTextFit(1, 34, 238, 560, student),
		pdfTextFit(0, 13, 191, 500, "This certificate is proudly presented to"),
		pdfTextFit(0, 22, 142, 500, "HAMASAH INTERNATIONAL"),
		qrOps,
		"BT /F1 7 Tf 0.04 0.18 0.26 rg 672 114 Td (Scan to verify) Tj ET",
		"BT /F1 6 Tf 0.04 0.18 0.26 rg 650 106 Td (" + pdfEscape(shortCertificateNo(cert.CertificateNo)) + ") Tj ET",
		"BT /F1 7 Tf 0.04 0.18 0.26 rg 656 94 Td (Issued on " + pdfEscape(dateText) + ") Tj ET",
		"Q",
	}, "\n")
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 842 595] /Resources << /Font << /F1 4 0 R /F2 5 0 R /F3 6 0 R >> >> /Contents 7 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Times-Italic >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
	}
	var builder strings.Builder
	builder.WriteString("%PDF-1.4\n")
	offsets := make([]int, 0, len(objects)+1)
	offsets = append(offsets, 0)
	for i, obj := range objects {
		offsets = append(offsets, builder.Len())
		builder.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", i+1, obj))
	}
	xref := builder.Len()
	builder.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(objects)+1))
	for i := 1; i < len(offsets); i++ {
		builder.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	builder.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(objects)+1, xref))
	return []byte(builder.String())
}

func WriteCertificateLocal(ctx context.Context, uploadDir string, cert Certificate, verifyURL string) string {
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	dir := filepath.Join(uploadDir, "certificates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		slog.WarnContext(ctx, "failed to create certificate directory", "error", err)
		return ""
	}
	filename := fmt.Sprintf("certificate-%s.pdf", cert.CertificateNo)
	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, CertificatePDF(cert, verifyURL), 0o644); err != nil {
		slog.WarnContext(ctx, "failed to write certificate pdf", "error", err)
		return ""
	}
	return "/media/certificates/" + filename
}

func pdfText(font int, size int, y int, text string) string {
	return pdfTextFit(font, size, y, 702, text)
}

func pdfTextFit(font int, size int, y int, maxWidth int, text string) string {
	width := pdfApproxTextWidth(font, text, size)
	for width > maxWidth && size > 8 {
		size--
		width = pdfApproxTextWidth(font, text, size)
	}
	x := (842 - width) / 2
	if x < 70 {
		x = 70
	}
	return fmt.Sprintf("BT /F%d %d Tf 0.04 0.18 0.26 rg %d %d Td (%s) Tj ET", font+1, size, x, y, pdfEscape(text))
}

func pdfApproxTextWidth(font int, text string, size int) int {
	width := 0.0
	for _, char := range text {
		width += pdfApproxCharWidth(font, char)
	}
	return int(width * float64(size))
}

func pdfApproxCharWidth(font int, char rune) float64 {
	if char == ' ' {
		return 0.28
	}
	if char >= '0' && char <= '9' {
		return 0.56
	}
	if char >= 'A' && char <= 'Z' {
		if char == 'I' {
			return 0.28
		}
		if char == 'M' || char == 'W' {
			return 0.86
		}
		return 0.67
	}
	if char >= 'a' && char <= 'z' {
		if char == 'i' || char == 'l' || char == 'j' || char == 't' {
			return 0.28
		}
		if char == 'm' || char == 'w' {
			return 0.78
		}
		return 0.5
	}
	if font == 2 {
		return 0.45
	}
	return 0.34
}

func shortCertificateNo(value string) string {
	if len(value) <= 24 {
		return value
	}
	return value[:12] + "..." + value[len(value)-9:]
}

func pdfQRCode(value string, x int, y int, size int) string {
	qr, err := qrcode.New(value, qrcode.Medium)
	if err != nil {
		return ""
	}
	bitmap := qr.Bitmap()
	if len(bitmap) == 0 {
		return ""
	}
	cell := float64(size) / float64(len(bitmap))
	var builder strings.Builder
	builder.WriteString("1 1 1 rg ")
	builder.WriteString(fmt.Sprintf("%d %d %d %d re f\n", x-4, y-4, size+8, size+8))
	builder.WriteString("0.03 0.16 0.23 rg\n")
	for row, cells := range bitmap {
		for col, dark := range cells {
			if !dark {
				continue
			}
			rx := float64(x) + float64(col)*cell
			ry := float64(y+size) - float64(row+1)*cell
			builder.WriteString(fmt.Sprintf("%.2f %.2f %.2f %.2f re f\n", rx, ry, cell+0.04, cell+0.04))
		}
	}
	return builder.String()
}

func pdfEscape(value string) string {
	var b bytes.Buffer
	for _, r := range value {
		if r > 255 {
			b.WriteRune('?')
			continue
		}
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '(':
			b.WriteString(`\(`)
		case ')':
			b.WriteString(`\)`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
