package memory

import (
	"context"
	"github.com/kianiomid/mamak/src/domain/entity"
	"sync"
)

type MemorySessionRepo struct {
	mu   sync.RWMutex
	data map[string][]entity.PracticeSession
}

func NewMemorySessionRepo() *MemorySessionRepo {
	return &MemorySessionRepo{
		data: make(map[string][]entity.PracticeSession),
	}
}

func (r *MemorySessionRepo) AddSession(ctx context.Context, s *entity.PracticeSession) error {
	// optionally check ctx.Err() for soft cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[s.ChildID] = append(r.data[s.ChildID], *s)
	return nil
}

func (r *MemorySessionRepo) GetSessions(ctx context.Context, childID string) ([]entity.PracticeSession, error) {
	// optionally check ctx.Err() for soft cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.data[childID], nil
}
