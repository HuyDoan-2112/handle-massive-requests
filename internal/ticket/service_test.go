package ticket

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

type fakeRepo struct {
	filter  Filter
	created Ticket
}

func (f *fakeRepo) Search(_ context.Context, filter Filter) ([]Ticket, error) {
	f.filter = filter
	return nil, nil
}

func (f *fakeRepo) Get(context.Context, uuid.UUID) (Ticket, error) {
	return Ticket{}, nil
}

func (f *fakeRepo) Create(_ context.Context, t Ticket) (Ticket, error) {
	f.created = t
	return t, nil
}

func (f *fakeRepo) Update(context.Context, uuid.UUID, Patch) (Ticket, error) {
	return Ticket{}, nil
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
			if _, err := NewService(repo).Search(t.Context(), Filter{Limit: tt.limit}); err != nil {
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
	if _, err := NewService(repo).Create(t.Context(), Ticket{}); err != nil {
		t.Fatal(err)
	}
	if repo.created.Status != StatusAvailable {
		t.Errorf("Status = %q, want %q", repo.created.Status, StatusAvailable)
	}
}
