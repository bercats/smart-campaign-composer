// Package sender is the worker's side of the send queue. It delivers a campaign's messages to
// the provider: each at most once by the provider's ledger, within the rate cap, whatever fails.
//
// # The queue
//
// The messages table is the queue, one row per (campaign, user, channel). Approval inserts a
// row as pending and due at once, or as skipped for a user without consent. A row is sending
// while an attempt has it, and retry while it waits for its next attempt. pending, sending and
// retry are open. sent, failed and skipped are final: nothing in this package changes such a
// row again.
//
// # Duplicates
//
// An attempt whose answer is lost may have been delivered: a timeout, a dropped connection, a
// 500 after the delivery, a worker that died. Such a message is tried again, and every attempt
// of a message carries the same Idempotency-Key, the message id in decimal, by which the
// provider delivers it once.
package sender

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotImplemented is what a stub returns until the worker is built.
var ErrNotImplemented = errors.New("not implemented")

// The statuses an Action gives a row.
const (
	Sent    = "sent"
	Retry   = "retry"
	Failed  = "failed"
	Skipped = "skipped"
)

// Why a message failed: the failure reason codes of docs/API.md, stored in last_error.
const (
	Rejected = "rejected" // the provider refused it
	GaveUp   = "gave_up"  // every attempt failed
	TooLong  = "too_long" // the text is over the limit for this recipient
)

// Outcome is how one request to the provider ended.
type Outcome struct {
	// Status is the HTTP status of the answer. 0 means that no answer arrived: the request
	// timed out, or the connection failed or was closed.
	Status int
	// RetryAfter is the answer's Retry-After header when it is a whole number of seconds, and
	// 0 when there is none or it is anything else.
	RetryAfter time.Duration
}

// Action is what becomes of a message after an attempt.
type Action struct {
	// Status is the row's new status: Sent, Retry, Failed or Skipped.
	Status string
	// Delay is how long a Retry waits before it can be claimed again. 0 with any other Status.
	Delay time.Duration
	// Reason is why a Failed message failed: Rejected, GaveUp or TooLong. "" with any other
	// Status.
	Reason string
}

// Policy is the retry policy: how many attempts a message gets, and how long it waits between
// them.
type Policy struct {
	MaxAttempts int           // the attempts a message gets, the first one included
	Base        time.Duration // the ceiling of the wait after the first attempt; it doubles with each attempt
	Cap         time.Duration // no wait is longer than this, a Retry-After included
}

// DefaultPolicy is what the worker runs with.
var DefaultPolicy = Policy{MaxAttempts: 5, Base: time.Second, Cap: time.Minute}

// Next decides what becomes of a message whose attempt ended as o. attempt is the number of
// that attempt, counted from 1: the row's attempts after the claim. random returns a number
// from 0 up to but not including 1. Next does no I/O and reads no clock, and random is its
// only source of chance.
//
// A 2xx status is Sent, on any attempt.
//
// 429, a 5xx status and no answer (Status 0) can be tried again. When attempt is MaxAttempts
// or above, the message is Failed with GaveUp. Below it, the message is a Retry with this
// Delay:
//
//   - After a 429 with a RetryAfter above 0: RetryAfter, or Cap when RetryAfter is longer.
//   - Otherwise exponential backoff with full jitter: with ceiling = min(Cap, Base × 2^(attempt-1)),
//     Delay is time.Duration(random() × float64(ceiling)). So it is at least 0 and below the
//     ceiling. The ceiling never passes Cap and never overflows, however large attempt is.
//
// Every other status is Failed with Rejected, on any attempt, and is never tried again: a 4xx
// other than 429, and a 1xx or 3xx, which no provider should answer with.
//
// An attempt above MaxAttempts happens: Reap gives a row back whatever its attempts.
func (p Policy) Next(o Outcome, attempt int, random func() float64) Action {
	return Action{}
}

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
	return nil, ErrNotImplemented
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
	return false, ErrNotImplemented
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
	return 0, ErrNotImplemented
}

// Config is what Run runs with. Only ProviderURL is required. A zero value in any other field
// means its default.
type Config struct {
	ProviderURL string        // the provider's base URL, without a slash at its end
	Policy      Policy        // default DefaultPolicy
	Rate        float64       // requests a second on each channel; default 100
	Timeout     time.Duration // how long one request may take; default 5 s
	Stale       time.Duration // the age at which a claim is reaped; default 30 s. Keep it well above Timeout
}

// Run is the worker. It sends every message that can be claimed, on both channels, until ctx
// is cancelled. Exactly one Run may work on a database: the rate cap lives in its process.
//
// An attempt at a claimed message goes through these steps:
//
//  1. The recipient and the campaign's content are read from the database as they are now.
//  2. Consent. If the recipient does not consent to the message's channel now (sms_consent,
//     email_consent), the message is finalized Skipped and nothing is sent.
//  3. Length. An sms message whose SMS is over content.SMSLimit, and an email message whose
//     subject is over content.SubjectLimit, counted as content.Measure counts with the
//     recipient's own first name, is finalized Failed with TooLong and nothing is sent.
//  4. The attempt waits on the limiter of its channel.
//  5. One POST to ProviderURL + "/sms" or "/email", with the body the provider asks for: to
//     is the recipient's phone or email, text is content.Render of the SMS, subject is
//     content.Render of the subject, and html is content.Email of the rendered subject and
//     body. Idempotency-Key is the message id in decimal, the same on every attempt of the
//     message. The request may take Timeout. An attempt makes exactly one request: the HTTP
//     client's own resend of a request that carries an idempotency key is switched off.
//  6. The Outcome goes through Policy.Next with the message's Attempts, and Finalize writes
//     the Action.
//
// No transaction and no lock is held during steps 4 and 5.
//
// Each channel has its own limiter, and every request of the channel takes a token from it,
// a retry like a first attempt. Tokens come at Rate a second and at most one is kept, so the
// requests of a channel never come faster than Rate a second, and a slow channel does not
// slow the other.
//
// About once a second Run also does two things:
//
//   - Reap, with Stale.
//   - Completion. A sending campaign without an open message becomes completed, with
//     completed_at = now(), by one conditional UPDATE.
//
// When ctx is cancelled Run claims nothing more, finishes the attempts of the messages it has
// claimed without cutting a request short, and returns nil. It leaves no row sending. An error
// of the database or of the provider does not end Run: it is logged, and the row is retried or
// reaped. Run returns an error at once, and sends nothing, when ProviderURL is empty.
func Run(ctx context.Context, db *pgxpool.Pool, cfg Config) error {
	return ErrNotImplemented
}
