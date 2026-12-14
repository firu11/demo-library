-- name: ListAuthors :many
SELECT id, name FROM authors
WHERE position(lower(sqlc.arg(query)::text) IN lower(name)) > 0
ORDER BY name, id;

-- name: GetAuthor :one
SELECT id, name FROM authors WHERE id = $1;

-- name: CreateAuthor :one
INSERT INTO authors (name) VALUES ($1) RETURNING id, name;

-- name: UpdateAuthor :one
UPDATE authors SET name = $2 WHERE id = $1 RETURNING id, name;

-- name: DeleteAuthor :execrows
DELETE FROM authors WHERE id = $1;
