//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
)

// envelope is the error body of docs/API.md.
type envelope struct {
	Error struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Problems []struct {
			Field  *string `json:"field"`
			Code   string  `json:"code"`
			Limit  *int    `json:"limit"`
			Actual *int    `json:"actual"`
		} `json:"problems"`
	} `json:"error"`
	Campaign *struct {
		Status string `json:"status"`
	} `json:"campaign"`
}

// Errors that need no campaign state answer with the envelope, and a brief is measured in
// code points: 2,000 two-byte letters fit, 2,001 do not.
func TestErrorsUseTheEnvelope(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t)))
	defer api.Close()

	for name, tc := range map[string]struct {
		method, path, body string
		status             int
		code, problem      string
	}{
		"brief at the limit": {"POST", "/campaigns", `{"brief": "` + strings.Repeat("ş", 2000) + `"}`, http.StatusCreated, "", ""},
		"brief too long":     {"POST", "/campaigns", `{"brief": "` + strings.Repeat("ş", 2001) + `"}`, http.StatusUnprocessableEntity, "validation_failed", "too_long"},
		"blank brief":        {"POST", "/campaigns", `{"brief": "  "}`, http.StatusUnprocessableEntity, "validation_failed", "required"},
		"no body":            {"POST", "/campaigns", ``, http.StatusUnprocessableEntity, "validation_failed", "required"},
		"malformed JSON":     {"POST", "/campaigns", `{"brief": `, http.StatusBadRequest, "bad_request", ""},
		"unknown campaign":   {"GET", "/campaigns/999", ``, http.StatusNotFound, "not_found", ""},
	} {
		t.Run(name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, api.URL+tc.path, strings.NewReader(tc.body))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Fatalf("want status %d, got %d", tc.status, resp.StatusCode)
			}
			if tc.code == "" {
				return
			}
			var env envelope
			if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
				t.Fatal(err)
			}
			if env.Error.Code != tc.code || env.Error.Message == "" || env.Error.Problems == nil || env.Campaign != nil {
				t.Fatalf("want code %q, a message, a problems list and a null campaign, got %+v", tc.code, env)
			}
			if tc.problem == "" {
				if len(env.Error.Problems) != 0 {
					t.Fatalf("want no problems, got %+v", env.Error.Problems)
				}
				return
			}
			if len(env.Error.Problems) != 1 {
				t.Fatalf("want one problem, got %+v", env.Error.Problems)
			}
			p := env.Error.Problems[0]
			if p.Code != tc.problem || p.Field == nil || *p.Field != "brief" {
				t.Fatalf("want problem %q on brief, got %+v", tc.problem, p)
			}
			if tooLong := tc.problem == "too_long"; tooLong != (p.Limit != nil) || tooLong != (p.Actual != nil) {
				t.Fatalf("limit and actual are set only for too_long, got %+v", p)
			}
			if p.Limit != nil && (*p.Limit != 2000 || *p.Actual != 2001) {
				t.Fatalf("want limit 2000 and actual 2001, got %d and %d", *p.Limit, *p.Actual)
			}
		})
	}
}

// request sends one call and decodes the answer into out, when out is not nil.
func request(t *testing.T, method, url, body string, wantStatus int, out any) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: want %d, got %d", method, url, wantStatus, resp.StatusCode)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
}

// Deriving the audience answers with the rule in words and the counts after consent. It can
// be repeated until approval, it discards content written for the old audience, and an error
// saves nothing.
func TestAudienceCanBeDerivedAgainUntilApproval(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	api := httptest.NewServer(httpapi.New(pool))
	defer api.Close()
	audience := api.URL + "/campaigns/1/audience"
	saveContent := func() {
		t.Helper() // not the content stream: it is slow on purpose
		if err := campaign.SaveContent(ctx, pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}); err != nil {
			t.Fatal(err)
		}
	}
	messages := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM messages`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, &c)
	if c.Rule != nil || c.Audience != nil {
		t.Fatalf("a draft has no rule and no audience, got %+v and %+v", c.Rule, c.Audience)
	}

	// No body: the brief stays. The fixture's Ayşe, Mehmet and Gülizar Nurhayat match the
	// example rule; Mehmet has no SMS consent and Gülizar Nurhayat no email consent.
	request(t, "POST", audience, ``, http.StatusOK, &c)
	texts := []string{}
	for _, cond := range c.Rule.Conditions {
		texts = append(texts, cond.Text)
	}
	wantTexts := []string{"Live in İstanbul", "Added to cart in the last 30 days", "Did not purchase in the last 30 days"}
	wantReach := campaign.Reach{Reachable: 2, NoConsent: 1}
	a := c.Audience
	if c.Status != "audience_ready" || c.Brief != "first" || !slices.Equal(texts, wantTexts) || c.Rule.Unmapped == nil ||
		a.Matched != 3 || a.SMS != wantReach || a.Email != wantReach || len(a.Sample) != 3 || a.Sample[0].FirstName != "Ayşe" {
		t.Fatalf("after deriving: status %s, brief %q, texts %q, unmapped %v, audience %+v", c.Status, c.Brief, texts, c.Rule.Unmapped, *a)
	}

	// Again, with an edited brief: it is saved with the rule.
	request(t, "POST", audience, `{"brief": "second"}`, http.StatusOK, &c)
	if c.Brief != "second" {
		t.Fatalf("the edited brief was not saved: %q", c.Brief)
	}

	// An error saves nothing: the brief, the status and the content stay.
	saveContent()
	var env envelope
	request(t, "POST", audience, `{"brief": " "}`, http.StatusUnprocessableEntity, &env)
	request(t, "GET", api.URL+"/campaigns/1", ``, http.StatusOK, &c)
	if env.Error.Code != "validation_failed" || c.Brief != "second" || c.Status != "content_ready" || c.Content == nil {
		t.Fatalf("a refused brief changed the campaign: code %s, brief %q, status %s, content %v", env.Error.Code, c.Brief, c.Status, c.Content)
	}

	// From content_ready the content is discarded.
	request(t, "POST", audience, ``, http.StatusOK, &c)
	if c.Status != "audience_ready" || c.Content != nil {
		t.Fatalf("deriving again kept the content: status %s, content %v", c.Status, c.Content)
	}

	// After approval the rule is frozen: 409 with the campaign as it is, and nothing written.
	saveContent()
	request(t, "POST", api.URL+"/campaigns/1/approve", ``, http.StatusOK, nil)
	queued := messages()
	if queued != 6*2 { // shortcut: every fixture user on two channels, until item 9 queues the audience
		t.Fatalf("approve queued %d messages, want 12", queued)
	}
	for _, path := range []string{"/campaigns/1/audience", "/campaigns/1/approve"} {
		env = envelope{}
		request(t, "POST", api.URL+path, `{"brief": "third"}`, http.StatusConflict, &env)
		if env.Error.Code != "wrong_status" || env.Campaign == nil || env.Campaign.Status != "sending" {
			t.Fatalf("POST %s after approval: want wrong_status with the sending campaign, got %+v", path, env)
		}
	}
	request(t, "GET", api.URL+"/campaigns/1", ``, http.StatusOK, &c)
	if n := messages(); n != queued || c.Brief != "second" {
		t.Fatalf("a refused change wrote something: %d messages (was %d), brief %q", n, queued, c.Brief)
	}

	// The list is summaries: no rule and no audience, so no audience query per row.
	var list []map[string]any
	request(t, "GET", api.URL+"/campaigns", ``, http.StatusOK, &list)
	if len(list) != 1 || list[0]["status"] != "sending" || len(list[0]) != 4 {
		t.Fatalf("want one summary of four fields, got %v", list)
	}
}

// The rule is checked against the values in the database before it is stored. With nobody in
// İstanbul the example rule is refused, with the validator's reason, and nothing is saved.
func TestAudienceRefusesARuleWithAValueTheDatabaseDoesNotHave(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool))
	defer api.Close()
	if _, err := pool.Exec(context.Background(), `UPDATE users SET city = 'Bursa' WHERE city = 'İstanbul'`); err != nil {
		t.Fatal(err)
	}

	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, nil)
	var env envelope
	request(t, "POST", api.URL+"/campaigns/1/audience", `{"brief": "second"}`, http.StatusUnprocessableEntity, &env)
	if env.Error.Code != "rule_invalid" || len(env.Error.Problems) != 1 ||
		env.Error.Problems[0].Code != "value_not_allowed" || env.Error.Problems[0].Field != nil {
		t.Fatalf("want rule_invalid with one value_not_allowed problem on no field, got %+v", env)
	}
	var c campaign.Campaign
	request(t, "GET", api.URL+"/campaigns/1", ``, http.StatusOK, &c)
	if c.Status != "draft" || c.Brief != "first" || c.Rule != nil {
		t.Fatalf("a refused rule changed the campaign: %+v", c)
	}
}
