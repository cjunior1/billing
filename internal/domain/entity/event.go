package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// EventSource identifies how a usage event entered the system.
type EventSource string

const (
	// EventSourceAPI indicates the event was submitted via the real-time REST endpoint.
	EventSourceAPI EventSource = "api"
	// EventSourceBatch indicates the event was submitted as part of a batch file upload.
	EventSourceBatch EventSource = "batch"
)

// DLQErrorCode classifies why an event was routed to the dead-letter queue.
type DLQErrorCode string

const (
	// ErrCodeNoTariff indicates no active tariff was found for the event's product.
	ErrCodeNoTariff DLQErrorCode = "NO_TARIFF_FOUND"
	// ErrCodeUnresolvedVar indicates the CEL formula referenced an unresolvable variable.
	ErrCodeUnresolvedVar DLQErrorCode = "UNRESOLVED_VARIABLE"
	// ErrCodeFormulaError indicates the CEL formula evaluation returned an error.
	ErrCodeFormulaError DLQErrorCode = "FORMULA_ERROR"
	// ErrCodeFormulaTimeout indicates the CEL formula evaluation exceeded the time limit.
	ErrCodeFormulaTimeout DLQErrorCode = "FORMULA_TIMEOUT"
	// ErrCodeInternal indicates an unexpected internal error occurred during processing.
	ErrCodeInternal DLQErrorCode = "INTERNAL_ERROR"
)

// UsageEvent represents an incoming billable usage record from an external system.
type UsageEvent struct {
	ID          uuid.UUID
	ProductCode string
	MerchantID  string
	Amount      decimal.Decimal
	Metadata    map[string]any
	Source      EventSource // "api" | "batch"
	BatchID     *uuid.UUID
	OccurredAt  time.Time
	IngestedAt  time.Time
}

// BilledEvent represents the result of successfully pricing a UsageEvent.
type BilledEvent struct {
	ID           uuid.UUID
	UsageEventID uuid.UUID
	TariffID     uuid.UUID
	FormulaUsed  string
	InputVars    map[string]any
	ResultAmount decimal.Decimal
	TierApplied  *VolumeTier
	BilledAt     time.Time
}

// DLQEvent represents a UsageEvent that could not be priced and was routed
// to the dead-letter queue for later inspection or replay.
type DLQEvent struct {
	ID            uuid.UUID
	UsageEventID  *uuid.UUID
	OriginalEvent UsageEvent
	ErrorCode     DLQErrorCode
	ErrorMessage  string
	RetryCount    int
	FailedAt      time.Time
	ReplayedAt    *time.Time
}
