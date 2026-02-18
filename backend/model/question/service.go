package question

import (
	"context"
)

type QuestionService interface {
	GetAllQuestions(ctx context.Context) ([]QuestionResponse, error)
	CreateQuestion(ctx context.Context, payload QuestionResponse) (QuestionResponse, error)
	DeleteQuestionById(ctx context.Context, id int) error
}
