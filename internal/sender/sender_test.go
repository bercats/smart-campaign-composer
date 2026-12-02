//go:build integration

package sender_test

// Ordinary tests of the worker, for what the locked spec tests leave out. They use the
// helpers of worker_spec_test.go, which cannot change under them.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/mockprovider"
	"github.com/bercats/smart-campaign-composer/internal/sender"
)

// drained waits until no message is open.
func drained(t *testing.T, pool *pgxpool.Pool, w *specWorker) {
	t.Helper()
	specWait(t, w, 30*time.Second, "every message to be final", func() (bool, string) {
		open := specValue[int64](t, pool, `SELECT count(*) FROM messages WHERE status IN ('pending', 'sending', 'retry')`)
		return open == 0, fmt.Sprintf("%d messages are open", open)
	})
}

func TestClaimTakesTheRowsDueLongestFirst(t *testing.T) {
	pool := db.Open(t)
	c := specCampaign(t, pool)
	// The ids go up in another order than the rows are due.
	specExec(t, pool, `
		INSERT INTO messages (campaign_id, user_id, channel, next_attempt_at) VALUES
			($1, 1, 'sms', now() - interval '1 hour'),
			($1, 4, 'sms', now() - interval '3 hours'),
			($1, 5, 'sms', now() - interval '2 hours')`, c)
	for _, user := range []int64{4, 5, 1} {
		ms, err := sender.Claim(context.Background(), pool, "sms", 1)
		if err != nil || len(ms) != 1 || ms[0].UserID != user {
			t.Fatalf("Claim returned %+v, %v, want the message of user %d: the one due longest", ms, err, user)
		}
	}
}

func TestCompleteNeedsEveryMessageFinal(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	open, final := specCampaign(t, pool), specCampaign(t, pool)
	specExec(t, pool, `INSERT INTO campaigns (brief) VALUES ('a draft')`)
	specExec(t, pool, `
		INSERT INTO messages (campaign_id, user_id, channel, status, sent_at) VALUES
			($1, 1, 'sms', 'sent', now()), ($1, 4, 'sms', 'sent', now()), ($1, 5, 'sms', 'retry', NULL),
			($2, 1, 'sms', 'sent', now()), ($2, 4, 'sms', 'failed', NULL), ($2, 2, 'sms', 'skipped', NULL)`, open, final)

	state := func() string {
		return specValue[string](t, pool, `SELECT string_agg(status || ' ' || (completed_at IS NOT NULL), ', ' ORDER BY id) FROM campaigns`)
	}
	if err := campaign.Complete(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if got, want := state(), "sending false, completed true, draft false"; got != want {
		t.Errorf("after Complete the campaigns are %q, want %q: one message of the first is still waiting", got, want)
	}
	specExec(t, pool, `UPDATE messages SET status = 'failed' WHERE status = 'retry'`)
	if err := campaign.Complete(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if got, want := state(), "completed true, completed true, draft false"; got != want {
		t.Errorf("after the last message ended the campaigns are %q, want %q", got, want)
	}
}

func TestRunRefusesAnEmptyProviderURL(t *testing.T) {
	pool := db.Open(t)
	specQueue(t, pool, specCampaign(t, pool))
	done := make(chan error, 1)
	go func() { done <- sender.Run(context.Background(), pool, sender.Config{}) }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("Run without a provider URL returned nil, want an error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run without a provider URL did not return")
	}
	if claimed := specValue[int64](t, pool, `SELECT count(*) FROM messages WHERE attempts > 0`); claimed != 0 {
		t.Errorf("Run without a provider URL claimed %d messages, want none", claimed)
	}
}

func TestATextTooLongForTheRecipientFails(t *testing.T) {
	pool := db.Open(t)
	provider := mockprovider.New(mockprovider.Config{})
	server := httptest.NewServer(provider)
	t.Cleanup(server.Close)

	// With Ayşe, 4 letters, the SMS is 155 and the subject 75. With Gülizar Nurhayat, 16
	// letters, they are 167 and 87: over 160 and over 80.
	c := specCampaign(t, pool)
	specExec(t, pool, `UPDATE campaigns SET content = jsonb_build_object(
		'sms', '{{first_name}} ' || repeat('a', 150),
		'email_subject', '{{first_name}} ' || repeat('b', 70),
		'email_body', 'Merhaba {{first_name}}') WHERE id = $1`, c)
	specExec(t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 1, 'sms'), ($1, 1, 'email'), ($1, 3, 'sms'), ($1, 3, 'email')`, c)
	specExec(t, pool, `UPDATE users SET email_consent = true WHERE id = 3`)

	w := specRun(t, pool, sender.Config{ProviderURL: server.URL})
	drained(t, pool, w)
	specStop(t, w)

	got := specValue[string](t, pool, `SELECT string_agg(user_id || ' ' || channel || ' ' || status || ' ' || coalesce(last_error, '-'), ', ' ORDER BY user_id, channel) FROM messages`)
	if want := "1 email sent -, 1 sms sent -, 3 email failed too_long, 3 sms failed too_long"; got != want {
		t.Errorf("the messages ended as %q, want %q", got, want)
	}
	if requests := specRequests(provider); requests != 2 {
		t.Errorf("the provider received %d requests, want 2: a text that is too long is not sent", requests)
	}
}

// A message the worker cannot prepare counts as an attempt without an answer. It ends when its
// attempts are used up, and it does not hold up the messages behind it.
func TestAMessageThatCannotBePreparedGivesUpAndBlocksNobody(t *testing.T) {
	pool := db.Open(t)
	provider := mockprovider.New(mockprovider.Config{})
	server := httptest.NewServer(provider)
	t.Cleanup(server.Close)

	broken, fine := specCampaign(t, pool), specCampaign(t, pool)
	specExec(t, pool, `UPDATE campaigns SET content = '[]' WHERE id = $1`, broken) // not the copy's shape
	specExec(t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 1, 'sms'), ($2, 4, 'sms')`, broken, fine)

	w := specRun(t, pool, sender.Config{ProviderURL: server.URL, Policy: sender.Policy{MaxAttempts: 3, Base: 10 * time.Millisecond, Cap: 20 * time.Millisecond}})
	drained(t, pool, w)
	specStop(t, w)

	got := specValue[string](t, pool, `SELECT string_agg(campaign_id || ' ' || status || ' ' || coalesce(last_error, '-') || ' ' || attempts, ', ' ORDER BY campaign_id) FROM messages`)
	if want := fmt.Sprintf("%d failed gave_up 3, %d sent - 1", broken, fine); got != want {
		t.Errorf("the messages ended as %q, want %q", got, want)
	}
	if requests := specRequests(provider); requests != 1 {
		t.Errorf("the provider received %d requests, want 1: nothing is sent for a message that cannot be prepared", requests)
	}
}

func TestTheRequestIsTheRenderedCopyUnderTheMessageID(t *testing.T) {
	pool := db.Open(t)
	type request struct {
		Key, ContentType string
		Body             map[string]string
	}
	var mu sync.Mutex
	got := map[string]request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := request{Key: r.Header.Get("Idempotency-Key"), ContentType: r.Header.Get("Content-Type")}
		json.NewDecoder(r.Body).Decode(&req.Body)
		mu.Lock()
		got[r.Method+" "+r.URL.Path] = req
		mu.Unlock()
	}))
	t.Cleanup(server.Close)

	c := specCampaign(t, pool)
	sms := specValue[int64](t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 5, 'sms') RETURNING id`, c)
	email := specValue[int64](t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 5, 'email') RETURNING id`, c)
	w := specRun(t, pool, sender.Config{ProviderURL: server.URL})
	drained(t, pool, w)
	specStop(t, w)

	// What the preview shows for Elif, user 5.
	html, err := content.Email("Elif, sepetin seni bekliyor", "Merhaba Elif,\n\nSepetin seni bekliyor.")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]request{
		"POST /sms": {strconv.FormatInt(sms, 10), "application/json", map[string]string{
			"to": "+900000000005", "text": "Merhaba Elif, sepetin seni bekliyor."}},
		"POST /email": {strconv.FormatInt(email, 10), "application/json", map[string]string{
			"to": "elif@example.com", "subject": "Elif, sepetin seni bekliyor", "html": html}},
	}
	mu.Lock()
	defer mu.Unlock()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the provider received\n%v\nwant\n%v", got, want)
	}
}

// The HTTP client sends a request that carries an idempotency key again by itself when a
// reused connection is closed without an answer. That second request would not have waited on
// the limiter and would not count as an attempt.
func TestADroppedConnectionIsOneRequestOfTheAttempt(t *testing.T) {
	pool := db.Open(t)
	var mu sync.Mutex
	seen := map[string]int{}
	total := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		mu.Lock()
		total++
		seen[r.Header.Get("Idempotency-Key")]++
		drop := total > 1 && seen[r.Header.Get("Idempotency-Key")] == 1
		mu.Unlock()
		// The first request of all is answered, so its connection is there to be used again.
		// The first request of every later message is dropped on it.
		if drop {
			if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
				conn.Close()
			}
		}
	}))
	t.Cleanup(server.Close)

	c := specCampaign(t, pool)
	first := specValue[int64](t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 1, 'sms') RETURNING id`, c)
	second := specValue[int64](t, pool, `INSERT INTO messages (campaign_id, user_id, channel, next_attempt_at) VALUES ($1, 4, 'sms', now() + interval '1 second') RETURNING id`, c)
	w := specRun(t, pool, sender.Config{ProviderURL: server.URL, Policy: sender.Policy{MaxAttempts: 5, Base: 20 * time.Millisecond, Cap: 50 * time.Millisecond}})
	drained(t, pool, w)
	specStop(t, w)

	rows := specMessages(t, pool)
	mu.Lock()
	defer mu.Unlock()
	for _, id := range []int64{first, second} {
		if m, requests := rows[id], seen[strconv.FormatInt(id, 10)]; m.Status != "sent" || requests != m.Attempts {
			t.Errorf("message %d is %s after %d attempts, and the provider received %d requests for it: want sent, and one request an attempt", id, m.Status, m.Attempts, requests)
		}
	}
	if m := rows[second]; m.Attempts != 2 {
		t.Errorf("the message whose first request was dropped took %d attempts, want 2: the drop is an attempt without an answer", m.Attempts)
	}
}

func TestARequestOverTheTimeoutIsAnAttemptWithoutAnAnswer(t *testing.T) {
	pool := db.Open(t)
	var mu sync.Mutex
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		mu.Lock()
		requests++
		first := requests == 1
		mu.Unlock()
		if first {
			time.Sleep(500 * time.Millisecond)
		}
	}))
	t.Cleanup(server.Close)

	c := specCampaign(t, pool)
	id := specValue[int64](t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 1, 'sms') RETURNING id`, c)
	w := specRun(t, pool, sender.Config{ProviderURL: server.URL, Timeout: 100 * time.Millisecond,
		Policy: sender.Policy{MaxAttempts: 5, Base: 20 * time.Millisecond, Cap: 50 * time.Millisecond}})
	drained(t, pool, w)
	specStop(t, w)
	if m := specMessages(t, pool)[id]; m.Status != "sent" || m.Attempts != 2 {
		t.Errorf("the message is %s after %d attempts, want sent after 2: the first answer took 500 ms against a timeout of 100 ms", m.Status, m.Attempts)
	}
}

// Run reaps by itself: a claim that a dead worker left behind is taken back and sent.
func TestRunTakesBackAStaleClaimAndSendsIt(t *testing.T) {
	pool := db.Open(t)
	provider := mockprovider.New(mockprovider.Config{})
	server := httptest.NewServer(provider)
	t.Cleanup(server.Close)

	c := specCampaign(t, pool)
	id := specValue[int64](t, pool, `
		INSERT INTO messages (campaign_id, user_id, channel, status, attempts, locked_at)
		VALUES ($1, 1, 'sms', 'sending', 1, now() - interval '1 minute') RETURNING id`, c)
	fresh := specValue[int64](t, pool, `
		INSERT INTO messages (campaign_id, user_id, channel, status, attempts, locked_at)
		VALUES ($1, 4, 'sms', 'sending', 1, now()) RETURNING id`, c)

	w := specRun(t, pool, sender.Config{ProviderURL: server.URL})
	specWait(t, w, 30*time.Second, "the stale claim to be sent", func() (bool, string) {
		m := specMessages(t, pool)[id]
		return m.Status == "sent", fmt.Sprintf("the message is %s after %d attempts", m.Status, m.Attempts)
	})
	specStop(t, w)
	rows := specMessages(t, pool)
	if m := rows[id]; m.Attempts != 2 {
		t.Errorf("the reaped message was sent after %d attempts, want 2", m.Attempts)
	}
	// Another worker's claim that is younger than Stale is not this worker's to touch.
	if m := rows[fresh]; m.Status != "sending" || m.Attempts != 1 {
		t.Errorf("the claim that is not stale is %s with %d attempts, want sending with 1", m.Status, m.Attempts)
	}
}

// arrivals is a provider that answers 200 and keeps the time of every request.
func arrivals(t *testing.T, delay time.Duration) (url string, times func() []time.Time) {
	var mu sync.Mutex
	var at []time.Time
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		at = append(at, time.Now())
		mu.Unlock()
		io.Copy(io.Discard, r.Body)
		time.Sleep(delay)
	}))
	t.Cleanup(server.Close)
	return server.URL, func() []time.Time {
		mu.Lock()
		defer mu.Unlock()
		sort.Slice(at, func(i, j int) bool { return at[i].Before(at[j]) })
		return append([]time.Time(nil), at...)
	}
}

func TestRetryAfterIsReadFromTheAnswer(t *testing.T) {
	pool := db.Open(t)
	var mu sync.Mutex
	var at []time.Time
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		mu.Lock()
		at = append(at, time.Now())
		first := len(at) == 1
		mu.Unlock()
		if first {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	t.Cleanup(server.Close)

	c := specCampaign(t, pool)
	specExec(t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 1, 'sms')`, c)
	// Without the header the second attempt would come within 20 ms.
	w := specRun(t, pool, sender.Config{ProviderURL: server.URL, Policy: sender.Policy{MaxAttempts: 5, Base: 20 * time.Millisecond, Cap: 5 * time.Second}})
	drained(t, pool, w)
	specStop(t, w)
	mu.Lock()
	defer mu.Unlock()
	if len(at) != 2 {
		t.Fatalf("the provider received %d requests, want 2", len(at))
	}
	if gap := at[1].Sub(at[0]); gap < 900*time.Millisecond {
		t.Errorf("the second attempt came %v after a 429 with Retry-After: 1, want a second or more", gap)
	}
}

// The limiter keeps one token. A channel that was idle for a while must not send the
// messages that then come in a burst: the chaos run's pace check cannot tell a burst of up to
// ten from a late arrival.
func TestAnIdleChannelDoesNotSendABurst(t *testing.T) {
	pool := db.Open(t)
	url, times := arrivals(t, 0)
	c := specCampaign(t, pool)
	w := specRun(t, pool, sender.Config{ProviderURL: url, Rate: 10})
	time.Sleep(500 * time.Millisecond) // five tokens' time with nothing to send
	specExec(t, pool, `INSERT INTO messages (campaign_id, user_id, channel) SELECT $1, id, 'sms' FROM users WHERE sms_consent`, c)
	drained(t, pool, w)
	specStop(t, w)

	at := times()
	if len(at) != 4 {
		t.Fatalf("the provider received %d requests, want the 4 sms messages of the fixture", len(at))
	}
	// At 10 a second the requests are 100 ms apart. 60 ms leaves room for one that arrives late.
	for i := 1; i < len(at); i++ {
		if gap := at[i].Sub(at[i-1]); gap < 60*time.Millisecond {
			t.Errorf("request %d arrived %v after the one before it, want about 100 ms at 10 a second", i+1, gap)
		}
	}
}

func TestACancelFinishesWhatWasClaimedAndLeavesTheRest(t *testing.T) {
	pool := db.Open(t)
	// Every answer takes 300 ms, so requests are under way when the cancel comes.
	url, times := arrivals(t, 300*time.Millisecond)
	specExec(t, pool, `
		INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
		SELECT 'Deniz', 'stop' || n || '@example.com', '+9055' || lpad(n::text, 8, '0'), 'İstanbul', true, true
		FROM generate_series(1, 300) AS n`)
	specQueue(t, pool, specCampaign(t, pool))

	w := specRun(t, pool, sender.Config{ProviderURL: url})
	specWait(t, w, 30*time.Second, "the first messages to be sent", func() (bool, string) {
		sent := specValue[int64](t, pool, `SELECT count(*) FROM messages WHERE status = 'sent'`)
		return sent >= 20, fmt.Sprintf("%d messages are sent", sent)
	})
	cancelled := time.Now()
	specStop(t, w)
	// What is claimed is half a second of sending, and a request takes 300 ms.
	if took := time.Since(cancelled); took > 5*time.Second {
		t.Errorf("Run returned %v after the cancel, want about a second", took)
	}

	var sending, unfinished, sent, untouched int64
	err := pool.QueryRow(context.Background(), `
		SELECT count(*) FILTER (WHERE status = 'sending'),
		       count(*) FILTER (WHERE attempts > 0 AND status <> 'sent'),
		       count(*) FILTER (WHERE status = 'sent'),
		       count(*) FILTER (WHERE status = 'pending' AND attempts = 0)
		FROM messages`).Scan(&sending, &unfinished, &sent, &untouched)
	if err != nil {
		t.Fatal(err)
	}
	if sending != 0 || unfinished != 0 {
		t.Errorf("after Run returned %d rows are sending and %d claimed rows are not sent, want none: what is claimed is finished, and no request is cut short", sending, unfinished)
	}
	if untouched == 0 {
		t.Errorf("no message is left pending: the cancel came too late for this test to show anything")
	}
	if requests := int64(len(times())); requests != sent {
		t.Errorf("the provider received %d requests and %d rows are sent, want the same number", requests, sent)
	}
}
