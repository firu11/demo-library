FROM golang:1.27-alpine AS build
WORKDIR /src
RUN CGO_ENABLED=0 go install -trimpath -ldflags="-s -w" \
    -tags="no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb" \
    github.com/pressly/goose/v3/cmd/goose@v3.30.2
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

FROM alpine:3.25 AS migrate
COPY --from=build /go/bin/goose /usr/local/bin/
COPY sql/migrations /migrations
ENV GOOSE_DRIVER=postgres GOOSE_MIGRATION_DIR=/migrations
USER nobody
CMD ["goose", "up"]

FROM alpine:3.25
COPY --from=build /out/ /usr/local/bin/
USER nobody
CMD ["api"]
