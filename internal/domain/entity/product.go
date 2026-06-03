// Package entity defines the core domain entities for the billing platform.
package entity

import (
	"time"

	"github.com/google/uuid"
)

// ProductStatus represents the lifecycle state of a product.
type ProductStatus string

const (
	// ProductStatusActive indicates the product is available for billing.
	ProductStatusActive ProductStatus = "active"
	// ProductStatusInactive indicates the product has been deactivated.
	ProductStatusInactive ProductStatus = "inactive"
)

// Product represents a billable service or item managed by the platform.
type Product struct {
	ID           uuid.UUID
	Name         string
	Description  string
	ExternalCode string
	Status       ProductStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
