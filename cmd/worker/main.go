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
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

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
		prometheus.MustRegister(sender.QueueDepth(db))
		mux := http.NewServeMux()
		mux.HandleFunc("GET /health", health(db))
		mux.Handle("GET /metrics", promhttp.Handler())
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

// health answers 200 when the database answers a ping within two seconds, and 503 when it
// does not: without it the worker claims nothing.
func health(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			slog.Error("health: the database does not answer", "err", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"status":"unavailable"}`)
			return
		}
		io.WriteString(w, `{"status":"ok"}`)
	}
}
