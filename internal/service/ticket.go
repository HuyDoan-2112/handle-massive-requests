package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/ticket"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type TicketRepository interface {
	Search(ctx context.Context, f ticket.Filter) ([]ticket.Ticket, error)
	Get(ctx context.Context, id uuid.UUID) (ticket.Ticket, error)
	Create(ctx context.Context, t ticket.Ticket) (ticket.Ticket, error)
	Update(ctx context.Context, id uuid.UUID, p ticket.Patch) (ticket.Ticket, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type TicketService struct {
	repo TicketRepository
}

func NewTicketService(repo TicketRepository) *TicketService {
	return &TicketService{repo: repo}
}

func (s *TicketService) Search(ctx context.Context, f ticket.Filter) ([]ticket.Ticket, error) {
	if f.Limit <= 0 {
		f.Limit = defaultLimit
	}
	f.Limit = min(f.Limit, maxLimit)
	return s.repo.Search(ctx, f)
}

func (s *TicketService) Get(ctx context.Context, id uuid.UUID) (ticket.Ticket, error) {
	return s.repo.Get(ctx, id)
}

func (s *TicketService) Create(ctx context.Context, t ticket.Ticket) (ticket.Ticket, error) {
	if t.Status == "" {
		t.Status = ticket.StatusAvailable
	}
	return s.repo.Create(ctx, t)
}

func (s *TicketService) Update(ctx context.Context, id uuid.UUID, p ticket.Patch) (ticket.Ticket, error) {
	return s.repo.Update(ctx, id, p)
}

func (s *TicketService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
