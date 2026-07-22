package exambuilder

import "time"

type Mode string
type Status string

const (
	ModeScheduled Mode   = "scheduled"
	ModeAnytime   Mode   = "anytime"
	StatusDraft   Status = "draft"
	StatusPub     Status = "published"
	StatusClosed  Status = "closed"
	StatusArchive Status = "archived"
)

type Exam struct {
	ID                     string     `json:"id"`
	TitleAR                string     `json:"title_ar"`
	TitleEN                string     `json:"title_en"`
	TitleID                string     `json:"title_id"`
	Description            string     `json:"description"`
	CoverImageURL          string     `json:"cover_image_url"`
	DurationMinutes        int        `json:"duration_minutes"`
	PassingGrade           float64    `json:"passing_grade"`
	PriceCents             int64      `json:"price_cents"`
	ParticipantQuota       *int       `json:"participant_quota,omitempty"`
	Mode                   Mode       `json:"mode"`
	ScheduledStartAt       *time.Time `json:"scheduled_start_at,omitempty"`
	ScheduledEndAt         *time.Time `json:"scheduled_end_at,omitempty"`
	Status                 Status     `json:"status"`
	RandomizeQuestions     bool       `json:"randomize_questions"`
	RandomizeOptions       bool       `json:"randomize_options"`
	ViolationFlagThreshold int        `json:"violation_flag_threshold"`
	QuestionCount          int        `json:"question_count"`
	CreatedBy              string     `json:"created_by"`
	UpdatedBy              string     `json:"updated_by"`
	SourceExamID           *string    `json:"source_exam_id,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	ArchivedAt             *time.Time `json:"archived_at,omitempty"`
}

type ExamQuestion struct {
	QuestionID string  `json:"question_id"`
	Position   int     `json:"position"`
	Points     float64 `json:"points"`
}

type Input struct {
	TitleAR                string          `json:"title_ar"`
	TitleEN                string          `json:"title_en"`
	TitleID                string          `json:"title_id"`
	Description            string          `json:"description"`
	CoverImageURL          string          `json:"cover_image_url"`
	DurationMinutes        int             `json:"duration_minutes"`
	PassingGrade           float64         `json:"passing_grade"`
	PriceCents             int64           `json:"price_cents"`
	ParticipantQuota       *int            `json:"participant_quota"`
	Mode                   Mode            `json:"mode"`
	ScheduledStartAt       *time.Time      `json:"scheduled_start_at"`
	ScheduledEndAt         *time.Time      `json:"scheduled_end_at"`
	Status                 Status          `json:"status"`
	RandomizeQuestions     bool            `json:"randomize_questions"`
	RandomizeOptions       bool            `json:"randomize_options"`
	ViolationFlagThreshold int             `json:"violation_flag_threshold"`
	Questions              []ExamQuestion  `json:"questions"`
	AutoSelect             AutoSelectInput `json:"auto_select"`
}

type AutoSelectInput struct {
	Enabled    bool   `json:"enabled"`
	CategoryID string `json:"category_id"`
	Difficulty string `json:"difficulty"`
	Type       string `json:"type"`
	Count      int    `json:"count"`
}

type PreviewQuestion struct {
	ID, Stem, Type, Difficulty, CategoryID string
	Position                               int
	Points                                 float64
}
type Preview struct {
	Exam      Exam              `json:"exam"`
	Questions []PreviewQuestion `json:"questions"`
}

type Filter struct {
	Search, Status, CreatedBy string
	Limit, Offset             int
}
type Page struct {
	Items                []Exam `json:"items"`
	Total, Limit, Offset int    `json:"total,omitempty"`
}
