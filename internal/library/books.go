package library

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

// selectBooks loads books with their authors aggregated into a JSON array.
const selectBooks = `
SELECT b.id, b.title, b.year,
       COALESCE(
           json_agg(json_build_object('id', a.id, 'name', a.name) ORDER BY a.name, a.id)
               FILTER (WHERE a.id IS NOT NULL),
           '[]'
       ) AS authors
FROM books b
LEFT JOIN book_authors ba ON ba.book_id = b.id
LEFT JOIN authors a ON a.id = ba.author_id
`

// Books returns books whose title contains query (case-insensitive) ordered by title.
// An empty query matches all books.
func (l *Library) Books(ctx context.Context, query string) ([]Book, error) {
	rows, _ := l.db.Query(ctx, selectBooks+`
		WHERE position(lower($1) IN lower(b.title)) > 0
		GROUP BY b.id
		ORDER BY b.title, b.id`,
		query,
	)
	return pgx.CollectRows(rows, pgx.RowToStructByName[Book])
}

// Book returns the book with the given ID including its authors.
func (l *Library) Book(ctx context.Context, id int64) (Book, error) {
	rows, _ := l.db.Query(ctx, selectBooks+`WHERE b.id = $1 GROUP BY b.id`, id)
	book, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Book])
	if errors.Is(err, pgx.ErrNoRows) {
		return Book{}, fmt.Errorf("book %d: %w", id, ErrNotFound)
	}
	return book, err
}

// CreateBook stores a new book and links it to the given authors.
func (l *Library) CreateBook(ctx context.Context, in BookInput) (Book, error) {
	if err := in.validate(); err != nil {
		return Book{}, err
	}

	var id int64
	err := pgx.BeginFunc(ctx, l.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO books (title, year) VALUES ($1, $2) RETURNING id`,
			strings.TrimSpace(in.Title), in.Year,
		).Scan(&id)
		if err != nil {
			return err
		}

		return linkAuthors(ctx, tx, id, in.AuthorIDs)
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

	err := pgx.BeginFunc(ctx, l.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE books SET title = $2, year = $3 WHERE id = $1`,
			id, strings.TrimSpace(in.Title), in.Year,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("book %d: %w", id, ErrNotFound)
		}

		if _, err := tx.Exec(ctx, `DELETE FROM book_authors WHERE book_id = $1`, id); err != nil {
			return err
		}

		return linkAuthors(ctx, tx, id, in.AuthorIDs)
	})
	if err != nil {
		return Book{}, err
	}

	return l.Book(ctx, id)
}

// DeleteBook removes the book and its links to authors.
func (l *Library) DeleteBook(ctx context.Context, id int64) error {
	tag, err := l.db.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("book %d: %w", id, ErrNotFound)
	}
	return nil
}

func linkAuthors(ctx context.Context, tx pgx.Tx, bookID int64, authorIDs []int64) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO book_authors (book_id, author_id)
		SELECT $1::bigint, unnest($2::bigint[])
		ON CONFLICT DO NOTHING`,
		bookID, authorIDs,
	)

	// 23503 is foreign_key_violation
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23503" {
		return fmt.Errorf("%w: unknown author", ErrInvalid)
	}
	return err
}
