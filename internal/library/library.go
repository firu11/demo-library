// Package library manages books and their authors stored in PostgreSQL.
package library

import (
	"errors"

	"github.com/firu11/demo-library/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid input")
)

type Library struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func New(pool *pgxpool.Pool) *Library {
	return &Library{pool: pool, q: db.New(pool)}
}
