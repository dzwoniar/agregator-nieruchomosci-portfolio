package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("catalog stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	startup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	db, err := pgxpool.New(startup, databaseURL)
	if err != nil {
		// Connection-string parsing errors can include the original value.
		return errors.New("invalid PostgreSQL connection configuration")
	}
	defer db.Close()

	if err := migrate(startup, db); err != nil {
		return fmt.Errorf("prepare database: %w", err)
	}

	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "import" {
			return errors.New("usage: catalog import <fixture>")
		}
		return enqueueFixture(startup, db, os.Args[2])
	}

	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		address = ":" + port
	}
	server := &http.Server{
		Addr:              address,
		Handler:           catalogHandler(db, os.Getenv("CATALOG_SECURE_COOKIE") == "1"),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	cleanupCtx, stopCleanup := context.WithCancel(ctx)
	defer stopCleanup()
	go cleanupDemoSessions(cleanupCtx, db)

	stopped := make(chan error, 1)
	go func() {
		slog.Info("catalog listening", "address", server.Addr)
		stopped <- server.ListenAndServe()
	}()

	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		return nil
	}
}
