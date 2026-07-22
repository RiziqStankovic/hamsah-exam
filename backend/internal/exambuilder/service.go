package exambuilder

import (
	"context"
	"errors"
)

type Store interface {
	Create(context.Context, Input, string) (Exam, error)
	Delete(context.Context, string, string, bool) error
	AutoSelect(context.Context, AutoSelectInput, string, bool) ([]ExamQuestion, error)
	Update(context.Context, string, Input, string, bool) (Exam, error)
	Get(context.Context, string, string, bool) (Exam, []ExamQuestion, error)
	List(context.Context, Filter) (Page, error)
	Duplicate(context.Context, string, string, bool) (Exam, error)
	Preview(context.Context, string, string, bool) (Preview, error)
	SetStatus(context.Context, string, Status, string, bool) (Exam, error)
}

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) Create(ctx context.Context, input Input, actor string) (Exam, error) {
	prepareDefaults(&input)
	if err := s.fillAuto(ctx, &input, actor, true); err != nil {
		return Exam{}, err
	}
	if err := Validate(input); err != nil {
		return Exam{}, err
	}
	return s.store.Create(ctx, input, actor)
}
func (s *Service) Delete(ctx context.Context, id, actor string, all bool) error {
	return s.store.Delete(ctx, id, actor, all)
}
func (s *Service) Update(ctx context.Context, id string, input Input, actor string, all bool) (Exam, error) {
	prepareDefaults(&input)
	if err := s.fillAuto(ctx, &input, actor, all); err != nil {
		return Exam{}, err
	}
	if err := Validate(input); err != nil {
		return Exam{}, err
	}
	return s.store.Update(ctx, id, input, actor, all)
}
func (s *Service) Get(ctx context.Context, id, actor string, all bool) (Exam, []ExamQuestion, error) {
	return s.store.Get(ctx, id, actor, all)
}
func (s *Service) List(ctx context.Context, f Filter) (Page, error) {
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	return s.store.List(ctx, f)
}
func (s *Service) Duplicate(ctx context.Context, id, actor string, all bool) (Exam, error) {
	return s.store.Duplicate(ctx, id, actor, all)
}
func (s *Service) Preview(ctx context.Context, id, actor string, all bool) (Preview, error) {
	return s.store.Preview(ctx, id, actor, all)
}
func (s *Service) SetStatus(ctx context.Context, id string, status Status, actor string, all bool) (Exam, error) {
	if status != StatusDraft && status != StatusPub && status != StatusClosed && status != StatusArchive {
		return Exam{}, errors.New("invalid exam status")
	}
	if status == StatusPub {
		_, q, err := s.store.Get(ctx, id, actor, all)
		if err != nil {
			return Exam{}, err
		}
		if len(q) == 0 {
			return Exam{}, errors.New("exam requires at least one question before publish")
		}
	}
	return s.store.SetStatus(ctx, id, status, actor, all)
}
func prepareDefaults(input *Input) {
	if input.Status == "" {
		input.Status = StatusDraft
	}
	if input.Mode == "" {
		input.Mode = ModeAnytime
	}
	if input.ViolationFlagThreshold <= 0 {
		input.ViolationFlagThreshold = 3
	}
}
func (s *Service) fillAuto(ctx context.Context, input *Input, actor string, all bool) error {
	if !input.AutoSelect.Enabled {
		return nil
	}
	items, err := s.store.AutoSelect(ctx, input.AutoSelect, actor, all)
	if err != nil {
		return err
	}
	start := len(input.Questions)
	for i := range items {
		items[i].Position = start + i + 1
	}
	input.Questions = append(input.Questions, items...)
	return nil
}
