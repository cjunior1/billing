package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TariffStatus represents the lifecycle state of a tariff.
type TariffStatus string

const (
	// TariffStatusActive indicates the tariff is currently in use for pricing.
	TariffStatusActive TariffStatus = "active"
	// TariffStatusInactive indicates the tariff has been deactivated.
	TariffStatusInactive TariffStatus = "inactive"
)

// Tariff represents a pricing rule associated with a product.
// A tariff holds a CEL formula and optional volume tiers.
type Tariff struct {
	ID          uuid.UUID
	ProductID   uuid.UUID
	Formula     string       // CEL expression
	Description string
	ValidFrom   time.Time
	ValidTo     *time.Time   // nil = open-ended
	Status      TariffStatus
	Tiers       []VolumeTier // loaded eagerly when needed
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// VolumeTier defines a price band within a tariff based on usage quantity.
type VolumeTier struct {
	ID        uuid.UUID
	TariffID  uuid.UUID
	MinQty    decimal.Decimal
	MaxQty    *decimal.Decimal // nil = unbounded
	UnitPrice decimal.Decimal
	CreatedAt time.Time
}
