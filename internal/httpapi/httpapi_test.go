//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
	"github.com/bercats/smart-campaign-composer/internal/llm"
)

// demo is the model layer of a run without a key, with no delay: for any brief without a
// marker it writes the rule of the case's example brief.
var demo = &llm.Demo{}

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
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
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
		"NUL in the brief":   {"POST", "/campaigns", `{"brief": "a\u0000b"}`, http.StatusBadRequest, "bad_request", ""},
		"unknown campaign":   {"GET", "/campaigns/999", ``, http.StatusNotFound, "not_found", ""},
	} {
		t.Run(name, func(t *testing.T) {
			var env envelope
			request(t, tc.method, api.URL+tc.path, tc.body, tc.status, &env)
			if tc.code == "" {
				return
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

// The app has no login, and a page of another site can send a POST the browser asks no
// permission for: text/plain, which the api reads as JSON all the same. So the api goes by
// what the browser says about where a request comes from. The page's own requests get
// through, and so does a client that is no browser and says nothing.
func TestARequestFromAnotherSiteIsRefused(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()
	host := strings.TrimPrefix(api.URL, "http://")

	for name, tc := range map[string]struct {
		method, header, value string
		status                int
	}{
		"another site":                   {"POST", "Sec-Fetch-Site", "cross-site", http.StatusForbidden},
		"the page itself":                {"POST", "Sec-Fetch-Site", "same-origin", http.StatusCreated},
		"no browser":                     {"POST", "", "", http.StatusCreated},
		"an older browser, another site": {"POST", "Origin", "https://evil.example", http.StatusForbidden},
		"an older browser, the page":     {"POST", "Origin", "http://" + host, http.StatusCreated},
		// A read changes nothing, and the browser keeps its answer from the other site.
		"another site, reading": {"GET", "Sec-Fetch-Site", "cross-site", http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, api.URL+"/campaigns", strings.NewReader(`{"brief": "a brief"}`))
			req.Header.Set("Content-Type", "text/plain")
			if tc.header != "" {
				req.Header.Set(tc.header, tc.value)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Fatalf("want %d, got %d", tc.status, resp.StatusCode)
			}
			if tc.status != http.StatusForbidden {
				return
			}
			var env envelope
			if err := json.NewDecoder(resp.Body).Decode(&env); err != nil || env.Error.Code != "forbidden" || env.Error.Message == "" {
				t.Fatalf("want the envelope with the code forbidden, got %+v, %v", env, err)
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

// saveCopy saves valid copy through the editor's endpoint, with the version c holds, and
// leaves the campaign as it is afterwards in c. A generation would be slower.
func saveCopy(t *testing.T, apiURL string, c *campaign.Campaign) {
	t.Helper()
	body := fmt.Sprintf(`{"content_version": %d, "sms": "s", "email_subject": "s", "email_body": "b"}`, c.ContentVersion)
	request(t, "PUT", fmt.Sprintf("%s/campaigns/%d/content", apiURL, c.ID), body, http.StatusOK, c)
}

// approve approves the campaign with the version c holds, and leaves it in c as it is afterwards.
func approve(t *testing.T, apiURL string, c *campaign.Campaign) {
	t.Helper()
	body := fmt.Sprintf(`{"content_version": %d}`, c.ContentVersion)
	request(t, "POST", fmt.Sprintf("%s/campaigns/%d/approve", apiURL, c.ID), body, http.StatusOK, c)
}

// Deriving the audience answers with the rule in words and the counts after consent. It can
// be repeated until approval, it discards content written for the old audience, and an error
// saves nothing.
func TestAudienceCanBeDerivedAgainUntilApproval(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	audience := api.URL + "/campaigns/1/audience"
	var c campaign.Campaign
	saveContent := func() { t.Helper(); saveCopy(t, api.URL, &c) }
	messages := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM messages`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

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
	approve(t, api.URL, &c)
	queued := messages()
	if queued != 3*2 { // the three matched users on two channels
		t.Fatalf("approve queued %d messages, want 6", queued)
	}
	env = envelope{}
	request(t, "POST", audience, `{"brief": "third"}`, http.StatusConflict, &env)
	if env.Error.Code != "wrong_status" || env.Campaign == nil || env.Campaign.Status != "sending" {
		t.Fatalf("deriving after approval: want wrong_status with the sending campaign, got %+v", env)
	}
	request(t, "GET", api.URL+"/campaigns/1", ``, http.StatusOK, &c)
	if n := messages(); n != queued || c.Brief != "second" {
		t.Fatalf("a refused change wrote something: %d messages (was %d), brief %q", n, queued, c.Brief)
	}

	// The list is summaries: no rule and no audience, so no audience query per row. The fifth
	// field is the delivery totals (TestEventsFollowTheCampaignUntilItCompletes).
	var list []map[string]any
	request(t, "GET", api.URL+"/campaigns", ``, http.StatusOK, &list)
	if len(list) != 1 || list[0]["status"] != "sending" || len(list[0]) != 5 {
		t.Fatalf("want one summary of five fields, got %v", list)
	}
}

// A city nobody lives in is still a city: the rule is stored and matches nobody. The demo
// rule names İstanbul, and here no user lives there. A value that is no known city at all is
// still refused: the Atlantis cases of the tests below.
func TestAudienceOfAKnownCityNobodyLivesInIsNobody(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	if _, err := pool.Exec(context.Background(), `UPDATE users SET city = 'Bursa' WHERE city = 'İstanbul'`); err != nil {
		t.Fatal(err)
	}

	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, nil)
	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns/1/audience", ``, http.StatusOK, &c)
	if c.Status != "audience_ready" || c.Rule == nil || len(c.Rule.Conditions) != 3 || c.Rule.Conditions[0].Text != "Live in İstanbul" {
		t.Fatalf("want the rule stored with its city, got %+v with rule %+v", c, c.Rule)
	}
	if a := c.Audience; a == nil || a.Matched != 0 || len(a.Sample) != 0 {
		t.Fatalf("want an audience of nobody, got %+v", a)
	}
}

// The rule comes from the model through the validation loop: a reply the validator refuses is
// sent back with its reasons, and the reply it accepts is stored and described.
func TestAudienceIsTheModelsValidatedRule(t *testing.T) {
	pool := db.Open(t)
	model := &llm.Scripted{Replies: []llm.Reply{
		{Text: `{"conditions":[{"field":"city","op":"eq","value":"Atlantis","within_days":null}],"unmapped":[]}`},
		{Text: `{"conditions":[{"field":"city","op":"in","value":["Ankara","İzmir"],"within_days":null}],"unmapped":["premium üyeler"]}`},
	}}
	api := httptest.NewServer(httpapi.New(pool, model))
	defer api.Close()
	// A city that only the database knows: it is no province.
	if _, err := pool.Exec(context.Background(), `UPDATE users SET city = 'Lefkoşa' WHERE city = 'İstanbul'`); err != nil {
		t.Fatal(err)
	}

	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, nil)
	request(t, "POST", api.URL+"/campaigns/1/audience", `{"brief": "Ankara ve İzmir'deki premium üyeler"}`, http.StatusOK, &c)
	if c.Status != "audience_ready" || len(c.Rule.Conditions) != 1 || c.Rule.Conditions[0].Text != "Live in Ankara or İzmir" ||
		!slices.Equal(c.Rule.Unmapped, []string{"premium üyeler"}) || c.Audience.Matched != 2 {
		t.Fatalf("status %s, rule %+v, audience %+v", c.Status, c.Rule, c.Audience)
	}
	// The model was given the edited brief and the known cities, the database's and the
	// provinces (nobody lives in Elazığ), and on the second call the reply it had written and
	// why it was refused.
	if len(model.RuleRequests) != 2 {
		t.Fatalf("the model was asked %d times, want 2", len(model.RuleRequests))
	}
	first, second := model.RuleRequests[0], model.RuleRequests[1]
	schema, _ := json.Marshal(first.Schema)
	if first.Brief != "Ankara ve İzmir'deki premium üyeler" {
		t.Errorf("first request: brief %q", first.Brief)
	}
	for _, city := range []string{`"Ankara"`, `"Lefkoşa"`, `"Elazığ"`} {
		if !strings.Contains(string(schema), city) {
			t.Errorf("first request: %s is not in the schema %s", city, schema)
		}
	}
	if !strings.Contains(second.Rejected, "Atlantis") || len(second.Feedback) != 1 || !strings.Contains(second.Feedback[0], "Atlantis") {
		t.Errorf("second request: rejected %q, feedback %q", second.Rejected, second.Feedback)
	}

	// With no body the stored brief is what the model reads.
	model.Replies = []llm.Reply{{Text: `{"conditions":[{"field":"purchase","op":"did","value":null,"within_days":90}],"unmapped":[]}`}}
	request(t, "POST", api.URL+"/campaigns/1/audience", ``, http.StatusOK, &c)
	if got := model.RuleRequests[2].Brief; got != "Ankara ve İzmir'deki premium üyeler" || c.Audience.Matched != 2 {
		t.Errorf("brief %q, matched %d", got, c.Audience.Matched)
	}

	// Once the rule is frozen the model is not asked at all.
	saveCopy(t, api.URL, &c)
	approve(t, api.URL, &c)
	request(t, "POST", api.URL+"/campaigns/1/audience", ``, http.StatusConflict, nil)
	if len(model.RuleRequests) != 3 {
		t.Errorf("a sending campaign cost a model call: %d requests", len(model.RuleRequests))
	}
}

// A brief whose only audience is a city nobody lives in is not a failure: nobody matches. The
// model is asked once (a second call would find the script empty and answer 500), and the
// part it could not apply is stored as the reason.
func TestAudienceMatchesNobodyWhenNothingInTheBriefApplies(t *testing.T) {
	model := &llm.Scripted{Replies: []llm.Reply{{Text: `{"conditions":[],"unmapped":["users that live in Elazığ"]}`}}}
	api := httptest.NewServer(httpapi.New(db.Open(t), model))
	defer api.Close()

	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, nil)
	request(t, "POST", api.URL+"/campaigns/1/audience", ``, http.StatusOK, nil)
	var c campaign.Campaign
	request(t, "GET", api.URL+"/campaigns/1", ``, http.StatusOK, &c) // read back: the state is stored
	if c.Status != "audience_ready" || c.Rule == nil || c.Rule.Conditions == nil || len(c.Rule.Conditions) != 0 ||
		!slices.Equal(c.Rule.Unmapped, []string{"users that live in Elazığ"}) {
		t.Fatalf("want audience_ready with no conditions and the part quoted, got %+v with rule %+v", c, c.Rule)
	}
	if a := c.Audience; a == nil || a.Matched != 0 || a.SMS != (campaign.Reach{}) || a.Email != (campaign.Reach{}) || a.Sample == nil || len(a.Sample) != 0 {
		t.Fatalf("want an audience of nobody, got %+v", a)
	}
}

// Each way the model can fail has its code, and none of them saves anything.
func TestAudienceAnswersForTheModelsFailures(t *testing.T) {
	pool := db.Open(t)
	empty := `{"conditions":[],"unmapped":[]}`
	atlantis := `{"conditions":[{"field":"city","op":"eq","value":"Atlantis","within_days":null}],"unmapped":[]}`
	id := 0
	for name, tc := range map[string]struct {
		replies  []llm.Reply
		status   int
		code     string
		problems []string // the codes of the last attempt's reasons
	}{
		"refused":                     {[]llm.Reply{{Err: llm.ErrRefused}}, http.StatusUnprocessableEntity, "llm_refused", nil},
		"unavailable":                 {[]llm.Reply{{Err: fmt.Errorf("%w: status 529", llm.ErrUnavailable)}}, http.StatusBadGateway, "llm_unavailable", nil},
		"three replies refused":       {[]llm.Reply{{Text: empty}, {Text: empty}, {Text: atlantis}}, http.StatusUnprocessableEntity, "rule_invalid", []string{"value_not_allowed"}},
		"cut off twice":               {[]llm.Reply{{Err: llm.ErrTruncated}, {Err: llm.ErrTruncated}}, http.StatusUnprocessableEntity, "rule_invalid", []string{"truncated"}},
		"a reply that is not a rule":  {[]llm.Reply{{Text: "no"}, {Text: "no"}, {Text: "no"}}, http.StatusUnprocessableEntity, "rule_invalid", []string{"invalid_reply"}},
		"an error nobody planned for": {[]llm.Reply{{Err: errors.New("boom")}}, http.StatusInternalServerError, "internal", nil},
	} {
		t.Run(name, func(t *testing.T) {
			api := httptest.NewServer(httpapi.New(pool, &llm.Scripted{Replies: tc.replies}))
			defer api.Close()
			id++
			campaignURL := fmt.Sprintf("%s/campaigns/%d", api.URL, id)
			request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, nil)

			var env envelope
			request(t, "POST", campaignURL+"/audience", `{"brief": "second"}`, tc.status, &env)
			codes := []string{}
			for _, p := range env.Error.Problems {
				codes = append(codes, p.Code)
				if p.Field != nil {
					t.Errorf("a rule problem belongs to no field, got %q", *p.Field)
				}
			}
			if env.Error.Code != tc.code || env.Error.Message == "" || !slices.Equal(codes, append([]string{}, tc.problems...)) {
				t.Fatalf("want %s with problems %v, got %+v", tc.code, tc.problems, env.Error)
			}
			var c campaign.Campaign
			request(t, "GET", campaignURL, ``, http.StatusOK, &c)
			if c.Status != "draft" || c.Brief != "first" || c.Rule != nil {
				t.Fatalf("a failure changed the campaign: %+v", c)
			}
		})
	}
}

// Without a key, /health names the fake and lists its scenarios, and the two audience
// scenarios produce their state: nobody to send to, and a part of the brief that is not applied.
func TestDemoScenarios(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()

	var health struct {
		Status, LLM string
		Scenarios   []llm.Scenario
	}
	request(t, "GET", api.URL+"/health", ``, http.StatusOK, &health)
	if health.Status != "ok" || health.LLM != "fake" || len(health.Scenarios) != 4 {
		t.Fatalf("health: %+v", health)
	}
	for i, scenario := range health.Scenarios {
		if scenario.Label == "" {
			t.Fatalf("scenario %d has no label", i)
		}
		var c campaign.Campaign
		body, _ := json.Marshal(map[string]string{"brief": scenario.Brief})
		request(t, "POST", api.URL+"/campaigns", string(body), http.StatusCreated, &c)
		request(t, "POST", fmt.Sprintf("%s/campaigns/%d/audience", api.URL, c.ID), ``, http.StatusOK, &c)
		wantMatched, wantUnmapped := int64(3), 0 // the fixture's cohort of the example brief
		switch scenario.Label {
		case "Nobody to send to":
			wantMatched = 0
		case "Part of the brief can't be applied":
			wantUnmapped = 1
		}
		if c.Status != "audience_ready" || c.Audience.Matched != wantMatched || len(c.Rule.Unmapped) != wantUnmapped {
			t.Errorf("%s: status %s, matched %d, unmapped %q", scenario.Label, c.Status, c.Audience.Matched, c.Rule.Unmapped)
		}
	}
}

// With a real model behind it, /health lists no scenario, as an empty list and not null.
func TestHealthWithAModel(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), &llm.Scripted{}))
	defer api.Close()
	var health map[string]any
	request(t, "GET", api.URL+"/health", ``, http.StatusOK, &health)
	if scenarios, isList := health["scenarios"].([]any); health["llm"] != "claude" || !isList || len(scenarios) != 0 {
		t.Fatalf("health: %v", health)
	}
}

// meanwhile is a model during whose call something else happens.
type meanwhile struct {
	llm.Client
	do func()
}

func (m meanwhile) GenerateRule(ctx context.Context, req llm.RuleRequest) (string, error) {
	m.do()
	return m.Client.GenerateRule(ctx, req)
}

// The stored rule belongs to the stored brief, even when another request changes the brief
// while the model is writing: what is stored with the rule is the brief the model read.
func TestAudienceStoresTheBriefTheModelRead(t *testing.T) {
	pool := db.Open(t)
	model := meanwhile{demo, func() {
		if _, err := pool.Exec(context.Background(), `UPDATE campaigns SET brief = 'changed meanwhile'`); err != nil {
			t.Error(err)
		}
	}}
	api := httptest.NewServer(httpapi.New(pool, model))
	defer api.Close()

	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, nil)
	request(t, "POST", api.URL+"/campaigns/1/audience", ``, http.StatusOK, &c)
	if c.Brief != "first" || c.Rule == nil {
		t.Fatalf("the rule written for %q is stored beside the brief %q", "first", c.Brief)
	}
}
