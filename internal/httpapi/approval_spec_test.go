//go:build integration

package httpapi_test

// Spec tests for work item 9, "Approval and materialization": approving once or twenty times
// produces exactly one set of messages, for exactly the content that was approved.
//
// They go through HTTP against real Postgres, and the message rows are the oracle for what was
// queued. This file is locked by checksum, so it uses no helper of the other test files in the
// package: every top-level name it declares, the tests aside, starts with "spec".

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
	"github.com/bercats/smart-campaign-composer/internal/llm"
)

// The rules the model answers with, and the users of db.Open's fixture they match.
const (
	// The case's example brief: Ayşe, Mehmet and Gülizar Nurhayat, users 1, 2 and 3.
	specRuleExample = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null},{"field":"add_to_cart","op":"did","value":null,"within_days":30},{"field":"purchase","op":"did_not","value":null,"within_days":30}],"unmapped":[]}`
	// Added to cart in the last 30 days: users 1 to 5.
	specRuleAddedToCart = `{"conditions":[{"field":"add_to_cart","op":"did","value":null,"within_days":30}],"unmapped":[]}`
	// No purchase in the last 30 days: users 1, 2, 3, 5 and 6. Can, user 4, bought 4 days ago.
	specRuleNoPurchase = `{"conditions":[{"field":"purchase","op":"did_not","value":null,"within_days":30}],"unmapped":[]}`
)

// Queries on the rows, the oracle for what was queued.
const (
	specCampaignStatus = `SELECT status FROM campaigns WHERE id = $1`
	specRowCount       = `SELECT count(*) FROM messages WHERE campaign_id = $1`
	// One user's rows as "channel status", for example "email pending, sms skipped"; "" for no row.
	specUserRows = `SELECT coalesce(string_agg(channel || ' ' || status, ', ' ORDER BY channel), '') FROM messages WHERE campaign_id = $1 AND user_id = $2`
	// Every column of every row of a campaign: "no row was added or touched" is one comparison.
	specSnapshot = `SELECT coalesce(string_agg(m::text, E'\n' ORDER BY m.id), '') FROM messages m WHERE m.campaign_id = $1`
)

type specChannel struct {
	Reachable int `json:"reachable"`
	NoConsent int `json:"no_consent"`
}

// specCampaign is the part of the campaign these tests read.
type specCampaign struct {
	ID             int64      `json:"id"`
	Status         string     `json:"status"`
	ApprovedAt     *time.Time `json:"approved_at"`
	ContentVersion int        `json:"content_version"`
	Audience       *struct {
		Matched int         `json:"matched"`
		SMS     specChannel `json:"sms"`
		Email   specChannel `json:"email"`
	} `json:"audience"`
}

// specReply is one answer of the API.
type specReply struct {
	Status   int          // the HTTP status; 0 when the request itself failed
	Code     string       // error.code of the error envelope; "" on a 2xx
	Campaign specCampaign // the body of a 2xx or the envelope's campaign; zero when that is null
}

// A request that hangs fails its test's assertion instead of the whole run.
var specClient = &http.Client{Timeout: 30 * time.Second}

// specStart returns the pool on the fixture, the model that answers the audience derivations,
// and the URL of the API.
func specStart(t *testing.T) (*pgxpool.Pool, *llm.Scripted, string) {
	t.Helper()
	pool := db.Open(t)
	model := &llm.Scripted{}
	api := httptest.NewServer(httpapi.New(pool, model))
	t.Cleanup(api.Close)
	return pool, model, api.URL
}

// specCall sends one request and decodes the answer. It reports with t.Errorf only, so a
// goroutine may call it; a request that failed comes back with Status 0, which no assertion
// accepts.
func specCall(t *testing.T, method, url, body string) specReply {
	t.Helper()
	var reply specReply
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Errorf("%s %s: %v", method, url, err)
		return reply
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := specClient.Do(req)
	if err != nil {
		t.Errorf("%s %s: %v", method, url, err)
		return reply
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("%s %s: reading the body: %v", method, url, err)
		return reply
	}
	reply.Status = res.StatusCode
	if res.StatusCode < 300 {
		err = json.Unmarshal(raw, &reply.Campaign)
	} else {
		var refusal struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
			Campaign specCampaign `json:"campaign"`
		}
		err = json.Unmarshal(raw, &refusal)
		reply.Code, reply.Campaign = refusal.Error.Code, refusal.Campaign
	}
	if err != nil {
		t.Errorf("%s %s answered %d with a body that does not decode: %v\n%s", method, url, res.StatusCode, err, raw)
	}
	return reply
}

// specApprove posts an approval of the campaign that carries version.
func specApprove(t *testing.T, api string, id int64, version int) specReply {
	t.Helper()
	return specCall(t, "POST", fmt.Sprintf("%s/campaigns/%d/approve", api, id), fmt.Sprintf(`{"content_version":%d}`, version))
}

// specReach creates a campaign and takes it to status: "draft", "audience_ready" or
// "content_ready". The audience is derived from rule, queued as the model's next reply.
// Test goroutine only.
func specReach(t *testing.T, api string, model *llm.Scripted, status, rule string) specCampaign {
	t.Helper()
	r := specCall(t, "POST", api+"/campaigns", `{"brief":"Users in Istanbul who added to cart in the last 30 days and did not purchase"}`)
	if r.Status != http.StatusCreated {
		t.Fatalf("setup: POST /campaigns answered %d %s, want 201", r.Status, r.Code)
	}
	path := fmt.Sprintf("%s/campaigns/%d", api, r.Campaign.ID)
	if status != "draft" {
		model.Replies = append(model.Replies, llm.Reply{Text: rule})
		r = specCall(t, "POST", path+"/audience", "")
		if r.Status != http.StatusOK {
			t.Fatalf("setup: POST %s/audience answered %d %s, want 200", path, r.Status, r.Code)
		}
	}
	if status == "content_ready" {
		r = specCall(t, "PUT", path+"/content", fmt.Sprintf(
			`{"content_version":%d,"sms":"Merhaba","email_subject":"Konu","email_body":"Merhaba"}`, r.Campaign.ContentVersion))
		if r.Status != http.StatusOK {
			t.Fatalf("setup: PUT %s/content answered %d %s, want 200", path, r.Status, r.Code)
		}
	}
	if r.Campaign.Status != status {
		t.Fatalf("setup: the campaign is %q, want %q", r.Campaign.Status, status)
	}
	return r.Campaign
}

// specOne runs a query that returns one value. Test goroutine only: an error stops the test.
func specOne[T any](t *testing.T, pool *pgxpool.Pool, query string, args ...any) T {
	t.Helper()
	var value T
	if err := pool.QueryRow(context.Background(), query, args...).Scan(&value); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return value
}

// Entry 1. Twenty concurrent approvals: one transition, a row count equal to audience times
// channels, and every response a 200 for the same campaign and content_version.
func TestApprovalTwentyAtOnceQueueOneSetOfMessages(t *testing.T) {
	pool, model, api := specStart(t)
	c := specReach(t, api, model, "content_ready", specRuleAddedToCart) // users 1 to 5

	replies := make([]specReply, 20)
	release := make(chan struct{})
	var wg sync.WaitGroup
	for i := range replies {
		wg.Go(func() {
			<-release
			replies[i] = specApprove(t, api, c.ID, c.ContentVersion)
		})
	}
	close(release)
	wg.Wait()

	var approvedAt *time.Time // of the first answer that has one
	for i, r := range replies {
		if r.Status != http.StatusOK {
			t.Errorf("approval %d answered %d %s, want 200", i, r.Status, r.Code)
			continue
		}
		if r.Campaign.ID != c.ID || r.Campaign.Status != "sending" || r.Campaign.ContentVersion != c.ContentVersion {
			t.Errorf("approval %d answered campaign %d, %q, version %d; want campaign %d, sending, version %d",
				i, r.Campaign.ID, r.Campaign.Status, r.Campaign.ContentVersion, c.ID, c.ContentVersion)
		}
		switch {
		case r.Campaign.ApprovedAt == nil:
			t.Errorf("approval %d answered approved_at null, want the time sending started", i)
		case approvedAt == nil:
			approvedAt = r.Campaign.ApprovedAt
		case !approvedAt.Equal(*r.Campaign.ApprovedAt):
			t.Errorf("approval %d answered approved_at %v and another one %v; one transition has one time",
				i, r.Campaign.ApprovedAt, approvedAt)
		}
	}

	if got := specOne[int](t, pool, specRowCount, c.ID); got != 10 {
		t.Errorf("the campaign has %d message rows, want 10: 5 matched users times 2 channels", got)
	}
	if got := specOne[int](t, pool, `SELECT count(*) FROM (SELECT DISTINCT user_id, channel FROM messages WHERE campaign_id = $1) AS pairs`, c.ID); got != 10 {
		t.Errorf("the campaign has rows for %d (user, channel) pairs, want 10: one row for each pair", got)
	}
	if got := specOne[string](t, pool, specCampaignStatus, c.ID); got != "sending" {
		t.Errorf("the campaign row is %q, want sending", got)
	}
}

// Entry 2. Concurrent approve and cancel: exactly one wins, and the other gets 409.
// Which one wins is not defined, so every round asserts the outcome of whichever won.
func TestApproveAgainstCancelHasExactlyOneWinner(t *testing.T) {
	pool, model, api := specStart(t)

	for round := range 10 {
		c := specReach(t, api, model, "content_ready", specRuleExample) // users 1, 2 and 3

		var approve, cancel specReply
		release := make(chan struct{})
		var wg sync.WaitGroup
		wg.Go(func() {
			<-release
			approve = specApprove(t, api, c.ID, c.ContentVersion)
		})
		wg.Go(func() {
			<-release
			cancel = specCall(t, "POST", fmt.Sprintf("%s/campaigns/%d/cancel", api, c.ID), "")
		})
		close(release)
		wg.Wait()

		// If the approve won: sending, with 3 matched users times 2 channels. If the cancel won: no row.
		winner, loser, status, rows := approve, cancel, "sending", 6
		if cancel.Status == http.StatusOK {
			winner, loser, status, rows = cancel, approve, "cancelled", 0
		}
		if winner.Status != http.StatusOK || loser.Status != http.StatusConflict || loser.Code != "wrong_status" {
			t.Fatalf("round %d: approve answered %d %s and cancel %d %s, want one 200 and one 409 wrong_status",
				round, approve.Status, approve.Code, cancel.Status, cancel.Code)
		}
		if winner.Campaign.ID != c.ID || winner.Campaign.Status != status {
			t.Errorf("round %d: the 200 answered campaign %d as %q, want campaign %d as %q",
				round, winner.Campaign.ID, winner.Campaign.Status, c.ID, status)
		}
		if set := winner.Campaign.ApprovedAt != nil; set != (status == "sending") {
			t.Errorf("round %d: the 200 answered approved_at %v for a campaign that is %s; only an approval sets it",
				round, winner.Campaign.ApprovedAt, status)
		}
		if loser.Campaign.ID != c.ID || loser.Campaign.Status != status {
			t.Errorf("round %d: the 409 carries campaign %d as %q, want campaign %d as it is now, %q",
				round, loser.Campaign.ID, loser.Campaign.Status, c.ID, status)
		}
		if got := specOne[string](t, pool, specCampaignStatus, c.ID); got != status {
			t.Errorf("round %d: the campaign row is %q, want %q", round, got, status)
		}
		if got := specOne[int](t, pool, specRowCount, c.ID); got != rows {
			t.Errorf("round %d: a campaign that is %s has %d message rows, want %d", round, status, got, rows)
		}
	}
}

// Entry 3. A stale version returns 409 and creates no rows.
func TestApproveWithAStaleVersionCreatesNoRows(t *testing.T) {
	pool, model, api := specStart(t)
	c := specReach(t, api, model, "content_ready", specRuleExample) // users 1, 2 and 3

	// A second save makes the version of the first one an older version.
	saved := specCall(t, "PUT", fmt.Sprintf("%s/campaigns/%d/content", api, c.ID), fmt.Sprintf(
		`{"content_version":%d,"sms":"Selam","email_subject":"Konu","email_body":"Selam"}`, c.ContentVersion))
	if saved.Status != http.StatusOK || saved.Campaign.ContentVersion != c.ContentVersion+1 {
		t.Fatalf("setup: the second save answered %d %s at version %d, want 200 at version %d",
			saved.Status, saved.Code, saved.Campaign.ContentVersion, c.ContentVersion+1)
	}
	current := saved.Campaign.ContentVersion

	for _, tc := range []struct {
		name    string
		version int
	}{
		{"an older version", current - 1},
		{"a version that is not reached yet", current + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := specApprove(t, api, c.ID, tc.version)
			if r.Status != http.StatusConflict || r.Code != "stale_version" {
				t.Fatalf("approving version %d of a campaign at version %d answered %d %s, want 409 stale_version",
					tc.version, current, r.Status, r.Code)
			}
			if r.Campaign.ID != c.ID || r.Campaign.Status != "content_ready" || r.Campaign.ContentVersion != current || r.Campaign.ApprovedAt != nil {
				t.Errorf("the 409 carries campaign %d, %q, version %d, approved_at %v; want campaign %d as it is: content_ready, version %d, approved_at null",
					r.Campaign.ID, r.Campaign.Status, r.Campaign.ContentVersion, r.Campaign.ApprovedAt, c.ID, current)
			}
			if got := specOne[int](t, pool, specRowCount, c.ID); got != 0 {
				t.Errorf("a refused approval created %d message rows, want none", got)
			}
			now := specCall(t, "GET", fmt.Sprintf("%s/campaigns/%d", api, c.ID), "")
			if now.Status != http.StatusOK || now.Campaign.Status != "content_ready" || now.Campaign.ContentVersion != current || now.Campaign.ApprovedAt != nil {
				t.Errorf("after the refusal GET answered %d: %q, version %d, approved_at %v; want 200: content_ready, version %d, approved_at null",
					now.Status, now.Campaign.Status, now.Campaign.ContentVersion, now.Campaign.ApprovedAt, current)
			}
		})
	}

	t.Run("the current version then still approves", func(t *testing.T) {
		r := specApprove(t, api, c.ID, current)
		if r.Status != http.StatusOK {
			t.Fatalf("approving the current version %d answered %d %s, want 200", current, r.Status, r.Code)
		}
		if r.Campaign.Status != "sending" || r.Campaign.ContentVersion != current || r.Campaign.ApprovedAt == nil {
			t.Errorf("the approval answered %q, version %d, approved_at %v; want sending, version %d, approved_at set",
				r.Campaign.Status, r.Campaign.ContentVersion, r.Campaign.ApprovedAt, current)
		}
		if got := specOne[int](t, pool, specRowCount, c.ID); got != 6 {
			t.Errorf("the campaign has %d message rows, want 6: 3 matched users times 2 channels", got)
		}
	})
}

// Entry 3, after approval: another version than the approved one is stale too, and changes nothing.
func TestApproveWithAnotherVersionAfterApprovalChangesNothing(t *testing.T) {
	pool, model, api := specStart(t)
	c := specReach(t, api, model, "content_ready", specRuleExample) // users 1, 2 and 3

	first := specApprove(t, api, c.ID, c.ContentVersion)
	if first.Status != http.StatusOK || first.Campaign.ApprovedAt == nil {
		t.Fatalf("the approval answered %d %s with approved_at %v, want 200 with approved_at set",
			first.Status, first.Code, first.Campaign.ApprovedAt)
	}
	before := specOne[string](t, pool, specSnapshot, c.ID)

	for _, tc := range []struct {
		name    string
		version int
	}{
		{"an older version", c.ContentVersion - 1},
		{"a version that is not reached yet", c.ContentVersion + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := specApprove(t, api, c.ID, tc.version)
			if r.Status != http.StatusConflict || r.Code != "stale_version" {
				t.Fatalf("approving version %d of a campaign approved with version %d answered %d %s, want 409 stale_version",
					tc.version, c.ContentVersion, r.Status, r.Code)
			}
			if r.Campaign.ID != c.ID || r.Campaign.Status != "sending" || r.Campaign.ContentVersion != c.ContentVersion {
				t.Errorf("the 409 carries campaign %d, %q, version %d; want campaign %d as it is: sending, version %d",
					r.Campaign.ID, r.Campaign.Status, r.Campaign.ContentVersion, c.ID, c.ContentVersion)
			}
			if at := r.Campaign.ApprovedAt; at == nil || !at.Equal(*first.Campaign.ApprovedAt) {
				t.Errorf("the 409 carries approved_at %v, want %v: it never changes", at, first.Campaign.ApprovedAt)
			}
			if after := specOne[string](t, pool, specSnapshot, c.ID); after != before {
				t.Errorf("a refused approval changed the message rows.\nbefore:\n%s\nafter:\n%s", before, after)
			}
			if got := specOne[string](t, pool, specCampaignStatus, c.ID); got != "sending" {
				t.Errorf("the campaign row is %q, want sending", got)
			}
		})
	}
}

// Entry 4. Approval from draft or audience_ready returns 409, whatever version it carries.
func TestApproveFromDraftOrAudienceReadyIsRefused(t *testing.T) {
	pool, model, api := specStart(t)

	for _, tc := range []struct {
		name   string
		status string
		ahead  int // added to the campaign's own content_version
	}{
		{"draft, with its own version", "draft", 0},
		{"draft, with another version", "draft", 1},
		{"audience_ready, with its own version", "audience_ready", 0},
		{"audience_ready, with another version", "audience_ready", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := specReach(t, api, model, tc.status, specRuleExample)

			r := specApprove(t, api, c.ID, c.ContentVersion+tc.ahead)
			if r.Status != http.StatusConflict || r.Code != "wrong_status" {
				t.Fatalf("approving version %d of a campaign that is %s at version %d answered %d %s, want 409 wrong_status",
					c.ContentVersion+tc.ahead, tc.status, c.ContentVersion, r.Status, r.Code)
			}
			if r.Campaign.ID != c.ID || r.Campaign.Status != tc.status || r.Campaign.ApprovedAt != nil {
				t.Errorf("the 409 carries campaign %d, %q, approved_at %v; want campaign %d as it is: %s, approved_at null",
					r.Campaign.ID, r.Campaign.Status, r.Campaign.ApprovedAt, c.ID, tc.status)
			}
			if got := specOne[int](t, pool, specRowCount, c.ID); got != 0 {
				t.Errorf("a refused approval created %d message rows, want none", got)
			}
			now := specCall(t, "GET", fmt.Sprintf("%s/campaigns/%d", api, c.ID), "")
			if now.Status != http.StatusOK || now.Campaign.Status != tc.status || now.Campaign.ContentVersion != c.ContentVersion || now.Campaign.ApprovedAt != nil {
				t.Errorf("after the refusal GET answered %d: %q, version %d, approved_at %v; want 200: %s, version %d, approved_at null",
					now.Status, now.Campaign.Status, now.Campaign.ContentVersion, now.Campaign.ApprovedAt, tc.status, c.ContentVersion)
			}
		})
	}
}

// Entry 5. Users without consent get skipped rows.
func TestApprovalSkipsTheChannelsWithoutConsent(t *testing.T) {
	pool, model, api := specStart(t)
	c := specReach(t, api, model, "content_ready", specRuleNoPurchase) // users 1, 2, 3, 5 and 6

	r := specApprove(t, api, c.ID, c.ContentVersion)
	if r.Status != http.StatusOK {
		t.Fatalf("the approval answered %d %s, want 200", r.Status, r.Code)
	}

	// Every user of the fixture is a case, so these are the exact rows of the campaign.
	for _, tc := range []struct {
		name string
		user int
		rows string
	}{
		{"consent for both channels: both rows are pending", 1, "email pending, sms pending"},
		{"no SMS consent: the SMS row is skipped and the email row is pending", 2, "email pending, sms skipped"},
		{"no email consent: the email row is skipped and the SMS row is pending", 3, "email skipped, sms pending"},
		{"not matched by the rule: no row", 4, ""},
		{"consent for both channels, in another city: both rows are pending", 5, "email pending, sms pending"},
		{"no consent for either channel: both rows are skipped", 6, "email skipped, sms skipped"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := specOne[string](t, pool, specUserRows, c.ID, tc.user); got != tc.rows {
				t.Errorf("user %d has the rows %q, want %q", tc.user, got, tc.rows)
			}
		})
	}

	// After approval the audience is read from the rows: a channel's no_consent is its skipped rows.
	want := specChannel{Reachable: 3, NoConsent: 2}
	if a := r.Campaign.Audience; a == nil {
		t.Errorf("the approval answered audience null, want the counts of the message rows")
	} else if a.Matched != 5 || a.SMS != want || a.Email != want {
		t.Errorf("the approval answered audience matched %d, sms %+v, email %+v; want matched 5 and %+v on both channels, as the message rows say",
			a.Matched, a.SMS, a.Email, want)
	}
}

// Entry 6. Approval after completion is a no-op 200.
func TestApprovalAfterCompletionIsANoOp(t *testing.T) {
	pool, model, api := specStart(t)
	c := specReach(t, api, model, "content_ready", specRuleExample) // users 1, 2 and 3

	first := specApprove(t, api, c.ID, c.ContentVersion)
	if first.Status != http.StatusOK || first.Campaign.ApprovedAt == nil {
		t.Fatalf("the approval answered %d %s with approved_at %v, want 200 with approved_at set",
			first.Status, first.Code, first.Campaign.ApprovedAt)
	}
	if got := specOne[int](t, pool, specRowCount, c.ID); got != 6 {
		t.Fatalf("the approval queued %d message rows, want 6: 3 matched users times 2 channels", got)
	}

	// What the worker does: every queued message reaches a final status, then the campaign completes.
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = now() WHERE campaign_id = $1 AND status = 'pending'`, c.ID); err != nil {
		t.Fatalf("setup: sending the messages: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE campaigns SET status = 'completed' WHERE id = $1`, c.ID); err != nil {
		t.Fatalf("setup: completing the campaign: %v", err)
	}
	before := specOne[string](t, pool, specSnapshot, c.ID)

	again := specApprove(t, api, c.ID, c.ContentVersion)
	if again.Status != http.StatusOK {
		t.Fatalf("approving the completed campaign again with the approved version answered %d %s, want 200", again.Status, again.Code)
	}
	if again.Campaign.ID != c.ID || again.Campaign.Status != "completed" || again.Campaign.ContentVersion != c.ContentVersion {
		t.Errorf("the repeat answered campaign %d, %q, version %d; want campaign %d, completed, version %d",
			again.Campaign.ID, again.Campaign.Status, again.Campaign.ContentVersion, c.ID, c.ContentVersion)
	}
	if at := again.Campaign.ApprovedAt; at == nil || !at.Equal(*first.Campaign.ApprovedAt) {
		t.Errorf("the repeat answered approved_at %v, want %v: it never changes", at, first.Campaign.ApprovedAt)
	}
	// The same rows with the same statuses: none was added, and none went back to pending.
	if after := specOne[string](t, pool, specSnapshot, c.ID); after != before {
		t.Errorf("the repeat changed the message rows.\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if got := specOne[string](t, pool, specCampaignStatus, c.ID); got != "completed" {
		t.Errorf("the campaign row is %q, want completed", got)
	}
}

// Entry 7. A user matched through several events gets one row per channel.
func TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents(t *testing.T) {
	pool, model, api := specStart(t)
	c := specReach(t, api, model, "content_ready", specRuleAddedToCart) // users 1 to 5

	// Ayşe now fits the rule through four add_to_cart events and Mehmet through three.
	if _, err := pool.Exec(context.Background(), `INSERT INTO events (user_id, type, occurred_at) VALUES
		(1, 'add_to_cart', now() - interval '1 hour'),
		(1, 'add_to_cart', now() - interval '1 day'),
		(1, 'add_to_cart', now() - interval '20 days'),
		(2, 'add_to_cart', now() - interval '2 hours'),
		(2, 'add_to_cart', now() - interval '12 days')`); err != nil {
		t.Fatalf("setup: inserting the events: %v", err)
	}

	r := specApprove(t, api, c.ID, c.ContentVersion)
	if r.Status != http.StatusOK {
		t.Fatalf("the approval answered %d %s, want 200: a user is matched once, however many of their events fit the rule", r.Status, r.Code)
	}

	for _, tc := range []struct {
		name string
		user int
		rows string
	}{
		{"four events, consent for both channels: one pending row per channel", 1, "email pending, sms pending"},
		{"three events, no SMS consent: one skipped SMS row and one pending email row", 2, "email pending, sms skipped"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := specOne[string](t, pool, specUserRows, c.ID, tc.user); got != tc.rows {
				t.Errorf("user %d has the rows %q, want %q", tc.user, got, tc.rows)
			}
		})
	}
	if got := specOne[int](t, pool, specRowCount, c.ID); got != 10 {
		t.Errorf("the campaign has %d message rows, want 10: 5 matched users times 2 channels", got)
	}
	if a := r.Campaign.Audience; a == nil {
		t.Errorf("the approval answered audience null, want matched 5")
	} else if a.Matched != 5 {
		t.Errorf("the approval answered audience.matched %d, want 5: the people who have messages", a.Matched)
	}
}
