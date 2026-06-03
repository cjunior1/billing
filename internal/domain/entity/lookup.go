package entity

import (
	"time"

	"github.com/google/uuid"
)

// LookupTable groups related key-value entries used as auxiliary data
// in CEL formula evaluation (e.g., interchange rates, regional taxes).
type LookupTable struct {
	ID          uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// LookupEntry is a single key-value pair belonging to a LookupTable.
type LookupEntry struct {
	ID            uuid.UUID
	LookupTableID uuid.UUID
	Key           string
	Value         string
	CreatedAt     time.Time
}
