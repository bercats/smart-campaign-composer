//go:build integration

package db_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bercats/smart-campaign-composer/internal/db"
)

// The schema itself refuses rows that break an invariant, whatever code path writes them.
func TestSchemaRejectsInvalidRows(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO campaigns (brief) VALUES ('b');
		INSERT INTO messages (campaign_id, user_id, channel) VALUES (1, 1, 'sms')`); err != nil {
		t.Fatal(err)
	}

	for name, sql := range map[string]string{
		"second message for one campaign, user and channel": `INSERT INTO messages (campaign_id, user_id, channel) VALUES (1, 1, 'sms')`,
		"unknown campaign status":                           `INSERT INTO campaigns (brief, status) VALUES ('b', 'approved')`,
		"unknown message status":                            `INSERT INTO messages (campaign_id, user_id, channel, status) VALUES (1, 2, 'sms', 'queued')`,
		"unknown channel":                                   `INSERT INTO messages (campaign_id, user_id, channel) VALUES (1, 2, 'push')`,
		"unknown event type":                                `INSERT INTO events (user_id, type, occurred_at) VALUES (1, 'login', now())`,
		"duplicate email": `INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
			VALUES ('X', 'ayse@example.com', '+909999999999', 'Bursa', true, true)`,
		"duplicate phone": `INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
			VALUES ('X', 'x@example.com', '+900000000001', 'Bursa', true, true)`,
		"audience_ready without a rule": `INSERT INTO campaigns (brief, status) VALUES ('b', 'audience_ready')`,
		"content_ready without content": `INSERT INTO campaigns (brief, status, rule) VALUES ('b', 'content_ready', '{}')`,
		"content without its lengths":   `INSERT INTO campaigns (brief, status, rule, content) VALUES ('b', 'audience_ready', '{}', '{}')`,
		"lengths without content":       `INSERT INTO campaigns (brief, status, rule, lengths) VALUES ('b', 'audience_ready', '{}', '{}')`,
		"sending without approved_at":   `INSERT INTO campaigns (brief, status, rule, content, lengths) VALUES ('b', 'sending', '{}', '{}', '{}')`,
		"approved_at on a draft":        `UPDATE campaigns SET approved_at = now() WHERE id = 1`,
		"completed_at on a draft":       `UPDATE campaigns SET completed_at = now() WHERE id = 1`,
		"sent without sent_at":          `UPDATE messages SET status = 'sent' WHERE id = 1`,
		"sent_at on an unsent message":  `UPDATE messages SET sent_at = now() WHERE id = 1`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := pool.Exec(ctx, sql)
			var pgErr *pgconn.PgError
			// Class 23 is integrity constraint violation: unique, check, foreign key, not null.
			if !errors.As(err, &pgErr) || !strings.HasPrefix(pgErr.Code, "23") {
				t.Fatalf("want a constraint violation, got %v", err)
			}
		})
	}
}
