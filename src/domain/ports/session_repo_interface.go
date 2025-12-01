package ports

import (
	"context"
	"github.com/kianiomid/mamak/src/domain/entity"
)

type ISessionRepository interface {
	AddSession(ctx context.Context, s *entity.PracticeSession) error
	GetSessions(ctx context.Context, childID string) ([]entity.PracticeSession, error)
}
