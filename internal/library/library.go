// Package library manages books and their authors stored in PostgreSQL.
package library

import (
	"context"
	_ "embed"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid input")
)

//go:embed schema.sql
var schema string

type Library struct {
	db       *pgxpool.Pool
	validate *validator.Validate
}

func New(db *pgxpool.Pool) *Library {
	return &Library{
		db:       db,
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

// Migrate creates the database schema if it does not exist yet.
func (l *Library) Migrate(ctx context.Context) error {
	_, err := l.db.Exec(ctx, schema)
	return err
}
