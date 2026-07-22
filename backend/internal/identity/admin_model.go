package identity

type AdminStats struct {
	TotalParticipants       int `json:"total_participants"`
	ActiveParticipants      int `json:"active_participants"`
	PendingParticipants     int `json:"pending_participants"`
	SuspendedParticipants   int `json:"suspended_participants"`
	EnrolledParticipants    int `json:"enrolled_participants"`
	NotEnrolledParticipants int `json:"not_enrolled_participants"`
	ActiveEnrollments       int `json:"active_enrollments"`
	PublishedExams          int `json:"published_exams"`
	ActiveAttempts          int `json:"active_attempts"`
	SubmittedAttempts       int `json:"submitted_attempts"`
	PassedAttempts          int `json:"passed_attempts"`
	FailedAttempts          int `json:"failed_attempts"`
	RemedialParticipants    int `json:"remedial_participants"`
	RemedialPendingPayment  int `json:"remedial_pending_payments"`
}

type RunningAttempt struct {
	AttemptID        string `json:"attempt_id"`
	ExamID           string `json:"exam_id"`
	ExamTitle        string `json:"exam_title"`
	ParticipantID    string `json:"participant_id"`
	ParticipantName  string `json:"participant_name"`
	ParticipantEmail string `json:"participant_email"`
	StartedAt        string `json:"started_at"`
	EndsAt           string `json:"ends_at"`
}

type ExamReportRow struct {
	AttemptID        string   `json:"attempt_id"`
	ExamID           string   `json:"exam_id"`
	ExamTitle        string   `json:"exam_title"`
	ParticipantID    string   `json:"participant_id"`
	ParticipantName  string   `json:"participant_name"`
	ParticipantEmail string   `json:"participant_email"`
	AttemptNumber    int      `json:"attempt_number"`
	Status           string   `json:"status"`
	StartedAt        string   `json:"started_at"`
	EndsAt           string   `json:"ends_at"`
	SubmittedAt      *string  `json:"submitted_at,omitempty"`
	Score            *float64 `json:"score,omitempty"`
	Passed           *bool    `json:"passed,omitempty"`
	PaymentStatus    string   `json:"payment_status"`
	AmountCents      int64    `json:"amount_cents"`
	CreatedByID      string   `json:"created_by_id"`
	CreatedByName    string   `json:"created_by_name"`
	FinalScore       *float64 `json:"final_score,omitempty"`
	IsRemedial       bool     `json:"is_remedial"`
}

type SettingsSummary struct {
	AppName       string `json:"app_name"`
	Storage       string `json:"storage"`
	PaymentMode   string `json:"payment_mode"`
	AutoMigrate   bool   `json:"auto_migrate"`
	UploadEnabled bool   `json:"upload_enabled"`
}
