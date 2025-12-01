package ports

import (
	"context"
	"github.com/kianiomid/mamak/src/domain/entity"
)

type ISessionService interface {
	RecordSession(ctx context.Context, ps *entity.PracticeSession) (*entity.PracticeSession, error)
	GetSummary(ctx context.Context, childID string, subjectFilter string) (*entity.ChildSummary, error)
}
