package question

import "time"

type Question struct {
	Id           int       `gorm:"id,omitempty"`
	QuestionText string    `gorm:"question_text"`
	Answer1      string    `gorm:"answer_1"`
	Answer2      string    `gorm:"answer_2"`
	Answer3      string    `gorm:"answer_3"`
	Answer4      string    `gorm:"answer_4"`
	CreatedAt    time.Time `gorm:"created_at,omitempty"`
}
