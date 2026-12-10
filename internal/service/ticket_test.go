package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/ticket"
)

type fakeRepo struct {
	filter  ticket.Filter
	created ticket.Ticket
}

func (f *fakeRepo) Search(_ context.Context, filter ticket.Filter) ([]ticket.Ticket, error) {
	f.filter = filter
	return nil, nil
}

func (f *fakeRepo) Get(context.Context, uuid.UUID) (ticket.Ticket, error) {
	return ticket.Ticket{}, nil
}

func (f *fakeRepo) Create(_ context.Context, t ticket.Ticket) (ticket.Ticket, error) {
	f.created = t
	return t, nil
}

func (f *fakeRepo) Update(context.Context, uuid.UUID, ticket.Patch) (ticket.Ticket, error) {
	return ticket.Ticket{}, nil
}

func (f *fakeRepo) Delete(context.Context, uuid.UUID) error {
	return nil
}

func TestSearchLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{"unset uses default", 0, defaultLimit},
		{"within range kept", 50, 50},
		{"above max capped", 1000, maxLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeRepo{}
			if _, err := NewTicketService(repo).Search(t.Context(), ticket.Filter{Limit: tt.limit}); err != nil {
				t.Fatal(err)
			}
			if repo.filter.Limit != tt.want {
				t.Errorf("Limit = %d, want %d", repo.filter.Limit, tt.want)
			}
		})
	}
}

func TestCreateDefaultsToAvailable(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	if _, err := NewTicketService(repo).Create(t.Context(), ticket.Ticket{}); err != nil {
		t.Fatal(err)
	}
	if repo.created.Status != ticket.StatusAvailable {
		t.Errorf("Status = %q, want %q", repo.created.Status, ticket.StatusAvailable)
	}
}
