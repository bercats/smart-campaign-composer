// Command worker sends queued messages to the provider.
package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/sender"
)

func main() {
	// SIGTERM is what `docker compose stop` sends. Run then finishes what it has claimed.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		slog.Error("worker stopped", "err", err)
		os.Exit(1)
	}

	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, `{"status":"ok"}`)
		})
		slog.Error("worker stopped", "err", http.ListenAndServe(":8081", mux))
		os.Exit(1)
	}()

	slog.Info("worker started", "provider", os.Getenv("PROVIDER_URL"))
	if err := sender.Run(ctx, db, sender.Config{ProviderURL: os.Getenv("PROVIDER_URL")}); err != nil {
		slog.Error("worker stopped", "err", err)
		os.Exit(1)
	}
	slog.Info("worker stopped")
}
