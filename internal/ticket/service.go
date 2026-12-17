package ticket

import (
	"context"

	"github.com/google/uuid"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type ticketStore interface {
	Search(ctx context.Context, f Filter) ([]Ticket, error)
	Get(ctx context.Context, id uuid.UUID) (Ticket, error)
	Create(ctx context.Context, t Ticket) (Ticket, error)
	Update(ctx context.Context, id uuid.UUID, p Patch) (Ticket, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repo ticketStore
}

func NewService(repo ticketStore) *Service {
	return &Service{repo: repo}
}

func (s *Service) Search(ctx context.Context, f Filter) ([]Ticket, error) {
	if f.Limit <= 0 {
		f.Limit = defaultLimit
	}
	f.Limit = min(f.Limit, maxLimit)
	return s.repo.Search(ctx, f)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (Ticket, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, t Ticket) (Ticket, error) {
	if t.Status == "" {
		t.Status = StatusAvailable
	}
	return s.repo.Create(ctx, t)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, p Patch) (Ticket, error) {
	return s.repo.Update(ctx, id, p)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
