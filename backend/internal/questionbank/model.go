package questionbank

import (
	"encoding/json"
	"time"
)

type QuestionType string

const (
	TypeSingle    QuestionType = "single_answer"
	TypeMultiple  QuestionType = "multiple_answer"
	TypeTrueFalse QuestionType = "true_false"
	TypeMatching  QuestionType = "matching"
	TypeOrdering  QuestionType = "ordering"
)

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

type Category struct {
	ID        string    `json:"id"`
	ParentID  *string   `json:"parent_id,omitempty"`
	Slug      string    `json:"slug"`
	NameAR    string    `json:"name_ar"`
	NameEN    string    `json:"name_en"`
	NameID    string    `json:"name_id"`
	IsActive  bool      `json:"is_active"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type Option struct {
	ID              string `json:"id"`
	Text            string `json:"text"`
	ImageURL        string `json:"image_url,omitempty"`
	IsCorrect       bool   `json:"is_correct,omitempty"`
	MatchText       string `json:"match_text,omitempty"`
	CorrectPosition *int   `json:"correct_position,omitempty"`
}
type Question struct {
	ID               string       `json:"id"`
	CategoryID       string       `json:"category_id"`
	Type             QuestionType `json:"type"`
	Difficulty       Difficulty   `json:"difficulty"`
	Status           string       `json:"status"`
	Language         string       `json:"language"`
	Stem             string       `json:"stem"`
	StemImageURL     string       `json:"stem_image_url,omitempty"`
	Explanation      string       `json:"explanation"`
	Weight           float64      `json:"weight"`
	Options          []Option     `json:"options"`
	CreatedBy        string       `json:"created_by"`
	UpdatedBy        string       `json:"updated_by"`
	SourceQuestionID *string      `json:"source_question_id,omitempty"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
	ArchivedAt       *time.Time   `json:"archived_at,omitempty"`
}
type CategoryInput struct {
	ParentID *string `json:"parent_id"`
	Slug     string  `json:"slug"`
	NameAR   string  `json:"name_ar"`
	NameEN   string  `json:"name_en"`
	NameID   string  `json:"name_id"`
	IsActive *bool   `json:"is_active"`
}
type QuestionInput struct {
	CategoryID   string       `json:"category_id"`
	Type         QuestionType `json:"type"`
	Difficulty   Difficulty   `json:"difficulty"`
	Language     string       `json:"language"`
	Stem         string       `json:"stem"`
	StemImageURL string       `json:"stem_image_url"`
	Explanation  string       `json:"explanation"`
	Weight       float64      `json:"weight"`
	Options      []Option     `json:"options"`
}
type Filter struct {
	Search, CategoryID, Status, Language string
	Type                                 QuestionType
	Difficulty                           Difficulty
	CreatedBy                            string
	Limit, Offset                        int
}
type Page struct {
	Items  []Question `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}
type AuditLog struct {
	ID         string          `json:"id"`
	EntityType string          `json:"entity_type"`
	EntityID   string          `json:"entity_id"`
	Action     string          `json:"action"`
	ActorID    string          `json:"actor_id"`
	BeforeData json.RawMessage `json:"before_data,omitempty"`
	AfterData  json.RawMessage `json:"after_data,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}
type AuditFilter struct {
	EntityType string
	EntityID   string
	Limit      int
}
