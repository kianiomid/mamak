package services

import (
	"context"
	"github.com/kianiomid/mamak/src/domain/entity"
	"github.com/kianiomid/mamak/src/domain/ports"
	"time"
)

type SessionService struct {
	sessionRepo ports.ISessionRepository
}

func NewSessionService(r ports.ISessionRepository) *SessionService {
	return &SessionService{
		sessionRepo: r,
	}
}

func (s *SessionService) RecordSession(ctx context.Context, psEntity *entity.PracticeSession) (*entity.PracticeSession, error) {
	ps := &entity.PracticeSession{
		ChildID:   psEntity.ChildID,
		Subject:   psEntity.Subject,
		Questions: psEntity.Questions,
		CreatedAt: time.Now(),
	}

	err := s.sessionRepo.AddSession(ctx, ps)
	return ps, err
}

func (s *SessionService) GetSummary(ctx context.Context, childID string, subjectFilter string) (*entity.ChildSummary, error) {
	sessions, _ := s.sessionRepo.GetSessions(ctx, childID)

	result := entity.ChildSummary{
		ChildID: childID,
	}

	agg := map[string]*entity.SubjectSummary{}

	for _, ps := range sessions {
		if subjectFilter != "" && ps.Subject != subjectFilter {
			continue
		}

		if agg[ps.Subject] == nil {
			agg[ps.Subject] = &entity.SubjectSummary{
				Subject: ps.Subject,
			}
		}

		agg[ps.Subject].TotalQuestions += len(ps.Questions)
		agg[ps.Subject].CorrectAnswers += ps.CorrectCount()
	}

	for _, v := range agg {
		result.Subjects = append(result.Subjects, *v)
	}

	return &result, nil
}
