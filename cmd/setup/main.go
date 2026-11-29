// Command setup runs once before the other services: it applies the migrations and seeds an empty database.
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/bercats/smart-campaign-composer/internal/db"
)

//go:embed seed.sql
var seedSQL string

func main() {
	if err := run(context.Background(), os.Getenv("DATABASE_URL")); err != nil {
		slog.Error("setup failed", "err", err)
		os.Exit(1)
	}
}

// run migrates, then seeds only if there are no users yet, so it is safe on every start.
func run(ctx context.Context, url string) error {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := db.Migrate(ctx, conn); err != nil {
		return err
	}
	var seeded bool
	if err := conn.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&seeded); err != nil {
		return err
	}
	if seeded {
		slog.Info("setup done, users already seeded")
		return nil
	}
	if _, err := conn.ExecContext(ctx, seedSQL); err != nil {
		return err
	}
	slog.Info("setup done, users seeded")
	return nil
}
