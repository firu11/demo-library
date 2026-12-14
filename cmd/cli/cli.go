package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/firu11/demo-library/internal/config"
	"github.com/firu11/demo-library/internal/library"
	"github.com/firu11/demo-library/sql/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "migrate" && os.Args[1] != "seed") {
		fmt.Fprintln(os.Stderr, "usage: cli migrate|seed")
		os.Exit(2)
	}
	command := os.Args[1]

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	slog.SetDefault(config.NewLogger(cfg))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	switch command {
	case "migrate":
		err = migrate(ctx, db)
	case "seed":
		err = seed(ctx, library.New(db))
	}
	if err != nil {
		panic(err)
	}

	slog.Info("command finished", "command", command)
}

// migrate applies all pending goose migrations.
func migrate(ctx context.Context, db *pgxpool.Pool) error {
	sqlDB := stdlib.OpenDBFromPool(db)
	defer sqlDB.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		return err
	}

	results, err := provider.Up(ctx)
	for _, r := range results {
		slog.Info("migration applied", "version", r.Source.Version, "file", r.Source.Path, "duration", r.Duration)
	}
	return err
}

// seed inserts a few sample authors and books unless the library already has authors.
func seed(ctx context.Context, lib *library.Library) error {
	authors, err := lib.Authors(ctx, "")
	if err != nil {
		return err
	}
	if len(authors) > 0 {
		slog.Info("library is not empty, skipping seed")
		return nil
	}

	karel, err := lib.CreateAuthor(ctx, library.AuthorInput{Name: "Karel Čapek"})
	if err != nil {
		return err
	}

	josef, err := lib.CreateAuthor(ctx, library.AuthorInput{Name: "Josef Čapek"})
	if err != nil {
		return err
	}

	books := []library.BookInput{
		{Title: "R.U.R.", Year: 1920, AuthorIDs: []int64{karel.ID}},
		{Title: "Válka s mloky", Year: 1936, AuthorIDs: []int64{karel.ID}},
		{Title: "Ze života hmyzu", Year: 1922, AuthorIDs: []int64{karel.ID, josef.ID}},
		{Title: "Povídání o pejskovi a kočičce", Year: 1929, AuthorIDs: []int64{josef.ID}},
	}
	for _, book := range books {
		if _, err := lib.CreateBook(ctx, book); err != nil {
			return err
		}
	}

	return nil
}
