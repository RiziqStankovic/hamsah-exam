package questionbank

import (
	"context"
	"errors"
	"io"

	"github.com/google/uuid"
)

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) Categories(ctx context.Context, all bool) ([]Category, error) {
	return s.store.ListCategories(ctx, all)
}
func (s *Service) CreateCategory(ctx context.Context, input CategoryInput, actor string) (Category, error) {
	if err := ValidateCategory(input); err != nil {
		return Category{}, err
	}
	return s.store.CreateCategory(ctx, input, actor)
}
func (s *Service) UpdateCategory(ctx context.Context, id string, input CategoryInput, actor string) (Category, error) {
	if err := ValidateCategory(input); err != nil {
		return Category{}, err
	}
	return s.store.UpdateCategory(ctx, id, input, actor)
}
func (s *Service) CreateQuestion(ctx context.Context, input QuestionInput, actor string) (Question, error) {
	if err := ValidateQuestion(input); err != nil {
		return Question{}, err
	}
	return s.store.CreateQuestion(ctx, input, actor)
}
func (s *Service) Question(ctx context.Context, id, actor string, all bool) (Question, error) {
	return s.store.Question(ctx, id, actor, all)
}
func (s *Service) Questions(ctx context.Context, filter Filter) (Page, error) {
	if filter.CategoryID != "" {
		if _, err := uuid.Parse(filter.CategoryID); err != nil {
			return Page{}, errors.New("invalid category_id filter")
		}
	}
	if filter.Type != "" && filter.Type != TypeSingle && filter.Type != TypeMultiple && filter.Type != TypeTrueFalse && filter.Type != TypeMatching && filter.Type != TypeOrdering {
		return Page{}, errors.New("invalid type filter")
	}
	if filter.Difficulty != "" && filter.Difficulty != DifficultyEasy && filter.Difficulty != DifficultyMedium && filter.Difficulty != DifficultyHard {
		return Page{}, errors.New("invalid difficulty filter")
	}
	if filter.Status != "" && filter.Status != "active" && filter.Status != "archived" {
		return Page{}, errors.New("invalid status filter")
	}
	if filter.Language != "" && filter.Language != "ar" && filter.Language != "en" && filter.Language != "id" {
		return Page{}, errors.New("invalid language filter")
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.store.ListQuestions(ctx, filter)
}
func (s *Service) UpdateQuestion(ctx context.Context, id string, input QuestionInput, actor string, all bool) (Question, error) {
	if err := ValidateQuestion(input); err != nil {
		return Question{}, err
	}
	return s.store.UpdateQuestion(ctx, id, input, actor, all)
}
func (s *Service) ArchiveQuestion(ctx context.Context, id, actor string, all bool) error {
	return s.store.ArchiveQuestion(ctx, id, actor, all)
}
func (s *Service) UnarchiveQuestion(ctx context.Context, id, actor string, all bool) error {
	return s.store.UnarchiveQuestion(ctx, id, actor, all)
}
func (s *Service) DuplicateQuestion(ctx context.Context, id, actor string, all bool) (Question, error) {
	return s.store.DuplicateQuestion(ctx, id, actor, all)
}
func (s *Service) AuditLogs(ctx context.Context, filter AuditFilter) ([]AuditLog, error) {
	if filter.EntityID != "" {
		if _, err := uuid.Parse(filter.EntityID); err != nil {
			return nil, errors.New("invalid entity_id filter")
		}
	}
	if filter.EntityType != "" && filter.EntityType != "question" && filter.EntityType != "category" {
		return nil, errors.New("invalid entity_type filter")
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	return s.store.AuditLogs(ctx, filter)
}
func (s *Service) ImportPreview(ctx context.Context, reader io.Reader) (ImportPreview, error) {
	categories, err := s.store.ListCategories(ctx, false)
	if err != nil {
		return ImportPreview{}, err
	}
	return ParseExcelImport(reader, categories)
}
func (s *Service) ImportCommit(ctx context.Context, rows []ImportRow, actor string) (ImportPreview, error) {
	result := ImportPreview{Rows: []ImportRow{}}
	for _, row := range rows {
		if err := ValidateQuestion(row.Question); err != nil {
			row.Valid = false
			row.Errors = append(row.Errors, err.Error())
			result.ErrorCount++
			result.Rows = append(result.Rows, row)
			continue
		}
		_, err := s.store.CreateQuestion(ctx, row.Question, actor)
		if err != nil {
			row.Valid = false
			row.Errors = append(row.Errors, err.Error())
			result.ErrorCount++
		} else {
			row.Valid = true
			row.Errors = nil
			result.ValidCount++
		}
		result.Rows = append(result.Rows, row)
	}
	return result, nil
}
