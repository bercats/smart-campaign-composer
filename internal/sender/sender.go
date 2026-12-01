// Package sender delivers queued messages to the provider.
package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/content"
)

var client = &http.Client{Timeout: 5 * time.Second}

type message struct {
	ID        int64
	Channel   string
	FirstName string
	Email     string
	Phone     string
	Content   content.Content
}

// Run sends pending messages forever.
// shortcut: no claim, limiter, retries or shutdown, and a fixed pace of ten a second so the
// dashboard counters visibly move; item 11 replaces this loop.
func Run(ctx context.Context, db *pgxpool.Pool, providerURL string) {
	for range time.Tick(500 * time.Millisecond) {
		if err := sendBatch(ctx, db, providerURL); err != nil {
			slog.Error("send batch", "err", err)
		}
	}
}

func sendBatch(ctx context.Context, db *pgxpool.Pool, providerURL string) error {
	rows, _ := db.Query(ctx, `
		SELECT m.id, m.channel, u.first_name, u.email, u.phone, c.content
		FROM messages m
		JOIN users u ON u.id = m.user_id
		JOIN campaigns c ON c.id = m.campaign_id
		WHERE m.status = 'pending'
		ORDER BY m.id
		LIMIT 5`)
	batch, err := pgx.CollectRows(rows, pgx.RowToStructByPos[message])
	if err != nil {
		return err
	}
	for _, m := range batch {
		if err := send(ctx, providerURL, m); err != nil {
			slog.Error("send", "message", m.ID, "err", err) // the row stays pending and is picked up again
			continue
		}
		if _, err := db.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = now() WHERE id = $1`, m.ID); err != nil {
			return err
		}
	}
	_, err = db.Exec(ctx, `
		UPDATE campaigns c SET status = 'completed', updated_at = now()
		WHERE c.status = 'sending'
		  AND NOT EXISTS (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status = 'pending')`)
	return err
}

// send posts one message to the provider, rendered for its recipient. The email goes out as
// the HTML the preview shows. The message id is the idempotency key on every attempt.
// shortcut: the length is not asserted again for this recipient; item 11 fails such a row as too_long.
func send(ctx context.Context, providerURL string, m message) error {
	payload := map[string]string{"to": m.Phone, "text": content.Render(m.Content.SMS, m.FirstName)}
	if m.Channel == "email" {
		html, err := content.Email(content.Render(m.Content.EmailSubject, m.FirstName), content.Render(m.Content.EmailBody, m.FirstName))
		if err != nil {
			return err
		}
		payload = map[string]string{"to": m.Email, "subject": content.Render(m.Content.EmailSubject, m.FirstName), "html": html}
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, providerURL+"/"+m.Channel, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", strconv.FormatInt(m.ID, 10))
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("provider answered %s", resp.Status)
	}
	return nil
}
