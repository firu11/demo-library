-- name: ListBooks :many
SELECT b.id, b.title, b.year,
       COALESCE(
           json_agg(json_build_object('id', a.id, 'name', a.name) ORDER BY a.name, a.id)
               FILTER (WHERE a.id IS NOT NULL),
           '[]'
       )::json AS authors
FROM books b
LEFT JOIN book_authors ba ON ba.book_id = b.id
LEFT JOIN authors a ON a.id = ba.author_id
WHERE position(lower(sqlc.arg(query)::text) IN lower(b.title)) > 0
GROUP BY b.id
ORDER BY b.title, b.id;

-- name: GetBook :one
SELECT b.id, b.title, b.year,
       COALESCE(
           json_agg(json_build_object('id', a.id, 'name', a.name) ORDER BY a.name, a.id)
               FILTER (WHERE a.id IS NOT NULL),
           '[]'
       )::json AS authors
FROM books b
LEFT JOIN book_authors ba ON ba.book_id = b.id
LEFT JOIN authors a ON a.id = ba.author_id
WHERE b.id = $1
GROUP BY b.id;

-- name: CreateBook :one
INSERT INTO books (title, year) VALUES ($1, $2) RETURNING id;

-- name: UpdateBook :execrows
UPDATE books SET title = $2, year = $3 WHERE id = $1;

-- name: DeleteBook :execrows
DELETE FROM books WHERE id = $1;

-- name: UnlinkBookAuthors :exec
DELETE FROM book_authors WHERE book_id = $1;

-- name: LinkBookAuthors :exec
INSERT INTO book_authors (book_id, author_id)
SELECT sqlc.arg(book_id)::bigint, unnest(sqlc.arg(author_ids)::bigint[])
ON CONFLICT DO NOTHING;
