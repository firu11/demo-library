package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/firu11/demo-library/internal/library"
	"github.com/spf13/cobra"
)

func (a *app) authorsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "authors",
		Aliases: []string{"author", "a"},
		Short:   "Manage authors",
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:     "list [query]",
			Aliases: []string{"ls"},
			Short:   "List authors, optionally filtered by name",
			Example: "  cli authors list\n  cli authors list čapek",
			RunE: a.run(func(ctx context.Context, args []string) error {
				authors, err := a.lib.Authors(ctx, strings.Join(args, " "))
				if err != nil {
					return err
				}

				rows := make([][]string, len(authors))
				for i, author := range authors {
					rows[i] = authorRow(author)
				}
				return a.print(authors, authorHeader, rows...)
			}),
		},
		&cobra.Command{
			Use:   "get <id>",
			Short: "Show an author",
			Args:  cobra.ExactArgs(1),
			RunE: a.run(func(ctx context.Context, args []string) error {
				id, err := parseID(args[0])
				if err != nil {
					return err
				}

				author, err := a.lib.Author(ctx, id)
				if err != nil {
					return err
				}
				return a.print(author, authorHeader, authorRow(author))
			}),
		},
		&cobra.Command{
			Use:     "create <name>",
			Aliases: []string{"add"},
			Short:   "Create an author",
			Example: "  cli authors create Karel Čapek",
			Args:    cobra.MinimumNArgs(1),
			RunE: a.run(func(ctx context.Context, args []string) error {
				author, err := a.lib.CreateAuthor(ctx, library.AuthorInput{Name: strings.Join(args, " ")})
				if err != nil {
					return err
				}
				return a.print(author, authorHeader, authorRow(author))
			}),
		},
		&cobra.Command{
			Use:     "update <id> <name>",
			Short:   "Rename an author",
			Example: "  cli authors update 1 Karel Čapek",
			Args:    cobra.MinimumNArgs(2),
			RunE: a.run(func(ctx context.Context, args []string) error {
				id, err := parseID(args[0])
				if err != nil {
					return err
				}

				author, err := a.lib.UpdateAuthor(ctx, id, library.AuthorInput{Name: strings.Join(args[1:], " ")})
				if err != nil {
					return err
				}
				return a.print(author, authorHeader, authorRow(author))
			}),
		},
		&cobra.Command{
			Use:     "delete <id>",
			Aliases: []string{"rm"},
			Short:   "Delete an author and their links to books",
			Args:    cobra.ExactArgs(1),
			RunE: a.run(func(ctx context.Context, args []string) error {
				id, err := parseID(args[0])
				if err != nil {
					return err
				}

				if err := a.lib.DeleteAuthor(ctx, id); err != nil {
					return err
				}
				fmt.Printf("deleted author %d\n", id)
				return nil
			}),
		},
	)

	return cmd
}
