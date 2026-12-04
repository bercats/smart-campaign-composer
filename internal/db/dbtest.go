//go:build integration

package db

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// fixture is a small, hand-checkable data set. After RESTART IDENTITY the users are ids 1 to 6.
// Users 1 to 3 match the case's example brief (İstanbul, cart add in the last 30 days, no purchase
// since), with every consent combination but none; user 4 bought after adding to the cart.
const fixture = `
INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent) VALUES
    ('Ayşe',             'ayse@example.com',   '+900000000001', 'İstanbul', true,  true),
    ('Mehmet',           'mehmet@example.com', '+900000000002', 'İstanbul', false, true),
    ('Gülizar Nurhayat', 'gulizar@example.com', '+900000000003', 'İstanbul', true,  false),
    ('Can',              'can@example.com',    '+900000000004', 'İstanbul', true,  true),
    ('Elif',             'elif@example.com',   '+900000000005', 'Ankara',   true,  true),
    ('Zeynep',           'zeynep@example.com', '+900000000006', 'İzmir',    false, false);
INSERT INTO events (user_id, type, occurred_at) VALUES
    (1, 'add_to_cart', now() - interval '3 days'),
    (2, 'add_to_cart', now() - interval '10 days'),
    (2, 'purchase',    now() - interval '60 days'),
    (3, 'add_to_cart', now() - interval '29 days'),
    (4, 'add_to_cart', now() - interval '5 days'),
    (4, 'purchase',    now() - interval '4 days'),
    (5, 'add_to_cart', now() - interval '2 days'),
    (6, 'product_view', now() - interval '1 day');`

var (
	rebuild    sync.Once
	rebuildErr error
)

// Open returns a pool on TEST_DATABASE_URL (a database whose name ends in "test") with empty tables and the fixture loaded.
// The first call in a test binary drops the schema and migrates from scratch, so the tests run
// on the schema of this checkout, whatever an earlier run left. Every caller shares one
// database: tests must not use t.Parallel, and `make test` runs packages one at a time (-p 1).
func Open(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL is not set: integration tests need a database, and make test starts one")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	// The schema is dropped below, so refuse anything that does not look like a test database.
	if name := pool.Config().ConnConfig.Database; !strings.HasSuffix(name, "test") {
		t.Fatalf("TEST_DATABASE_URL names database %q: its name must end in \"test\", because the harness drops its schema", name)
	}

	rebuild.Do(func() {
		if _, rebuildErr = pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); rebuildErr == nil {
			rebuildErr = Migrate(ctx, stdlib.OpenDBFromPool(pool))
		}
	})
	if rebuildErr != nil {
		t.Fatal(rebuildErr)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, events, campaigns, messages RESTART IDENTITY;`+fixture); err != nil {
		t.Fatal(err)
	}
	return pool
}
