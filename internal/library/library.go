// Package library manages books and their authors stored in PostgreSQL.
package library

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"

	"github.com/jmoiron/sqlx"
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid input")
)

//go:embed schema.sql
var schema string

type Library struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Library {
	return &Library{db: db}
}

// Migrate creates the database schema if it does not exist yet.
func (l *Library) Migrate(ctx context.Context) error {
	_, err := l.db.ExecContext(ctx, schema)
	return err
}

// notFound translates a missing row into ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// affected returns ErrNotFound when the statement changed no rows.
func affected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
