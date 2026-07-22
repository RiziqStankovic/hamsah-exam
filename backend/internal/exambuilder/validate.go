package exambuilder

import (
	"errors"
	"strings"
)

var ErrNotFound = errors.New("exam not found")

func Validate(input Input) error {
	if strings.TrimSpace(input.TitleAR) == "" {
		return errors.New("title_ar is required")
	}
	if input.DurationMinutes <= 0 {
		return errors.New("duration_minutes must be greater than zero")
	}
	if input.PassingGrade < 0 || input.PassingGrade > 100 {
		return errors.New("passing_grade must be between 0 and 100")
	}
	if input.PriceCents < 0 {
		return errors.New("price_cents must not be negative")
	}
	if input.ViolationFlagThreshold <= 0 {
		return errors.New("violation_flag_threshold must be greater than zero")
	}
	if input.ParticipantQuota != nil && *input.ParticipantQuota <= 0 {
		return errors.New("participant_quota must be greater than zero")
	}
	if input.Mode == "" {
		input.Mode = ModeAnytime
	}
	if input.Mode != ModeAnytime && input.Mode != ModeScheduled {
		return errors.New("invalid exam mode")
	}
	if input.Mode == ModeScheduled {
		if input.ScheduledStartAt == nil || input.ScheduledEndAt == nil || !input.ScheduledEndAt.After(*input.ScheduledStartAt) {
			return errors.New("scheduled exam requires valid start and end time")
		}
	}
	if input.Status == "" {
		input.Status = StatusDraft
	}
	if input.Status != StatusDraft && input.Status != StatusPub && input.Status != StatusClosed && input.Status != StatusArchive {
		return errors.New("invalid exam status")
	}
	seen := map[string]bool{}
	for index, question := range input.Questions {
		if strings.TrimSpace(question.QuestionID) == "" {
			return errors.New("question_id is required")
		}
		if seen[question.QuestionID] {
			return errors.New("question_id must be unique")
		}
		seen[question.QuestionID] = true
		if question.Position <= 0 || question.Position != index+1 {
			return errors.New("question positions must be sequential")
		}
		if question.Points <= 0 {
			return errors.New("question points must be greater than zero")
		}
	}
	return nil
}
