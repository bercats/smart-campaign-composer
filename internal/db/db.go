// Package db holds what every database user shares: the migrations runner and, under the
// integration build tag, the test harness.
package db

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"

	"github.com/bercats/smart-campaign-composer/migrations"
)

// Migrate applies every pending migration.
func Migrate(ctx context.Context, conn *sql.DB) error {
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.FS)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
