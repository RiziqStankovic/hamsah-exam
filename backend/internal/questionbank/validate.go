package questionbank

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("question bank item not found")
var ErrConflict = errors.New("question bank conflict")
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func ValidateCategory(input CategoryInput) error {
	if !slugPattern.MatchString(input.Slug) {
		return errors.New("slug must use lowercase letters, numbers, and hyphens")
	}
	if len(strings.TrimSpace(input.NameAR)) < 2 {
		return errors.New("name_ar is required")
	}
	if input.ParentID != nil {
		if _, err := uuid.Parse(*input.ParentID); err != nil {
			return errors.New("invalid parent_id")
		}
	}
	return nil
}
func ValidateQuestion(input QuestionInput) error {
	if _, err := uuid.Parse(input.CategoryID); err != nil {
		return errors.New("invalid category_id")
	}
	if input.Language != "ar" && input.Language != "en" && input.Language != "id" {
		return errors.New("language must be ar, en, or id")
	}
	if strings.TrimSpace(input.Stem) == "" {
		return errors.New("stem is required")
	}
	if input.Weight <= 0 {
		return errors.New("weight must be greater than zero")
	}
	if input.Difficulty != DifficultyEasy && input.Difficulty != DifficultyMedium && input.Difficulty != DifficultyHard {
		return errors.New("invalid difficulty")
	}
	if input.StemImageURL != "" {
		if !validMediaURL(input.StemImageURL) {
			return errors.New("invalid stem_image_url")
		}
	}
	ids := map[string]bool{}
	for index := range input.Options {
		option := &input.Options[index]
		if strings.TrimSpace(option.ID) == "" {
			option.ID = uuid.NewString()
		}
		if ids[option.ID] {
			return errors.New("option ids must be unique")
		}
		ids[option.ID] = true
		if strings.TrimSpace(option.Text) == "" && option.ImageURL == "" {
			return fmt.Errorf("option %d requires text or image", index+1)
		}
	}
	switch input.Type {
	case TypeSingle:
		if len(input.Options) < 2 {
			return errors.New("single answer requires at least two options")
		}
		if correctCount(input.Options) != 1 {
			return errors.New("single answer requires exactly one correct option")
		}
	case TypeMultiple:
		if len(input.Options) < 2 {
			return errors.New("multiple answer requires at least two options")
		}
		count := correctCount(input.Options)
		if count < 1 || count == len(input.Options) {
			return errors.New("multiple answer requires correct and incorrect options")
		}
	case TypeTrueFalse:
		if len(input.Options) != 2 || correctCount(input.Options) != 1 {
			return errors.New("true/false requires exactly two options and one correct answer")
		}
	case TypeMatching:
		if len(input.Options) < 2 {
			return errors.New("matching requires at least two pairs")
		}
		for _, option := range input.Options {
			if strings.TrimSpace(option.MatchText) == "" {
				return errors.New("every matching option requires match_text")
			}
		}
	case TypeOrdering:
		if len(input.Options) < 2 {
			return errors.New("ordering requires at least two options")
		}
		positions := map[int]bool{}
		for _, option := range input.Options {
			if option.CorrectPosition == nil || *option.CorrectPosition < 1 || *option.CorrectPosition > len(input.Options) || positions[*option.CorrectPosition] {
				return errors.New("ordering positions must be unique and sequential")
			}
			positions[*option.CorrectPosition] = true
		}
	default:
		return errors.New("invalid question type")
	}
	return nil
}
func validMediaURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https" || strings.HasPrefix(value, "/media/")
}
func correctCount(options []Option) int {
	count := 0
	for _, option := range options {
		if option.IsCorrect {
			count++
		}
	}
	return count
}
