package ticket

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrNotFound = errors.New("ticket not found")
	ErrInvalid  = errors.New("invalid ticket")
)

type Status string

const (
	StatusAvailable Status = "available"
	StatusReserved  Status = "reserved"
	StatusSold      Status = "sold"
	StatusCancelled Status = "cancelled"
)

type Type string

const (
	TypeBasicEconomy   Type = "BasicEconomy"
	TypeEconomy        Type = "Economy"
	TypePremiumEconomy Type = "PremiumEconomy"
	TypeBusiness       Type = "Business"
	TypeFirst          Type = "First"
)

type Ticket struct {
	ID                uuid.UUID       `json:"id"`
	Name              string          `json:"name"`
	Status            Status          `json:"status"`
	DepartureLocation string          `json:"departure_location"`
	Destination       string          `json:"destination"`
	Price             decimal.Decimal `json:"price"`
	Type              Type            `json:"ticket_type"`
	TimeStart         time.Time       `json:"time_start"`
	TimeEnd           time.Time       `json:"time_end"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type Filter struct {
	From   string
	To     string
	Date   *time.Time
	Limit  int
	Offset int
}

type Patch struct {
	Name              *string
	Status            *Status
	DepartureLocation *string
	Destination       *string
	Price             *decimal.Decimal
	Type              *Type
	TimeStart         *time.Time
	TimeEnd           *time.Time
}
