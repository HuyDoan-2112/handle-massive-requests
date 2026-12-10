package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/ticket"
)

type TicketService interface {
	Search(ctx context.Context, f ticket.Filter) ([]ticket.Ticket, error)
	Get(ctx context.Context, id uuid.UUID) (ticket.Ticket, error)
	Create(ctx context.Context, t ticket.Ticket) (ticket.Ticket, error)
	Update(ctx context.Context, id uuid.UUID, p ticket.Patch) (ticket.Ticket, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type ticketHandler struct {
	svc TicketService
}

type searchQuery struct {
	From   string    `form:"from"`
	To     string    `form:"to"`
	Date   time.Time `form:"date" time_format:"2006-01-02" time_utc:"1"`
	Limit  int       `form:"limit" binding:"omitempty,min=1"`
	Offset int       `form:"offset" binding:"omitempty,min=0"`
}

type createRequest struct {
	Name              string           `json:"name" binding:"required"`
	Status            ticket.Status    `json:"status" binding:"omitempty,oneof=available reserved sold cancelled"`
	DepartureLocation string           `json:"departure_location" binding:"required"`
	Destination       string           `json:"destination" binding:"required"`
	Price             *decimal.Decimal `json:"price" binding:"required"`
	Type              ticket.Type      `json:"ticket_type" binding:"required,oneof=BasicEconomy Economy PremiumEconomy Business First"`
	TimeStart         time.Time        `json:"time_start" binding:"required"`
	TimeEnd           time.Time        `json:"time_end" binding:"required"`
}

type updateRequest struct {
	Name              *string          `json:"name" binding:"omitempty,min=1"`
	Status            *ticket.Status   `json:"status" binding:"omitempty,oneof=available reserved sold cancelled"`
	DepartureLocation *string          `json:"departure_location" binding:"omitempty,min=1"`
	Destination       *string          `json:"destination" binding:"omitempty,min=1"`
	Price             *decimal.Decimal `json:"price"`
	Type              *ticket.Type     `json:"ticket_type" binding:"omitempty,oneof=BasicEconomy Economy PremiumEconomy Business First"`
	TimeStart         *time.Time       `json:"time_start"`
	TimeEnd           *time.Time       `json:"time_end"`
}

func (h *ticketHandler) search(c *gin.Context) {
	var q searchQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		badRequest(c, err)
		return
	}
	f := ticket.Filter{From: q.From, To: q.To, Limit: q.Limit, Offset: q.Offset}
	if !q.Date.IsZero() {
		f.Date = &q.Date
	}

	tickets, err := h.svc.Search(c.Request.Context(), f)
	if err != nil {
		writeError(c, err)
		return
	}
	if tickets == nil {
		tickets = []ticket.Ticket{}
	}
	c.JSON(http.StatusOK, gin.H{"tickets": tickets})
}

func (h *ticketHandler) get(c *gin.Context) {
	id, ok := ticketID(c)
	if !ok {
		return
	}
	t, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *ticketHandler) create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	t, err := h.svc.Create(c.Request.Context(), ticket.Ticket{
		Name:              req.Name,
		Status:            req.Status,
		DepartureLocation: req.DepartureLocation,
		Destination:       req.Destination,
		Price:             *req.Price,
		Type:              req.Type,
		TimeStart:         req.TimeStart,
		TimeEnd:           req.TimeEnd,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *ticketHandler) update(c *gin.Context) {
	id, ok := ticketID(c)
	if !ok {
		return
	}
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	t, err := h.svc.Update(c.Request.Context(), id, ticket.Patch(req))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *ticketHandler) delete(c *gin.Context) {
	id, ok := ticketID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func ticketID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a UUID"})
		return uuid.Nil, false
	}
	return id, true
}

func badRequest(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ticket.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ticket.ErrInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
