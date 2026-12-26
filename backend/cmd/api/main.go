package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lcaohoanq/shoppe/backend/internal/app"
	"github.com/lcaohoanq/shoppe/backend/internal/config"
	"github.com/lcaohoanq/shoppe/backend/internal/database"
)

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		client := http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://127.0.0.1:8080/api/v1/health")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return errors.New(resp.Status)
		}
		return nil
	}

	c, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, c.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = db.Ping(ctx); err != nil {
		return err
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			return database.Migrate(ctx, db, "internal/database/migrations")
		case "seed":
			return database.Seed(ctx, db, "seeds/catalog.sql")
		default:
			return errors.New("usage: shoppe [migrate|seed|healthcheck]")
		}
	}
	services := app.NewServices(db, c)
	server := http.Server{
		Addr:         c.Addr,
		Handler:      app.Router(services, db.Ping, c.Origin, "seeds/images"),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}
	slog.Info("Shoppe listening", "addr", c.Addr)
	stop, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-stop.Done():
		timeout, release := context.WithTimeout(ctx, 30*time.Second)
		defer release()
		return server.Shutdown(timeout)
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("Shoppe stopped", "error", err)
		os.Exit(1)
	}
}
