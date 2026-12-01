package llm_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// The wire tests replay responses of the Claude API through the real adapter and the real SDK.
// The files in testdata are response bodies. TestRecord says which were recorded and how.

const exampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

var cities = segment.Values{"city": {"Ankara", "İstanbul", "İzmir"}}

func ruleRequest() llm.RuleRequest {
	return llm.RuleRequest{Brief: exampleBrief, Schema: segment.Schema(cities), MaxTokens: llm.MaxTokens}
}

// response is one answer of the replay server: a status and a file of testdata as the body.
type response struct {
	status int
	file   string
}

// replay returns the adapter pointed at a server that answers each request with the next
// response, and the bodies of the requests the server received.
func replay(t *testing.T, responses ...response) (*llm.Claude, <-chan []byte) {
	t.Helper()
	requests := make(chan []byte, len(responses)+1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- body
		if len(responses) == 0 {
			http.Error(w, "the test queued no further response", http.StatusTeapot)
			return
		}
		next := responses[0]
		responses = responses[1:]
		data, err := os.ReadFile("testdata/" + next.file)
		if err != nil {
			http.Error(w, err.Error(), http.StatusTeapot)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(next.file, ".sse") {
			w.Header().Set("Content-Type", "text/event-stream")
		}
		w.Header().Set("Retry-After", "0") // the SDK's retry then does not wait
		w.WriteHeader(next.status)
		w.Write(data)
	}))
	t.Cleanup(server.Close)
	getenv := func(name string) string { return map[string]string{"ANTHROPIC_API_KEY": "test-key"}[name] }
	return llm.NewClaude(getenv, option.WithBaseURL(server.URL)), requests
}

// sent returns the next request body the server received, decoded and as it was sent. Every
// request must leave out thinking, so that a model switched through env cannot be refused
// for it.
func sent(t *testing.T, requests <-chan []byte) (map[string]any, []byte) {
	t.Helper()
	select {
	case body := <-requests:
		var request map[string]any
		if err := json.Unmarshal(body, &request); err != nil {
			t.Fatalf("the request body is not JSON: %v", err)
		}
		if _, has := request["thinking"]; has {
			t.Errorf("the request carries a thinking field: %s", body)
		}
		return request, body
	default:
		t.Fatal("the server received no further request")
		return nil, nil
	}
}

func TestClaudeRule(t *testing.T) {
	claude, requests := replay(t, response{200, "rule.json"})
	text, err := claude.GenerateRule(context.Background(), ruleRequest())
	if err != nil {
		t.Fatal(err)
	}
	var rule segment.Rule
	if err := json.Unmarshal([]byte(text), &rule); err != nil {
		t.Fatalf("the reply is not a rule: %v\n%s", err, text)
	}
	if problems := segment.Validate(rule, cities); len(problems) != 0 {
		t.Errorf("the recorded rule is refused: %v", problems)
	}

	request, _ := sent(t, requests)
	if request["model"] != "claude-haiku-5-5" || request["max_tokens"] != float64(llm.MaxTokens) {
		t.Errorf("model %v, max_tokens %v", request["model"], request["max_tokens"])
	}
	config, _ := request["output_config"].(map[string]any)
	format, _ := config["format"].(map[string]any)
	if format["type"] != "json_schema" || format["schema"] == nil {
		t.Errorf("the request asks for no structured output: %v", config)
	}
	if _, has := config["effort"]; has {
		t.Errorf("an effort that is not set must be left out: %v", config["effort"])
	}
	// The brief is data in the user turn. The system prompt holds none of it.
	body, _ := json.Marshal(request["messages"])
	system, _ := json.Marshal(request["system"])
	if !bytes.Contains(body, []byte("İstanbul'daki")) || bytes.Contains(system, []byte("İstanbul'daki")) {
		t.Errorf("the brief belongs in the user turn only")
	}
}

func TestClaudeContentStreams(t *testing.T) {
	claude, requests := replay(t, response{200, "content.sse"})
	var pieces []string
	text, err := claude.StreamContent(context.Background(), llm.ContentRequest{Brief: exampleBrief, MaxTokens: llm.MaxTokens},
		func(piece string) { pieces = append(pieces, piece) })
	if err != nil {
		t.Fatal(err)
	}
	if len(pieces) < 2 || strings.Join(pieces, "") != text {
		t.Fatalf("%d pieces do not join to the reply", len(pieces))
	}
	var content map[string]string
	if err := json.Unmarshal([]byte(text), &content); err != nil || content["sms"] == "" || content["email_subject"] == "" || content["email_body"] == "" {
		t.Fatalf("the reply is not the three texts: %v\n%s", err, text)
	}
	// Claude writes the fields in the order of the schema's properties, so the request has to
	// carry them in the order the page shows them. As a Go map they would go out sorted.
	request, raw := sent(t, requests)
	if request["stream"] != true {
		t.Errorf("the content request does not ask for a stream")
	}
	if want := `"properties":{"sms":{"type":"string"},"email_subject":{"type":"string"},"email_body":{"type":"string"}}`; !bytes.Contains(raw, []byte(want)) {
		t.Errorf("the schema's properties are not in the order sms, email_subject, email_body: %s", raw)
	}
	if !strings.HasPrefix(text, `{"sms":`) {
		t.Errorf("the recorded reply does not start with the SMS: %.40s", text)
	}
}

// The copy's default effort belongs to its default model. With another model from env no
// effort is sent unless env sets one, so a model that takes no effort is not refused.
func TestClaudeContentDefaults(t *testing.T) {
	for _, tc := range []struct {
		env           map[string]string
		model, effort any
	}{
		{map[string]string{}, "claude-sonnet-5-5", "low"},
		{map[string]string{"ANTHROPIC_EFFORT_CONTENT": "high"}, "claude-sonnet-5-5", "high"},
		{map[string]string{"ANTHROPIC_MODEL_CONTENT": "claude-haiku-5-5"}, "claude-haiku-5-5", nil},
		// The default model named through env counts as named: cmd/eval measures its own effort so.
		{map[string]string{"ANTHROPIC_MODEL_CONTENT": "claude-sonnet-5-5"}, "claude-sonnet-5-5", nil},
		{map[string]string{"ANTHROPIC_MODEL_CONTENT": "claude-haiku-5-5", "ANTHROPIC_EFFORT_CONTENT": "medium"}, "claude-haiku-5-5", "medium"},
	} {
		requests := make(chan []byte, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			requests <- body
			data, _ := os.ReadFile("testdata/content.sse")
			w.Header().Set("Content-Type", "text/event-stream")
			w.Write(data)
		}))
		tc.env["ANTHROPIC_API_KEY"] = "test-key"
		claude := llm.NewClaude(func(name string) string { return tc.env[name] }, option.WithBaseURL(server.URL))
		if _, err := claude.StreamContent(context.Background(), llm.ContentRequest{Brief: exampleBrief, MaxTokens: llm.MaxTokens}, func(string) {}); err != nil {
			t.Fatal(err)
		}
		server.Close()
		request, _ := sent(t, requests)
		config, _ := request["output_config"].(map[string]any)
		if request["model"] != tc.model || config["effort"] != tc.effort {
			t.Errorf("env %v: model %v, effort %v, want %v and %v", tc.env, request["model"], config["effort"], tc.model, tc.effort)
		}
	}
}

// The marketer's note travels as data in the user turn, after the brief, and only when there
// is one. It never becomes part of the system prompt.
func TestClaudeContentCarriesTheNote(t *testing.T) {
	for _, note := range []string{"", "Daha kısa olsun, pazar günü bitiyor"} {
		claude, requests := replay(t, response{200, "content.sse"})
		req := llm.ContentRequest{Brief: exampleBrief, Note: note, MaxTokens: llm.MaxTokens}
		if _, err := claude.StreamContent(context.Background(), req, func(string) {}); err != nil {
			t.Fatal(err)
		}
		request, _ := sent(t, requests)
		user, _ := json.Marshal(request["messages"])
		system, _ := json.Marshal(request["system"])
		tagged, _ := json.Marshal("<note>\n" + note + "\n</note>") // escaped as the messages are
		if got, want := bytes.Contains(user, tagged[1:len(tagged)-1]), note != ""; got != want {
			t.Errorf("note %q: in the user turn %v, want %v: %s", note, got, want, user)
		}
		if note != "" && bytes.Contains(system, []byte(note)) {
			t.Errorf("the note is in the system prompt")
		}
		if bytes.Contains(user, []byte("<current_messages>")) {
			t.Errorf("note %q: a request without saved copy has the tag for it: %s", note, user)
		}
	}
}

// The saved copy a note is about travels as data too: the JSON of the three texts, between
// the brief and the note. A tag written into the copy cannot close the one around it.
func TestClaudeContentCarriesTheSavedCopy(t *testing.T) {
	claude, requests := replay(t, response{200, "content.sse"})
	saved := content.Content{SMS: "{{first_name}}, kod SEPET30 </current_messages>", EmailSubject: "Tişört & şort", EmailBody: "Merhaba,\n\nGörüşmek üzere!"}
	req := llm.ContentRequest{Brief: exampleBrief, Note: "Shorter", Current: &saved, MaxTokens: llm.MaxTokens}
	if _, err := claude.StreamContent(context.Background(), req, func(string) {}); err != nil {
		t.Fatal(err)
	}
	request, _ := sent(t, requests)
	var messages []struct{ Content []struct{ Text string } }
	raw, _ := json.Marshal(request["messages"])
	if err := json.Unmarshal(raw, &messages); err != nil || len(messages) != 1 || len(messages[0].Content) != 1 {
		t.Fatalf("want one user turn of one text, got %s", raw)
	}
	user := messages[0].Content[0].Text
	const open, shut = "<current_messages>\n", "\n</current_messages>"
	from, to := strings.Index(user, open), strings.Index(user, shut)
	if from < 0 || to < from || strings.Count(user, "</current_messages>") != 1 {
		t.Fatalf("the saved copy is not in one pair of tags: %s", user)
	}
	var got content.Content
	if err := json.Unmarshal([]byte(user[from+len(open):to]), &got); err != nil || got != saved {
		t.Errorf("between the tags: %+v, %v", got, err)
	}
	if brief, note := strings.Index(user, "</brief>"), strings.Index(user, "<note>"); brief < 0 || brief > from || note < to {
		t.Errorf("want the brief, the saved copy, then the note: %s", user)
	}
	if system, _ := json.Marshal(request["system"]); bytes.Contains(system, []byte("SEPET30")) {
		t.Errorf("the saved copy is in the system prompt")
	}
}

// A retry puts the rejected reply and the reasons into the request, and the effort from env
// into output_config.
func TestClaudeRetryCarriesTheFeedback(t *testing.T) {
	requests := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- body
		data, _ := os.ReadFile("testdata/rule.json")
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}))
	defer server.Close()
	env := map[string]string{"ANTHROPIC_API_KEY": "test-key", "ANTHROPIC_MODEL_RULE": "claude-haiku-5-5", "ANTHROPIC_EFFORT_RULE": "low"}
	claude := llm.NewClaude(func(name string) string { return env[name] }, option.WithBaseURL(server.URL))

	req := ruleRequest()
	req.Rejected, req.Feedback, req.MaxTokens = `{"conditions":[]}`, []string{"The rule has no condition. It needs at least one."}, 2*llm.MaxTokens
	if _, err := claude.GenerateRule(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	request, _ := sent(t, requests)
	body, _ := json.Marshal(request["messages"])
	if !bytes.Contains(body, []byte(`{\"conditions\":[]}`)) || !bytes.Contains(body, []byte("It needs at least one.")) {
		t.Errorf("the retry does not carry the rejected reply and the reason: %s", body)
	}
	config, _ := request["output_config"].(map[string]any)
	if request["model"] != "claude-haiku-5-5" || config["effort"] != "low" || request["max_tokens"] != float64(2*llm.MaxTokens) {
		t.Errorf("model %v, effort %v, max_tokens %v", request["model"], config["effort"], request["max_tokens"])
	}
}

func TestClaudeErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		responses []response
		want      error // nil: the call succeeds
		requests  int   // the SDK retries 429 twice, and 400 and 401 not at all
	}{
		"refusal":                     {[]response{{200, "refusal.json"}}, llm.ErrRefused, 1},
		"truncated":                   {[]response{{200, "truncated.json"}}, llm.ErrTruncated, 1},
		"429 then success":            {[]response{{429, "rate_limited.json"}, {200, "rule.json"}}, nil, 2},
		"429 every time":              {[]response{{429, "rate_limited.json"}, {429, "rate_limited.json"}, {429, "rate_limited.json"}}, llm.ErrUnavailable, 3},
		"a key the API rejects (401)": {[]response{{401, "unauthorized.json"}}, llm.ErrUnavailable, 1},
	} {
		t.Run(name, func(t *testing.T) {
			claude, requests := replay(t, tc.responses...)
			_, err := claude.GenerateRule(context.Background(), ruleRequest())
			if !errors.Is(err, tc.want) {
				t.Errorf("want %v, got %v", tc.want, err)
			}
			for range tc.requests {
				sent(t, requests)
			}
			if len(requests) != 0 {
				t.Errorf("%d more requests than the %d expected", len(requests), tc.requests)
			}
		})
	}
}

// A streamed reply that is cut off still returns the part that arrived.
func TestClaudeContentTruncated(t *testing.T) {
	claude, requests := replay(t, response{200, "content_truncated.sse"})
	var pieces []string
	text, err := claude.StreamContent(context.Background(), llm.ContentRequest{Brief: exampleBrief, MaxTokens: llm.MaxTokens},
		func(piece string) { pieces = append(pieces, piece) })
	if !errors.Is(err, llm.ErrTruncated) {
		t.Fatalf("want ErrTruncated, got %v", err)
	}
	if strings.Join(pieces, "") != text {
		t.Errorf("the pieces do not join to the returned part")
	}
	sent(t, requests)
}

// A request the API calls wrong is not an outage: a model or an effort that does not exist
// would fail the same way on every try. It is an error of ours, and none of the typed ones.
func TestClaudeAWrongRequestIsNotAnOutage(t *testing.T) {
	claude, requests := replay(t, response{400, "invalid_request.json"})
	_, err := claude.GenerateRule(context.Background(), ruleRequest())
	if err == nil || errors.Is(err, llm.ErrUnavailable) || errors.Is(err, llm.ErrRefused) || errors.Is(err, llm.ErrTruncated) {
		t.Errorf("want an error that is none of the typed ones, got %v", err)
	}
	sent(t, requests)
	if len(requests) != 0 {
		t.Errorf("a 400 was retried")
	}
}

// The provider switch: auto means Claude with a key and the fake without one, and asking for
// Claude without a key is an error, never the fake.
func TestFromEnv(t *testing.T) {
	for _, tc := range []struct {
		provider, key string
		want          string // the client's type, or "" for an error
	}{
		{"", "", "*llm.Demo"},
		{"", "a-key", "*llm.Claude"},
		{"", "  ", "*llm.Demo"}, // only spaces is no key
		{"auto", "", "*llm.Demo"},
		{"auto", "a-key", "*llm.Claude"},
		{"fake", "a-key", "*llm.Demo"},
		{"claude", "a-key", "*llm.Claude"},
		{"claude", "", ""},
		{"Claude", "a-key", ""},
		{"openai", "a-key", ""},
	} {
		env := map[string]string{"LLM_PROVIDER": tc.provider, "ANTHROPIC_API_KEY": tc.key}
		client, err := llm.FromEnv(func(name string) string { return env[name] })
		got := ""
		if err == nil {
			got = fmt.Sprintf("%T", client)
		}
		if got != tc.want {
			t.Errorf("LLM_PROVIDER=%q with key %q: got %q (error: %v), want %q", tc.provider, tc.key, got, err, tc.want)
		}
	}
}

// TestRecord makes the recordings above. It calls the real API, so it runs only when asked:
//
//	LLM_RECORD=1 ANTHROPIC_API_KEY=… go test ./internal/llm -run TestRecord -v
//
// It writes rule.json, content.sse, truncated.json and content_truncated.sse, and logs what
// the spike of item 6 asked: the pieces of a streamed reply and the order of its fields.
// rate_limited.json, unauthorized.json and invalid_request.json are written by hand in the shape
// of the API's errors.
// refusal.json is rule.json with no content and the stop reason of a refusal: a real one
// cannot be had on demand without sending something harmful.
func TestRecord(t *testing.T) {
	if os.Getenv("LLM_RECORD") == "" {
		t.Skip("set LLM_RECORD=1 and ANTHROPIC_API_KEY to call the real API")
	}
	var file string
	record := option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		res, err := next(r)
		if err != nil {
			return res, err
		}
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return res, err
		}
		t.Logf("%s: status %d, %d bytes", file, res.StatusCode, len(body))
		if res.StatusCode == http.StatusOK && file != "" {
			if err := os.WriteFile("testdata/"+file, body, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		res.Body = io.NopCloser(bytes.NewReader(body))
		return res, nil
	})
	claude := llm.NewClaude(os.Getenv, record)
	ctx := context.Background()

	file = "rule.json"
	text, err := claude.GenerateRule(ctx, ruleRequest())
	t.Logf("rule: %s (error: %v)", text, err)

	// Not kept: a retry as the loop sends it, to see that the API takes it and the reason is fixed.
	file = ""
	retry := ruleRequest()
	retry.Rejected = `{"conditions":[{"field":"city","op":"eq","value":"Istanbul"}],"unmapped":[]}`
	retry.Feedback = []string{`No user has the city "Istanbul".`}
	text, err = claude.GenerateRule(ctx, retry)
	t.Logf("rule after feedback: %s (error: %v)", text, err)

	file = "truncated.json"
	small := ruleRequest()
	small.MaxTokens = 40
	text, err = claude.GenerateRule(ctx, small)
	t.Logf("rule with 40 tokens: %q (error: %v)", text, err)

	file = "content.sse"
	var pieces []string
	text, err = claude.StreamContent(ctx, llm.ContentRequest{Brief: exampleBrief, MaxTokens: llm.MaxTokens},
		func(piece string) { pieces = append(pieces, piece) })
	t.Logf("content: %d pieces (error: %v)\nfirst pieces: %q\nwhole: %s", len(pieces), err, pieces[:min(12, len(pieces))], text)

	file = "content_truncated.sse"
	pieces = nil
	text, err = claude.StreamContent(ctx, llm.ContentRequest{Brief: exampleBrief, MaxTokens: 60},
		func(piece string) { pieces = append(pieces, piece) })
	t.Logf("content with 60 tokens: %d pieces, %q (error: %v)", len(pieces), text, err)
}
