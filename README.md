# Demo Library

A REST API for managing books and authors (many-to-many), built with Go, Echo v5 and PostgreSQL.

## Run

```sh
docker compose --profile seed up --build     # db, migration, sample data, API on :8080
docker compose --profile migrate up --build  # db, migration, API
docker compose up --build                    # db, API (schema must already exist)
```

Without Docker:

```sh
export DATABASE_URL=postgres://user:pass@localhost:5432/knihovna
go run ./cmd/cli migrate
go run ./cmd/api
```

| Variable       | Default | Description                       |
| -------------- | ------- | --------------------------------- |
| `DATABASE_URL` |         | PostgreSQL connection (required)  |
| `HTTP_ADDR`    | `:8080` | HTTP listen address               |
| `PRODUCTION`   | `false` | JSON logs instead of colored text |
| `CORS_ORIGINS` | `*`     | Comma-separated allowed origins   |

## Database

```
sqlc.yaml         sqlc config
sql/migrations/   goose migrations (001_name.sql, 002_name.sql, ...), embedded into the CLI
sql/queries/      SQL queries for sqlc
internal/db/      generated code, do not edit
```

`go run ./cmd/cli migrate` applies pending migrations. Name new migrations by hand with a
3-digit version (e.g. `002_add_isbn.sql`) using `-- +goose Up` / `-- +goose Down` sections.
After changing migrations or queries, regenerate the Go code:

```sh
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
```

## API

| Method | Path           | Body / query                               |
| ------ | -------------- | ------------------------------------------ |
| GET    | `/books?q=`    | `q` searches titles (optional)             |
| POST   | `/books`       | `{"title": "", "year": 0, "authorIds": []}` |
| GET    | `/books/:id`   |                                            |
| PUT    | `/books/:id`   | same as POST                               |
| DELETE | `/books/:id`   |                                            |
| GET    | `/authors?q=`  | `q` searches names (optional)              |
| POST   | `/authors`     | `{"name": ""}`                             |
| GET    | `/authors/:id` |                                            |
| PUT    | `/authors/:id` | same as POST                               |
| DELETE | `/authors/:id` |                                            |

```sh
curl -X POST localhost:8080/authors -H 'Content-Type: application/json' -d '{"name": "Karel Čapek"}'
curl -X POST localhost:8080/books -H 'Content-Type: application/json' \
  -d '{"title": "R.U.R.", "year": 1920, "authorIds": [1]}'
```

Invalid input returns `400`, missing resources `404`.
