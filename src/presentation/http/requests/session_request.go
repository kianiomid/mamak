package requests

import (
	"errors"
	"github.com/kianiomid/mamak/src/domain/entity"
)

type GetChildIdRequest struct {
	ChildId string `uri:"childId" binding:"required"`
}

func (s GetChildIdRequest) RequestToEntity() *entity.ChildSummary {
	return &entity.ChildSummary{
		ChildID: s.ChildId,
	}
}

type RecordSession struct {
	Subject   string            `json:"subject" binding:"required"`
	Questions []entity.Question `json:"questions" binding:"required"`
}

func (r RecordSession) RequestToEntity() (*entity.PracticeSession, error) {
	if r.Subject == "" || len(r.Questions) == 0 {
		return nil, errors.New("invalid input")
	}

	return &entity.PracticeSession{
		Subject:   r.Subject,
		Questions: r.Questions,
	}, nil
}

type GetSummaryRequest struct {
	Subject string `form:"subject"`
}

func (s GetSummaryRequest) RequestToEntity() string {
	return s.Subject
}
