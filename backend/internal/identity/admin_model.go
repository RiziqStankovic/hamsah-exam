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

type SettingsSummary struct {
	AppName       string `json:"app_name"`
	Storage       string `json:"storage"`
	PaymentMode   string `json:"payment_mode"`
	AutoMigrate   bool   `json:"auto_migrate"`
	UploadEnabled bool   `json:"upload_enabled"`
}
