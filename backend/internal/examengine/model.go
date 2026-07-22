package examengine

import (
	"encoding/json"
	"time"
)

type Status string

const (
	StatusProgress  Status = "in_progress"
	StatusSubmitted Status = "submitted"
	StatusExpired   Status = "expired"
)

type CatalogExam struct {
	ID                     string     `json:"id"`
	EnrollmentID           *string    `json:"enrollment_id,omitempty"`
	GatewayOrderID         *string    `json:"gateway_order_id,omitempty"`
	GatewayToken           *string    `json:"gateway_token,omitempty"`
	PaymentRedirectURL     *string    `json:"payment_redirect_url,omitempty"`
	TitleAR                string     `json:"title_ar"`
	TitleEN                string     `json:"title_en"`
	TitleID                string     `json:"title_id"`
	Description            string     `json:"description"`
	CoverImageURL          string     `json:"cover_image_url"`
	DurationMinutes        int        `json:"duration_minutes"`
	PassingGrade           float64    `json:"passing_grade"`
	PriceCents             int64      `json:"price_cents"`
	AmountCents            int64      `json:"amount_cents"`
	ParticipantQuota       *int       `json:"participant_quota,omitempty"`
	Mode                   string     `json:"mode"`
	ScheduledStartAt       *time.Time `json:"scheduled_start_at,omitempty"`
	ScheduledEndAt         *time.Time `json:"scheduled_end_at,omitempty"`
	ViolationFlagThreshold int        `json:"violation_flag_threshold"`
	QuestionCount          int        `json:"question_count"`
	Enrolled               bool       `json:"enrolled"`
	EnrollmentStatus       *string    `json:"enrollment_status,omitempty"`
	PaymentStatus          *string    `json:"payment_status,omitempty"`
	CanStart               bool       `json:"can_start"`
	StartBlockedReason     string     `json:"start_blocked_reason,omitempty"`
	AttemptID              *string    `json:"attempt_id,omitempty"`
	AttemptStatus          *string    `json:"attempt_status,omitempty"`
	AttemptScore           *float64   `json:"attempt_score,omitempty"`
	AttemptPassed          *bool      `json:"attempt_passed,omitempty"`
	AttemptCount           int        `json:"attempt_count"`
}

type Attempt struct {
	ID                     string     `json:"id"`
	ExamID                 string     `json:"exam_id"`
	Status                 Status     `json:"status"`
	StartedAt              time.Time  `json:"started_at"`
	EndsAt                 time.Time  `json:"ends_at"`
	SubmittedAt            *time.Time `json:"submitted_at,omitempty"`
	Score                  *float64   `json:"score,omitempty"`
	Passed                 *bool      `json:"passed,omitempty"`
	ViolationFlagThreshold int        `json:"violation_flag_threshold"`
	ServerTime             time.Time  `json:"server_time"`
}

type AttemptHistory struct {
	ID              string     `json:"id"`
	ExamID          string     `json:"exam_id"`
	TitleAR         string     `json:"title_ar"`
	TitleEN         string     `json:"title_en"`
	TitleID         string     `json:"title_id"`
	Status          Status     `json:"status"`
	StartedAt       time.Time  `json:"started_at"`
	EndsAt          time.Time  `json:"ends_at"`
	SubmittedAt     *time.Time `json:"submitted_at,omitempty"`
	Score           *float64   `json:"score,omitempty"`
	Passed          *bool      `json:"passed,omitempty"`
	AttemptNumber   int        `json:"attempt_number"`
	DurationMinutes int        `json:"duration_minutes"`
}

type AttemptQuestion struct {
	ID       string          `json:"id"`
	Position int             `json:"position"`
	Points   float64         `json:"points"`
	Snapshot json.RawMessage `json:"snapshot"`
}

type AttemptDetail struct {
	Attempt   Attempt           `json:"attempt"`
	Questions []AttemptQuestion `json:"questions"`
	Answers   json.RawMessage   `json:"answers"`
}

type ViolationType string

const (
	ViolationTabSwitch        ViolationType = "tab_switch"
	ViolationWindowBlur       ViolationType = "window_blur"
	ViolationFullscreenExit   ViolationType = "fullscreen_exit"
	ViolationCopy             ViolationType = "copy"
	ViolationCut              ViolationType = "cut"
	ViolationPaste            ViolationType = "paste"
	ViolationContextMenu      ViolationType = "context_menu"
	ViolationDevtoolsShortcut ViolationType = "devtools_shortcut"
	ViolationPrintShortcut    ViolationType = "print_shortcut"
)

type ViolationInput struct {
	Type     ViolationType   `json:"type"`
	Note     string          `json:"note"`
	Metadata json.RawMessage `json:"metadata"`
}

type ViolationSummary struct {
	AttemptID     string         `json:"attempt_id"`
	Total         int            `json:"total"`
	ByType        map[string]int `json:"by_type"`
	Flagged       bool           `json:"flagged"`
	FlagThreshold int            `json:"flag_threshold"`
}

type ViolationReport struct {
	AttemptID        string     `json:"attempt_id"`
	ExamID           string     `json:"exam_id"`
	ExamTitle        string     `json:"exam_title"`
	ParticipantID    string     `json:"participant_id"`
	ParticipantName  string     `json:"participant_name"`
	ParticipantEmail string     `json:"participant_email"`
	AttemptStatus    Status     `json:"attempt_status"`
	StartedAt        time.Time  `json:"started_at"`
	SubmittedAt      *time.Time `json:"submitted_at,omitempty"`
	Total            int        `json:"total"`
	TabSwitch        int        `json:"tab_switch"`
	WindowBlur       int        `json:"window_blur"`
	FullscreenExit   int        `json:"fullscreen_exit"`
	BlockedAction    int        `json:"blocked_action"`
	Flagged          bool       `json:"flagged"`
	Notes            string     `json:"notes"`
	LastOccurredAt   time.Time  `json:"last_occurred_at"`
}

type Certificate struct {
	ID               string    `json:"id"`
	ExamID           string    `json:"exam_id"`
	AttemptID        string    `json:"attempt_id"`
	ParticipantID    string    `json:"participant_id"`
	ParticipantName  string    `json:"participant_name"`
	ParticipantEmail string    `json:"participant_email"`
	ExamTitle        string    `json:"exam_title"`
	Score            float64   `json:"score"`
	CertificateNo    string    `json:"certificate_no"`
	Status           string    `json:"status"`
	VerifyURL        string    `json:"verify_url"`
	FileURL          string    `json:"file_url"`
	IssuedAt         time.Time `json:"issued_at"`
}

type CatalogPage struct {
	Items                []CatalogExam `json:"items"`
	Total, Limit, Offset int           `json:"total","limit","offset"`
}
