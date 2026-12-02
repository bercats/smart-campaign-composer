package sender

import "time"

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

// DefaultPolicy is what the worker runs with. Eight attempts wait at most 1, 2, 4, 8, 16, 32
// and 60 seconds between them: about a minute on average, and two at most, before a message
// gives up. That is how long a provider can be down without failing the messages in flight.
var DefaultPolicy = Policy{MaxAttempts: 8, Base: time.Second, Cap: time.Minute}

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
	switch {
	case o.Status/100 == 2:
		return Action{Status: Sent}
	case o.Status != 0 && o.Status != 429 && o.Status/100 != 5:
		return Action{Status: Failed, Reason: Rejected}
	case attempt >= p.MaxAttempts:
		return Action{Status: Failed, Reason: GaveUp}
	case o.Status == 429 && o.RetryAfter > 0:
		return Action{Status: Retry, Delay: min(o.RetryAfter, p.Cap)}
	}
	// Doubling stops at Cap, so the loop is short and cannot overflow whatever attempt is.
	ceiling := p.Base
	for i := 1; i < attempt && 0 < ceiling && ceiling < p.Cap; i++ {
		ceiling *= 2
	}
	return Action{Status: Retry, Delay: time.Duration(random() * float64(min(ceiling, p.Cap)))}
}
