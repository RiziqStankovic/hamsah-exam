package questionbank

import "testing"

const categoryID = "7829ef35-8801-4ee4-8807-0ba03717d442"

func ptr(value int) *int { return &value }
func baseInput(kind QuestionType, options []Option) QuestionInput {
	return QuestionInput{CategoryID: categoryID, Type: kind, Difficulty: DifficultyMedium, Language: "ar", Stem: "ما الإجابة الصحيحة؟", Weight: 1, Options: options}
}
func TestValidateSupportedQuestionTypes(t *testing.T) {
	tests := []struct {
		name  string
		input QuestionInput
	}{
		{"single", baseInput(TypeSingle, []Option{{Text: "A", IsCorrect: true}, {Text: "B"}})},
		{"multiple", baseInput(TypeMultiple, []Option{{Text: "A", IsCorrect: true}, {Text: "B", IsCorrect: true}, {Text: "C"}})},
		{"true false", baseInput(TypeTrueFalse, []Option{{Text: "صحيح", IsCorrect: true}, {Text: "خطأ"}})},
		{"matching", baseInput(TypeMatching, []Option{{Text: "A", MatchText: "1"}, {Text: "B", MatchText: "2"}})},
		{"ordering", baseInput(TypeOrdering, []Option{{Text: "A", CorrectPosition: ptr(1)}, {Text: "B", CorrectPosition: ptr(2)}})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateQuestion(test.input); err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
func TestSingleAnswerRejectsMultipleCorrectOptions(t *testing.T) {
	input := baseInput(TypeSingle, []Option{{Text: "A", IsCorrect: true}, {Text: "B", IsCorrect: true}})
	if err := ValidateQuestion(input); err == nil {
		t.Fatal("expected validation error")
	}
}
func TestOrderingRejectsDuplicatePositions(t *testing.T) {
	input := baseInput(TypeOrdering, []Option{{Text: "A", CorrectPosition: ptr(1)}, {Text: "B", CorrectPosition: ptr(1)}})
	if err := ValidateQuestion(input); err == nil {
		t.Fatal("expected validation error")
	}
}
func TestCategoryRequiresSafeSlugAndArabicName(t *testing.T) {
	if err := ValidateCategory(CategoryInput{Slug: "Fiqh Dasar", NameAR: "الفقه"}); err == nil {
		t.Fatal("expected unsafe slug error")
	}
	if err := ValidateCategory(CategoryInput{Slug: "fiqh-dasar", NameAR: "الفقه"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
