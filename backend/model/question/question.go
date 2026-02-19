package question

import "time"

type Question struct {
	Id           int       `gorm:"column:id"`
	QuestionText string    `gorm:"column:question_text"`
	Answer1      string    `gorm:"column:answer_1"`
	Answer2      string    `gorm:"column:answer_2"`
	Answer3      string    `gorm:"column:answer_3"`
	Answer4      string    `gorm:"column:answer_4"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

type QuestionResponse struct {
	Id            int                    `json:"id,omitempty"`
	Order         int                    `json:"order,omitempty"`
	QuestionText  string                 `json:"question_text"`
	AnswerOptions []AnswerOptionResponse `json:"answer_options"`
}

type AnswerOptionResponse struct {
	Order int    `json:"order"`
	Text  string `json:"text"`
}
