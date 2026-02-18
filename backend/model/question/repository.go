package question

import (
	"context"
)

type QuestionRepository interface {
	GetAllQuestions(ctx context.Context) ([]Question, error)
	CreateQuestion(ctx context.Context, payload Question) (Question, error)
	DeleteQuestionById(ctx context.Context, id int) error
}
