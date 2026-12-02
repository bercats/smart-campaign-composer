//go:build integration

package campaign_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
)

// sending inserts a campaign that was approved the given time ago, without messages.
func sending(t *testing.T, pool *pgxpool.Pool, ago string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(), `
		INSERT INTO campaigns (brief, status, rule, content, lengths, approved_at)
		VALUES ('b', 'sending', '{"conditions":[],"unmapped":[]}', '{}', '{}', now() - $1::interval)
		RETURNING id`, ago).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// The snapshot is the JSON of docs/API.md, counted from the rows: both channels with zeros,
// the totals without the skipped message, a retry that is with the worker under retry, and
// the failures by reason, largest first and sms first among equals.
func TestProgressCountsTheMessages(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	id := sending(t, pool, "1 minute")
	if _, err := pool.Exec(ctx, `
		INSERT INTO messages (campaign_id, user_id, channel, status, attempts, sent_at, last_error) VALUES
			($1, 1, 'sms',   'pending', 0, NULL, NULL),
			($1, 2, 'sms',   'sending', 1, NULL, NULL),
			($1, 3, 'sms',   'sending', 2, NULL, NULL), -- a retry in flight
			($1, 4, 'sms',   'retry',   1, NULL, NULL),
			($1, 5, 'sms',   'sent',    1, now() - interval '1 second', NULL),
			($1, 6, 'sms',   'failed',  1, NULL, 'rejected'),
			($1, 1, 'email', 'sent',    1, now() - interval '2 seconds', NULL),
			($1, 2, 'email', 'sent',    3, now() - interval '3 seconds', NULL),
			($1, 3, 'email', 'failed',  1, NULL, 'rejected'),
			($1, 4, 'email', 'failed',  8, NULL, 'gave_up'),
			($1, 5, 'email', 'failed',  8, NULL, 'gave_up'),
			($1, 6, 'email', 'skipped', 0, NULL, NULL)`, id); err != nil {
		t.Fatal(err)
	}

	snap, err := campaign.Progress(ctx, pool, id)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(snap)
	want := `{"status":"sending","completed_at":null,"delivery":{"total":11,"sent":3,"failed":4,"channels":{` +
		`"email":{"pending":0,"sending":0,"retry":0,"sent":2,"failed":3,"skipped":1,"rate_per_second":0},` +
		`"sms":{"pending":1,"sending":1,"retry":2,"sent":1,"failed":1,"skipped":0,"rate_per_second":0}},` +
		`"failures":[{"channel":"email","reason":"gave_up","count":2},{"channel":"sms","reason":"rejected","count":1},{"channel":"email","reason":"rejected","count":1}]}}`
	if string(got) != want {
		t.Errorf("the snapshot is\n%s\nwant\n%s", got, want)
	}

	// The campaign carries the same delivery, and its row of the list the three totals.
	c, err := campaign.Get(ctx, pool, id)
	if err != nil {
		t.Fatal(err)
	}
	if onCampaign, _ := json.Marshal(c.Delivery); string(onCampaign) != string(must(json.Marshal(snap.Delivery))) {
		t.Errorf("the campaign's delivery is %s", onCampaign)
	}
	draft, err := campaign.Create(ctx, pool, "a draft")
	if err != nil {
		t.Fatal(err)
	}
	list, err := campaign.List(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != draft.ID || list[0].Delivery != nil ||
		list[1].ID != id || list[1].Delivery == nil || *list[1].Delivery != (campaign.Totals{Total: 11, Sent: 3, Failed: 4}) {
		t.Errorf("the list is %s", must(json.Marshal(list)))
	}

	// Before approval there is nothing to count, and no campaign is not an empty one.
	if snap, err := campaign.Progress(ctx, pool, draft.ID); err != nil || snap.Status != "draft" || snap.Delivery != nil || draft.Delivery != nil {
		t.Errorf("a draft's snapshot is %+v, %v", snap, err)
	}
	if _, err := campaign.Progress(ctx, pool, 999); !errors.Is(err, campaign.ErrNotFound) {
		t.Errorf("an unknown campaign: want ErrNotFound, got %v", err)
	}
}

// The rate is what was sent in the last five seconds by the second, over the time since the
// approval when that is shorter, and 0 once the campaign is completed.
func TestTheRateIsMeasuredOverFiveSecondsOrSinceTheApproval(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	rates := func(id int64) (sms, email int) {
		t.Helper()
		snap, err := campaign.Progress(ctx, pool, id)
		if err != nil {
			t.Fatal(err)
		}
		return snap.Delivery.Channels["sms"].RatePerSecond, snap.Delivery.Channels["email"].RatePerSecond
	}
	// 40 more users, ids 7 to 46, so that a rate is more than a rounding.
	exec(`INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
		SELECT 'Deniz', 'u' || n || '@example.com', '+9055' || lpad(n::text, 8, '0'), 'İstanbul', true, true FROM generate_series(1, 40) n`)

	// Twenty sent now and twenty half a minute ago: 20 in five seconds is 4 a second.
	long := sending(t, pool, "1 minute")
	exec(`INSERT INTO messages (campaign_id, user_id, channel, status, attempts, sent_at)
		SELECT $1, id, 'sms', 'sent', 1, CASE WHEN id <= 26 THEN now() ELSE now() - interval '30 seconds' END FROM users WHERE id > 6`, long)
	if sms, email := rates(long); sms != 4 || email != 0 {
		t.Errorf("twenty in the last five seconds: the rates are %d on sms and %d on email, want 4 and 0", sms, email)
	}

	// Five sent over 2.2 s and a little are 2 a second, until the little is 1.1 s. Over five
	// seconds they would be 1.
	short := sending(t, pool, "2.2 seconds")
	exec(`INSERT INTO messages (campaign_id, user_id, channel, status, attempts, sent_at)
		SELECT $1, id, 'sms', 'sent', 1, now() FROM users WHERE id <= 5`, short)
	if sms, _ := rates(short); sms != 2 {
		t.Errorf("five in the 2.2 s since the approval: the rate is %d, want 2", sms)
	}
	exec(`UPDATE campaigns SET status = 'completed', completed_at = now() WHERE id = $1`, short)
	if sms, _ := rates(short); sms != 0 {
		t.Errorf("a completed campaign sends at %d a second, want 0", sms)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
