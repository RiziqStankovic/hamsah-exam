package identity

import "time"

type Role string

const (
	RoleSuperAdmin  Role = "super_admin"
	RoleAdmin       Role = "admin"
	RoleTeacher     Role = "teacher"
	RoleProctor     Role = "proctor"
	RoleParticipant Role = "participant"
)

type User struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	FullName        string     `json:"full_name"`
	Role            Role       `json:"role"`
	Status          string     `json:"status"`
	PreferredLocale string     `json:"preferred_locale"`
	PhoneNumber     string     `json:"phone_number,omitempty"`
	Gender          string     `json:"gender,omitempty"`
	BirthDate       *time.Time `json:"birth_date,omitempty"`
	Address         string     `json:"address,omitempty"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	PasswordHash    string     `json:"-"`
}

type ParticipantSummary struct {
	User
	EnrollmentCount int        `json:"enrollment_count"`
	AttemptCount    int        `json:"attempt_count"`
	LastAttemptAt   *time.Time `json:"last_attempt_at,omitempty"`
}

type ParticipantDetail struct {
	ParticipantSummary
	ActiveEnrollmentCount int `json:"active_enrollment_count"`
	PassedAttemptCount    int `json:"passed_attempt_count"`
}

type ParticipantFilter struct {
	Search string
	Status string
	Limit  int
	Offset int
}

type ParticipantPage struct {
	Items                []ParticipantSummary `json:"items"`
	Total, Limit, Offset int                  `json:"total","limit","offset"`
}

type Session struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	User         User   `json:"user"`
}

type Claims struct {
	UserID    string
	Role      Role
	SessionID string
}
