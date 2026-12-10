package ticket

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ticketService interface {
	Search(ctx context.Context, f Filter) ([]Ticket, error)
	Get(ctx context.Context, id uuid.UUID) (Ticket, error)
	Create(ctx context.Context, t Ticket) (Ticket, error)
	Update(ctx context.Context, id uuid.UUID, p Patch) (Ticket, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Handler struct {
	svc ticketService
}

func NewHandler(svc ticketService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	tickets := rg.Group("/tickets")
	tickets.GET("", h.search)
	tickets.POST("", h.create)
	tickets.GET("/:id", h.get)
	tickets.PATCH("/:id", h.update)
	tickets.DELETE("/:id", h.delete)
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
	Status            Status           `json:"status" binding:"omitempty,oneof=available reserved sold cancelled"`
	DepartureLocation string           `json:"departure_location" binding:"required"`
	Destination       string           `json:"destination" binding:"required"`
	Price             *decimal.Decimal `json:"price" binding:"required"`
	Type              Type             `json:"ticket_type" binding:"required,oneof=BasicEconomy Economy PremiumEconomy Business First"`
	TimeStart         time.Time        `json:"time_start" binding:"required"`
	TimeEnd           time.Time        `json:"time_end" binding:"required"`
}

type updateRequest struct {
	Name              *string          `json:"name" binding:"omitempty,min=1"`
	Status            *Status          `json:"status" binding:"omitempty,oneof=available reserved sold cancelled"`
	DepartureLocation *string          `json:"departure_location" binding:"omitempty,min=1"`
	Destination       *string          `json:"destination" binding:"omitempty,min=1"`
	Price             *decimal.Decimal `json:"price"`
	Type              *Type            `json:"ticket_type" binding:"omitempty,oneof=BasicEconomy Economy PremiumEconomy Business First"`
	TimeStart         *time.Time       `json:"time_start"`
	TimeEnd           *time.Time       `json:"time_end"`
}

func (h *Handler) search(c *gin.Context) {
	var q searchQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		badRequest(c, err)
		return
	}
	f := Filter{From: q.From, To: q.To, Limit: q.Limit, Offset: q.Offset}
	if !q.Date.IsZero() {
		f.Date = &q.Date
	}

	tickets, err := h.svc.Search(c.Request.Context(), f)
	if err != nil {
		writeError(c, err)
		return
	}
	if tickets == nil {
		tickets = []Ticket{}
	}
	c.JSON(http.StatusOK, gin.H{"tickets": tickets})
}

func (h *Handler) get(c *gin.Context) {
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

func (h *Handler) create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	t, err := h.svc.Create(c.Request.Context(), Ticket{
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

func (h *Handler) update(c *gin.Context) {
	id, ok := ticketID(c)
	if !ok {
		return
	}
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	t, err := h.svc.Update(c.Request.Context(), id, Patch(req))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *Handler) delete(c *gin.Context) {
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
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
