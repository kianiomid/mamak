package response

import "github.com/kianiomid/mamak/src/domain/entity"

type SessionRecordResponse struct {
	Subject        string `json:"subject"`
	TotalQuestions int    `json:"totalQuestions"`
	CorrectAnswers int    `json:"correctAnswers"`
}

func ToSessionRecordResponse(ps *entity.PracticeSession) *SessionRecordResponse {
	if ps != nil {
		return &SessionRecordResponse{
			Subject:        ps.Subject,
			TotalQuestions: len(ps.Questions),
			CorrectAnswers: ps.CorrectCount(),
		}
	}

	return nil
}
