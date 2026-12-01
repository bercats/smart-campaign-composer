// Package campaign owns the campaigns and messages tables and every campaign status change.
package campaign

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/segment"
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
	ID     int64  `json:"id"`
	Brief  string `json:"brief"`
	Status string `json:"status"`
	Rule   *Rule  `json:"rule"` // null until an audience is derived
	// Audience is null when Rule is. It is never stored: Get recounts it from the rule.
	Audience  *Audience `json:"audience"`
	Content   *Content  `json:"content"` // null until content is generated
	CreatedAt time.Time `json:"created_at"`
}

// Rule is a stored rule as the API shows it.
type Rule struct {
	Conditions []Condition `json:"conditions"`
	Unmapped   []string    `json:"unmapped"`
}

// Condition is a stored condition with the sentence fragment the UI renders for it.
type Condition struct {
	segment.Condition
	Text string `json:"text"`
}

// Summary is a campaign in the list.
type Summary struct {
	ID        int64     `json:"id"`
	Brief     string    `json:"brief"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func Create(ctx context.Context, db *pgxpool.Pool, brief string) (Campaign, error) {
	var id int64
	if err := db.QueryRow(ctx, `INSERT INTO campaigns (brief) VALUES ($1) RETURNING id`, brief).Scan(&id); err != nil {
		return Campaign{}, err
	}
	return Get(ctx, db, id)
}

// Get returns the campaign with its rule described and its audience counted as the database
// is now.
func Get(ctx context.Context, db *pgxpool.Pool, id int64) (Campaign, error) {
	var c Campaign
	var rule *segment.Rule
	err := db.QueryRow(ctx, `SELECT id, brief, status, rule, content, created_at FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &rule, &c.Content, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, ErrNotFound
	}
	if err != nil || rule == nil {
		return c, err
	}
	// A rule without conditions says that no condition can express what the brief asks for.
	// It matches nobody, and segment.Compile refuses it, so it can never come to mean everyone.
	audience := Audience{Sample: []Person{}}
	if len(rule.Conditions) > 0 {
		if audience, err = CountAudience(ctx, db, *rule); err != nil {
			return Campaign{}, err
		}
	}
	c.Audience = &audience
	c.Rule = &Rule{Conditions: []Condition{}, Unmapped: append([]string{}, rule.Unmapped...)} // [] in JSON, never null
	for _, cond := range rule.Conditions {
		c.Rule.Conditions = append(c.Rule.Conditions, Condition{Condition: cond, Text: segment.Describe(cond)})
	}
	return c, nil
}

// Status returns only the campaign's status. The dashboard stream reads it every second and
// needs no audience.
func Status(ctx context.Context, db *pgxpool.Pool, id int64) (string, error) {
	var status string
	err := db.QueryRow(ctx, `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return status, err
}

// List returns the newest campaigns, at most 50. A summary carries no audience, so listing
// runs no audience query.
func List(ctx context.Context, db *pgxpool.Pool) ([]Summary, error) {
	rows, _ := db.Query(ctx, `SELECT id, brief, status, created_at FROM campaigns ORDER BY id DESC LIMIT 50`)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Summary])
}

// audienceOpen holds the statuses in which the audience can still be derived.
var audienceOpen = []string{"draft", "audience_ready", "content_ready"}

// CanDeriveAudience reports whether DeriveAudience is allowed in this status. The handler asks
// before it pays for a model call. The UPDATE in DeriveAudience still decides a race.
func CanDeriveAudience(status string) bool { return slices.Contains(audienceOpen, status) }

// DeriveAudience stores a rule that segment.Validate accepted, or one without conditions for a
// brief nothing of which can be applied (see Get), and moves the campaign to audience_ready.
// It is allowed again from audience_ready, and from content_ready, where it discards the
// content written for the old audience. brief is the text the rule was derived from. It is
// stored in the same statement, so the stored rule always belongs to the stored brief,
// whichever of two requests finishes last.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64, brief string, rule segment.Rule) error {
	return transition(ctx, db, `
		UPDATE campaigns
		SET rule = $2, brief = $3, content = NULL, status = 'audience_ready', updated_at = now()
		WHERE id = $1 AND status = ANY($4)`, id, rule, brief, audienceOpen)
}

// SaveContent stores generated content and moves audience_ready to content_ready.
func SaveContent(ctx context.Context, db *pgxpool.Pool, id int64, content Content) error {
	return transition(ctx, db,
		`UPDATE campaigns SET content = $2, status = 'content_ready', updated_at = now() WHERE id = $1 AND status = 'audience_ready'`,
		id, content)
}

// Approve moves content_ready to sending and queues one message per user and channel.
// Both happen in one transaction, so a campaign is never sending without its messages.
// shortcut: queues every user, not the rule's audience, and ignores consent; item 9 materializes from the compiled rule.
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
