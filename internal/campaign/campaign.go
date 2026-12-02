// Package campaign owns the campaigns table and every campaign status change. It inserts a
// campaign's messages at approval and reads them; from then on the worker, internal/sender,
// is what changes them.
package campaign

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

var (
	ErrNotFound = errors.New("campaign not found")
	// ErrConflict means the campaign is not in the status the action needs.
	ErrConflict = errors.New("campaign is in the wrong status for this action")
	// ErrAudienceEmpty means an approval would have queued no message to send. It is an
	// ErrConflict: errors.Is(ErrAudienceEmpty, ErrConflict) holds.
	ErrAudienceEmpty = fmt.Errorf("%w: nobody can receive it", ErrConflict)
)

type Campaign struct {
	ID     int64  `json:"id"`
	Brief  string `json:"brief"`
	Status string `json:"status"`
	// Generating is true while a content generation holds the lease.
	Generating bool  `json:"generating"`
	Rule       *Rule `json:"rule"` // null until an audience is derived
	// Audience is null when Rule is. Until approval it is never stored: Get recounts it from
	// the rule. From approval on Get reads it from the campaign's messages, so it no longer
	// moves with the users: Matched is the people who have messages, a channel's NoConsent its
	// skipped messages and Reachable the others, and Sample the five recipients with the lowest
	// ids, each with consent for a channel unless their message on it is skipped.
	Audience *Audience        `json:"audience"`
	Content  *content.Content `json:"content"` // null until content is saved
	// ContentVersion goes up by one on every save and every time the audience is derived,
	// and never down. It is 0 in a draft.
	ContentVersion int `json:"content_version"`
	// Lengths is null when Content is. It was measured when the content was saved, with the
	// longest first name the audience had then.
	Lengths   *content.Lengths `json:"lengths"`
	CreatedAt time.Time        `json:"created_at"`
	// ApprovedAt is when sending started, on the database clock. It is null until the campaign
	// is approved and never changes afterwards.
	ApprovedAt *time.Time `json:"approved_at"`
	// CompletedAt is when the worker found no open message left, on the database clock. It is
	// null until the campaign is completed.
	CompletedAt *time.Time `json:"completed_at"`
	// Delivery is null until the campaign is approved. Get counts it from the messages.
	Delivery *Delivery `json:"delivery"`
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
	Delivery  *Totals   `json:"delivery"` // null until the campaign is approved
}

func Create(ctx context.Context, db *pgxpool.Pool, brief string) (Campaign, error) {
	var id int64
	if err := db.QueryRow(ctx, `INSERT INTO campaigns (brief) VALUES ($1) RETURNING id`, brief).Scan(&id); err != nil {
		return Campaign{}, err
	}
	return Get(ctx, db, id)
}

// Get returns the campaign with its rule described and its audience: counted from the rule as
// the database is now, or, once the campaign is approved, read from its messages.
func Get(ctx context.Context, db *pgxpool.Pool, id int64) (Campaign, error) {
	var c Campaign
	var rule *segment.Rule
	err := db.QueryRow(ctx, `
		SELECT id, brief, status, NOT `+free+`, rule, content, content_version, lengths, created_at, approved_at, completed_at
		FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &c.Generating, &rule, &c.Content, &c.ContentVersion, &c.Lengths, &c.CreatedAt, &c.ApprovedAt, &c.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, ErrNotFound
	}
	if err == nil && c.ApprovedAt != nil {
		var snap Snapshot
		snap, err = Progress(ctx, db, id)
		c.Delivery = snap.Delivery
	}
	if err != nil || rule == nil {
		return c, err
	}
	// A rule without conditions says that no condition can express what the brief asks for.
	// It matches nobody, and segment.Compile refuses it, so it can never come to mean everyone.
	audience := Audience{Sample: []Person{}}
	switch {
	case c.ApprovedAt != nil:
		audience, err = recipients(ctx, db, id)
	case len(rule.Conditions) > 0:
		audience, err = CountAudience(ctx, db, *rule)
	}
	if err != nil {
		return Campaign{}, err
	}
	c.Audience = &audience
	c.Rule = &Rule{Conditions: []Condition{}, Unmapped: append([]string{}, rule.Unmapped...)} // [] in JSON, never null
	for _, cond := range rule.Conditions {
		c.Rule.Conditions = append(c.Rule.Conditions, Condition{Condition: cond, Text: segment.Describe(cond)})
	}
	return c, nil
}

// List returns the newest campaigns, at most 50, each approved one with the totals of its
// messages. A summary carries no audience, so listing runs no audience query.
func List(ctx context.Context, db *pgxpool.Pool) ([]Summary, error) {
	// The totals are counted per campaign: the index messages_dashboard covers that.
	rows, _ := db.Query(ctx, `
		SELECT c.id, c.brief, c.status, c.created_at, c.approved_at IS NOT NULL, t.total, t.sent, t.failed
		FROM (SELECT id, brief, status, created_at, approved_at FROM campaigns ORDER BY id DESC LIMIT 50) c,
		     LATERAL (SELECT count(*) FILTER (WHERE status <> 'skipped') AS total,
		                     count(*) FILTER (WHERE status = 'sent') AS sent,
		                     count(*) FILTER (WHERE status = 'failed') AS failed
		              FROM messages WHERE campaign_id = c.id) t
		ORDER BY c.id DESC`)
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Summary, error) {
		var s Summary
		var approved bool
		var totals Totals
		err := row.Scan(&s.ID, &s.Brief, &s.Status, &s.CreatedAt, &approved, &totals.Total, &totals.Sent, &totals.Failed)
		if approved {
			s.Delivery = &totals
		}
		return s, err
	})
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
// whichever of two requests finishes last. While a generation runs it is refused: the copy
// being written is for the audience as it is. It moves content_version on, so that an edit
// which was checked against the audience before this one is refused as stale.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64, brief string, rule segment.Rule) error {
	return transition(ctx, db, `
		UPDATE campaigns
		SET rule = $2, brief = $3, content = NULL, lengths = NULL, content_version = content_version + 1,
		    status = 'audience_ready', updated_at = now()
		WHERE id = $1 AND status = ANY($4) AND `+free, id, rule, brief, audienceOpen)
}

// free holds for a campaign with no generation running: no lease, or one that ran out.
const free = `(generating_until IS NULL OR generating_until <= now())`

// contentOpen holds the statuses in which the copy can be written, by a generation or by hand.
var contentOpen = []string{"audience_ready", "content_ready"}

// CanWriteContent reports whether the copy can be written in this status. As with
// CanDeriveAudience, the handler asks first and the UPDATE decides a race.
func CanWriteContent(status string) bool { return slices.Contains(contentOpen, status) }

// StartGeneration takes the generation lease for the given time, on the database clock. It
// returns the lease, which SaveGenerated and EndGeneration need: it is what tells this
// generation from a later one that took the lease after this one's ran out. version is the
// content_version the tab that asks shows, as in SaveContent: a generation replaces the copy,
// or with a note changes it, so it starts only from the copy that tab has shown. ErrConflict
// means that another generation holds the lease, that the version is no longer the current
// one, or that the status does not allow a generation.
func StartGeneration(ctx context.Context, db *pgxpool.Pool, id int64, version int, lease time.Duration) (time.Time, error) {
	var until time.Time
	err := db.QueryRow(ctx, `
		UPDATE campaigns SET generating_until = now() + make_interval(secs => $2)
		WHERE id = $1 AND status = ANY($3) AND content_version = $4 AND `+free+`
		RETURNING generating_until`, id, lease.Seconds(), contentOpen, version).Scan(&until)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrConflict
	}
	return until, err
}

// EndGeneration gives the lease back when nothing was saved. It does nothing when the lease
// is no longer this generation's.
func EndGeneration(ctx context.Context, db *pgxpool.Pool, id int64, lease time.Time) error {
	_, err := db.Exec(ctx, `UPDATE campaigns SET generating_until = NULL WHERE id = $1 AND generating_until = $2`, id, lease)
	return err
}

// saveContent is the one statement that stores copy: with its lengths, a new version and the
// status content_ready. The caller has validated the copy; what is stored is always valid.
const saveContent = `
	UPDATE campaigns
	SET content = $2, lengths = $3, content_version = content_version + 1, status = 'content_ready',
	    generating_until = NULL, updated_at = now()
	WHERE id = $1 AND status = ANY($4) AND `

// SaveGenerated stores the copy of the generation that holds the lease, and gives the lease
// back. ErrConflict means nothing was saved: the campaign was approved or cancelled meanwhile,
// or the lease ran out and is another generation's.
func SaveGenerated(ctx context.Context, db *pgxpool.Pool, id int64, lease time.Time, c content.Content, lengths content.Lengths) error {
	return transition(ctx, db, saveContent+`generating_until = $5`, id, c, lengths, contentOpen, lease)
}

// SaveContent stores copy the marketer edited. version is the content_version the editor
// started from. ErrConflict means nothing was saved: the version is no longer the current
// one, a generation is running, or the status does not allow it.
func SaveContent(ctx context.Context, db *pgxpool.Pool, id int64, version int, c content.Content, lengths content.Lengths) error {
	return transition(ctx, db, saveContent+`content_version = $5 AND `+free, id, c, lengths, contentOpen, version)
}

// Approve moves a content_ready campaign to sending and inserts its messages, in one
// transaction: a campaign is never sending without its messages, and never has messages
// without being sending. version is the content_version of the copy the marketer saw.
//
// The messages are one row per channel, sms and email, for every user the campaign's rule
// matches when Approve runs: pending for a user who consented to that channel, skipped for
// one who did not. A user is matched once, however many of their events fit the rule. Consent
// is read from users by the statement that inserts, never from the rule.
//
// Approve is idempotent. It returns nil when the campaign is sending or completed and was
// approved with this version, whether this call did that or an earlier one. A repeat changes
// nothing: no message is added or touched, and ApprovedAt stays. Of any number of concurrent
// calls with the same version one makes the transition, and all of them return nil.
//
// ErrConflict means nothing changed: the campaign is a draft, audience_ready or cancelled,
// its content_version is not version (before the approval or after it), or it does not
// exist. ErrAudienceEmpty, which is an ErrConflict, means no pending message would have been
// inserted: the rule matches nobody now, or nobody it matches consented to a channel. The
// transaction is then rolled back as a whole: the campaign stays content_ready and has no
// message, not even a skipped one.
//
// A running generation is not waited for. It finds the status changed and saves nothing
// (SaveGenerated).
func Approve(ctx context.Context, db *pgxpool.Pool, id int64, version int) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var rule segment.Rule
		err := tx.QueryRow(ctx, `
			UPDATE campaigns SET status = 'sending', approved_at = now(), updated_at = now()
			WHERE id = $1 AND status = 'content_ready' AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
		if errors.Is(err, pgx.ErrNoRows) {
			// Not this call's transition. If this version was approved before, that is the same
			// answer. An approved campaign keeps its status range and its version for good, so
			// reading them after the UPDATE lost is no race.
			var approved bool
			err = tx.QueryRow(ctx, `
				SELECT EXISTS (SELECT FROM campaigns
				               WHERE id = $1 AND status IN ('sending', 'completed') AND content_version = $2)`,
				id, version).Scan(&approved)
			if err == nil && !approved {
				err = ErrConflict
			}
			return err
		}
		if err != nil {
			return err
		}
		if len(rule.Conditions) == 0 {
			return ErrAudienceEmpty // matches nobody (see Get); segment.Compile would refuse it
		}
		matching, args, err := segment.Compile(rule)
		if err != nil {
			return err
		}
		// The compiled rule uses $1 to $n, so the campaign id is the argument after them. Consent
		// decides the status of each row here, in the statement that inserts it.
		var pending int
		err = tx.QueryRow(ctx, `
			WITH queued AS (
				INSERT INTO messages (campaign_id, user_id, channel, status)
				SELECT $`+strconv.Itoa(len(args)+1)+`::bigint, u.id, c.channel, CASE WHEN c.consent THEN 'pending' ELSE 'skipped' END
				FROM users u, LATERAL (VALUES ('sms', u.sms_consent), ('email', u.email_consent)) AS c (channel, consent)
				WHERE u.id IN (`+matching+`)
				ON CONFLICT DO NOTHING
				RETURNING status)
			SELECT count(*) FILTER (WHERE status = 'pending') FROM queued`, append(args, id)...).Scan(&pending)
		if err == nil && pending == 0 {
			err = ErrAudienceEmpty // the error rolls back the status and the skipped rows
		}
		return err
	})
}

// Cancel moves a draft, audience_ready or content_ready campaign to cancelled, with one
// conditional UPDATE, and leaves its rule and content as they are. It returns nil when the
// campaign is cancelled, whether this call did that or an earlier one. ErrConflict means
// nothing changed: the campaign is sending or completed, or it does not exist. Of a Cancel
// and an Approve that run at the same time exactly one wins, and the other returns
// ErrConflict.
func Cancel(ctx context.Context, db *pgxpool.Pool, id int64) error {
	// cancelled is in the list, so a repeat matches and changes nothing.
	return transition(ctx, db, `
		UPDATE campaigns SET status = 'cancelled', updated_at = now()
		WHERE id = $1 AND status IN ('draft', 'audience_ready', 'content_ready', 'cancelled')`, id)
}

// Complete moves every sending campaign that has no open message left (pending, sending or
// retry) to completed and sets completed_at, with one conditional UPDATE. The worker calls it
// about once a second. It is not part of ending a message: two attempts that end the last two
// messages at the same moment do not see each other's write, and neither would complete the
// campaign.
func Complete(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		UPDATE campaigns c SET status = 'completed', completed_at = now(), updated_at = now()
		WHERE c.status = 'sending'
		  AND NOT EXISTS (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status IN ('pending', 'sending', 'retry'))`)
	return err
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
