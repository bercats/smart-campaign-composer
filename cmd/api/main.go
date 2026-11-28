// Command api serves the HTTP API and its streams.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/httpapi"
)

func main() {
	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err == nil {
		slog.Info("api listening", "addr", ":8080")
		err = http.ListenAndServe(":8080", httpapi.New(db))
	}
	slog.Error("api stopped", "err", err)
	os.Exit(1)
}
