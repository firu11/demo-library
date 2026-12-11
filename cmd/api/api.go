package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/firu11/demo-library/internal/config"
	"github.com/firu11/demo-library/internal/library"
	"github.com/firu11/demo-library/internal/rest"
	"github.com/firu11/knihovna/internal/config"
	"github.com/firu11/knihovna/internal/library"
	"github.com/firu11/knihovna/internal/rest"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v5"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger := config.NewLogger(cfg)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sqlx.ConnectContext(ctx, "pgx", cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)

	// on a signal, Start stops accepting connections and returns once in-flight requests finish
	server := echo.StartConfig{
		Address:    cfg.Address,
		HideBanner: true,
	}
	if err := server.Start(ctx, rest.New(library.New(db), cfg, logger)); err != nil {
		panic(err)
	}
}
