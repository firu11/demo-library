package library

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/firu11/demo-library/internal/db"
	"github.com/jackc/pgx/v5"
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
	rows, err := l.q.ListAuthors(ctx, query)
	if err != nil {
		return nil, err
	}

	authors := make([]Author, len(rows))
	for i, row := range rows {
		authors[i] = Author(row)
	}
	return authors, nil
}

// Author returns the author with the given ID.
func (l *Library) Author(ctx context.Context, id int64) (Author, error) {
	author, err := l.q.GetAuthor(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Author{}, fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return Author(author), err
}

// CreateAuthor stores a new author.
func (l *Library) CreateAuthor(ctx context.Context, in AuthorInput) (Author, error) {
	if err := in.validate(); err != nil {
		return Author{}, err
	}

	author, err := l.q.CreateAuthor(ctx, strings.TrimSpace(in.Name))
	return Author(author), err
}

// UpdateAuthor replaces the author with the given ID.
func (l *Library) UpdateAuthor(ctx context.Context, id int64, in AuthorInput) (Author, error) {
	if err := in.validate(); err != nil {
		return Author{}, err
	}

	author, err := l.q.UpdateAuthor(ctx, db.UpdateAuthorParams{ID: id, Name: strings.TrimSpace(in.Name)})
	if errors.Is(err, pgx.ErrNoRows) {
		return Author{}, fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return Author(author), err
}

// DeleteAuthor removes the author and their links to books.
func (l *Library) DeleteAuthor(ctx context.Context, id int64) error {
	n, err := l.q.DeleteAuthor(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("author %d: %w", id, ErrNotFound)
	}
	return nil
}
