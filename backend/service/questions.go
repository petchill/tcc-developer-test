package service

import (
	"context"
	mQuestion "tcc-developer-test-backend/model/question"
)

type questionService struct {
	questionRepo mQuestion.QuestionRepository
}

func NewQuestionService(questionRepo mQuestion.QuestionRepository) *questionService {
	return &questionService{
		questionRepo: questionRepo,
	}
}

func (s *questionService) GetAllQuestions(ctx context.Context) ([]mQuestion.QuestionResponse, error) {
	rawQuestions, err := s.questionRepo.GetAllQuestions(ctx)
	if err != nil {
		return []mQuestion.QuestionResponse{}, err
	}

	questions := []mQuestion.QuestionResponse{}
	for i, rawQuestion := range rawQuestions {
		question := convertRawQuestionToResponse(rawQuestion)
		question.Order = i + 1
		questions = append(questions, question)
	}

	return questions, nil
}

func convertRawQuestionToResponse(raw mQuestion.Question) mQuestion.QuestionResponse {
	return mQuestion.QuestionResponse{
		Id:           raw.Id,
		Order:        raw.Id,
		QuestionText: raw.QuestionText,
		AnswerOptions: []mQuestion.AnswerOptionResponse{
			{
				Order: 1,
				Text:  raw.Answer1,
			},
			{
				Order: 2,
				Text:  raw.Answer2,
			},
			{
				Order: 3,
				Text:  raw.Answer3,
			},
			{
				Order: 4,
				Text:  raw.Answer4,
			},
		},
	}
}

func convertResponseQuestionToRaw(response mQuestion.QuestionResponse) mQuestion.Question {
	raw := mQuestion.Question{
		Id:           response.Id,
		QuestionText: response.QuestionText,
	}

	for _, option := range response.AnswerOptions {
		switch option.Order {
		case 1:
			raw.Answer1 = option.Text
		case 2:
			raw.Answer2 = option.Text
		case 3:
			raw.Answer3 = option.Text
		case 4:
			raw.Answer4 = option.Text
		}
	}

	return raw
}

func (s *questionService) CreateQuestion(ctx context.Context, payload mQuestion.QuestionResponse) (mQuestion.QuestionResponse, error) {
	rawPayload := convertResponseQuestionToRaw(payload)
	rawQuestion, err := s.questionRepo.CreateQuestion(ctx, rawPayload)
	if err != nil {
		return mQuestion.QuestionResponse{}, err
	}
	payload.Id = rawQuestion.Id

	return payload, nil
}

func (s *questionService) DeleteQuestionById(ctx context.Context, id int) error {
	return s.questionRepo.DeleteQuestionById(ctx, id)
}
