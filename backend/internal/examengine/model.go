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
	ID                 string     `json:"id"`
	TitleAR            string     `json:"title_ar"`
	TitleEN            string     `json:"title_en"`
	TitleID            string     `json:"title_id"`
	Description        string     `json:"description"`
	CoverImageURL      string     `json:"cover_image_url"`
	DurationMinutes    int        `json:"duration_minutes"`
	PassingGrade       float64    `json:"passing_grade"`
	PriceCents         int64      `json:"price_cents"`
	ParticipantQuota   *int       `json:"participant_quota,omitempty"`
	Mode               string     `json:"mode"`
	ScheduledStartAt   *time.Time `json:"scheduled_start_at,omitempty"`
	ScheduledEndAt     *time.Time `json:"scheduled_end_at,omitempty"`
	QuestionCount      int        `json:"question_count"`
	Enrolled           bool       `json:"enrolled"`
	EnrollmentStatus   *string    `json:"enrollment_status,omitempty"`
	PaymentStatus      *string    `json:"payment_status,omitempty"`
	CanStart           bool       `json:"can_start"`
	StartBlockedReason string     `json:"start_blocked_reason,omitempty"`
	AttemptID          *string    `json:"attempt_id,omitempty"`
	AttemptStatus      *string    `json:"attempt_status,omitempty"`
	AttemptScore       *float64   `json:"attempt_score,omitempty"`
	AttemptPassed      *bool      `json:"attempt_passed,omitempty"`
	AttemptCount       int        `json:"attempt_count"`
}

type Attempt struct {
	ID          string     `json:"id"`
	ExamID      string     `json:"exam_id"`
	Status      Status     `json:"status"`
	StartedAt   time.Time  `json:"started_at"`
	EndsAt      time.Time  `json:"ends_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	Score       *float64   `json:"score,omitempty"`
	Passed      *bool      `json:"passed,omitempty"`
	ServerTime  time.Time  `json:"server_time"`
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

type CatalogPage struct {
	Items                []CatalogExam `json:"items"`
	Total, Limit, Offset int           `json:"total","limit","offset"`
}
