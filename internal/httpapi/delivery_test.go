//go:build integration

package httpapi_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
)

// follow opens the events stream of a campaign and returns a function that reads its next
// snapshot. It reports false when the server has ended the stream.
func follow(t *testing.T, apiURL string, id int64) func() (campaign.Snapshot, bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // a stream that never ends fails the test
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/campaigns/%d/events", apiURL, id), nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if got := resp.Header.Get("Content-Type"); resp.StatusCode != http.StatusOK || got != "text/event-stream" {
		t.Fatalf("the stream answered %d %s", resp.StatusCode, got)
	}
	lines := bufio.NewScanner(resp.Body)
	return func() (campaign.Snapshot, bool) {
		t.Helper()
		for lines.Scan() {
			data, ok := strings.CutPrefix(lines.Text(), "data: ")
			if !ok {
				continue // the blank line that ends an event
			}
			var snap campaign.Snapshot
			if err := json.Unmarshal([]byte(data), &snap); err != nil {
				t.Fatalf("%v in %s", err, data)
			}
			return snap, true
		}
		if err := lines.Err(); err != nil {
			t.Fatalf("the stream broke: %v", err)
		}
		return campaign.Snapshot{}, false
	}
}

// The stream follows a sending campaign second by second and ends by itself after the
// snapshot that says completed. The campaign and its row of the list carry the same numbers.
func TestEventsFollowTheCampaignUntilItCompletes(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	ctx := context.Background()

	// The example brief matches users 1 to 3: four messages to send, two skipped for consent.
	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "b"}`, http.StatusCreated, &c)
	one := fmt.Sprintf("%s/campaigns/%d", api.URL, c.ID)
	if c.Delivery != nil {
		t.Errorf("a draft has a delivery: %+v", c.Delivery)
	}
	request(t, "POST", one+"/audience", ``, http.StatusOK, &c)
	saveCopy(t, api.URL, &c)
	approve(t, api.URL, &c)
	if d := c.Delivery; d == nil || d.Totals != (campaign.Totals{Total: 4}) || *d.Channels["sms"] != (campaign.ChannelDelivery{Pending: 2, Skipped: 1}) ||
		*d.Channels["email"] != (campaign.ChannelDelivery{Pending: 2, Skipped: 1}) || d.Failures == nil || len(d.Failures) != 0 {
		t.Fatalf("the approval answered with the delivery %s", must(json.Marshal(d)))
	}

	next := follow(t, api.URL, c.ID)
	first, ok := next()
	if !ok || first.Status != "sending" || first.CompletedAt != nil || first.Delivery == nil || first.Delivery.Totals != (campaign.Totals{Total: 4}) {
		t.Fatalf("the first snapshot is %s", must(json.Marshal(first)))
	}

	// The worker's part, by hand: one message fails, three are sent, and the campaign completes.
	if _, err := pool.Exec(ctx, `
		UPDATE messages SET status = 'failed', last_error = 'rejected', attempts = 1 WHERE user_id = 1 AND channel = 'sms';
		UPDATE messages SET status = 'sent', sent_at = now(), attempts = 1 WHERE status = 'pending'`); err != nil {
		t.Fatal(err)
	}
	if err := campaign.Complete(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var last campaign.Snapshot
	for snap, ok := next(); ok; snap, ok = next() {
		last = snap
	}
	want := campaign.Totals{Total: 4, Sent: 3, Failed: 1}
	if d := last.Delivery; last.Status != "completed" || last.CompletedAt == nil || d == nil || d.Totals != want ||
		len(d.Failures) != 1 || d.Failures[0] != (campaign.Failure{Channel: "sms", Reason: "rejected", Count: 1}) ||
		d.Channels["sms"].RatePerSecond != 0 || d.Channels["email"].RatePerSecond != 0 {
		t.Fatalf("the stream ended after %s, want the completed campaign", must(json.Marshal(last)))
	}

	// A completed campaign is one snapshot, and so is one that was never approved.
	next = follow(t, api.URL, c.ID)
	if snap, ok := next(); !ok || snap.Status != "completed" {
		t.Errorf("a completed campaign's stream began with %+v", snap)
	}
	if snap, ok := next(); ok {
		t.Errorf("a completed campaign's stream went on with %+v", snap)
	}
	var draft campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "a draft"}`, http.StatusCreated, &draft)
	next = follow(t, api.URL, draft.ID)
	if snap, ok := next(); !ok || snap.Status != "draft" || snap.Delivery != nil {
		t.Errorf("a draft's stream began with %+v", snap)
	}
	if snap, ok := next(); ok {
		t.Errorf("a draft's stream went on with %+v", snap)
	}

	// The same numbers on the campaign and in the list; a draft's delivery is null there.
	request(t, "GET", one, ``, http.StatusOK, &c)
	if c.Status != "completed" || c.Delivery == nil || c.Delivery.Totals != want {
		t.Errorf("the campaign carries the delivery %s", must(json.Marshal(c.Delivery)))
	}
	var list []campaign.Summary
	request(t, "GET", api.URL+"/campaigns", ``, http.StatusOK, &list)
	if len(list) != 2 || list[0].Delivery != nil || list[1].Delivery == nil || *list[1].Delivery != want {
		t.Errorf("the list is %s", must(json.Marshal(list)))
	}

	var env envelope
	request(t, "GET", api.URL+"/campaigns/999/events", ``, http.StatusNotFound, &env)
	if env.Error.Code != "not_found" {
		t.Errorf("the stream of an unknown campaign answered %+v", env)
	}
}

// A snapshot that fails does not end the stream. If it did, the browser would reconnect, be
// answered 500 while the database is still away, and stop following for good.
func TestTheStreamOutlivesAFailedSnapshot(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "b"}`, http.StatusCreated, &c)
	request(t, "POST", fmt.Sprintf("%s/campaigns/%d/audience", api.URL, c.ID), ``, http.StatusOK, &c)
	saveCopy(t, api.URL, &c)
	approve(t, api.URL, &c)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/campaigns/%d/events", api.URL, c.ID), nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body := bufio.NewReader(resp.Body)
	if first, err := body.ReadString('\n'); err != nil || !strings.Contains(first, `"status":"sending"`) {
		t.Fatalf("the first snapshot is %q, %v", first, err)
	}

	pool.Close() // every snapshot fails from here on
	ended := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.Discard, body)
		ended <- err
	}()
	select {
	case err := <-ended:
		t.Fatalf("the stream ended (%v) when a snapshot failed", err)
	case <-time.After(1500 * time.Millisecond): // past the next snapshot, which is a second after the first
	}
	cancel() // the client leaves, and the handler with it: api.Close waits for that
	<-ended
}

// Health answers 503 when the database does not, and still says which model layer runs.
func TestHealthFollowsTheDatabase(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	var health struct{ Status, LLM string }
	request(t, "GET", api.URL+"/health", ``, http.StatusOK, &health)
	if health.Status != "ok" {
		t.Errorf("with the database the status is %q", health.Status)
	}
	pool.Close()
	request(t, "GET", api.URL+"/health", ``, http.StatusServiceUnavailable, &health)
	if health.Status != "unavailable" || health.LLM != "fake" {
		t.Errorf("without the database health says %+v", health)
	}
}

// /metrics is served in the Prometheus text format, and a derived audience shows in it.
func TestMetricsShowTheModelsCalls(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "b"}`, http.StatusCreated, &c)
	request(t, "POST", fmt.Sprintf("%s/campaigns/%d/audience", api.URL, c.ID), ``, http.StatusOK, &c)

	resp, err := http.Get(api.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/plain") {
		t.Fatalf("/metrics answered %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	for _, series := range []string{
		`llm_calls_total{outcome="accepted",purpose="rule"} `,
		`llm_call_duration_seconds_count{purpose="rule"} `,
	} {
		if !strings.Contains(string(body), "\n"+series) {
			t.Errorf("/metrics has no series %s", series)
		}
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
