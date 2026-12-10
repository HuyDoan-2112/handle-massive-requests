package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/ticket"
)

const ticketColumns = `id, name, status, departure_location, destination, price,
	ticket_type, time_start, time_end, created_at, updated_at`

const checkViolation = "23514"

type TicketRepository struct {
	pool *pgxpool.Pool
}

func NewTicketRepository(pool *pgxpool.Pool) *TicketRepository {
	return &TicketRepository{pool: pool}
}

func (r *TicketRepository) Search(ctx context.Context, f ticket.Filter) ([]ticket.Ticket, error) {
	var where []string
	var args []any
	add := func(cond string, arg any) {
		args = append(args, arg)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.From != "" {
		add("departure_location = $%d", f.From)
	}
	if f.To != "" {
		add("destination = $%d", f.To)
	}
	if f.Date != nil {
		add("time_start >= $%d", *f.Date)
		add("time_start < $%d", f.Date.AddDate(0, 0, 1))
	}

	query := "SELECT " + ticketColumns + " FROM tickets"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, f.Limit, f.Offset)
	query += fmt.Sprintf(" ORDER BY time_start, id LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search tickets: %w", err)
	}
	tickets, err := pgx.CollectRows(rows, scanTicket)
	if err != nil {
		return nil, fmt.Errorf("search tickets: %w", err)
	}
	return tickets, nil
}

func (r *TicketRepository) Get(ctx context.Context, id uuid.UUID) (ticket.Ticket, error) {
	rows, _ := r.pool.Query(ctx, "SELECT "+ticketColumns+" FROM tickets WHERE id = $1", id)
	return collectOne(rows, "get ticket")
}

func (r *TicketRepository) Create(ctx context.Context, t ticket.Ticket) (ticket.Ticket, error) {
	rows, _ := r.pool.Query(ctx, `
		INSERT INTO tickets (name, status, departure_location, destination, price, ticket_type, time_start, time_end)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+ticketColumns,
		t.Name, t.Status, t.DepartureLocation, t.Destination, t.Price, t.Type, t.TimeStart, t.TimeEnd)
	return collectOne(rows, "create ticket")
}

func (r *TicketRepository) Update(ctx context.Context, id uuid.UUID, p ticket.Patch) (ticket.Ticket, error) {
	rows, _ := r.pool.Query(ctx, `
		UPDATE tickets SET
			name               = COALESCE($2, name),
			status             = COALESCE($3, status),
			departure_location = COALESCE($4, departure_location),
			destination        = COALESCE($5, destination),
			price              = COALESCE($6, price),
			ticket_type        = COALESCE($7, ticket_type),
			time_start         = COALESCE($8, time_start),
			time_end           = COALESCE($9, time_end),
			updated_at         = now()
		WHERE id = $1
		RETURNING `+ticketColumns,
		id, p.Name, p.Status, p.DepartureLocation, p.Destination, p.Price, p.Type, p.TimeStart, p.TimeEnd)
	return collectOne(rows, "update ticket")
}

func (r *TicketRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM tickets WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete ticket: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ticket.ErrNotFound
	}
	return nil
}

func scanTicket(row pgx.CollectableRow) (ticket.Ticket, error) {
	var t ticket.Ticket
	err := row.Scan(&t.ID, &t.Name, &t.Status, &t.DepartureLocation, &t.Destination, &t.Price,
		&t.Type, &t.TimeStart, &t.TimeEnd, &t.CreatedAt, &t.UpdatedAt)
	t.TimeStart, t.TimeEnd = t.TimeStart.UTC(), t.TimeEnd.UTC()
	t.CreatedAt, t.UpdatedAt = t.CreatedAt.UTC(), t.UpdatedAt.UTC()
	return t, err
}

func collectOne(rows pgx.Rows, op string) (ticket.Ticket, error) {
	t, err := pgx.CollectExactlyOneRow(rows, scanTicket)
	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		return t, nil
	case errors.Is(err, pgx.ErrNoRows):
		return ticket.Ticket{}, ticket.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == checkViolation:
		return ticket.Ticket{}, fmt.Errorf("%w: %s", ticket.ErrInvalid, pgErr.ConstraintName)
	default:
		return ticket.Ticket{}, fmt.Errorf("%s: %w", op, err)
	}
}
