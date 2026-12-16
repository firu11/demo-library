package library

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Author struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AuthorInput struct {
	Name string `json:"name" validate:"required"`
}

// Authors returns authors whose name contains query (case-insensitive) ordered by name.
// An empty query matches all authors.
func (l *Library) Authors(ctx context.Context, query string) ([]Author, error) {
	rows, _ := l.db.Query(ctx, `
		SELECT id, name FROM authors
		WHERE position(lower($1) IN lower(name)) > 0
		ORDER BY name, id`,
		query,
	)
	return pgx.CollectRows(rows, pgx.RowToStructByName[Author])
}

// Author returns the author with the given ID.
func (l *Library) Author(ctx context.Context, id int64) (Author, error) {
	rows, _ := l.db.Query(ctx, `SELECT id, name FROM authors WHERE id = $1`, id)
	author, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Author])
	if errors.Is(err, pgx.ErrNoRows) {
		return Author{}, fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return author, err
}

// CreateAuthor stores a new author.
func (l *Library) CreateAuthor(ctx context.Context, in AuthorInput) (Author, error) {
	in.Name = strings.TrimSpace(in.Name)
	if err := l.validate.Struct(in); err != nil {
		return Author{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}

	rows, _ := l.db.Query(ctx, `INSERT INTO authors (name) VALUES ($1) RETURNING id, name`, in.Name)
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Author])
}

// UpdateAuthor replaces the author with the given ID.
func (l *Library) UpdateAuthor(ctx context.Context, id int64, in AuthorInput) (Author, error) {
	in.Name = strings.TrimSpace(in.Name)
	if err := l.validate.Struct(in); err != nil {
		return Author{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}

	rows, _ := l.db.Query(ctx, `UPDATE authors SET name = $2 WHERE id = $1 RETURNING id, name`, id, in.Name)
	author, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Author])
	if errors.Is(err, pgx.ErrNoRows) {
		return Author{}, fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return author, err
}

// DeleteAuthor removes the author and their links to books.
func (l *Library) DeleteAuthor(ctx context.Context, id int64) error {
	tag, err := l.db.Exec(ctx, `DELETE FROM authors WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return nil
}
