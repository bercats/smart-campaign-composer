// Package campaign owns the campaigns and messages tables and every campaign status change.
package campaign

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("campaign not found")
	// ErrConflict means the campaign is not in the status the action needs.
	ErrConflict = errors.New("campaign is in the wrong status for this action")
)

// Content is the copy for both channels. EmailBody is plain text, paragraphs separated by blank lines.
type Content struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

type Campaign struct {
	ID            int64     `json:"id"`
	Brief         string    `json:"brief"`
	Status        string    `json:"status"`
	AudienceCount *int64    `json:"audience_count"` // null while the campaign is a draft
	Content       *Content  `json:"content"`        // null until content is generated
	CreatedAt     time.Time `json:"created_at"`
}

// The skeleton's hardcoded rule matches every user, so the audience is a plain count.
const selectCampaigns = `
	SELECT id, brief, status,
	       CASE WHEN status <> 'draft' THEN (SELECT count(*) FROM users) END,
	       content, created_at
	FROM campaigns`

func Create(ctx context.Context, db *pgxpool.Pool, brief string) (Campaign, error) {
	var id int64
	if err := db.QueryRow(ctx, `INSERT INTO campaigns (brief) VALUES ($1) RETURNING id`, brief).Scan(&id); err != nil {
		return Campaign{}, err
	}
	return Get(ctx, db, id)
}

func Get(ctx context.Context, db *pgxpool.Pool, id int64) (Campaign, error) {
	rows, _ := db.Query(ctx, selectCampaigns+` WHERE id = $1`, id)
	c, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Campaign])
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, ErrNotFound
	}
	return c, err
}

func List(ctx context.Context, db *pgxpool.Pool) ([]Campaign, error) {
	rows, _ := db.Query(ctx, selectCampaigns+` ORDER BY id DESC`)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Campaign])
}

// DeriveAudience moves a draft to audience_ready.
// shortcut: stores an empty placeholder rule that matches everyone; item 5 stores the derived rule.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return transition(ctx, db,
		`UPDATE campaigns SET rule = '{"conditions": []}', status = 'audience_ready', updated_at = now()
		 WHERE id = $1 AND status = 'draft'`, id)
}

// SaveContent stores generated content and moves audience_ready to content_ready.
func SaveContent(ctx context.Context, db *pgxpool.Pool, id int64, content Content) error {
	return transition(ctx, db,
		`UPDATE campaigns SET content = $2, status = 'content_ready', updated_at = now() WHERE id = $1 AND status = 'audience_ready'`,
		id, content)
}

// Approve moves content_ready to sending and queues one message per user and channel.
// Both happen in one transaction, so a campaign is never sending without its messages.
func Approve(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		err := transition(ctx, tx, `UPDATE campaigns SET status = 'sending', updated_at = now() WHERE id = $1 AND status = 'content_ready'`, id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO messages (campaign_id, user_id, channel)
			SELECT $1, u.id, c.channel
			FROM users u CROSS JOIN (VALUES ('sms'), ('email')) AS c (channel)`, id)
		return err
	})
}

// Counts returns the campaign's message totals as counts[channel][status].
func Counts(ctx context.Context, db *pgxpool.Pool, id int64) (map[string]map[string]int, error) {
	rows, _ := db.Query(ctx, `SELECT channel, status, count(*) FROM messages WHERE campaign_id = $1 GROUP BY channel, status`, id)
	counts := map[string]map[string]int{}
	var channel, status string
	var n int
	_, err := pgx.ForEachRow(rows, []any{&channel, &status, &n}, func() error {
		if counts[channel] == nil {
			counts[channel] = map[string]int{}
		}
		counts[channel][status] = n
		return nil
	})
	return counts, err
}

// execer is what a pool and a transaction share.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// transition runs one conditional UPDATE (WHERE status = expected), so the database decides a race.
// It returns ErrConflict when no row matched: the campaign is missing or in another status.
func transition(ctx context.Context, db execer, sql string, args ...any) error {
	tag, err := db.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 0 {
		err = ErrConflict
	}
	return err
}
