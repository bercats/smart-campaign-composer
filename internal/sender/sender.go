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
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/content"
)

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
	if cfg.ProviderURL == "" {
		return errors.New("sender: the provider URL is empty")
	}
	if cfg.Policy == (Policy{}) {
		cfg.Policy = DefaultPolicy
	}
	cfg.Rate = cmp.Or(cfg.Rate, 100)
	cfg.Timeout = cmp.Or(cfg.Timeout, 5*time.Second)
	cfg.Stale = cmp.Or(cfg.Stale, 30*time.Second)

	w := worker{db: db, cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}}

	var channels sync.WaitGroup
	for _, channel := range []string{"sms", "email"} {
		channels.Go(func() { w.channel(ctx, channel) })
	}
	second := time.NewTicker(time.Second)
	defer second.Stop()
	for {
		select {
		case <-ctx.Done():
			channels.Wait()
			return nil
		case <-second.C:
			if _, err := Reap(ctx, db, cfg.Stale); err != nil && ctx.Err() == nil {
				slog.Error("reap", "err", err)
			}
			if err := campaign.Complete(ctx, db); err != nil && ctx.Err() == nil {
				slog.Error("complete campaigns", "err", err)
			}
		}
	}
}

type worker struct {
	db     *pgxpool.Pool
	cfg    Config
	client *http.Client
}

// poll is how long a channel waits before it looks again when nothing was due.
const poll = 100 * time.Millisecond

// channel claims and sends the messages of one channel until ctx is cancelled, and returns
// when every message it claimed is finalized.
func (w *worker) channel(ctx context.Context, channel string) {
	limiter := rate.NewLimiter(rate.Limit(w.cfg.Rate), burst)
	// What is claimed is finished: nothing below stops at the cancel.
	work := context.WithoutCancel(ctx)
	// Half a second of sending in one claim. It is what a shutdown has to finish.
	batch := max(1, int(w.cfg.Rate/2))

	var attempts sync.WaitGroup
	defer attempts.Wait()
	for ctx.Err() == nil {
		messages, err := Claim(work, w.db, channel, batch)
		wait := poll
		if err != nil {
			slog.Error("claim", "channel", channel, "err", err)
			wait = time.Second // while the database is down, one line a second is enough
		}
		if len(messages) == 0 {
			select {
			case <-ctx.Done():
			case <-time.After(wait):
			}
			continue
		}
		for _, m := range messages {
			body, action, err := w.prepare(work, m)
			switch {
			case err != nil:
				// Like a request without an answer: tried again later, until the attempts are used up.
				slog.Error("prepare", "message", m.ID, "err", err)
				w.finalize(work, m, w.cfg.Policy.Next(Outcome{}, m.Attempts, rand.Float64))
			case body == nil:
				w.finalize(work, m, action)
			default:
				// The wait is here, in the one goroutine of the channel, and not in the attempt's
				// own: after a stall only one token is waiting, so the requests cannot bunch.
				limiter.Wait(work)
				attempts.Go(func() {
					w.finalize(work, m, w.cfg.Policy.Next(w.send(work, m, body), m.Attempts, rand.Float64))
				})
			}
		}
	}
}

// burst is the tokens a limiter keeps: one, so a channel that was idle cannot send two
// requests at once.
const burst = 1

// prepare reads the recipient and the content as they are now and returns the body of the
// request. A nil body means that nothing is sent, and the action is what the message ends as:
// Skipped without consent, Failed with TooLong when the text is over its limit for this name.
func (w *worker) prepare(ctx context.Context, m Message) (body []byte, _ Action, err error) {
	var firstName, to string
	var consent bool
	var c content.Content
	err = w.db.QueryRow(ctx, `
		SELECT u.first_name,
		       CASE m.channel WHEN 'sms' THEN u.phone ELSE u.email END,
		       CASE m.channel WHEN 'sms' THEN u.sms_consent ELSE u.email_consent END,
		       c.content
		FROM messages m JOIN users u ON u.id = m.user_id JOIN campaigns c ON c.id = m.campaign_id
		WHERE m.id = $1`, m.ID).Scan(&firstName, &to, &consent, &c)
	if err != nil {
		return nil, Action{}, err
	}
	if !consent {
		return nil, Action{Status: Skipped}, nil
	}
	lengths := content.Measure(c, firstName)
	length, payload := lengths.SMS, map[string]string{"to": to, "text": content.Render(c.SMS, firstName)}
	if m.Channel == "email" {
		subject := content.Render(c.EmailSubject, firstName)
		html, err := content.Email(subject, content.Render(c.EmailBody, firstName))
		if err != nil {
			return nil, Action{}, err
		}
		length, payload = lengths.EmailSubject, map[string]string{"to": to, "subject": subject, "html": html}
	}
	if length.Length > length.Limit {
		return nil, Action{Status: Failed, Reason: TooLong}, nil
	}
	body, err = json.Marshal(payload)
	return body, Action{}, err
}

// send makes the one request of an attempt and returns how it ended.
func (w *worker) send(ctx context.Context, m Message, body []byte) Outcome {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.cfg.ProviderURL+"/"+m.Channel, bytes.NewReader(body))
	if err != nil {
		slog.Error("send", "message", m.ID, "err", err)
		return Outcome{}
	}
	// Without this the client sends a request that carries an idempotency key a second time by
	// itself when a reused connection is dropped, and that request has not waited on the limiter.
	req.GetBody = nil
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", strconv.FormatInt(m.ID, 10))
	defer func(start time.Time) { sendSeconds.WithLabelValues(m.Channel).Observe(time.Since(start).Seconds()) }(time.Now())
	resp, err := w.client.Do(req)
	if err != nil {
		return Outcome{} // no answer: a timeout or a connection that failed or was closed
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) // read to the end, so the connection is used again
	o := Outcome{Status: resp.StatusCode}
	if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
		o.RetryAfter = time.Duration(seconds) * time.Second
	}
	return o
}

// finalize writes the end of an attempt, and counts it for /metrics. A write that fails leaves
// the row sending, and Reap takes it back: the next attempt carries the same key, so nothing
// is delivered twice.
func (w *worker) finalize(ctx context.Context, m Message, a Action) {
	wrote, err := Finalize(ctx, w.db, m, a)
	if err != nil {
		slog.Error("finalize", "message", m.ID, "status", a.Status, "err", err)
	}
	result := cmp.Or(a.Reason, a.Status) // a failure by its reason: rejected, gave_up, too_long
	if !wrote {
		result = lost
	}
	attemptsTotal.WithLabelValues(m.Channel, result).Inc()
	if m.Attempts > 1 {
		retriesTotal.WithLabelValues(m.Channel).Inc()
	}
}
