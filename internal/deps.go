// Package internal contains a build-time dependency anchor.
// This file ensures all required dependencies are included in go.mod and go.sum.
package internal

import (
	_ "github.com/golang-migrate/migrate/v4"
	_ "github.com/google/uuid"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/nats-io/nats.go"
	_ "github.com/redis/go-redis/v9"
	_ "github.com/shopspring/decimal"
	_ "github.com/stretchr/testify/assert"
	_ "github.com/google/cel-go/cel"
)
