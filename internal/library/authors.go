package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Author struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AuthorInput struct {
	Name string `json:"name"`
}

func (in AuthorInput) validate() error {
	if strings.TrimSpace(in.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalid)
	}
	return nil
}

// Authors returns authors whose name contains query (case-insensitive) ordered by name.
// An empty query matches all authors.
func (l *Library) Authors(ctx context.Context, query string) ([]Author, error) {
	authors := []Author{}
	err := l.db.SelectContext(ctx, &authors, `
		SELECT id, name FROM authors
		WHERE position(lower($1) IN lower(name)) > 0
		ORDER BY name, id`,
		query,
	)
	return authors, err
}

// Author returns the author with the given ID.
func (l *Library) Author(ctx context.Context, id int64) (Author, error) {
	var author Author
	err := l.db.GetContext(ctx, &author, `SELECT id, name FROM authors WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Author{}, fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return author, err
}

// CreateAuthor stores a new author.
func (l *Library) CreateAuthor(ctx context.Context, in AuthorInput) (Author, error) {
	if err := in.validate(); err != nil {
		return Author{}, err
	}

	var author Author
	err := l.db.GetContext(ctx, &author, `INSERT INTO authors (name) VALUES ($1) RETURNING id, name`,
		strings.TrimSpace(in.Name),
	)
	return author, err
}

// UpdateAuthor replaces the author with the given ID.
func (l *Library) UpdateAuthor(ctx context.Context, id int64, in AuthorInput) (Author, error) {
	if err := in.validate(); err != nil {
		return Author{}, err
	}

	var author Author
	err := l.db.GetContext(ctx, &author, `UPDATE authors SET name = $2 WHERE id = $1 RETURNING id, name`,
		id, strings.TrimSpace(in.Name),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Author{}, fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return author, err
}

// DeleteAuthor removes the author and their links to books.
func (l *Library) DeleteAuthor(ctx context.Context, id int64) error {
	res, err := l.db.ExecContext(ctx, `DELETE FROM authors WHERE id = $1`, id)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return nil
}
