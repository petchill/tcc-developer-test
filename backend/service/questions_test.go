package service

import (
	"context"
	mQuestion "tcc-developer-test-backend/model/question"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRepo struct {
	questionRepo *mQuestion.MockQuestionRepository
}

var mockTime = time.Now()

func Test_GetAllQuestions(t *testing.T) {
	type TestCase struct {
		name           string
		beforeTest     func(mockRepo mockRepo)
		expectedErr    error
		expectedResult []mQuestion.QuestionResponse
	}

	testCases := []TestCase{
		{
			name: "[positive]_When_everything_is_alright_then_return_converted_questions",
			beforeTest: func(mockRepo mockRepo) {
				mockRepo.questionRepo.EXPECT().GetAllQuestions(mock.Anything).Return([]mQuestion.Question{
					{
						Id:           1,
						QuestionText: "what is this?",
						Answer1:      "pen",
						Answer2:      "apple",
						Answer3:      "pie",
						Answer4:      "pineapple",
						CreatedAt:    mockTime,
					},
				}, nil)
			},
			expectedErr: nil,
			expectedResult: []mQuestion.QuestionResponse{
				{
					Id:           1,
					Order:        1,
					QuestionText: "what is this?",
					AnswerOptions: []mQuestion.AnswerOptionResponse{
						{
							Order: 1,
							Text:  "pen",
						},
						{
							Order: 2,
							Text:  "apple",
						},
						{
							Order: 3,
							Text:  "pie",
						},
						{
							Order: 4,
							Text:  "pineapple",
						},
					},
				},
			},
		},
	}

	for _, tc := range testCases {

		mockQuestionRepo := new(mQuestion.MockQuestionRepository)
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := mockRepo{
				questionRepo: mockQuestionRepo,
			}
			tc.beforeTest(mockRepo)

			questionService := &questionService{
				questionRepo: mockRepo.questionRepo,
			}

			result, err := questionService.GetAllQuestions(context.Background())
			assert.Equal(t, tc.expectedResult, result)
			assert.Equal(t, tc.expectedErr, err)

		})
	}
}

func Test_CreateQuestion(t *testing.T) {
	type TestCase struct {
		name           string
		payload        mQuestion.QuestionResponse
		beforeTest     func(mockRepo mockRepo)
		expectedErr    error
		expectedResult mQuestion.QuestionResponse
	}

	testCases := []TestCase{
		{
			name: "[positive]_When_everything_is_alright_then_return_payload_with_id",
			payload: mQuestion.QuestionResponse{
				Order:        1,
				QuestionText: "what is this?",
				AnswerOptions: []mQuestion.AnswerOptionResponse{
					{
						Order: 1,
						Text:  "pen",
					},
					{
						Order: 2,
						Text:  "apple",
					},
					{
						Order: 3,
						Text:  "pie",
					},
					{
						Order: 4,
						Text:  "pineapple",
					},
				},
			},
			beforeTest: func(mockRepo mockRepo) {
				mockRepo.questionRepo.EXPECT().CreateQuestion(mock.Anything,
					mQuestion.Question{
						QuestionText: "what is this?",
						Answer1:      "pen",
						Answer2:      "apple",
						Answer3:      "pie",
						Answer4:      "pineapple",
					},
				).Return(mQuestion.Question{
					Id:           1,
					QuestionText: "what is this?",
					Answer1:      "pen",
					Answer2:      "apple",
					Answer3:      "pie",
					Answer4:      "pineapple",
					CreatedAt:    mockTime,
				}, nil)
			},
			expectedErr: nil,
			expectedResult: mQuestion.QuestionResponse{
				Id:           1,
				Order:        1,
				QuestionText: "what is this?",
				AnswerOptions: []mQuestion.AnswerOptionResponse{
					{
						Order: 1,
						Text:  "pen",
					},
					{
						Order: 2,
						Text:  "apple",
					},
					{
						Order: 3,
						Text:  "pie",
					},
					{
						Order: 4,
						Text:  "pineapple",
					},
				},
			},
		},
	}

	for _, tc := range testCases {

		mockQuestionRepo := new(mQuestion.MockQuestionRepository)
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := mockRepo{
				questionRepo: mockQuestionRepo,
			}
			tc.beforeTest(mockRepo)

			questionService := &questionService{
				questionRepo: mockRepo.questionRepo,
			}

			result, err := questionService.CreateQuestion(context.Background(), tc.payload)
			assert.Equal(t, tc.expectedResult, result)
			assert.Equal(t, tc.expectedErr, err)

		})
	}
}
