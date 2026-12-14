package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/firu11/demo-library/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Book struct {
	ID      int64    `json:"id"`
	Title   string   `json:"title"`
	Year    int      `json:"year"`
	Authors []Author `json:"authors"`
}

type BookInput struct {
	Title     string  `json:"title"`
	Year      int     `json:"year"`
	AuthorIDs []int64 `json:"authorIds"`
}

func (in BookInput) validate() error {
	if strings.TrimSpace(in.Title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalid)
	}
	if in.Year < 1 {
		return fmt.Errorf("%w: year must be positive", ErrInvalid)
	}
	return nil
}

// Books returns books whose title contains query (case-insensitive) ordered by title.
// An empty query matches all books.
func (l *Library) Books(ctx context.Context, query string) ([]Book, error) {
	rows, err := l.q.ListBooks(ctx, query)
	if err != nil {
		return nil, err
	}

	books := make([]Book, len(rows))
	for i, row := range rows {
		if books[i], err = newBook(db.GetBookRow(row)); err != nil {
			return nil, err
		}
	}
	return books, nil
}

// Book returns the book with the given ID including its authors.
func (l *Library) Book(ctx context.Context, id int64) (Book, error) {
	row, err := l.q.GetBook(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Book{}, fmt.Errorf("book %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return Book{}, err
	}

	return newBook(row)
}

// CreateBook stores a new book and links it to the given authors.
func (l *Library) CreateBook(ctx context.Context, in BookInput) (Book, error) {
	if err := in.validate(); err != nil {
		return Book{}, err
	}

	var id int64
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		q := l.q.WithTx(tx)

		var err error
		id, err = q.CreateBook(ctx, db.CreateBookParams{Title: strings.TrimSpace(in.Title), Year: int32(in.Year)})
		if err != nil {
			return err
		}

		return linkAuthors(ctx, q, id, in.AuthorIDs)
	})
	if err != nil {
		return Book{}, err
	}

	return l.Book(ctx, id)
}

// UpdateBook replaces the book with the given ID including its authors.
func (l *Library) UpdateBook(ctx context.Context, id int64, in BookInput) (Book, error) {
	if err := in.validate(); err != nil {
		return Book{}, err
	}

	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		q := l.q.WithTx(tx)

		n, err := q.UpdateBook(ctx, db.UpdateBookParams{ID: id, Title: strings.TrimSpace(in.Title), Year: int32(in.Year)})
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("book %d: %w", id, ErrNotFound)
		}

		if err := q.UnlinkBookAuthors(ctx, id); err != nil {
			return err
		}

		return linkAuthors(ctx, q, id, in.AuthorIDs)
	})
	if err != nil {
		return Book{}, err
	}

	return l.Book(ctx, id)
}

// DeleteBook removes the book and its links to authors.
func (l *Library) DeleteBook(ctx context.Context, id int64) error {
	n, err := l.q.DeleteBook(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("book %d: %w", id, ErrNotFound)
	}
	return nil
}

func newBook(row db.GetBookRow) (Book, error) {
	book := Book{ID: row.ID, Title: row.Title, Year: int(row.Year)}
	err := json.Unmarshal(row.Authors, &book.Authors)
	return book, err
}

func linkAuthors(ctx context.Context, q *db.Queries, bookID int64, authorIDs []int64) error {
	err := q.LinkBookAuthors(ctx, db.LinkBookAuthorsParams{BookID: bookID, AuthorIds: authorIDs})

	// 23503 is foreign_key_violation
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23503" {
		return fmt.Errorf("%w: unknown author", ErrInvalid)
	}
	return err
}
