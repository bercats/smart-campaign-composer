// Command setup runs once before the other services: it applies the migrations and seeds the users.
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/bercats/smart-campaign-composer/migrations"
)

//go:embed seed.sql
var seedSQL string

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("setup failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return err
	}

	seeded, err := db.ExecContext(ctx, seedSQL)
	if err != nil {
		return err
	}
	users, _ := seeded.RowsAffected()
	slog.Info("setup done", "users_seeded", users)
	return nil
}
