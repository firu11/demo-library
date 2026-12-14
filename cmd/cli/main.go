// Command cli manages the library database from the terminal.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/firu11/demo-library/internal/config"
	"github.com/firu11/demo-library/internal/library"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"
)

type app struct {
	json bool
	pool *pgxpool.Pool
	lib  *library.Library
}

func main() {
	a := &app{}

	root := &cobra.Command{
		Use:          "cli",
		Short:        "Manage the library database",
		SilenceUsage: true,
	}
	root.PersistentFlags().BoolVar(&a.json, "json", false, "print output as JSON")
	root.AddCommand(a.seedCmd(), a.authorsCmd(), a.booksCmd())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// run wraps fn so it executes with a connected database.
func (a *app) run(fn func(ctx context.Context, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		slog.SetDefault(config.NewLogger(cfg))

		ctx := cmd.Context()
		a.pool, err = pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer a.pool.Close()

		a.lib = library.New(a.pool)
		return fn(ctx, args)
	}
}
