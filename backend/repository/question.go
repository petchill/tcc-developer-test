package repository

import (
	"context"
	"log"
	mQuestion "tcc-developer-test-backend/model/question"

	"gorm.io/gorm"
)

type questionRepository struct {
	gorm *gorm.DB
}

func NewQuestionRepository(gorm *gorm.DB) *questionRepository {
	return &questionRepository{
		gorm: gorm,
	}
}

func (r *questionRepository) GetAllQuestions(ctx context.Context) ([]mQuestion.Question, error) {
	questions := []mQuestion.Question{}
	err := r.gorm.Table("question").Find(&questions).Order("created_at ASC").Error
	if err != nil {
		log.Println("Error GetAllQuestions", err)
		return questions, err
	}

	return questions, nil
}

func (r *questionRepository) CreateQuestion(ctx context.Context, payload mQuestion.Question) (mQuestion.Question, error) {
	payload.Id = 0
	err := r.gorm.Table("question").Create(&payload).Error
	if err != nil {
		log.Println("Error CreateQuestion", err)
		return payload, err
	}
	return payload, nil
}

func (r *questionRepository) DeleteQuestionById(ctx context.Context, id int) error {
	err := r.gorm.Table("question").Where("id = ?", id).Delete(&mQuestion.Question{}).Error
	if err != nil {
		log.Println("Error DeleteQuestionById", err)
		return err
	}

	return nil
}
