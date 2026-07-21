package questionbank

import "context"

type Store interface {
	ListCategories(context.Context, bool) ([]Category, error)
	CreateCategory(context.Context, CategoryInput, string) (Category, error)
	UpdateCategory(context.Context, string, CategoryInput, string) (Category, error)
	CreateQuestion(context.Context, QuestionInput, string) (Question, error)
	Question(context.Context, string, string, bool) (Question, error)
	ListQuestions(context.Context, Filter) (Page, error)
	UpdateQuestion(context.Context, string, QuestionInput, string, bool) (Question, error)
	ArchiveQuestion(context.Context, string, string, bool) error
	UnarchiveQuestion(context.Context, string, string, bool) error
	DuplicateQuestion(context.Context, string, string, bool) (Question, error)
	AuditLogs(context.Context, AuditFilter) ([]AuditLog, error)
}
