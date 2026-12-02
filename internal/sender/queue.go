package sender

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Message is one claimed row of the queue.
type Message struct {
	ID         int64
	CampaignID int64
	UserID     int64
	Channel    string // sms or email
	// Attempts is the row's attempts after the claim: 1 for a first attempt. It is the name
	// of this claim. Finalize changes the row only while the row still carries it.
	Attempts int
}

// Claim takes up to limit messages of one channel, sms or email, for sending and returns them.
//
// A row can be claimed when it is pending or retry and its next_attempt_at is not after the
// database's now(). The rows due longest are taken first. One statement makes each of them
// sending, sets its locked_at to now() and raises its attempts by one.
//
// No row is returned by two calls, however many run at once: a call passes over the rows
// another is claiming and does not wait for them (SKIP LOCKED). Nothing to claim is an empty
// result, not an error.
func Claim(ctx context.Context, db *pgxpool.Pool, channel string, limit int) ([]Message, error) {
	// The rows are picked in a CTE, which runs once: as a subquery the planner may run the
	// SELECT again for each row, and then more than limit rows are locked and taken.
	// The order is next_attempt_at alone, which the index messages_claimable gives. Approval
	// makes a whole campaign due at one instant, and a second sort key would have every claim
	// read and sort all of those rows to take a few.
	rows, _ := db.Query(ctx, `
		WITH due AS (
			SELECT id FROM messages
			WHERE channel = $1 AND status IN ('pending', 'retry') AND next_attempt_at <= now()
			ORDER BY next_attempt_at
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		)
		UPDATE messages m SET status = 'sending', locked_at = now(), attempts = m.attempts + 1
		FROM due WHERE m.id = due.id
		RETURNING m.id, m.campaign_id, m.user_id, m.channel, m.attempts`, channel, limit)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Message])
}

// Finalize ends the attempt that the claim of m started. It writes a to the row and reports
// whether it did:
//
//   - Sent: the row is sent, with sent_at = now().
//   - Retry: the row is retry, with next_attempt_at = now() + a.Delay.
//   - Failed: the row is failed, with last_error = a.Reason.
//   - Skipped: the row is skipped.
//
// now() is the database's. locked_at becomes null in each case, and attempts stays. Any other
// Status is an error.
//
// The row is written only while it is sending and its attempts is m.Attempts. If it is not,
// the claim is no longer the caller's: Reap took the row back, and another attempt may have
// it or may have ended it. Finalize then changes nothing and returns false and no error.
func Finalize(ctx context.Context, db *pgxpool.Pool, m Message, a Action) (bool, error) {
	if a.Status != Sent && a.Status != Retry && a.Status != Failed && a.Status != Skipped {
		return false, fmt.Errorf("finalize message %d: %q is not a status an attempt ends in", m.ID, a.Status)
	}
	tag, err := db.Exec(ctx, `
		UPDATE messages SET
			status = $3,
			locked_at = NULL,
			sent_at = CASE WHEN $3 = 'sent' THEN now() END,
			next_attempt_at = CASE WHEN $3 = 'retry' THEN now() + $4::interval ELSE next_attempt_at END,
			last_error = CASE WHEN $3 = 'failed' THEN $5 ELSE last_error END
		WHERE id = $1 AND status = 'sending' AND attempts = $2`,
		m.ID, m.Attempts, a.Status, a.Delay, a.Reason)
	return tag.RowsAffected() == 1, err
}

// Reap takes back the claims of a worker that died or stalled. Every sending row whose
// locked_at is more than stale before the database's now() becomes retry and due at once,
// with locked_at null. Reap returns how many rows it took back.
//
// attempts stays, whatever it is. The next Claim raises it, so a Finalize of the lost claim
// changes nothing. The request of the lost attempt may have reached the provider, and only
// another attempt with the same Idempotency-Key can find that out, so the row is tried again
// even when its attempts are used up.
func Reap(ctx context.Context, db *pgxpool.Pool, stale time.Duration) (int64, error) {
	// next_attempt_at stays: it was due when the row was claimed, so the row is due now, and
	// ahead of the rows that became due after it.
	tag, err := db.Exec(ctx, `
		UPDATE messages SET status = 'retry', locked_at = NULL
		WHERE status = 'sending' AND locked_at < now() - $1::interval`, stale)
	return tag.RowsAffected(), err
}
