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
	"github.com/firu11/knihovna/internal/config"
	"github.com/firu11/knihovna/internal/library"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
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

	db, err := sqlx.ConnectContext(ctx, "pgx", cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	lib := library.New(db)

	switch command {
	case "migrate":
		err = lib.Migrate(ctx)
	case "seed":
		err = seed(ctx, lib)
	}
	if err != nil {
		panic(err)
	}

	slog.Info("command finished", "command", command)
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
