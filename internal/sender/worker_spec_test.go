//go:build integration

package sender_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/mockprovider"
	"github.com/bercats/smart-campaign-composer/internal/sender"
)

// specExec runs one statement of a test's setup.
func specExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("setup: %v\n%s", err, sql)
	}
}

// specValue runs a query of one row and one column.
func specValue[T any](t *testing.T, pool *pgxpool.Pool, sql string, args ...any) T {
	t.Helper()
	var v T
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("query: %v\n%s", err, sql)
	}
	return v
}

// specIDs runs a query of one bigint column.
func specIDs(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) []int64 {
	t.Helper()
	rows, err := pool.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatalf("query: %v\n%s", err, sql)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatalf("query: %v\n%s", err, sql)
	}
	return ids
}

// specText returns a whole message row as text, to tell whether anything in it changed.
func specText(t *testing.T, pool *pgxpool.Pool, id int64) string {
	t.Helper()
	return specValue[string](t, pool, `SELECT m::text FROM messages m WHERE m.id = $1`, id)
}

// specCampaign inserts a campaign as approval leaves it, sending, and returns its id.
func specCampaign(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	return specValue[int64](t, pool, `
INSERT INTO campaigns (brief, status, rule, content, lengths, approved_at)
VALUES (
    'Remind the people of İstanbul of the basket they left',
    'sending',
    '{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null}],"unmapped":[]}',
    '{"sms":"Merhaba {{first_name}}, sepetin seni bekliyor.","email_subject":"{{first_name}}, sepetin seni bekliyor","email_body":"Merhaba {{first_name}},\n\nSepetin seni bekliyor."}',
    '{"sms":{"length":60,"limit":160},"email_subject":{"length":40,"limit":80}}',
    now()
)
RETURNING id`)
}

// specQueue inserts the messages approval leaves behind, for every user and both channels:
// a pending row, due at once, where the user consents to the channel, and a skipped row
// where not.
func specQueue(t *testing.T, pool *pgxpool.Pool, campaign int64) {
	t.Helper()
	specExec(t, pool, `
INSERT INTO messages (campaign_id, user_id, channel, status)
SELECT $1::bigint, u.id, c.channel,
       CASE WHEN (c.channel = 'sms' AND u.sms_consent) OR (c.channel = 'email' AND u.email_consent)
            THEN 'pending' ELSE 'skipped' END
FROM users u CROSS JOIN (VALUES ('sms'), ('email')) AS c (channel)
ORDER BY u.id, c.channel`, campaign)
}

// specMessage is a message row with what the tests need of its user. Locked says that
// locked_at is set, LastError is "" when last_error is null, To is the user's phone for sms
// and the user's email for email, and Consent is the user's consent to the channel now.
type specMessage struct {
	ID        int64
	UserID    int64
	Channel   string
	Status    string
	Attempts  int
	Locked    bool
	LastError string
	To        string
	Consent   bool
}

// specMessages reads every message row, by id.
func specMessages(t *testing.T, pool *pgxpool.Pool) map[int64]specMessage {
	t.Helper()
	rows, err := pool.Query(context.Background(), `
SELECT m.id, m.user_id, m.channel, m.status, m.attempts, m.locked_at IS NOT NULL, coalesce(m.last_error, ''),
       CASE m.channel WHEN 'sms' THEN u.phone ELSE u.email END,
       CASE m.channel WHEN 'sms' THEN u.sms_consent ELSE u.email_consent END
FROM messages m JOIN users u ON u.id = m.user_id`)
	if err != nil {
		t.Fatalf("read the messages: %v", err)
	}
	defer rows.Close()
	ms := map[int64]specMessage{}
	for rows.Next() {
		var m specMessage
		if err := rows.Scan(&m.ID, &m.UserID, &m.Channel, &m.Status, &m.Attempts, &m.Locked, &m.LastError, &m.To, &m.Consent); err != nil {
			t.Fatalf("read the messages: %v", err)
		}
		ms[m.ID] = m
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read the messages: %v", err)
	}
	return ms
}

// specWorker is one sender.Run in a goroutine. done is closed when Run has returned, and err
// is what it returned: read err only after done is closed.
type specWorker struct {
	cancel context.CancelFunc
	done   chan struct{}
	err    error
}

// specRun starts sender.Run. Call it after db.Open: its cleanup stops Run before the pool is
// closed.
func specRun(t *testing.T, pool *pgxpool.Pool, cfg sender.Config) *specWorker {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	w := &specWorker{cancel: cancel, done: make(chan struct{})}
	go func() {
		w.err = sender.Run(ctx, pool, cfg)
		close(w.done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-w.done:
		case <-time.After(30 * time.Second):
			t.Errorf("Run did not return within 30 s of the cancel")
		}
	})
	return w
}

// specWait polls cond until it holds. cond also describes the state it saw, for the failure.
// A Run that returns while its context is not cancelled fails the test at once.
func specWait(t *testing.T, w *specWorker, limit time.Duration, what string, cond func() (bool, string)) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for {
		select {
		case <-w.done:
			t.Fatalf("Run returned %v while its context was not cancelled, before %s", w.err, what)
		default:
		}
		ok, state := cond()
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("after %v still waiting for %s: %s", limit, what, state)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// specStop cancels Run and requires it to return nil.
func specStop(t *testing.T, w *specWorker) {
	t.Helper()
	w.cancel()
	select {
	case <-w.done:
	case <-time.After(30 * time.Second):
		t.Fatalf("Run did not return within 30 s of the cancel")
	}
	if w.err != nil {
		t.Fatalf("Run returned %v after the cancel, want nil", w.err)
	}
}

// specRequests is the number of send requests the provider received on both channels, however
// it answered them.
func specRequests(p *mockprovider.Provider) int {
	n := 0
	for _, s := range p.Stats() {
		for _, count := range s.Outcomes {
			n += count
		}
	}
	return n
}

// specPace measures the pace of one channel by the times of its requests. It sorts times, in
// place, and returns the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs
// i <= j: the allowance the times need for
// (j - i + 1) <= rate × (t_j - t_i).Seconds() + allowance to hold in every window. count and
// span are the window that needs it: how many requests it has and how long it is.
func specPace(times []time.Time, rate float64) (needed float64, count int, span time.Duration) {
	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
	for i := range times {
		for j := i; j < len(times); j++ {
			d := times[j].Sub(times[i])
			if n := float64(j-i+1) - rate*d.Seconds(); n > needed {
				needed, count, span = n, j-i+1, d
			}
		}
	}
	return needed, count, span
}

func TestConcurrentClaimersNeverReceiveTheSameRow(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	campaign := specCampaign(t, pool)

	const rows, claimers, limit = 400, 16, 7
	specExec(t, pool, `
INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
SELECT 'Deniz', 'spec' || n::text || '@example.com', '+9055' || lpad(n::text, 8, '0'), 'İstanbul', true, true
FROM generate_series(1, $1::int) AS n`, rows)
	claimable := specIDs(t, pool, `
INSERT INTO messages (campaign_id, user_id, channel)
SELECT $1::bigint, id, 'sms' FROM users WHERE id > 6 ORDER BY id
RETURNING id`, campaign)
	if len(claimable) != rows {
		t.Fatalf("setup: %d claimable rows, want %d", len(claimable), rows)
	}

	// What a claim of sms must leave alone: rows that are not due yet, rows that are final, a
	// row another attempt has, and the rows of the other channel.
	others := specIDs(t, pool, `
INSERT INTO messages (campaign_id, user_id, channel, status, attempts, next_attempt_at, locked_at, last_error, sent_at) VALUES
    ($1::bigint, 1, 'sms',   'pending', 0, now() + interval '1 hour', NULL,  NULL,       NULL),
    ($1::bigint, 2, 'sms',   'retry',   1, now() + interval '1 hour', NULL,  NULL,       NULL),
    ($1::bigint, 3, 'sms',   'skipped', 0, now(),                     NULL,  NULL,       NULL),
    ($1::bigint, 4, 'sms',   'sent',    1, now(),                     NULL,  NULL,       now()),
    ($1::bigint, 5, 'sms',   'failed',  1, now(),                     NULL,  'rejected', NULL),
    ($1::bigint, 6, 'sms',   'sending', 1, now(),                     now(), NULL,       NULL),
    ($1::bigint, 1, 'email', 'pending', 0, now(),                     NULL,  NULL,       NULL),
    ($1::bigint, 2, 'email', 'retry',   1, now(),                     NULL,  NULL,       NULL)
RETURNING id`, campaign)
	if len(others) != 8 {
		t.Fatalf("setup: %d rows that cannot be claimed, want 8", len(others))
	}
	before := map[int64]string{}
	for _, id := range others {
		before[id] = specText(t, pool, id)
	}

	var (
		mu      sync.Mutex
		claimed []sender.Message
		failure error
		wg      sync.WaitGroup
	)
	start := make(chan struct{})
	for i := 0; i < claimers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			// A call returns at least one row or ends the loop, so no claimer needs more than
			// rows calls. The bound only stops a Claim that returns rows without taking them.
			for call := 0; call < rows; call++ {
				ms, err := sender.Claim(ctx, pool, "sms", limit)
				if err == nil && len(ms) > limit {
					err = fmt.Errorf("a claim of up to %d returned %d messages", limit, len(ms))
				}
				mu.Lock()
				if err != nil && failure == nil {
					failure = err
				}
				claimed = append(claimed, ms...)
				mu.Unlock()
				if err != nil || len(ms) == 0 {
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	if failure != nil {
		t.Fatalf("Claim: %v", failure)
	}

	wanted := map[int64]bool{}
	for _, id := range claimable {
		wanted[id] = true
	}
	seen := map[int64]int{}
	twice, strangers, wrong := 0, 0, 0
	for _, m := range claimed {
		seen[m.ID]++
		if seen[m.ID] == 2 {
			twice++
		}
		if !wanted[m.ID] {
			strangers++
		}
		if m.Attempts != 1 || m.Channel != "sms" || m.CampaignID != campaign {
			wrong++
		}
	}
	missing := 0
	for _, id := range claimable {
		if seen[id] == 0 {
			missing++
		}
	}
	if twice > 0 {
		t.Errorf("%d rows were returned by more than one Claim, want none", twice)
	}
	if missing > 0 {
		t.Errorf("%d of the %d claimable rows were returned by no Claim", missing, rows)
	}
	if strangers > 0 {
		t.Errorf("%d returned messages are rows that cannot be claimed: not due, final, sending or of the other channel", strangers)
	}
	if wrong > 0 {
		t.Errorf("%d returned messages do not have Attempts 1, Channel sms and CampaignID %d", wrong, campaign)
	}

	taken := specValue[int64](t, pool, `
SELECT count(*) FROM messages
WHERE id = ANY($1) AND status = 'sending' AND attempts = 1
  AND locked_at IS NOT NULL AND locked_at <= now() AND locked_at > now() - interval '5 minutes'`, claimable)
	if taken != rows {
		t.Errorf("%d of the %d claimed rows are sending with attempts 1 and locked_at at the database's now()", taken, rows)
	}
	for _, id := range others {
		if after := specText(t, pool, id); after != before[id] {
			t.Errorf("Claim changed a row it must not take:\nbefore %s\nafter  %s", before[id], after)
		}
	}

	ms, err := sender.Claim(ctx, pool, "sms", limit)
	if err != nil || len(ms) != 0 {
		t.Errorf("Claim with nothing left to claim returned %d messages and the error %v, want none and nil", len(ms), err)
	}
}

func TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	specQueue(t, pool, specCampaign(t, pool))
	due := specIDs(t, pool, `SELECT id FROM messages WHERE channel = 'sms' AND status = 'pending' ORDER BY id`)
	if len(due) != 4 {
		t.Fatalf("setup: %d pending sms rows, want the 4 of the fixture", len(due))
	}
	held := due[0]

	// Another claim is in the middle of taking the row: it holds the row's lock and has not
	// committed yet.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, `SELECT 1 FROM messages WHERE id = $1 FOR UPDATE`, held); err != nil {
		t.Fatalf("setup: %v", err)
	}

	waited, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ms, err := sender.Claim(waited, pool, "sms", 10)
	if err != nil {
		t.Fatalf("Claim while another transaction holds one row: %v; it must pass over the row and not wait for it", err)
	}
	if len(ms) != 3 {
		t.Errorf("Claim returned %d messages, want the 3 rows nobody holds", len(ms))
	}
	for _, m := range ms {
		if m.ID == held {
			t.Errorf("Claim returned message %d, which another transaction holds", held)
		}
	}

	// The other claim gives up; the row is free again.
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("setup: %v", err)
	}
	ms, err = sender.Claim(ctx, pool, "sms", 10)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if len(ms) != 1 || ms[0].ID != held || ms[0].Attempts != 1 {
		t.Errorf("Claim after the lock was released returned %+v, want message %d with Attempts 1", ms, held)
	}
}

func TestReapTakesBackOnlyTheClaimsOlderThanStale(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	specQueue(t, pool, specCampaign(t, pool))

	ms, err := sender.Claim(ctx, pool, "sms", 10)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if len(ms) != 4 {
		t.Fatalf("Claim returned %d messages, want the 4 pending sms rows of the fixture", len(ms))
	}
	// A minute passes for two of the four claims. One of the two is of a message whose attempts
	// are used up.
	old, spent := ms[0], ms[1]
	specExec(t, pool, `UPDATE messages SET locked_at = now() - interval '1 minute' WHERE id = $1`, old.ID)
	specExec(t, pool, `UPDATE messages SET locked_at = now() - interval '1 minute', attempts = 9 WHERE id = $1`, spent.ID)
	before := map[int64]string{}
	for _, id := range specIDs(t, pool, `SELECT id FROM messages WHERE id <> ALL($1)`, []int64{old.ID, spent.ID}) {
		before[id] = specText(t, pool, id)
	}

	n, err := sender.Reap(ctx, pool, 30*time.Second)
	if err != nil {
		t.Fatalf("Reap: %v", err)
	}
	if n != 2 {
		t.Errorf("Reap(30 s) returned %d, want 2: the two claims that are a minute old", n)
	}
	rows := specMessages(t, pool)
	if m := rows[old.ID]; m.Status != "retry" || m.Attempts != 1 || m.Locked {
		t.Errorf("the reaped message is %s with attempts %d (locked: %v), want retry with attempts 1 and locked_at null", m.Status, m.Attempts, m.Locked)
	}
	if m := rows[spent.ID]; m.Status != "retry" || m.Attempts != 9 || m.Locked {
		t.Errorf("the reaped message with 9 attempts is %s with attempts %d (locked: %v), want retry with attempts 9 and locked_at null", m.Status, m.Attempts, m.Locked)
	}
	for id, text := range before {
		if after := specText(t, pool, id); after != text {
			t.Errorf("Reap(30 s) changed a row that is no claim older than 30 s:\nbefore %s\nafter  %s", text, after)
		}
	}

	// The rows it took back are due at once, and the next Claim raises their attempts.
	again, err := sender.Claim(ctx, pool, "sms", 10)
	if err != nil {
		t.Fatalf("Claim after Reap: %v", err)
	}
	if len(again) != 2 {
		t.Fatalf("Claim after Reap returned %d messages, want the 2 rows Reap took back", len(again))
	}
	for _, m := range again {
		switch {
		case m.ID == old.ID && m.Attempts == 2:
		case m.ID == spent.ID && m.Attempts == 10:
		default:
			t.Errorf("Claim after Reap returned %+v, want message %d with Attempts 2 and message %d with Attempts 10", m, old.ID, spent.ID)
		}
	}

	n, err = sender.Reap(ctx, pool, 30*time.Second)
	if err != nil {
		t.Fatalf("Reap: %v", err)
	}
	if n != 0 {
		t.Errorf("Reap(30 s) returned %d with only fresh claims, want 0", n)
	}
}

func TestFinalizeWithAStaleAttemptNumberChangesNothing(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	specQueue(t, pool, specCampaign(t, pool))

	ms, err := sender.Claim(ctx, pool, "sms", 1)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if len(ms) != 1 || ms[0].Attempts != 1 {
		t.Fatalf("Claim returned %+v, want one message with Attempts 1", ms)
	}
	lost := ms[0]

	actions := []sender.Action{
		{Status: sender.Sent},
		{Status: sender.Retry, Delay: time.Hour},
		{Status: sender.Failed, Reason: sender.GaveUp},
		{Status: sender.Skipped},
	}
	refused := func(when string, m sender.Message) {
		t.Helper()
		before := specText(t, pool, m.ID)
		for _, a := range actions {
			ok, err := sender.Finalize(ctx, pool, m, a)
			if err != nil || ok {
				t.Errorf("%s: Finalize(Attempts %d, %+v) returned %v, %v, want false and nil", when, m.Attempts, a, ok, err)
			}
			if after := specText(t, pool, m.ID); after != before {
				t.Errorf("%s: Finalize(Attempts %d, %+v) changed the row:\nbefore %s\nafter  %s", when, m.Attempts, a, before, after)
				before = after
			}
		}
	}

	// The claim goes stale and Reap takes the row back.
	specExec(t, pool, `UPDATE messages SET locked_at = now() - interval '1 minute' WHERE id = $1`, lost.ID)
	n, err := sender.Reap(ctx, pool, 30*time.Second)
	if err != nil {
		t.Fatalf("Reap: %v", err)
	}
	if n != 1 {
		t.Fatalf("Reap(30 s) returned %d, want 1: the claim that is a minute old", n)
	}
	refused("after Reap took the row back", lost)

	// A second claim takes the row.
	again, err := sender.Claim(ctx, pool, "sms", 10)
	if err != nil {
		t.Fatalf("Claim after Reap: %v", err)
	}
	var current sender.Message
	for _, m := range again {
		if m.ID == lost.ID {
			current = m
		}
	}
	if current.ID != lost.ID || current.Attempts != 2 {
		t.Fatalf("Claim after Reap returned %+v, want message %d among them with Attempts 2", again, lost.ID)
	}
	refused("while a second claim has the row", lost)

	// The second claim is the row's, so its Finalize writes.
	ok, err := sender.Finalize(ctx, pool, current, sender.Action{Status: sender.Sent})
	if err != nil {
		t.Fatalf("Finalize of the current claim: %v", err)
	}
	if !ok {
		t.Fatalf("Finalize of the current claim returned false, want true")
	}
	if m := specMessages(t, pool)[lost.ID]; m.Status != "sent" || m.Attempts != 2 || m.Locked {
		t.Errorf("after Finalize(Sent) of the current claim the row is %s with attempts %d (locked: %v), want sent with attempts 2 and locked_at null", m.Status, m.Attempts, m.Locked)
	}

	// The row is final: no claim changes it again.
	refused("after the row was sent, the lost claim", lost)
	refused("after the row was sent, the claim that sent it", current)
}

func TestFinalizeOfTheCurrentClaimWritesTheAction(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	specQueue(t, pool, specCampaign(t, pool))

	sms, err := sender.Claim(ctx, pool, "sms", 10)
	if err != nil {
		t.Fatalf("Claim of sms: %v", err)
	}
	email, err := sender.Claim(ctx, pool, "email", 10)
	if err != nil {
		t.Fatalf("Claim of email: %v", err)
	}
	if len(sms) != 4 || len(email) != 4 {
		t.Fatalf("Claim returned %d sms and %d email messages, want the 4 pending rows of each channel in the fixture", len(sms), len(email))
	}
	ms := append(sms, email...)

	// holds is what else the contract says of the row, as SQL.
	cases := []struct {
		name   string
		action sender.Action
		status string
		holds  string
	}{
		{"Sent: the row is sent, with sent_at = now()", sender.Action{Status: sender.Sent}, "sent", `sent_at <= now() AND sent_at > now() - interval '1 minute'`},
		{"Retry: the row is retry, with next_attempt_at = now() + Delay", sender.Action{Status: sender.Retry, Delay: time.Hour}, "retry", `next_attempt_at <= now() + interval '1 hour' AND next_attempt_at > now() + interval '59 minutes'`},
		{"Failed with Rejected: the row is failed, with last_error rejected", sender.Action{Status: sender.Failed, Reason: sender.Rejected}, "failed", `last_error = 'rejected'`},
		{"Failed with GaveUp: the row is failed, with last_error gave_up", sender.Action{Status: sender.Failed, Reason: sender.GaveUp}, "failed", `last_error = 'gave_up'`},
		{"Failed with TooLong: the row is failed, with last_error too_long", sender.Action{Status: sender.Failed, Reason: sender.TooLong}, "failed", `last_error = 'too_long'`},
		{"Skipped: the row is skipped", sender.Action{Status: sender.Skipped}, "skipped", `true`},
	}
	for i, c := range cases {
		m := ms[i]
		t.Run(c.name, func(t *testing.T) {
			ok, err := sender.Finalize(ctx, pool, m, c.action)
			if err != nil {
				t.Fatalf("Finalize: %v", err)
			}
			if !ok {
				t.Fatalf("Finalize of the current claim returned false, want true")
			}
			if got := specMessages(t, pool)[m.ID]; got.Status != c.status || got.Attempts != 1 || got.Locked {
				t.Errorf("the row is %s with attempts %d (locked: %v), want %s with attempts 1 and locked_at null", got.Status, got.Attempts, got.Locked, c.status)
			}
			if !specValue[bool](t, pool, `SELECT coalesce((`+c.holds+`), false) FROM messages WHERE id = $1`, m.ID) {
				t.Errorf("the row does not hold: %s\n%s", c.holds, specText(t, pool, m.ID))
			}
		})
	}

	t.Run("any other Status is an error and writes nothing", func(t *testing.T) {
		m := ms[len(cases)]
		before := specText(t, pool, m.ID)
		for _, a := range []sender.Action{{}, {Status: "pending"}, {Status: "sending"}} {
			ok, err := sender.Finalize(ctx, pool, m, a)
			if err == nil || ok {
				t.Errorf("Finalize with Status %q returned %v, %v, want false and an error", a.Status, ok, err)
			}
		}
		if after := specText(t, pool, m.ID); after != before {
			t.Errorf("Finalize with a Status that is no Action status changed the row:\nbefore %s\nafter  %s", before, after)
		}
	})
}

func TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	provider := mockprovider.New(mockprovider.Config{})
	server := httptest.NewServer(provider)
	t.Cleanup(server.Close)

	campaign := specCampaign(t, pool)
	id := specValue[int64](t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 1, 'sms') RETURNING id`, campaign)
	key := strconv.FormatInt(id, 10)

	// The worker that died: it claimed the row and its request reached the provider, but it
	// never wrote the answer to the row.
	ms, err := sender.Claim(ctx, pool, "sms", 1)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if len(ms) != 1 || ms[0].ID != id || ms[0].Attempts != 1 {
		t.Fatalf("Claim returned %+v, want message %d with Attempts 1", ms, id)
	}
	req, err := http.NewRequest(http.MethodPost, server.URL+"/sms", strings.NewReader(`{"to":"+900000000001","text":"Merhaba Ayşe, sepetin seni bekliyor."}`))
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("setup: the request of the lost attempt: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("setup: the request of the lost attempt was answered %d, want 200", resp.StatusCode)
	}
	if lines := len(provider.Deliveries()); lines != 1 {
		t.Fatalf("setup: the ledger has %d lines after the lost attempt, want 1", lines)
	}

	// Its claim goes stale and is reaped.
	specExec(t, pool, `UPDATE messages SET locked_at = now() - interval '1 minute' WHERE id = $1`, id)
	n, err := sender.Reap(ctx, pool, 30*time.Second)
	if err != nil {
		t.Fatalf("Reap: %v", err)
	}
	if n != 1 {
		t.Fatalf("Reap(30 s) returned %d, want 1: the claim that is a minute old", n)
	}

	w := specRun(t, pool, sender.Config{ProviderURL: server.URL})
	specWait(t, w, 30*time.Second, "the reaped message to be final", func() (bool, string) {
		open := specValue[int64](t, pool, `SELECT count(*) FROM messages WHERE status IN ('pending', 'sending', 'retry')`)
		return open == 0, fmt.Sprintf("%d messages are open", open)
	})
	specStop(t, w)

	if m := specMessages(t, pool)[id]; m.Status != "sent" || m.Attempts != 2 || m.Locked {
		t.Errorf("the reaped message is %s with attempts %d (locked: %v), want sent with attempts 2 and locked_at null", m.Status, m.Attempts, m.Locked)
	}
	ledger := provider.Deliveries()
	if len(ledger) != 1 {
		t.Errorf("the ledger has %d lines, want 1: the second attempt must carry the key of the first, %q, so that the provider delivers nothing again\n%+v", len(ledger), key, ledger)
	} else if d := ledger[0]; d.Key != key || d.Channel != "sms" || d.To != "+900000000001" {
		t.Errorf("the one ledger line is %+v, want key %q to +900000000001 by sms", d, key)
	}
	if suppressed := provider.Stats()["sms"].DuplicatesSuppressed; suppressed != 1 {
		t.Errorf("the provider suppressed %d duplicates on sms, want 1: the attempt after the reap", suppressed)
	}
	if requests := specRequests(provider); requests != 2 {
		t.Errorf("the provider received %d requests, want 2: that of the lost attempt and that of the attempt after the reap", requests)
	}
}

func TestConsentRevokedAfterApprovalEndsAsSkipped(t *testing.T) {
	pool := db.Open(t)
	provider := mockprovider.New(mockprovider.Config{})
	server := httptest.NewServer(provider)
	t.Cleanup(server.Close)

	specQueue(t, pool, specCampaign(t, pool))
	// After approval Ayşe (1) withdraws her sms consent and Can (4) his email consent. Their
	// rows on those channels are pending.
	specExec(t, pool, `UPDATE users SET sms_consent = false WHERE id = 1`)
	specExec(t, pool, `UPDATE users SET email_consent = false WHERE id = 4`)
	skippedAtApproval := map[int64]string{}
	for _, id := range specIDs(t, pool, `SELECT id FROM messages WHERE status = 'skipped'`) {
		skippedAtApproval[id] = specText(t, pool, id)
	}

	w := specRun(t, pool, sender.Config{ProviderURL: server.URL})
	specWait(t, w, 30*time.Second, "every message to be final", func() (bool, string) {
		open := specValue[int64](t, pool, `SELECT count(*) FROM messages WHERE status IN ('pending', 'sending', 'retry')`)
		return open == 0, fmt.Sprintf("%d messages are open", open)
	})
	specStop(t, w)

	// Ayşe's sms and Can's email were withdrawn after approval. Mehmet (2) never consented to
	// sms, Gülizar Nurhayat (3) never to email, Zeynep (6) to neither. Elif (5) consents to both.
	want := []struct {
		user    int64
		channel string
		status  string
	}{
		{1, "sms", "skipped"},
		{1, "email", "sent"},
		{2, "sms", "skipped"},
		{2, "email", "sent"},
		{3, "sms", "sent"},
		{3, "email", "skipped"},
		{4, "sms", "sent"},
		{4, "email", "skipped"},
		{5, "sms", "sent"},
		{5, "email", "sent"},
		{6, "sms", "skipped"},
		{6, "email", "skipped"},
	}
	rows := specMessages(t, pool)
	byKey := map[string]specMessage{}
	got := map[string]specMessage{}
	for _, m := range rows {
		byKey[strconv.FormatInt(m.ID, 10)] = m
		got[fmt.Sprintf("%d %s", m.UserID, m.Channel)] = m
	}
	if len(rows) != len(want) {
		t.Errorf("there are %d message rows, want %d", len(rows), len(want))
	}
	sent := 0
	for _, c := range want {
		m := got[fmt.Sprintf("%d %s", c.user, c.channel)]
		if m.Status != c.status {
			t.Errorf("the %s message of user %d ended %q, want %s", c.channel, c.user, m.Status, c.status)
		}
		if m.Locked {
			t.Errorf("the %s message of user %d still has locked_at set", c.channel, c.user)
		}
		if c.status == "sent" {
			sent++
		}
	}
	for id, text := range skippedAtApproval {
		if after := specText(t, pool, id); after != text {
			t.Errorf("a row that approval left skipped was changed:\nbefore %s\nafter  %s", text, after)
		}
	}

	ledger := provider.Deliveries()
	if len(ledger) != sent {
		t.Errorf("the ledger has %d lines, want %d: one for each message of a user who consents", len(ledger), sent)
	}
	lines := map[string]int{}
	for _, d := range ledger {
		lines[d.Key]++
		if (d.Channel == "sms" && d.To == "+900000000001") || (d.Channel == "email" && d.To == "can@example.com") {
			t.Errorf("the ledger has a delivery to %s by %s, whose consent was withdrawn before the send", d.To, d.Channel)
		}
		m, ok := byKey[d.Key]
		if !ok {
			t.Errorf("the ledger has a delivery under the key %q, which is the id of no message", d.Key)
			continue
		}
		if d.Channel != m.Channel || d.To != m.To {
			t.Errorf("the delivery of message %d went to %s by %s, want %s by %s", m.ID, d.To, d.Channel, m.To, m.Channel)
		}
		if !m.Consent {
			t.Errorf("the ledger has a delivery to %s by %s, a user who does not consent to that channel", d.To, d.Channel)
		}
	}
	for key, m := range byKey {
		if m.Status == "sent" && lines[key] != 1 {
			t.Errorf("message %d is sent and the ledger has %d deliveries under its key, want 1", m.ID, lines[key])
		}
	}
	if requests := specRequests(provider); requests != sent {
		t.Errorf("the provider received %d requests, want %d: nothing is sent for a user without consent, and this provider fails nothing", requests, sent)
	}
}

func TestChaosRunWithEveryFailureModeOn(t *testing.T) {
	pool := db.Open(t)
	// Every failure the provider has, each often. Latency is above the worker's Timeout, so a
	// slow answer is a lost one after the delivery. Limit is far above the worker's rate, so the
	// provider's own limit cannot hide the worker's pace.
	provider := mockprovider.New(mockprovider.Config{
		Seed:        20261202,
		Throttle:    0.10,
		ErrorBefore: 0.10,
		ErrorAfter:  0.08,
		Drop:        0.08,
		Slow:        0.08,
		Latency:     600 * time.Millisecond,
		Invalid:     0.05,
		Limit:       100000,
	})
	// Every send request by the time it arrived, per channel. The ledger alone does not show
	// the pace: it has a line only for a delivery, and a retry, a throttled request and a
	// request that failed before processing are requests too.
	var arrivedMu sync.Mutex
	arrived := map[string][]time.Time{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && (r.URL.Path == "/sms" || r.URL.Path == "/email") {
			now := time.Now()
			channel := strings.TrimPrefix(r.URL.Path, "/")
			arrivedMu.Lock()
			arrived[channel] = append(arrived[channel], now)
			arrivedMu.Unlock()
		}
		provider.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	// 600 users with mixed consent, so approval leaves skipped rows.
	specExec(t, pool, `
INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
SELECT 'Deniz', 'spec' || n::text || '@example.com', '+9055' || lpad(n::text, 8, '0'), 'İstanbul', n % 5 <> 0, n % 3 <> 0
FROM generate_series(1, 600) AS n`)
	campaign := specCampaign(t, pool)
	specQueue(t, pool, campaign)
	// After approval some users withdraw a consent. Their rows are pending.
	specExec(t, pool, `UPDATE users SET sms_consent = false WHERE id % 7 = 0`)
	specExec(t, pool, `UPDATE users SET email_consent = false WHERE id % 11 = 0`)

	sendable := map[string]int{}
	skippedAtApproval, revoked := 0, 0
	for _, m := range specMessages(t, pool) {
		switch {
		case m.Status == "skipped":
			skippedAtApproval++
		case !m.Consent:
			revoked++
		default:
			sendable[m.Channel]++
		}
	}
	if skippedAtApproval == 0 || revoked == 0 || sendable["sms"] < 300 || sendable["email"] < 300 {
		t.Fatalf("setup: %d rows skipped at approval, %d pending rows without consent, %d sms and %d email rows to send; want some of the first two and at least 300 of each channel", skippedAtApproval, revoked, sendable["sms"], sendable["email"])
	}

	// Rate and Stale stay at their defaults: 100 a second on each channel, and 30 s.
	w := specRun(t, pool, sender.Config{
		ProviderURL: server.URL,
		Policy:      sender.Policy{MaxAttempts: 12, Base: 20 * time.Millisecond, Cap: 200 * time.Millisecond},
		Timeout:     250 * time.Millisecond,
	})
	specWait(t, w, 2*time.Minute, "every message to be final and the campaign to be completed", func() (bool, string) {
		var open int64
		var status string
		var completedAt bool
		err := pool.QueryRow(context.Background(), `
SELECT (SELECT count(*) FROM messages WHERE status IN ('pending', 'sending', 'retry')), status, completed_at IS NOT NULL
FROM campaigns WHERE id = $1`, campaign).Scan(&open, &status, &completedAt)
		if err != nil {
			t.Fatalf("read the campaign: %v", err)
		}
		return open == 0 && status == "completed" && completedAt, fmt.Sprintf("%d messages are open and the campaign is %s", open, status)
	})
	specStop(t, w)
	// Close waits for the requests the worker gave up on, so the ledger is whole.
	server.Close()

	rows := specMessages(t, pool)
	ledger := provider.Deliveries()
	stats := provider.Stats()

	// Every row ends in a terminal status.
	byKey := map[string]specMessage{}
	sent := map[string]int{}
	attempts := 0
	var notFinal, locked, badReason, consentBroken []int64
	for _, m := range rows {
		byKey[strconv.FormatInt(m.ID, 10)] = m
		attempts += m.Attempts
		switch m.Status {
		case "sent":
			sent[m.Channel]++
		case "failed":
			if m.LastError != sender.Rejected && m.LastError != sender.GaveUp && m.LastError != sender.TooLong {
				badReason = append(badReason, m.ID)
			}
		case "skipped":
		default:
			notFinal = append(notFinal, m.ID)
		}
		if m.Locked {
			locked = append(locked, m.ID)
		}
		if m.Consent == (m.Status == "skipped") {
			consentBroken = append(consentBroken, m.ID)
		}
	}
	if len(notFinal) > 0 {
		t.Errorf("%d rows are not sent, failed or skipped after Run returned, for example message %d, which is %s", len(notFinal), notFinal[0], rows[notFinal[0]].Status)
	}
	if len(locked) > 0 {
		t.Errorf("%d rows still have locked_at set after Run returned, for example message %d", len(locked), locked[0])
	}
	if len(badReason) > 0 {
		t.Errorf("%d failed rows have a last_error that is none of rejected, gave_up and too_long, for example message %d with %q", len(badReason), badReason[0], rows[badReason[0]].LastError)
	}
	if len(consentBroken) > 0 {
		m := rows[consentBroken[0]]
		t.Errorf("%d rows ended against the user's consent, for example message %d: %s for a user whose %s consent is %v; want skipped without consent and sent or failed with it", len(consentBroken), m.ID, m.Status, m.Channel, m.Consent)
	}
	for _, channel := range []string{"sms", "email"} {
		if sent[channel]*2 < sendable[channel] {
			t.Errorf("only %d of the %d %s messages to consenting users were sent: with 12 attempts almost every one gets through", sent[channel], sendable[channel], channel)
		}
	}

	// The ledger shows at most one delivery per (campaign, user, channel), and none to a user
	// without consent.
	lines := map[string]int{}
	reached := map[string]int{}
	at := map[string][]time.Time{}
	for _, d := range ledger {
		lines[d.Key]++
		reached[d.Channel+" to "+d.To]++
		at[d.Channel] = append(at[d.Channel], d.At)
		m, ok := byKey[d.Key]
		if !ok {
			t.Errorf("the ledger has a delivery under the key %q, which is the id of no message", d.Key)
			continue
		}
		if d.Channel != m.Channel || d.To != m.To {
			t.Errorf("the delivery of message %d went to %s by %s, want %s by %s", m.ID, d.To, d.Channel, m.To, m.Channel)
		}
		if !m.Consent || m.Status == "skipped" {
			t.Errorf("the ledger has a delivery to %s by %s (message %d, %s), a user who does not consent to that channel", d.To, d.Channel, m.ID, m.Status)
		}
	}
	for key, n := range lines {
		if n > 1 {
			t.Errorf("the ledger has %d deliveries under the key %s, want at most 1", n, key)
		}
	}
	for who, n := range reached {
		if n > 1 {
			t.Errorf("the ledger has %d deliveries by %s, want at most 1", n, who)
		}
	}
	sentWithoutOneLine := 0
	for key, m := range byKey {
		if m.Status == "sent" && lines[key] != 1 {
			sentWithoutOneLine++
		}
	}
	if sentWithoutOneLine > 0 {
		t.Errorf("%d sent rows do not have exactly one ledger line under their key", sentWithoutOneLine)
	}

	// Every failure mode was on.
	for _, mode := range []string{"throttled", "error_before", "error_after", "dropped", "slow", "invalid_recipient"} {
		if stats["sms"].Outcomes[mode]+stats["email"].Outcomes[mode] == 0 {
			t.Errorf("the provider never answered %s: the run did not meet every failure mode", mode)
		}
	}
	// An attempt makes exactly one request, so the provider saw no more requests than the rows
	// count attempts.
	if requests := specRequests(provider); requests > attempts {
		t.Errorf("the provider received %d requests and the rows count %d attempts: an attempt makes one request", requests, attempts)
	}

	// The ledger shows at most 100 per second per channel. Every request of a channel takes a
	// token, tokens come at Rate a second and at most one is kept, so in any span of time d the
	// worker starts at most rate × d + 1 requests of a channel, and a request arrives a little
	// after it was started, never before. So for the sorted arrival times of a channel every
	// pair i <= j holds (j - i + 1) <= rate × (t_j - t_i).Seconds() + allowance. The allowance
	// is 11 requests: the one kept token, and 100 ms of arrival delay at 100 a second. It is a
	// fixed number of requests and does not grow with the window: 111 in any one second, 211 in
	// any two, 511 in any five. The longer the window, the tighter the check.
	const rate, allowance = 100.0, 11.0
	for _, channel := range []string{"sms", "email"} {
		// The server is closed, so nothing appends any more. specPace sorts requests in place;
		// nothing reads the recorder's list in another order afterwards.
		arrivedMu.Lock()
		requests := arrived[channel]
		arrivedMu.Unlock()

		// The recorder must have seen every request the provider counted, or the check of every
		// request proves nothing.
		counted := 0
		for _, n := range stats[channel].Outcomes {
			counted += n
		}
		if len(requests) != counted {
			t.Errorf("%s: the test recorded %d requests and the provider counted %d: the pace of every request cannot be judged", channel, len(requests), counted)
		}

		// Every request, a retry like a first attempt, by the time it arrived.
		needed, count, span := specPace(requests, rate)
		if needed > allowance {
			t.Errorf("%s: %d requests arrived within %v, and at %v a second that span allows %.1f (rate × span + %v)", channel, count, span, rate, rate*span.Seconds()+allowance, allowance)
		}
		// The ledger: the deliveries, by the time the provider recorded them. Its list is not
		// read again after this.
		if n, c, s := specPace(at[channel], rate); n > allowance {
			t.Errorf("%s: the ledger has %d deliveries within %v, and at %v a second that span allows %.1f (rate × span + %v)", channel, c, s, rate, rate*s.Seconds()+allowance, allowance)
		}
		// The provider's own counter of the requests in one clock second.
		if peak := stats[channel].PeakPerSecond; float64(peak) > rate+allowance {
			t.Errorf("%s: the provider counted %d requests in one clock second, want at most %v (rate + %v)", channel, peak, rate+allowance, allowance)
		}

		// The figures of this run, also when everything passes. requests is sorted by now, so
		// its ends are the first arrival and the last.
		total, average := time.Duration(0), 0.0
		if len(requests) > 0 {
			total = requests[len(requests)-1].Sub(requests[0])
		}
		// The average counts the requests after the first: n requests paced at exactly the rate
		// span (n - 1) / rate seconds.
		if total > 0 {
			average = float64(len(requests)-1) / total.Seconds()
		}
		t.Logf("%s: %d requests in %v from the first arrival to the last; the requests after the first come at %.2f a second over that time; the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs, the allowance this run needed, is %.2f of %v", channel, len(requests), total, average, needed, allowance)
	}
}
