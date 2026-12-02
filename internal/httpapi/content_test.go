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
	"time"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
	"github.com/bercats/smart-campaign-composer/internal/llm"
)

// exampleRule is the rule of the case's example brief, as a scripted model writes it. In the
// fixture it matches Ayşe, Mehmet and Gülizar Nurhayat.
const exampleRule = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null},{"field":"add_to_cart","op":"did","value":null,"within_days":30},{"field":"purchase","op":"did_not","value":null,"within_days":30}],"unmapped":[]}`

// longest is the longest first name of that audience: 16 code points.
const longest = "Gülizar Nurhayat"

// event is one line of the content stream, with the fields of all five events.
type event struct {
	Type        string `json:"type"`
	Attempt     int    `json:"attempt"`
	MaxAttempts int    `json:"max_attempts"`
	Field       string `json:"field"`
	Text        string `json:"text"`
	Problems    []struct {
		Field   *string `json:"field"`
		Code    string  `json:"code"`
		Message string  `json:"message"`
		Limit   *int    `json:"limit"`
		Actual  *int    `json:"actual"`
	} `json:"problems"`
	Code     string             `json:"code"`
	Message  string             `json:"message"`
	Draft    *content.Content   `json:"draft"`
	Campaign *campaign.Campaign `json:"campaign"`
}

// stream posts to a campaign's content endpoint and reads the whole stream. It reports
// anything else than a 200 stream as an error, so it can run beside the test's goroutine.
func stream(ctx context.Context, campaignURL, body string) ([]event, error) {
	req, _ := http.NewRequestWithContext(ctx, "POST", campaignURL+"/content", strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); resp.StatusCode != http.StatusOK || ct != "application/x-ndjson" {
		return nil, fmt.Errorf("POST content: status %d, content type %q", resp.StatusCode, ct)
	}
	var events []event
	for lines := json.NewDecoder(resp.Body); lines.More(); {
		var e event
		if err := lines.Decode(&e); err != nil {
			return events, err
		}
		events = append(events, e)
	}
	return events, nil
}

// asking is the body of a POST content from a tab that shows the campaign as it is now: its
// version, with the note when there is one.
func asking(t *testing.T, campaignURL, note string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"content_version": get(t, campaignURL).ContentVersion, "note": note})
	return string(body)
}

// generate runs a generation asked from such a tab and returns its stream.
func generate(t *testing.T, campaignURL, note string) []event {
	t.Helper()
	events, err := stream(context.Background(), campaignURL, asking(t, campaignURL, note))
	if err != nil {
		t.Fatal(err)
	}
	return events
}

// shape is the stream in words, with each run of deltas as the name of its field:
// "attempt 1", "sms", "email_subject", "email_body", "invalid 1 sms:too_long", "validated".
func shape(events []event) []string {
	var lines []string
	for _, e := range events {
		line := e.Type
		switch e.Type {
		case "attempt":
			line = fmt.Sprintf("attempt %d", e.Attempt)
		case "delta":
			line = e.Field
		case "invalid":
			line = fmt.Sprintf("invalid %d", e.Attempt)
		case "failed":
			line = "failed " + e.Code
		}
		if e.Type == "invalid" || e.Type == "failed" {
			for _, p := range e.Problems {
				field := "-"
				if p.Field != nil {
					field = *p.Field
				}
				line += " " + field + ":" + p.Code
			}
		}
		if len(lines) == 0 || lines[len(lines)-1] != line {
			lines = append(lines, line)
		}
	}
	return lines
}

// drafted joins the deltas of the last attempt: what the page shows when the stream ends.
func drafted(events []event) content.Content {
	draft := map[string]string{}
	for _, e := range events {
		switch e.Type {
		case "attempt":
			draft = map[string]string{}
		case "delta":
			draft[e.Field] += e.Text
		}
	}
	return content.Content{SMS: draft["sms"], EmailSubject: draft["email_subject"], EmailBody: draft["email_body"]}
}

// ready creates a campaign and derives its audience: it is audience_ready when this returns.
func ready(t *testing.T, apiURL, brief string) (campaign.Campaign, string) {
	t.Helper()
	var c campaign.Campaign
	body, _ := json.Marshal(map[string]string{"brief": brief})
	request(t, "POST", apiURL+"/campaigns", string(body), http.StatusCreated, &c)
	campaignURL := fmt.Sprintf("%s/campaigns/%d", apiURL, c.ID)
	request(t, "POST", campaignURL+"/audience", ``, http.StatusOK, &c)
	return c, campaignURL
}

func get(t *testing.T, campaignURL string) (c campaign.Campaign) {
	t.Helper()
	request(t, "GET", campaignURL, ``, http.StatusOK, &c)
	return c
}

// conflictCode sends a request that has to answer 409, and returns its code. The answer has
// to carry the campaign as it is.
func conflictCode(t *testing.T, method, url, body string) string {
	t.Helper()
	var env envelope
	request(t, method, url, body, http.StatusConflict, &env)
	if env.Campaign == nil || env.Error.Message == "" {
		t.Errorf("%s %s: a 409 carries the campaign and a message, got %+v", method, url, env)
	}
	return env.Error.Code
}

// A generation streams the three texts field by field, validates them against the longest
// first name of the audience, saves them and moves the campaign to content_ready. It can be
// asked for again there, and every save is a new version.
func TestContentIsStreamedValidatedAndSaved(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	if c.ContentVersion != 1 || c.Content != nil || c.Lengths != nil || c.Generating { // deriving the audience was version 1
		t.Fatalf("before any content: %+v", c)
	}

	events := generate(t, url, ``)
	if want := []string{"attempt 1", "sms", "email_subject", "email_body", "validated"}; !slices.Equal(shape(events), want) {
		t.Fatalf("the stream was %q, want %q", shape(events), want)
	}
	if events[0].MaxAttempts != llm.MaxAttempts {
		t.Errorf("max_attempts is %d", events[0].MaxAttempts)
	}
	draft := drafted(events)
	saved := events[len(events)-1].Campaign
	if saved == nil || saved.Status != "content_ready" || saved.Content == nil || *saved.Content != draft || saved.ContentVersion != 2 || saved.Generating {
		t.Fatalf("the validated event carries %+v, the draft was %+v", saved, draft)
	}
	// Measured with the longest name of the audience, not with the first one of the sample.
	if want := content.Measure(draft, longest); saved.Lengths == nil || *saved.Lengths != want || want == content.Measure(draft, "Ayşe") {
		t.Errorf("lengths %+v, want %+v", saved.Lengths, want)
	}
	if got := get(t, url); got.Status != "content_ready" || *got.Content != draft || got.ContentVersion != 2 {
		t.Errorf("read back: %+v", got)
	}

	events = generate(t, url, "Shorter")
	if last := events[len(events)-1]; last.Type != "validated" || last.Campaign.ContentVersion != 3 {
		t.Errorf("a second generation ended with %+v", last)
	}

	// The note has a limit, in code points: 500 two-byte letters fit.
	generate(t, url, strings.Repeat("ş", 500))
	var env envelope
	request(t, "POST", url+"/content", asking(t, url, strings.Repeat("ş", 501)), http.StatusUnprocessableEntity, &env)
	if p := env.Error.Problems; env.Error.Code != "validation_failed" || len(p) != 1 || *p[0].Field != "note" || p[0].Code != "too_long" || *p[0].Limit != 500 || *p[0].Actual != 501 {
		t.Errorf("a note of 501: %+v", env.Error)
	}
}

// The demo's two message scenarios reach the page: copy that is refused once and then
// accepted, and copy that is refused three times, which saves nothing and leaves the draft.
func TestDemoMessageScenarios(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()
	var health struct{ Scenarios []llm.Scenario }
	request(t, "GET", api.URL+"/health", ``, http.StatusOK, &health)
	brief := map[string]string{}
	for _, s := range health.Scenarios {
		brief[s.Label] = s.Brief
	}
	attempt := func(n int) []string {
		return []string{fmt.Sprintf("attempt %d", n), "sms", "email_subject", "email_body"}
	}

	_, url := ready(t, api.URL, brief["Messages need a second attempt"])
	events := generate(t, url, ``)
	want := slices.Concat(attempt(1), []string{"invalid 1 sms:too_long"}, attempt(2), []string{"validated"})
	if !slices.Equal(shape(events), want) {
		t.Fatalf("second attempt: the stream was %q, want %q", shape(events), want)
	}
	for _, e := range events {
		if e.Type != "invalid" {
			continue
		}
		if p := e.Problems[0]; p.Message == "" || p.Limit == nil || *p.Limit != 160 || p.Actual == nil || *p.Actual <= 160 {
			t.Errorf("the invalid event's problem: %+v", p)
		}
	}
	if c := get(t, url); c.Status != "content_ready" || c.ContentVersion != 2 {
		t.Errorf("second attempt: %+v", c)
	}

	_, url = ready(t, api.URL, brief["Messages fail three times"])
	events = generate(t, url, ``)
	want = slices.Concat(attempt(1), []string{"invalid 1 sms:too_long"}, attempt(2), []string{"invalid 2 sms:too_long"}, attempt(3), []string{"failed invalid_output sms:too_long"})
	if !slices.Equal(shape(events), want) {
		t.Fatalf("three failures: the stream was %q, want %q", shape(events), want)
	}
	failed := events[len(events)-1]
	if failed.Message == "" || failed.Campaign != nil || failed.Draft == nil || *failed.Draft != drafted(events) || failed.Draft.SMS == "" {
		t.Errorf("the failed event: %+v with draft %+v", failed, failed.Draft)
	}
	if c := get(t, url); c.Status != "audience_ready" || c.Content != nil || c.ContentVersion != 1 || c.Generating {
		t.Errorf("a failed generation changed the campaign: %+v", c)
	}
}

// The model is given the brief and the note, and after a refusal its own reply with the
// validator's sentence: the same sentence the page was shown.
func TestContentCarriesTheNoteAndTheFeedback(t *testing.T) {
	tooLong := `{"sms":"{{first_name}}` + strings.Repeat("a", 145) + `","email_subject":"s","email_body":"b"}` // 16 + 145 = 161
	model := &llm.Scripted{Replies: []llm.Reply{{Text: exampleRule}, {Text: tooLong}, {Text: `{"sms":"s","email_subject":"s","email_body":"b"}`}}}
	api := httptest.NewServer(httpapi.New(db.Open(t), model))
	defer api.Close()
	_, url := ready(t, api.URL, "the brief")

	events := generate(t, url, "Shorter")
	if want := []string{"attempt 1", "sms", "email_subject", "email_body", "invalid 1 sms:too_long", "attempt 2", "sms", "email_subject", "email_body", "validated"}; !slices.Equal(shape(events), want) {
		t.Fatalf("the stream was %q", shape(events))
	}
	if len(model.ContentRequests) != 2 {
		t.Fatalf("the model was asked %d times, want 2", len(model.ContentRequests))
	}
	first, second := model.ContentRequests[0], model.ContentRequests[1]
	if first.Brief != "the brief" || first.Note != "Shorter" || first.Rejected != "" || len(first.Feedback) != 0 {
		t.Errorf("the first request: %+v", first)
	}
	var shown string
	for _, e := range events {
		if e.Type == "invalid" {
			shown = e.Problems[0].Message
			if *e.Problems[0].Actual != 161 {
				t.Errorf("the SMS was measured as %d, want 161 with %s", *e.Problems[0].Actual, longest)
			}
		}
	}
	if second.Rejected != tooLong || second.Note != "Shorter" || !slices.Equal(second.Feedback, []string{shown}) || !strings.Contains(shown, "160") {
		t.Errorf("the second request: feedback %q, shown %q", second.Feedback, shown)
	}
}

// A note is about the copy as it is saved, a marketer's edit included: that copy travels to
// the model with the note. Without a note the model is asked for new copy, and with no copy
// saved yet a note travels alone.
func TestANoteTravelsWithTheSavedCopy(t *testing.T) {
	valid := `{"sms":"s","email_subject":"s","email_body":"b"}`
	model := &llm.Scripted{Replies: []llm.Reply{{Text: exampleRule}, {Text: valid}, {Text: valid}, {Text: valid}}}
	api := httptest.NewServer(httpapi.New(db.Open(t), model))
	defer api.Close()
	_, url := ready(t, api.URL, "the brief")

	generate(t, url, "Friendlier") // nothing is saved yet
	edit := content.Content{SMS: "{{first_name}}, kod SEPET30", EmailSubject: "Konu", EmailBody: "Elle yazıldı"}
	body, _ := json.Marshal(map[string]any{"content_version": get(t, url).ContentVersion, "sms": edit.SMS, "email_subject": edit.EmailSubject, "email_body": edit.EmailBody})
	request(t, "PUT", url+"/content", string(body), http.StatusOK, nil)
	generate(t, url, "Shorter")
	generate(t, url, ``)

	if len(model.ContentRequests) != 3 {
		t.Fatalf("the model was asked %d times, want 3", len(model.ContentRequests))
	}
	first, withNote, without := model.ContentRequests[0], model.ContentRequests[1], model.ContentRequests[2]
	if first.Note != "Friendlier" || first.Current != nil {
		t.Errorf("with no copy saved: note %q, current %+v", first.Note, first.Current)
	}
	if withNote.Note != "Shorter" || withNote.Current == nil || *withNote.Current != edit {
		t.Errorf("a note after an edit: note %q, current %+v, want the edit", withNote.Note, withNote.Current)
	}
	if without.Current != nil {
		t.Errorf("without a note the saved copy went along: %+v", without.Current)
	}
}

// A generation carries the version its tab shows, as a save does. Tab B saves an edit while
// tab A still shows the copy from before it: tab A's generation answers 409 stale_version,
// with a note and without one, the edit stays as it is and the model is not asked. Without a
// version nothing starts either. From the version the edit made, the generation runs.
func TestAGenerationStartsOnlyFromTheVersionItsTabShows(t *testing.T) {
	model := &llm.Scripted{Replies: []llm.Reply{{Text: exampleRule}, {Text: `{"sms":"new","email_subject":"s","email_body":"b"}`}}}
	api := httptest.NewServer(httpapi.New(db.Open(t), model))
	defer api.Close()
	c, url := ready(t, api.URL, "the brief")
	shown := c.ContentVersion // tab A
	saveCopy(t, api.URL, &c)  // tab B: c is now the campaign with the edit

	for _, note := range []string{"", "Shorter"} {
		body := fmt.Sprintf(`{"content_version": %d, "note": %q}`, shown, note)
		if code := conflictCode(t, "POST", url+"/content", body); code != "stale_version" {
			t.Errorf("a generation from version %d with note %q: %s, want stale_version", shown, note, code)
		}
	}
	for _, body := range []string{``, `{"note": "Shorter"}`} {
		var env envelope
		request(t, "POST", url+"/content", body, http.StatusUnprocessableEntity, &env)
		if p := env.Error.Problems; env.Error.Code != "validation_failed" || len(p) != 1 || *p[0].Field != "content_version" || p[0].Code != "required" {
			t.Errorf("a generation without a version, body %q: %+v", body, env.Error)
		}
	}
	if got := get(t, url); got.ContentVersion != c.ContentVersion || *got.Content != *c.Content || got.Generating {
		t.Errorf("a refused generation changed the campaign: %+v", got)
	}
	if len(model.ContentRequests) != 0 {
		t.Errorf("the model was asked %d times by generations that were refused", len(model.ContentRequests))
	}

	if events := generate(t, url, ``); events[len(events)-1].Type != "validated" || get(t, url).Content.SMS != "new" {
		t.Errorf("a generation from the current version: %q", shape(events))
	}
}

// Each way the model can fail ends the stream with its code. Nothing is saved, and the lease
// is given back.
func TestContentAnswersForTheModelsFailures(t *testing.T) {
	pool := db.Open(t)
	for name, tc := range map[string]struct {
		replies []llm.Reply
		want    string // the last line of the stream's shape
		draft   bool
	}{
		"refused":                             {[]llm.Reply{{Err: llm.ErrRefused}}, "failed llm_refused", false},
		"unavailable":                         {[]llm.Reply{{Err: fmt.Errorf("%w: status 529", llm.ErrUnavailable)}}, "failed llm_unavailable", false},
		"an error nobody planned for":         {[]llm.Reply{{Err: errors.New("boom")}}, "failed internal", false},
		"cut off twice":                       {[]llm.Reply{{Text: `{"sms":"Sel`, Err: llm.ErrTruncated}, {Text: `{"sms":"Selam`, Err: llm.ErrTruncated}}, "failed invalid_output -:truncated", true},
		"three replies that are not the copy": {[]llm.Reply{{Text: "no"}, {Text: "no"}, {Text: "no"}}, "failed invalid_output -:invalid_reply", true},
	} {
		t.Run(name, func(t *testing.T) {
			model := &llm.Scripted{Replies: append([]llm.Reply{{Text: exampleRule}}, tc.replies...)}
			api := httptest.NewServer(httpapi.New(pool, model))
			defer api.Close()
			_, url := ready(t, api.URL, "first")

			events := generate(t, url, ``)
			lines := shape(events)
			failed := events[len(events)-1]
			if lines[len(lines)-1] != tc.want || failed.Message == "" || failed.Campaign != nil || (failed.Draft != nil) != tc.draft {
				t.Fatalf("the stream was %q and ended with %+v, want %q", lines, failed, tc.want)
			}
			if tc.draft && *failed.Draft != drafted(events) {
				t.Errorf("the draft is %+v, the stream showed %+v", *failed.Draft, drafted(events))
			}
			if c := get(t, url); c.Status != "audience_ready" || c.Content != nil || c.ContentVersion != 1 || c.Generating {
				t.Fatalf("a failure changed the campaign: %+v", c)
			}
		})
	}
}

// held is a model whose copy waits. started says that a call has begun, and closing release
// lets every call go on.
type held struct {
	llm.Client
	started chan struct{}
	release chan struct{}
}

func hold(model llm.Client) held {
	return held{model, make(chan struct{}, 8), make(chan struct{})}
}

func (h held) StreamContent(ctx context.Context, req llm.ContentRequest, emit func(string)) (string, error) {
	h.started <- struct{}{}
	select {
	case <-h.release:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return h.Client.StreamContent(ctx, req, emit)
}

// start begins a generation in the background and returns once the model has been asked.
// The channel delivers the stream when it has ended.
func start(t *testing.T, ctx context.Context, model held, campaignURL string) <-chan []event {
	t.Helper()
	body := asking(t, campaignURL, "")
	done := make(chan []event, 1)
	go func() {
		events, err := stream(ctx, campaignURL, body)
		if err != nil && ctx.Err() == nil {
			t.Error(err)
		}
		done <- events
	}()
	select {
	case <-model.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the model was never asked")
	}
	return done
}

// One generation runs per campaign. While it does, a second one, deriving the audience and
// saving copy answer 409 generating, and a check still works. A lease that a killed stream
// left behind runs out on the database clock.
func TestOneGenerationAtATime(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	model := hold(demo)
	api := httptest.NewServer(httpapi.New(pool, model))
	defer api.Close()
	_, url := ready(t, api.URL, "first")
	copy := `"sms": "s", "email_subject": "s", "email_body": "b"}`

	done := start(t, ctx, model, url)
	if c := get(t, url); !c.Generating || c.Status != "audience_ready" {
		t.Fatalf("while the model writes: %+v", c)
	}
	for _, blocked := range []struct{ method, path, body string }{
		{"POST", "/content", `{"content_version": 1}`},
		{"POST", "/audience", ``},
		{"PUT", "/content", `{"content_version": 1, ` + copy},
	} {
		if code := conflictCode(t, blocked.method, url+blocked.path, blocked.body); code != "generating" {
			t.Errorf("%s %s while a generation runs: %s, want generating", blocked.method, blocked.path, code)
		}
	}
	request(t, "POST", url+"/content/check", `{`+copy, http.StatusOK, nil)

	close(model.release)
	events := <-done
	if c := get(t, url); len(events) == 0 || events[len(events)-1].Type != "validated" || c.Generating || c.ContentVersion != 2 {
		t.Fatalf("after the generation: %q, %+v", shape(events), c)
	}
	// The edit that was refused while the model wrote started from version 1, and the
	// generation saved version 2. Sent again, the edit is stale: it cannot replace copy its
	// editor has not shown, and the generation did not replace an edit, since none was saved.
	if code := conflictCode(t, "PUT", url+"/content", `{"content_version": 1, `+copy); code != "stale_version" {
		t.Errorf("the refused edit sent again after the generation: %s, want stale_version", code)
	}
	if c := get(t, url); c.ContentVersion != 2 || c.Content.SMS == "s" {
		t.Errorf("the stale edit changed the generation's copy: %+v", c)
	}

	// A stream that was killed never gave its lease back. Until it runs out nothing starts.
	if _, err := pool.Exec(ctx, `UPDATE campaigns SET generating_until = now() + interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	if code := conflictCode(t, "POST", url+"/content", `{"content_version": 2}`); code != "generating" || !get(t, url).Generating {
		t.Errorf("under a lease that is still live: %s", code)
	}
	if _, err := pool.Exec(ctx, `UPDATE campaigns SET generating_until = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if get(t, url).Generating {
		t.Errorf("a lease that ran out still counts")
	}
	if events := generate(t, url, ``); events[len(events)-1].Type != "validated" {
		t.Errorf("after the lease ran out: %q", shape(events))
	}
}

// When the client leaves, the generation stops, the lease goes back and nothing is saved.
func TestALeavingClientEndsTheGeneration(t *testing.T) {
	model := hold(demo)
	api := httptest.NewServer(httpapi.New(db.Open(t), model))
	defer api.Close()
	_, url := ready(t, api.URL, "first")

	ctx, leave := context.WithCancel(context.Background())
	done := start(t, ctx, model, url)
	leave()
	<-done
	for wait := 0; get(t, url).Generating; wait++ {
		if wait == 250 {
			t.Fatal("the lease was not given back within five seconds")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if c := get(t, url); c.Status != "audience_ready" || c.Content != nil || c.ContentVersion != 1 {
		t.Errorf("an abandoned generation changed the campaign: %+v", c)
	}
}

// Approval is not blocked by a generation. The generation then finds the campaign changed,
// saves nothing and says so with the campaign as it is.
func TestApprovalWinsOverARunningGeneration(t *testing.T) {
	model := hold(demo)
	api := httptest.NewServer(httpapi.New(db.Open(t), model))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	saveCopy(t, api.URL, &c)

	done := start(t, context.Background(), model, url)
	approve(t, api.URL, &c)
	close(model.release)
	events := <-done
	if len(events) == 0 {
		t.Fatal("the stream had no event")
	}
	failed := events[len(events)-1]
	if failed.Type != "failed" || failed.Code != "conflict" || failed.Campaign == nil || failed.Campaign.Status != "sending" || failed.Draft != nil {
		t.Fatalf("the stream ended with %+v", failed)
	}
	if got := get(t, url); got.Content.SMS != "s" || got.ContentVersion != 2 || got.Generating {
		t.Errorf("the approved content changed: %+v", got)
	}
}

// A saved edit is validated by the server with the longest first name of the audience. An
// invalid one is refused with every problem and saves nothing.
func TestSavingEditedCopy(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	put := func(version int, sms, subject, body string) string {
		text, _ := json.Marshal(map[string]any{"content_version": version, "sms": sms, "email_subject": subject, "email_body": body})
		return string(text)
	}
	fits := "{{first_name}}" + strings.Repeat("a", 144) // 16 + 144 = 160 with the longest name

	// Allowed in audience_ready, which is what lets a failed generation's draft be fixed by hand.
	request(t, "PUT", url+"/content", put(1, fits, "Konu", "Merhaba"), http.StatusOK, &c)
	if c.Status != "content_ready" || c.ContentVersion != 2 || c.Content.SMS != fits || c.Lengths.SMS != (content.Length{Length: 160, Limit: 160}) || c.Lengths.EmailSubject != (content.Length{Length: 4, Limit: 80}) {
		t.Fatalf("after a save: %+v with lengths %+v", c, c.Lengths)
	}

	problems := func(body string) []string {
		t.Helper()
		var env envelope
		request(t, "PUT", url+"/content", body, http.StatusUnprocessableEntity, &env)
		if env.Error.Code != "validation_failed" {
			t.Fatalf("want validation_failed, got %+v", env.Error)
		}
		var found []string
		for _, p := range env.Error.Problems {
			line := *p.Field + ":" + p.Code
			if p.Limit != nil {
				line += fmt.Sprintf(" %d/%d", *p.Actual, *p.Limit)
			}
			found = append(found, line)
		}
		return found
	}
	if got := problems(put(2, fits+"a", "Konu", "Merhaba")); !slices.Equal(got, []string{"sms:too_long 161/160"}) {
		t.Errorf("161 characters: %q", got)
	}
	if got, want := problems(put(2, fits+"a", "{{last_name}} {indirim", " ")), []string{"sms:too_long 161/160", "email_subject:unknown_variable", "email_subject:malformed_variable", "email_body:required"}; !slices.Equal(got, want) {
		t.Errorf("every problem together: %q, want %q", got, want)
	}
	if got := problems(`{"sms": "s", "email_subject": "s", "email_body": "b"}`); !slices.Equal(got, []string{"content_version:required"}) {
		t.Errorf("no version: %q", got)
	}
	request(t, "PUT", url+"/content", `{"content_version": 2, "sms": "a\u0000b", "email_subject": "s", "email_body": "b"}`, http.StatusBadRequest, nil)
	if got := get(t, url); got.ContentVersion != 2 || got.Content.SMS != fits {
		t.Fatalf("a refused save changed the campaign: %+v", got)
	}

	// The version the editor started from has to be the current one.
	if code := conflictCode(t, "PUT", url+"/content", put(0, "s", "s", "b")); code != "stale_version" {
		t.Errorf("an old version: %s, want stale_version", code)
	}
	request(t, "PUT", url+"/content", put(2, "s", "s", "b"), http.StatusOK, &c)
	if c.ContentVersion != 3 {
		t.Errorf("the version is %d after a second save, want 3", c.ContentVersion)
	}

	// Not in a draft, and not once the campaign is sending.
	var draft campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "second"}`, http.StatusCreated, &draft)
	draftURL := fmt.Sprintf("%s/campaigns/%d", api.URL, draft.ID)
	approve(t, api.URL, &c)
	for _, u := range []string{draftURL, url} {
		for _, call := range []struct{ method, path, body string }{
			{"PUT", "/content", put(3, "s", "s", "b")}, {"POST", "/content/check", put(3, "s", "s", "b")}, {"POST", "/content", `{"content_version": 3}`},
		} {
			if code := conflictCode(t, call.method, u+call.path, call.body); code != "wrong_status" {
				t.Errorf("%s %s%s: %s, want wrong_status", call.method, u, call.path, code)
			}
		}
	}
}

// The check is the save's validation with nothing saved: the editor's counters are its numbers.
func TestCheckingCopySavesNothing(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()
	_, url := ready(t, api.URL, "first")
	var out struct {
		Problems []struct {
			Field, Code   string
			Limit, Actual *int
		}
		Lengths content.Lengths
	}
	body := fmt.Sprintf(`{"sms": %q, "email_subject": "Merhaba {{first_name}}", "email_body": "b"}`, "{{first_name}}"+strings.Repeat("a", 145))
	request(t, "POST", url+"/content/check", body, http.StatusOK, &out)
	want := content.Lengths{SMS: content.Length{Length: 161, Limit: 160}, EmailSubject: content.Length{Length: 24, Limit: 80}}
	if out.Lengths != want || len(out.Problems) != 1 || out.Problems[0].Field != "sms" || out.Problems[0].Code != "too_long" || *out.Problems[0].Actual != 161 {
		t.Errorf("the check answered %+v", out)
	}
	var raw map[string]json.RawMessage
	request(t, "POST", url+"/content/check", `{"sms": "s", "email_subject": "s", "email_body": "b"}`, http.StatusOK, &raw)
	if string(raw["problems"]) != "[]" {
		t.Errorf("valid copy has problems %s, want []", raw["problems"])
	}
	if c := get(t, url); c.Status != "audience_ready" || c.Content != nil || c.ContentVersion != 1 {
		t.Errorf("a check changed the campaign: %+v", c)
	}
}

// With nobody reachable there is nobody to write for: all three answer 409 audience_empty,
// and the model is not asked. It holds when nobody matches and when nobody who matches consented.
func TestNobodyReachableRefusesContent(t *testing.T) {
	pool := db.Open(t)
	nobody := `{"conditions":[{"field":"city","op":"eq","value":"Elazığ","within_days":null}],"unmapped":[]}`
	model := &llm.Scripted{Replies: []llm.Reply{{Text: nobody}, {Text: exampleRule}}}
	api := httptest.NewServer(httpapi.New(pool, model))
	defer api.Close()

	_, noMatch := ready(t, api.URL, "first")
	c, noConsent := ready(t, api.URL, "second")
	if _, err := pool.Exec(context.Background(), `UPDATE users SET sms_consent = false, email_consent = false`); err != nil {
		t.Fatal(err)
	}
	if c.Audience.Matched != 3 || get(t, noConsent).Audience.Matched != 3 {
		t.Fatalf("the second campaign matches %d", c.Audience.Matched)
	}
	copy := `"sms": "s", "email_subject": "s", "email_body": "b"}`
	for _, url := range []string{noMatch, noConsent} {
		for _, call := range []struct{ method, path, body string }{
			{"POST", "/content", `{"content_version": 1}`}, {"PUT", "/content", `{"content_version": 1, ` + copy}, {"POST", "/content/check", `{` + copy},
		} {
			if code := conflictCode(t, call.method, url+call.path, call.body); code != "audience_empty" {
				t.Errorf("%s %s%s: %s, want audience_empty", call.method, url, call.path, code)
			}
		}
	}
	if len(model.ContentRequests) != 0 {
		t.Errorf("the model was asked for copy %d times", len(model.ContentRequests))
	}
}

// The preview is the saved email in the layout for the first person of the sample, with the
// text as text. Without content there is nothing to preview.
func TestEmailPreview(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	preview := func(want int) (string, http.Header) {
		t.Helper()
		resp, err := http.Get(url + "/email-preview")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("GET email-preview: %d, want %d", resp.StatusCode, want)
		}
		var body strings.Builder
		fmt.Fprint(&body, resp.Header.Get("Content-Type"), "\n")
		buf := make([]byte, 1<<16)
		for {
			n, err := resp.Body.Read(buf)
			body.Write(buf[:n])
			if err != nil {
				break
			}
		}
		return body.String(), resp.Header
	}

	preview(http.StatusNotFound)
	request(t, "GET", api.URL+"/campaigns/999/email-preview", ``, http.StatusNotFound, nil)

	text, _ := json.Marshal(map[string]any{
		"content_version": c.ContentVersion, "sms": "s",
		"email_subject": "{{first_name}} için <b>%30</b>", "email_body": "Merhaba {{first_name}},\n\n<script>alert(1)</script>",
	})
	request(t, "PUT", url+"/content", string(text), http.StatusOK, nil)
	html, header := preview(http.StatusOK)
	for _, want := range []string{"text/html; charset=utf-8\n", "<title>Ayşe için &lt;b&gt;%30&lt;/b&gt;</title>", ">Merhaba Ayşe,</p>", "&lt;script&gt;alert(1)&lt;/script&gt;"} {
		if !strings.Contains(html, want) {
			t.Errorf("the preview does not hold %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, "<script") || strings.Contains(html, "{{first_name}}") || header.Get("Content-Security-Policy") == "" {
		t.Errorf("the preview runs a script, kept the variable, or has no policy:\n%s", html)
	}
	// Byte for byte the worker's email to that person: the two functions the sender calls.
	sent, _ := content.Email(content.Render("{{first_name}} için <b>%30</b>", "Ayşe"), content.Render("Merhaba {{first_name}},\n\n<script>alert(1)</script>", "Ayşe"))
	if html != "text/html; charset=utf-8\n"+sent {
		t.Errorf("the preview is not the email the worker sends:\n%s\nwant:\n%s", html, sent)
	}

	// With nobody in the sample the variable is shown as written.
	if _, err := pool.Exec(context.Background(), `UPDATE users SET city = 'Bursa'`); err != nil {
		t.Fatal(err)
	}
	if html, _ := preview(http.StatusOK); !strings.Contains(html, ">Merhaba {{first_name}},</p>") {
		t.Errorf("with an empty sample:\n%s", html)
	}
}
