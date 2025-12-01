package entity

import "time"

type Question struct {
	QuestionText  string
	CorrectAnswer string
	GivenAnswer   string
}

type PracticeSession struct {
	ChildID   string
	Subject   string
	Questions []Question
	CreatedAt time.Time
}

func (ps PracticeSession) CorrectCount() int {
	correct := 0
	for _, q := range ps.Questions {
		if q.CorrectAnswer == q.GivenAnswer {
			correct++
		}
	}
	return correct
}
