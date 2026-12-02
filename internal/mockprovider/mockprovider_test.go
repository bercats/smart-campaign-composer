package mockprovider

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	bodies = map[string]string{
		"sms":   `{"to":%q,"text":"Merhaba Ayşe"}`,
		"email": `{"to":%q,"subject":"Merhaba","html":"<p>Merhaba Ayşe</p>"}`,
	}
	recipients = map[string]string{"sms": "+900000001234", "email": "user1234@example.com"}
)

// unlimited keeps the provider's own limit out of tests that send more than 100 in a second.
const unlimited = 1 << 30

func serve(t *testing.T, cfg Config) (*Provider, *httptest.Server) {
	t.Helper()
	p := New(cfg)
	srv := httptest.NewServer(p)
	t.Cleanup(srv.Close)
	return p, srv
}

type reply struct {
	status     int
	retryAfter string
	body       map[string]string
}

// post sends one request with the body as given. An empty key sends no Idempotency-Key.
// Every request gets a connection of its own: on a reused one Go's client quietly sends a
// request that carries Idempotency-Key again when the server drops the connection, and the
// provider would count two requests where the test made one.
func post(srv *httptest.Server, channel, key, body string) (reply, error) {
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/"+channel, strings.NewReader(body))
	if err != nil {
		return reply{}, err
	}
	req.Close = true
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return reply{}, err
	}
	defer resp.Body.Close()
	r := reply{status: resp.StatusCode, retryAfter: resp.Header.Get("Retry-After")}
	json.NewDecoder(resp.Body).Decode(&r.body)
	return r, nil
}

// send posts a well-formed message and fails the test when no answer comes back.
func send(t *testing.T, srv *httptest.Server, channel, key, to string) reply {
	t.Helper()
	r, err := post(srv, channel, key, fmt.Sprintf(bodies[channel], to))
	if err != nil {
		t.Fatalf("POST /%s with key %s: %v", channel, key, err)
	}
	return r
}

func TestAKeyIsDeliveredOnceHoweverOftenItRepeats(t *testing.T) {
	p, srv := serve(t, Config{})

	for _, channel := range []string{"sms", "email"} {
		first := send(t, srv, channel, "key-"+channel, recipients[channel])
		if first.status != http.StatusOK || first.body["status"] != "accepted" || first.body["id"] == "" {
			t.Fatalf("%s: first send answered %+v, want 200 accepted with an id", channel, first)
		}
		for range 2 {
			if again := send(t, srv, channel, "key-"+channel, recipients[channel]); !reflect.DeepEqual(again, first) {
				t.Errorf("%s: a repeat answered %+v, want the first answer %+v", channel, again, first)
			}
		}
	}

	for channel, s := range p.Stats() {
		want := Stats{Delivered: 1, DuplicatesSuppressed: 2, PeakPerSecond: s.PeakPerSecond, MaxPerRecipient: 1, Outcomes: map[string]int{"ok": 3}}
		if !reflect.DeepEqual(s, want) {
			t.Errorf("%s stats: got %+v, want %+v", channel, s, want)
		}
	}

	ledger := p.Deliveries()
	if len(ledger) != 2 {
		t.Fatalf("ledger: %d deliveries, want 2: %+v", len(ledger), ledger)
	}
	for i, channel := range []string{"sms", "email"} {
		d := ledger[i]
		if d.ID != i+1 || d.Key != "key-"+channel || d.Channel != channel || d.To != recipients[channel] || d.At.IsZero() {
			t.Errorf("ledger[%d]: got %+v, want id %d, key key-%s, channel %s, to %s and a time", i, d, i+1, channel, channel, recipients[channel])
		}
	}

	// The ledger is also kept by recipient: a second key to the same number is a second
	// delivery to that person, which no key can show.
	if r := send(t, srv, "sms", "another-key", recipients["sms"]); r.status != http.StatusOK {
		t.Fatalf("a new key answered %+v, want 200", r)
	}
	if s := p.Stats()["sms"]; s.Delivered != 2 || s.MaxPerRecipient != 2 {
		t.Errorf("after a second key to the same recipient: delivered %d, max per recipient %d, want 2 and 2", s.Delivered, s.MaxPerRecipient)
	}
}

func TestOneKeySentManyTimesAtOnceIsDeliveredOnce(t *testing.T) {
	p, srv := serve(t, Config{})

	var wg sync.WaitGroup
	ids := make([]string, 50)
	for i := range ids {
		wg.Go(func() {
			if r, err := post(srv, "sms", "same-key", fmt.Sprintf(bodies["sms"], recipients["sms"])); err == nil {
				ids[i] = r.body["id"]
			}
		})
	}
	wg.Wait()

	for i, id := range ids {
		if id != "1" {
			t.Errorf("request %d was answered with delivery id %q, want 1", i, id)
		}
	}
	if s := p.Stats()["sms"]; s.Delivered != 1 || s.DuplicatesSuppressed != 49 {
		t.Errorf("delivered %d and suppressed %d, want 1 and 49", s.Delivered, s.DuplicatesSuppressed)
	}
}

func TestARequestThatCannotBeDeliveredIsRefused(t *testing.T) {
	p, srv := serve(t, Config{})

	for _, tc := range []struct {
		name, channel, key, body, want string
	}{
		{"no key", "sms", "", fmt.Sprintf(bodies["sms"], recipients["sms"]), "missing_idempotency_key"},
		{"not JSON", "sms", "k", `to=+900000001234`, "invalid_request"},
		{"no text", "sms", "k", `{"to":"+900000001234"}`, "invalid_request"},
		{"no subject", "email", "k", `{"to":"a@example.com","html":"<p>x</p>"}`, "invalid_request"},
		{"no html", "email", "k", `{"to":"a@example.com","subject":"x"}`, "invalid_request"},
		{"no recipient", "email", "k", `{"subject":"x","html":"<p>x</p>"}`, "invalid_request"},
		{"a number without a country code", "sms", "k", fmt.Sprintf(bodies["sms"], "05321234567"), "invalid_recipient"},
		{"an address sent as SMS", "sms", "k", fmt.Sprintf(bodies["sms"], "a@example.com"), "invalid_recipient"},
		{"an address without @", "email", "k", fmt.Sprintf(bodies["email"], "nobody"), "invalid_recipient"},
	} {
		r, err := post(srv, tc.channel, tc.key, tc.body)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if r.status != http.StatusBadRequest || r.body["error"] != tc.want {
			t.Errorf("%s: got %d %v, want 400 %s", tc.name, r.status, r.body, tc.want)
		}
	}
	if ledger := p.Deliveries(); len(ledger) != 0 {
		t.Errorf("refused requests left %d deliveries in the ledger: %+v", len(ledger), ledger)
	}

	// A provider that answered GET /sms with 200 would hide a worker that used the wrong method.
	for path, want := range map[string]int{"/sms": http.StatusMethodNotAllowed, "/health": http.StatusOK} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("GET %s: status %d, want %d", path, resp.StatusCode, want)
		}
	}
}

// Each mode is set to every request, and one key is sent twice. A mode that fails before
// processing must leave no delivery; one that fails after it must leave exactly one, and
// the second attempt must then be a suppressed duplicate.
func TestEachFailureMode(t *testing.T) {
	const latency = 40 * time.Millisecond
	for _, tc := range []struct {
		outcome    string
		cfg        Config
		status     int // 0: the connection is closed without an answer
		retryAfter string
		delivered  int
	}{
		{"throttled", Config{Throttle: 1}, http.StatusTooManyRequests, "1", 0},
		{"error_before", Config{ErrorBefore: 1}, http.StatusInternalServerError, "", 0},
		{"error_after", Config{ErrorAfter: 1}, http.StatusInternalServerError, "", 1},
		{"dropped", Config{Drop: 1}, 0, "", 1},
		{"slow", Config{Slow: 1, Latency: latency}, http.StatusOK, "", 1},
	} {
		t.Run(tc.outcome, func(t *testing.T) {
			p, srv := serve(t, tc.cfg)
			for attempt := 1; attempt <= 2; attempt++ {
				start := time.Now()
				r, err := post(srv, "email", "k", fmt.Sprintf(bodies["email"], recipients["email"]))
				switch {
				case tc.status == 0 && err == nil:
					t.Errorf("attempt %d: got an answer, %+v, want the connection closed", attempt, r)
				case tc.status != 0 && err != nil:
					t.Fatalf("attempt %d: %v", attempt, err)
				case r.status != tc.status || r.retryAfter != tc.retryAfter:
					t.Errorf("attempt %d: got %d with Retry-After %q, want %d with %q", attempt, r.status, r.retryAfter, tc.status, tc.retryAfter)
				}
				if tc.outcome == "slow" && time.Since(start) < latency {
					t.Errorf("attempt %d: answered after %v, want at least %v", attempt, time.Since(start), latency)
				}
			}
			want := Stats{Delivered: tc.delivered, DuplicatesSuppressed: tc.delivered, MaxPerRecipient: tc.delivered, PeakPerSecond: 2, Outcomes: map[string]int{tc.outcome: 2}}
			got := p.Stats()["email"]
			got.PeakPerSecond = 2 // the two attempts may fall in different seconds
			if !reflect.DeepEqual(got, want) {
				t.Errorf("stats: got %+v, want %+v", got, want)
			}
		})
	}
}

// run sends two attempts of each key and returns what every attempt was answered with.
func run(t *testing.T, cfg Config, keys []string) map[string][2]int {
	t.Helper()
	_, srv := serve(t, cfg)
	answers := map[string][2]int{}
	for attempt := range 2 {
		for _, key := range keys {
			a := answers[key]
			if r, err := post(srv, "sms", key, fmt.Sprintf(bodies["sms"], recipients["sms"])); err == nil {
				a[attempt] = r.status // a dropped connection stays 0
			}
			answers[key] = a
		}
	}
	return answers
}

func TestFailuresFollowTheSeedAndNotTheOrderOfArrival(t *testing.T) {
	cfg := Config{Seed: 1, Throttle: 0.2, ErrorBefore: 0.1, ErrorAfter: 0.1, Drop: 0.1, Limit: unlimited}
	keys := make([]string, 300)
	for i := range keys {
		keys[i] = fmt.Sprint(i + 1) // the worker's keys are message ids: small numbers in a row
	}
	backwards := make([]string, len(keys))
	for i, key := range keys {
		backwards[len(keys)-1-i] = key
	}

	first := run(t, cfg, keys)
	if again := run(t, cfg, backwards); !maps.Equal(first, again) {
		t.Error("the same seed answered the same attempts differently when the keys arrived in another order")
	}
	cfg.Seed = 2
	if other := run(t, cfg, keys); maps.Equal(first, other) {
		t.Error("another seed answered every attempt the same way")
	}

	// 600 attempts at these rates: about 120 are throttled, 120 answered 500, 60 dropped and 300 accepted.
	// The counts are fixed by the seed, so the bounds only have to be wide enough to stay true if roll changes.
	count, recovered := map[int]int{}, 0
	for _, a := range first {
		count[a[0]]++
		count[a[1]]++
		if a[0] != http.StatusOK && a[1] == http.StatusOK {
			recovered++
		}
	}
	// Each attempt draws anew. If the key alone decided, a message that failed once would fail for ever.
	if recovered == 0 {
		t.Error("no key was accepted on its second attempt after a failed first one")
	}
	for status, bounds := range map[int][2]int{429: {90, 150}, 500: {90, 150}, 0: {35, 85}, 200: {260, 340}} {
		if n := count[status]; n < bounds[0] || n > bounds[1] {
			t.Errorf("status %d: %d of 600 attempts, want %d to %d", status, n, bounds[0], bounds[1])
		}
	}
}

func TestInvalidRecipientsAreTheSameOnesEveryTime(t *testing.T) {
	refused := func(seed int64) map[string]bool {
		_, srv := serve(t, Config{Seed: seed, Invalid: 0.3, Limit: unlimited})
		out := map[string]bool{}
		for i := range 200 {
			to := fmt.Sprintf("+90000000%04d", i)
			r := send(t, srv, "sms", "first-"+to, to)
			if again := send(t, srv, "sms", "second-"+to, to); again.status != r.status {
				t.Errorf("%s was answered %d and then %d under another key", to, r.status, again.status)
			}
			if r.status == http.StatusBadRequest {
				out[to] = true
			}
		}
		return out
	}

	first := refused(1)
	if len(first) < 40 || len(first) > 80 {
		t.Errorf("%d of 200 recipients refused at a rate of 0.3, want 40 to 80", len(first))
	}
	if !maps.Equal(first, refused(1)) {
		t.Error("the same seed refused other recipients in a second run")
	}
	if maps.Equal(first, refused(2)) {
		t.Error("another seed refused exactly the same recipients")
	}
}

func TestTheLimitIsPerChannelAndPerSecond(t *testing.T) {
	p, srv := serve(t, Config{})
	clock := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	p.now = func() time.Time { return clock }

	for i := range 100 {
		if r := send(t, srv, "sms", fmt.Sprint("k", i), recipients["sms"]); r.status != http.StatusOK {
			t.Fatalf("request %d of the second answered %d, want 200", i+1, r.status)
		}
	}
	if r := send(t, srv, "sms", "over", recipients["sms"]); r.status != http.StatusTooManyRequests || r.retryAfter != "1" {
		t.Errorf("request 101 of the second answered %d with Retry-After %q, want 429 with 1", r.status, r.retryAfter)
	}
	if r := send(t, srv, "email", "other-channel", recipients["email"]); r.status != http.StatusOK {
		t.Errorf("email answered %d while SMS was over its limit, want 200", r.status)
	}

	clock = clock.Add(time.Second)
	if r := send(t, srv, "sms", "over", recipients["sms"]); r.status != http.StatusOK {
		t.Errorf("the refused key answered %d in the next second, want 200", r.status)
	}

	stats := p.Stats()
	if s := stats["sms"]; s.PeakPerSecond != 101 || s.Outcomes["rate_limited"] != 1 || s.Delivered != 101 || s.DuplicatesSuppressed != 0 {
		t.Errorf("sms stats: got %+v, want a peak of 101, 1 rate_limited, 101 delivered and no duplicate", s)
	}
	if s := stats["email"]; s.PeakPerSecond != 1 {
		t.Errorf("email peak: %d, want 1", s.PeakPerSecond)
	}
}

func TestStatsOverHTTPAndReset(t *testing.T) {
	p, srv := serve(t, Config{})
	send(t, srv, "sms", "k", recipients["sms"])
	send(t, srv, "sms", "k", recipients["sms"])

	resp, err := http.Get(srv.URL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got map[string]map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]any{
		"sms":   {"delivered": 1.0, "duplicates_suppressed": 1.0, "peak_per_second": got["sms"]["peak_per_second"], "max_per_recipient": 1.0, "outcomes": map[string]any{"ok": 2.0}},
		"email": {"delivered": 0.0, "duplicates_suppressed": 0.0, "peak_per_second": 0.0, "max_per_recipient": 0.0, "outcomes": map[string]any{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GET /stats: got %v, want %v", got, want)
	}

	resp, err = http.Post(srv.URL+"/reset", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if s := p.Stats()["sms"]; s.Delivered != 0 || s.DuplicatesSuppressed != 0 || s.PeakPerSecond != 0 || len(s.Outcomes) != 0 || len(p.Deliveries()) != 0 {
		t.Errorf("after reset: stats %+v and %d deliveries, want nothing", s, len(p.Deliveries()))
	}
	if r := send(t, srv, "sms", "k", recipients["sms"]); r.body["id"] != "1" || p.Stats()["sms"].DuplicatesSuppressed != 0 {
		t.Errorf("a key from before the reset got delivery id %q, want a first delivery with id 1", r.body["id"])
	}
}

func TestFromEnv(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(name string) string { return vars[name] }
	}

	mix := Config{Seed: 1, Throttle: 0.05, ErrorBefore: 0.03, ErrorAfter: 0.01, Drop: 0.01, Slow: 0.05, Latency: 2 * time.Second, Invalid: 0.01}
	if got, err := FromEnv(env(nil)); err != nil || got != mix {
		t.Errorf("empty environment: got %+v, %v, want the default mix %+v", got, err, mix)
	}
	off := map[string]string{
		"MOCK_THROTTLE_RATE": "0", "MOCK_ERROR_BEFORE_RATE": "0", "MOCK_ERROR_AFTER_RATE": "0",
		"MOCK_DROP_RATE": "0", "MOCK_SLOW_RATE": "0", "MOCK_INVALID_RATE": "0",
	}
	if got, err := FromEnv(env(off)); err != nil || got != (Config{Seed: 1, Latency: 2 * time.Second}) {
		t.Errorf("every rate set to 0: got %+v, %v, want no failures", got, err)
	}

	got, err := FromEnv(env(map[string]string{
		"MOCK_SEED": "42", "MOCK_THROTTLE_RATE": "0.05", "MOCK_ERROR_BEFORE_RATE": "0.03", "MOCK_ERROR_AFTER_RATE": "0.01",
		"MOCK_DROP_RATE": "0.01", "MOCK_SLOW_RATE": "0.05", "MOCK_LATENCY": "300ms", "MOCK_INVALID_RATE": "0.005",
	}))
	want := Config{Seed: 42, Throttle: 0.05, ErrorBefore: 0.03, ErrorAfter: 0.01, Drop: 0.01, Slow: 0.05, Latency: 300 * time.Millisecond, Invalid: 0.005}
	if err != nil || got != want {
		t.Errorf("full environment: got %+v, %v, want %+v", got, err, want)
	}

	for name, vars := range map[string]map[string]string{
		"a rate above 1":           {"MOCK_THROTTLE_RATE": "1.5"},
		"a negative rate":          {"MOCK_INVALID_RATE": "-0.1"},
		"a rate that is no number": {"MOCK_DROP_RATE": "often"},
		"a rate of NaN":            {"MOCK_SLOW_RATE": "NaN"},
		"rates that add up over 1": {"MOCK_THROTTLE_RATE": "0.6", "MOCK_ERROR_BEFORE_RATE": "0.6"},
		"a seed with a fraction":   {"MOCK_SEED": "1.5"},
		"a latency without a unit": {"MOCK_LATENCY": "300"},
	} {
		if got, err := FromEnv(env(vars)); err == nil {
			t.Errorf("%s: got %+v, want an error", name, got)
		}
	}
}
