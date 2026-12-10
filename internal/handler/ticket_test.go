package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/ticket"
)

type fakeService struct {
	filter  ticket.Filter
	created ticket.Ticket
	patch   ticket.Patch
	err     error
}

func (f *fakeService) Search(_ context.Context, filter ticket.Filter) ([]ticket.Ticket, error) {
	f.filter = filter
	return nil, f.err
}

func (f *fakeService) Get(_ context.Context, id uuid.UUID) (ticket.Ticket, error) {
	return ticket.Ticket{ID: id}, f.err
}

func (f *fakeService) Create(_ context.Context, t ticket.Ticket) (ticket.Ticket, error) {
	f.created = t
	t.ID = uuid.New()
	return t, f.err
}

func (f *fakeService) Update(_ context.Context, id uuid.UUID, p ticket.Patch) (ticket.Ticket, error) {
	f.patch = p
	return ticket.Ticket{ID: id}, f.err
}

func (f *fakeService) Delete(context.Context, uuid.UUID) error {
	return f.err
}

func serve(svc TicketService, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	SetupRouter(svc).ServeHTTP(w, req)
	return w
}

const validTicket = `{
	"name": "SE1",
	"departure_location": "Hanoi",
	"destination": "Saigon",
	"price": "129.99",
	"ticket_type": "Economy",
	"time_start": "2030-01-15T09:00:00Z",
	"time_end": "2030-01-15T11:00:00Z"
}`

func TestCreateTicket(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	w := serve(svc, http.MethodPost, "/api/v1/tickets", validTicket)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", w.Code, w.Body)
	}
	if svc.created.Price.String() != "129.99" || svc.created.Type != ticket.TypeEconomy {
		t.Errorf("created = %+v", svc.created)
	}
	if !strings.Contains(w.Body.String(), `"price":"129.99"`) {
		t.Errorf("body = %s, want price as exact string", w.Body)
	}
}

func TestCreateTicketRejectsBadInput(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"missing name":   strings.Replace(validTicket, `"name": "SE1",`, "", 1),
		"missing price":  strings.Replace(validTicket, `"price": "129.99",`, "", 1),
		"unknown type":   strings.Replace(validTicket, `"Economy"`, `"Cargo"`, 1),
		"unknown status": strings.Replace(validTicket, `"name": "SE1",`, `"name": "SE1", "status": "lost",`, 1),
		"not json":       "{",
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if w := serve(&fakeService{}, http.MethodPost, "/api/v1/tickets", body); w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400; body %s", w.Code, w.Body)
			}
		})
	}
}

func TestSearchTickets(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	w := serve(svc, http.MethodGet, "/api/v1/tickets?from=Hanoi&to=Saigon&date=2030-01-15&limit=5&offset=10", "")

	if w.Code != http.StatusOK || w.Body.String() != `{"tickets":[]}` {
		t.Fatalf("got %d %s, want 200 with empty list", w.Code, w.Body)
	}
	day := time.Date(2030, 1, 15, 0, 0, 0, 0, time.UTC)
	f := svc.filter
	if f.From != "Hanoi" || f.To != "Saigon" || f.Date == nil || !f.Date.Equal(day) || f.Limit != 5 || f.Offset != 10 {
		t.Errorf("filter = %+v", f)
	}
}

func TestSearchTicketsRejectsBadQuery(t *testing.T) {
	t.Parallel()

	for _, query := range []string{"date=15-01-2030", "limit=-1", "offset=-1"} {
		if w := serve(&fakeService{}, http.MethodGet, "/api/v1/tickets?"+query, ""); w.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", query, w.Code)
		}
	}
}

func TestUpdateTicketPassesOnlyGivenFields(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	w := serve(svc, http.MethodPatch, "/api/v1/tickets/"+uuid.NewString(), `{"status":"sold"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", w.Code, w.Body)
	}
	if svc.patch.Status == nil || *svc.patch.Status != ticket.StatusSold || svc.patch.Name != nil {
		t.Errorf("patch = %+v, want only status", svc.patch)
	}
}

func TestErrorStatus(t *testing.T) {
	t.Parallel()

	id := "/api/v1/tickets/" + uuid.NewString()
	tests := []struct {
		name         string
		err          error
		method, path string
		want         int
	}{
		{"bad id", nil, http.MethodGet, "/api/v1/tickets/42", http.StatusBadRequest},
		{"not found", ticket.ErrNotFound, http.MethodGet, id, http.StatusNotFound},
		{"database check", ticket.ErrInvalid, http.MethodPatch, id, http.StatusBadRequest},
		{"unexpected", errors.New("connection reset"), http.MethodDelete, id, http.StatusInternalServerError},
		{"deleted", nil, http.MethodDelete, id, http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := serve(&fakeService{err: tt.err}, tt.method, tt.path, `{}`)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d; body %s", w.Code, tt.want, w.Body)
			}
			if tt.want == http.StatusInternalServerError && strings.Contains(w.Body.String(), "connection reset") {
				t.Errorf("body %s leaks the internal error", w.Body)
			}
		})
	}
}
