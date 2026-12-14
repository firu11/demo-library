package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/firu11/demo-library/internal/library"
	"github.com/spf13/cobra"
)

func (a *app) booksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "books",
		Aliases: []string{"book", "b"},
		Short:   "Manage books",
	}

	var createIn, updateIn library.BookInput

	create := &cobra.Command{
		Use:     "create <title>",
		Aliases: []string{"add"},
		Short:   "Create a book",
		Example: "  cli books create R.U.R. --year 1920 --author 1\n  cli books create Ze života hmyzu --year 1922 --author 1,2",
		Args:    cobra.MinimumNArgs(1),
		RunE: a.run(func(ctx context.Context, args []string) error {
			createIn.Title = strings.Join(args, " ")

			book, err := a.lib.CreateBook(ctx, createIn)
			if err != nil {
				return err
			}
			return a.print(book, bookHeader, bookRow(book))
		}),
	}
	bookFlags(create, &createIn)

	update := &cobra.Command{
		Use:     "update <id> <title>",
		Short:   "Replace a book including its authors",
		Example: "  cli books update 1 R.U.R. --year 1920 --author 1",
		Args:    cobra.MinimumNArgs(2),
		RunE: a.run(func(ctx context.Context, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			updateIn.Title = strings.Join(args[1:], " ")

			book, err := a.lib.UpdateBook(ctx, id, updateIn)
			if err != nil {
				return err
			}
			return a.print(book, bookHeader, bookRow(book))
		}),
	}
	bookFlags(update, &updateIn)

	cmd.AddCommand(
		&cobra.Command{
			Use:     "list [query]",
			Aliases: []string{"ls"},
			Short:   "List books, optionally filtered by title",
			Example: "  cli books list\n  cli books list mloky",
			RunE: a.run(func(ctx context.Context, args []string) error {
				books, err := a.lib.Books(ctx, strings.Join(args, " "))
				if err != nil {
					return err
				}

				rows := make([][]string, len(books))
				for i, book := range books {
					rows[i] = bookRow(book)
				}
				return a.print(books, bookHeader, rows...)
			}),
		},
		&cobra.Command{
			Use:   "get <id>",
			Short: "Show a book with its authors",
			Args:  cobra.ExactArgs(1),
			RunE: a.run(func(ctx context.Context, args []string) error {
				id, err := parseID(args[0])
				if err != nil {
					return err
				}

				book, err := a.lib.Book(ctx, id)
				if err != nil {
					return err
				}
				return a.print(book, bookHeader, bookRow(book))
			}),
		},
		create,
		update,
		&cobra.Command{
			Use:     "delete <id>",
			Aliases: []string{"rm"},
			Short:   "Delete a book",
			Args:    cobra.ExactArgs(1),
			RunE: a.run(func(ctx context.Context, args []string) error {
				id, err := parseID(args[0])
				if err != nil {
					return err
				}

				if err := a.lib.DeleteBook(ctx, id); err != nil {
					return err
				}
				fmt.Printf("deleted book %d\n", id)
				return nil
			}),
		},
	)

	return cmd
}

// bookFlags registers the year and author flags shared by create and update.
func bookFlags(cmd *cobra.Command, in *library.BookInput) {
	cmd.Flags().IntVarP(&in.Year, "year", "y", 0, "publication year (required)")
	cmd.Flags().Int64SliceVarP(&in.AuthorIDs, "author", "a", nil, "author ID, repeatable or comma-separated")
	cmd.MarkFlagRequired("year")
}
