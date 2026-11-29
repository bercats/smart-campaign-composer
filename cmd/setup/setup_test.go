//go:build integration

package main

import (
	"context"
	"os"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/db"
)

func TestSetupSeedsOnceAndCoversTheExampleBrief(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE users, events RESTART IDENTITY CASCADE`); err != nil { // setup seeds only an empty table
		t.Fatal(err)
	}

	// fingerprint changes if any user or event row is added, removed or altered.
	fingerprint := func() string {
		var s string
		err := pool.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM users) || '/' || (SELECT count(*) FROM events) || '/' ||
			       (SELECT md5(string_agg(u::text, ',' ORDER BY id)) FROM users u) || '/' ||
			       (SELECT md5(string_agg(e::text, ',' ORDER BY id)) FROM events e)`).Scan(&s)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	url := os.Getenv("TEST_DATABASE_URL")
	if err := run(ctx, url); err != nil {
		t.Fatal(err)
	}
	first := fingerprint()
	if err := run(ctx, url); err != nil {
		t.Fatal(err)
	}
	if again := fingerprint(); again != first {
		t.Fatalf("second setup changed the data: %s, then %s", first, again)
	}

	var longest int
	if err := pool.QueryRow(ctx, `SELECT max(char_length(first_name)) FROM users`).Scan(&longest); err != nil {
		t.Fatal(err)
	}
	if longest < 16 {
		t.Errorf("want some long first names for the length checks, the longest has %d letters", longest)
	}

	// The case's brief: İstanbul, added to the cart in the last 30 days, no purchase in the last 30 days.
	var total, sms, email, neither int
	err := pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE sms_consent), count(*) FILTER (WHERE email_consent),
		       count(*) FILTER (WHERE NOT sms_consent AND NOT email_consent)
		FROM users u
		WHERE city = 'İstanbul'
		  AND EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'add_to_cart' AND e.occurred_at > now() - interval '30 days')
		  AND NOT EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'purchase' AND e.occurred_at > now() - interval '30 days')`,
	).Scan(&total, &sms, &email, &neither)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("example-brief cohort: %d users, %d with SMS consent, %d with email consent, %d with neither", total, sms, email, neither)
	if total < 100 || total > 1000 {
		t.Errorf("want a few hundred users in the example-brief cohort, got %d", total)
	}
	if sms == total || email == total || neither == 0 {
		t.Errorf("want mixed consent in the cohort, got sms %d, email %d, neither %d of %d", sms, email, neither, total)
	}
}
