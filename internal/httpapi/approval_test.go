//go:build integration

package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
)

// Approval and cancel beyond the locked tests of approval_spec_test.go. demo writes the rule of
// the case's example brief: Ayşe, Mehmet without SMS consent, Gülizar Nurhayat without email
// consent.

// An approval says which version of the messages it approves, and of a campaign that exists.
func TestApproveNeedsAVersionAndACampaign(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	saveCopy(t, api.URL, &c)

	var env envelope
	request(t, "POST", url+"/approve", ``, http.StatusUnprocessableEntity, &env)
	if p := env.Error.Problems; env.Error.Code != "validation_failed" || len(p) != 1 || p[0].Field == nil || *p[0].Field != "content_version" || p[0].Code != "required" {
		t.Errorf("without a version: %+v", env.Error)
	}
	if got := get(t, url); got.Status != "content_ready" || got.ApprovedAt != nil {
		t.Errorf("a refused approval changed the campaign: %s, approved at %v", got.Status, got.ApprovedAt)
	}
	request(t, "POST", api.URL+"/campaigns/999/approve", `{"content_version": 2}`, http.StatusNotFound, nil)
	request(t, "POST", api.URL+"/campaigns/999/cancel", ``, http.StatusNotFound, nil)
}

// When nobody the rule matches can be reached any more, the approval is refused as a whole:
// the campaign stays content_ready and gets no message, not even a skipped one.
func TestApprovalIsRefusedWhenNobodyCanReceive(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	saveCopy(t, api.URL, &c)

	// The copy was saved for people who could be reached. Since then all of them withdrew.
	if _, err := pool.Exec(ctx, `UPDATE users SET sms_consent = false, email_consent = false`); err != nil {
		t.Fatal(err)
	}
	if code := conflictCode(t, "POST", url+"/approve", fmt.Sprintf(`{"content_version": %d}`, c.ContentVersion)); code != "audience_empty" {
		t.Errorf("with nobody reachable: %s, want audience_empty", code)
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM messages`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if got := get(t, url); got.Status != "content_ready" || got.ApprovedAt != nil || rows != 0 {
		t.Fatalf("the refused approval left %s, approved at %v, %d messages", got.Status, got.ApprovedAt, rows)
	}

	// One reachable person on one channel is enough, and the others are skipped.
	if _, err := pool.Exec(ctx, `UPDATE users SET email_consent = true WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	approve(t, api.URL, &c)
	if a := c.Audience; c.Status != "sending" || a.Matched != 3 || a.SMS != (campaign.Reach{NoConsent: 3}) || a.Email != (campaign.Reach{Reachable: 1, NoConsent: 2}) {
		t.Errorf("after the approval: %s with audience %+v", c.Status, a)
	}
}

// From approval on the audience is the people who were queued. It no longer moves with the
// users or their consent, and the email preview is still for the first of them.
func TestAudienceIsFixedAtApproval(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	saveCopy(t, api.URL, &c)
	approve(t, api.URL, &c)

	// Nobody matches the rule any more, and nobody consents.
	if _, err := pool.Exec(context.Background(), `UPDATE users SET city = 'Bursa', sms_consent = false, email_consent = false`); err != nil {
		t.Fatal(err)
	}
	a := get(t, url).Audience
	reach := campaign.Reach{Reachable: 2, NoConsent: 1}
	if a.Matched != 3 || a.SMS != reach || a.Email != reach || len(a.Sample) != 3 {
		t.Fatalf("the audience of the approved campaign moved: %+v", a)
	}
	// Consent as the messages were queued; the city as the user is now.
	if want := (campaign.Person{FirstName: "Mehmet", City: "Bursa", SMSConsent: false, EmailConsent: true}); a.Sample[0].FirstName != "Ayşe" || a.Sample[1] != want {
		t.Errorf("the sample is %+v, want Ayşe first and then %+v", a.Sample, want)
	}
	resp, err := http.Get(url + "/email-preview")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("the preview of an approved campaign: %d", resp.StatusCode)
	}
}

// Cancel stops a campaign that was not approved, keeps what it had, and can be repeated. A
// cancelled campaign takes no further action, and from sending on it is too late to cancel.
func TestCancel(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()

	var draft campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, &draft)
	_, audienceReady := ready(t, api.URL, "second")
	c, contentReady := ready(t, api.URL, "third")
	saveCopy(t, api.URL, &c)
	for _, url := range []string{fmt.Sprintf("%s/campaigns/%d", api.URL, draft.ID), audienceReady, contentReady} {
		before := get(t, url)
		for range 2 { // the second is the repeat
			var got campaign.Campaign
			request(t, "POST", url+"/cancel", ``, http.StatusOK, &got)
			if got.Status != "cancelled" || got.ApprovedAt != nil || (got.Rule == nil) != (before.Rule == nil) || (got.Content == nil) != (before.Content == nil) {
				t.Errorf("cancelling a %s campaign: %+v", before.Status, got)
			}
		}
	}

	version := fmt.Sprintf(`{"content_version": %d`, c.ContentVersion)
	for _, call := range []struct{ method, path, body string }{
		{"POST", "/approve", version + `}`}, {"POST", "/audience", ``}, {"POST", "/content", version + `}`},
		{"PUT", "/content", version + `, "sms": "s", "email_subject": "s", "email_body": "b"}`},
	} {
		if code := conflictCode(t, call.method, contentReady+call.path, call.body); code != "wrong_status" {
			t.Errorf("%s %s on a cancelled campaign: %s, want wrong_status", call.method, call.path, code)
		}
	}

	sending, url := ready(t, api.URL, "fourth")
	saveCopy(t, api.URL, &sending)
	approve(t, api.URL, &sending)
	for _, status := range []string{"sending", "completed"} {
		if _, err := pool.Exec(ctx, `UPDATE campaigns SET status = $1 WHERE id = $2`, status, sending.ID); err != nil {
			t.Fatal(err)
		}
		if code := conflictCode(t, "POST", url+"/cancel", ``); code != "wrong_status" {
			t.Errorf("cancelling a %s campaign: %s, want wrong_status", status, code)
		}
		if got := get(t, url); got.Status != status {
			t.Errorf("a refused cancel left the campaign %s, want %s", got.Status, status)
		}
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id <> $1`, sending.ID).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("cancelled campaigns have %d messages (%v)", rows, err)
	}
}
