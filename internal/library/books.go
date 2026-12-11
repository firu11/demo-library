package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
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
	books := []Book{}
	err := l.db.SelectContext(ctx, &books, `
		SELECT id, title, year FROM books
		WHERE position(lower($1) IN lower(title)) > 0
		ORDER BY title, id`,
		query,
	)
	if err != nil {
		return nil, err
	}

	if err := l.loadAuthors(ctx, books); err != nil {
		return nil, err
	}

	return books, nil
}

// Book returns the book with the given ID including its authors.
func (l *Library) Book(ctx context.Context, id int64) (Book, error) {
	var book Book
	err := l.db.GetContext(ctx, &book, `SELECT id, title, year FROM books WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Book{}, fmt.Errorf("book %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return Book{}, err
	}

	books := []Book{book}
	if err := l.loadAuthors(ctx, books); err != nil {
		return Book{}, err
	}

	return books[0], nil
}

// loadAuthors fills in the authors of each book with a single query.
func (l *Library) loadAuthors(ctx context.Context, books []Book) error {
	ids := make([]int64, len(books))
	byID := make(map[int64]*Book, len(books))
	for i := range books {
		books[i].Authors = []Author{}
		ids[i] = books[i].ID
		byID[books[i].ID] = &books[i]
	}

	var links []struct {
		BookID int64 `db:"book_id"`
		Author
	}
	err := l.db.SelectContext(ctx, &links, `
		SELECT ba.book_id, a.id, a.name
		FROM book_authors ba
		JOIN authors a ON a.id = ba.author_id
		WHERE ba.book_id = ANY($1)
		ORDER BY a.name, a.id`,
		ids,
	)
	if err != nil {
		return err
	}

	for _, link := range links {
		book := byID[link.BookID]
		book.Authors = append(book.Authors, link.Author)
	}

	return nil
}

// CreateBook stores a new book and links it to the given authors.
func (l *Library) CreateBook(ctx context.Context, in BookInput) (Book, error) {
	if err := in.validate(); err != nil {
		return Book{}, err
	}

	tx, err := l.db.BeginTxx(ctx, nil)
	if err != nil {
		return Book{}, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.GetContext(ctx, &id, `INSERT INTO books (title, year) VALUES ($1, $2) RETURNING id`,
		strings.TrimSpace(in.Title), in.Year,
	)
	if err != nil {
		return Book{}, err
	}

	if err := linkAuthors(ctx, tx, id, in.AuthorIDs); err != nil {
		return Book{}, err
	}

	if err := tx.Commit(); err != nil {
		return Book{}, err
	}

	return l.Book(ctx, id)
}

// UpdateBook replaces the book with the given ID including its authors.
func (l *Library) UpdateBook(ctx context.Context, id int64, in BookInput) (Book, error) {
	if err := in.validate(); err != nil {
		return Book{}, err
	}

	tx, err := l.db.BeginTxx(ctx, nil)
	if err != nil {
		return Book{}, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `UPDATE books SET title = $2, year = $3 WHERE id = $1`,
		id, strings.TrimSpace(in.Title), in.Year,
	)
	if err != nil {
		return Book{}, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return Book{}, err
	}
	if n == 0 {
		return Book{}, fmt.Errorf("book %d: %w", id, ErrNotFound)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM book_authors WHERE book_id = $1`, id); err != nil {
		return Book{}, err
	}

	if err := linkAuthors(ctx, tx, id, in.AuthorIDs); err != nil {
		return Book{}, err
	}

	if err := tx.Commit(); err != nil {
		return Book{}, err
	}

	return l.Book(ctx, id)
}

// DeleteBook removes the book and its links to authors.
func (l *Library) DeleteBook(ctx context.Context, id int64) error {
	res, err := l.db.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("book %d: %w", id, ErrNotFound)
	}
	return nil
}

func linkAuthors(ctx context.Context, tx *sqlx.Tx, bookID int64, authorIDs []int64) error {
	_, err := tx.ExecContext(ctx, `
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
