package main

import (
	"context"
	"log/slog"

	"github.com/firu11/demo-library/internal/library"
	"github.com/spf13/cobra"
)

func (a *app) seedCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "seed",
		Short: "Insert sample authors and books into an empty library",
		Args:  cobra.NoArgs,
		RunE: a.run(func(ctx context.Context, _ []string) error {
			return seed(ctx, a.lib)
		}),
	}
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

	slog.Info("library seeded", "authors", 2, "books", len(books))
	return nil
}
