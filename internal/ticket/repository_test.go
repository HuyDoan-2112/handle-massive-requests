package ticket

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/db"
)

func newRepo(t *testing.T) *Repository {
	t.Helper()
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("TEST_POSTGRES_URL not set")
	}
	pool, err := db.NewPool(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return NewRepository(pool)
}

func newTicket(route string, start time.Time) Ticket {
	return Ticket{
		Name:              "test " + route,
		Status:            StatusAvailable,
		DepartureLocation: route + "-from",
		Destination:       route + "-to",
		Price:             decimal.RequireFromString("129.99"),
		Type:              TypeEconomy,
		TimeStart:         start,
		TimeEnd:           start.Add(2 * time.Hour),
	}
}

func TestTicketLifecycle(t *testing.T) {
	repo := newRepo(t)
	ctx := t.Context()
	route := uuid.NewString()
	day := time.Date(2030, 1, 15, 0, 0, 0, 0, time.UTC)

	created, err := repo.Create(ctx, newTicket(route, day.Add(9*time.Hour)))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	t.Cleanup(func() { _ = repo.Delete(context.Background(), created.ID) })
	if !created.Price.Equal(decimal.RequireFromString("129.99")) {
		t.Errorf("Price = %s, want 129.99", created.Price)
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil || got.Name != created.Name {
		t.Fatalf("Get() = %+v, %v", got, err)
	}

	found, err := repo.Search(ctx, Filter{From: route + "-from", To: route + "-to", Date: &day, Limit: 10})
	if err != nil || len(found) != 1 || found[0].ID != created.ID {
		t.Fatalf("Search() = %v, %v; want the created ticket", found, err)
	}
	nextDay := day.AddDate(0, 0, 1)
	found, err = repo.Search(ctx, Filter{From: route + "-from", Date: &nextDay, Limit: 10})
	if err != nil || len(found) != 0 {
		t.Fatalf("Search(next day) = %v, %v; want none", found, err)
	}

	sold := StatusSold
	updated, err := repo.Update(ctx, created.ID, Patch{Status: &sold})
	if err != nil || updated.Status != StatusSold || updated.Name != created.Name {
		t.Fatalf("Update() = %+v, %v", updated, err)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := repo.Get(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() after delete error = %v, want ErrNotFound", err)
	}
}

func TestCreateRejectsEndBeforeStart(t *testing.T) {
	repo := newRepo(t)
	bad := newTicket(uuid.NewString(), time.Now())
	bad.TimeEnd = bad.TimeStart.Add(-time.Hour)

	_, err := repo.Create(t.Context(), bad)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("Create() error = %v, want ErrInvalid", err)
	}
}

func TestMissingTicket(t *testing.T) {
	repo := newRepo(t)
	id := uuid.New()
	name := "x"

	if _, err := repo.Get(t.Context(), id); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get() error = %v, want ErrNotFound", err)
	}
	if _, err := repo.Update(t.Context(), id, Patch{Name: &name}); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update() error = %v, want ErrNotFound", err)
	}
	if err := repo.Delete(t.Context(), id); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}
