// Command api serves the HTTP API and its streams.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/httpapi"
	"github.com/bercats/smart-campaign-composer/internal/llm"
)

func main() {
	slog.Error("api stopped", "err", run())
	os.Exit(1)
}

func run() error {
	// First, so a wrong LLM_PROVIDER or a missing key stops the service before it serves.
	client, err := llm.FromEnv(os.Getenv)
	if err != nil {
		return err
	}
	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	slog.Info("api listening", "addr", ":8080", "llm", fmt.Sprintf("%T", client))
	return http.ListenAndServe(":8080", httpapi.New(db, client))
}
