// Package mockprovider is the fake SMS and email provider the worker sends to. It fails the
// way a real one does, and it keeps a ledger of what it delivered, so a test can ask it what
// really reached a recipient.
//
// Requests:
//
//	POST /sms     {"to": "+900000001234", "text": "…"}
//	POST /email   {"to": "a@example.com", "subject": "…", "html": "…"}
//	GET  /stats   the Stats of both channels: {"sms": {…}, "email": {…}}
//	POST /reset   forget everything, as Reset does
//	GET  /health
//
// A send needs an Idempotency-Key header. The first request with a key that gets as far as
// processing is delivered: it is recorded in the ledger and answered 200 with
// {"status":"accepted","id":"<delivery id>"}. Every later request with that key replays that
// answer, delivers nothing and is counted as a suppressed duplicate. Keys are one namespace
// across both channels.
//
// A send is answered in this order, and the first rule that applies decides:
//
//  1. Over the channel's limit of requests in this second: 429 with Retry-After.
//  2. No Idempotency-Key, or a body that is not the JSON above with every field filled: 400.
//  3. An invalid recipient: 400. Nothing in 1 to 3 is recorded.
//  4. The failure drawn for this attempt of this key, see Config.
//
// The clock second of rule 1 is a fixed window: at most Limit requests are let through
// between one tick of the provider's clock and the next, whatever they are answered.
package mockprovider

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Config sets how the provider fails. The zero value never fails on purpose and still
// enforces the limit.
//
// Throttle, ErrorBefore, ErrorAfter, Drop and Slow are shares of requests between 0 and 1,
// and their sum is at most 1. Each request that reaches processing gets exactly one of them
// or none. Which one is fixed by Seed, the key and how many requests with that key were
// processed before: the same Seed gives the n-th attempt of a key the same fate in every run,
// in whatever order requests arrive. A replayed request draws like any other, so the answer
// to a duplicate can be lost too.
type Config struct {
	Seed int64

	Throttle    float64 // 429 with Retry-After; nothing is recorded
	ErrorBefore float64 // 500; nothing is recorded
	ErrorAfter  float64 // 500 after the delivery is recorded
	Drop        float64 // the connection is closed without an answer after the delivery is recorded
	Slow        float64 // 200 after waiting Latency; the delivery is recorded before the wait

	Latency time.Duration

	// Invalid is the share of recipients that are refused with 400. Which ones is fixed by
	// Seed and the recipient, so a refused recipient is refused on every attempt. A recipient
	// that is not a phone number in international form or an address with an @ is refused
	// whatever the share.
	Invalid float64

	// Limit is the number of requests per clock second the provider lets through on each
	// channel. 0 means 100.
	Limit int
}

// FromEnv reads the Config from MOCK_SEED, MOCK_THROTTLE_RATE, MOCK_ERROR_BEFORE_RATE,
// MOCK_ERROR_AFTER_RATE, MOCK_DROP_RATE, MOCK_SLOW_RATE, MOCK_LATENCY (a Go duration) and
// MOCK_INVALID_RATE. An empty variable means its default, and the defaults are the realistic
// mix of .env.example: about one request in ten fails, one in twenty is slow by 2s, and one
// recipient in a hundred is refused. A rate of 0 switches that failure off. A value that does
// not parse, a rate outside 0 to 1 and failure rates that add up to more than 1 are errors.
func FromEnv(getenv func(string) string) (Config, error) {
	var errs []error
	rate := func(name, byDefault string) float64 {
		v, err := strconv.ParseFloat(cmp.Or(getenv(name), byDefault), 64)
		if err != nil || !(v >= 0 && v <= 1) { // written so that NaN, which parses, is refused too
			errs = append(errs, fmt.Errorf("%s is %q: it must be a number from 0 to 1", name, getenv(name)))
		}
		return v
	}
	c := Config{
		Throttle:    rate("MOCK_THROTTLE_RATE", "0.05"),
		ErrorBefore: rate("MOCK_ERROR_BEFORE_RATE", "0.03"),
		ErrorAfter:  rate("MOCK_ERROR_AFTER_RATE", "0.01"),
		Drop:        rate("MOCK_DROP_RATE", "0.01"),
		Slow:        rate("MOCK_SLOW_RATE", "0.05"),
		Invalid:     rate("MOCK_INVALID_RATE", "0.01"),
	}
	if sum := c.Throttle + c.ErrorBefore + c.ErrorAfter + c.Drop + c.Slow; sum > 1 {
		errs = append(errs, fmt.Errorf("the failure rates add up to %g: at most 1", sum))
	}
	var err error
	if c.Seed, err = strconv.ParseInt(cmp.Or(getenv("MOCK_SEED"), "1"), 10, 64); err != nil {
		errs = append(errs, fmt.Errorf("MOCK_SEED is %q: it must be a whole number", getenv("MOCK_SEED")))
	}
	if c.Latency, err = time.ParseDuration(cmp.Or(getenv("MOCK_LATENCY"), "2s")); err != nil || c.Latency < 0 {
		errs = append(errs, fmt.Errorf("MOCK_LATENCY is %q: it must be a duration such as 500ms or 2s", getenv("MOCK_LATENCY")))
	}
	if len(errs) > 0 {
		return Config{}, fmt.Errorf("mock provider config: %v", errs)
	}
	return c, nil
}

// Delivery is one message the provider delivered: one line of the ledger.
type Delivery struct {
	ID      int       // the id the provider answered with; it counts up from 1 across both channels
	Key     string    // the Idempotency-Key of the request
	Channel string    // sms or email
	To      string    // the recipient, as sent
	At      time.Time // when the provider recorded it
}

// Stats is what happened on one channel since the start or the last reset.
type Stats struct {
	// Delivered is the number of ledger lines of the channel.
	Delivered int `json:"delivered"`
	// DuplicatesSuppressed counts requests whose key was delivered before.
	DuplicatesSuppressed int `json:"duplicates_suppressed"`
	// PeakPerSecond is the most requests that arrived in one clock second, refused ones
	// included. Above the limit it shows a sender that does not pace itself.
	PeakPerSecond int `json:"peak_per_second"`
	// MaxPerRecipient is the most deliveries one recipient got. After a single campaign 1
	// means nobody received a message twice, under whatever keys.
	MaxPerRecipient int `json:"max_per_recipient"`
	// Outcomes counts every request under what was done with it: ok, slow, error_after and
	// dropped were processed; throttled and error_before were failed before processing;
	// rate_limited, missing_idempotency_key, invalid_request and invalid_recipient were
	// refused.
	Outcomes map[string]int `json:"outcomes"`
}

// Provider is the mock provider. It is an http.Handler, so a test mounts it with httptest
// and reads Deliveries and Stats straight from it.
type Provider struct {
	cfg Config
	mux *http.ServeMux
	now func() time.Time // the clock of the limit and of Delivery.At; tests replace it

	// shortcut: the ledger and its indexes live in memory and grow until Reset, about 1 MB for
	// 10,000 deliveries; a provider that ran for weeks would have to expire old keys.
	mu       sync.Mutex
	ledger   []Delivery
	byKey    map[string]int // key to index in ledger
	attempts map[string]int // key to requests processed so far
	channels map[string]*channel
}

type channel struct {
	second       int64 // the clock second being counted
	inSecond     int
	perRecipient map[string]int
	stats        Stats
}

// New returns a provider with an empty ledger.
func New(cfg Config) *Provider {
	p := &Provider{cfg: cfg, mux: http.NewServeMux(), now: time.Now}
	p.Reset()
	p.mux.HandleFunc("POST /sms", p.send("sms"))
	p.mux.HandleFunc("POST /email", p.send("email"))
	p.mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p.Stats())
	})
	p.mux.HandleFunc("POST /reset", func(http.ResponseWriter, *http.Request) { p.Reset() })
	p.mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"status":"ok"}`)
	})
	return p
}

func (p *Provider) ServeHTTP(w http.ResponseWriter, r *http.Request) { p.mux.ServeHTTP(w, r) }

// Reset empties the ledger and the counters, and forgets every key and every attempt.
func (p *Provider) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ledger, p.byKey, p.attempts = nil, map[string]int{}, map[string]int{}
	p.channels = map[string]*channel{}
	for _, name := range []string{"sms", "email"} {
		p.channels[name] = &channel{perRecipient: map[string]int{}, stats: Stats{Outcomes: map[string]int{}}}
	}
}

// Deliveries returns a copy of the ledger in the order the deliveries were recorded.
func (p *Provider) Deliveries() []Delivery {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.ledger)
}

// Stats returns the counters of both channels, keyed sms and email.
func (p *Provider) Stats() map[string]Stats {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[string]Stats{}
	for name, c := range p.channels {
		s := c.stats
		s.Outcomes = maps.Clone(s.Outcomes)
		out[name] = s
	}
	return out
}

var validRecipient = map[string]*regexp.Regexp{
	"sms":   regexp.MustCompile(`^\+[0-9]{8,15}$`),
	"email": regexp.MustCompile(`^[^@\s]+@[^@\s]+$`),
}

func (p *Provider) send(channelName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var msg struct{ To, Text, Subject, HTML string }
		complete := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&msg) == nil && msg.To != "" &&
			(channelName == "sms" && msg.Text != "" || channelName == "email" && msg.Subject != "" && msg.HTML != "")

		outcome, d := p.process(channelName, r.Header.Get("Idempotency-Key"), msg.To, complete)

		w.Header().Set("Content-Type", "application/json")
		switch outcome {
		case "rate_limited", "throttled":
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			io.WriteString(w, `{"error":"too_many_requests"}`)
		case "missing_idempotency_key", "invalid_request", "invalid_recipient":
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error":%q}`, outcome)
		case "error_before", "error_after": // the same answer: the sender cannot tell which it was
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, `{"error":"internal_error"}`)
		case "dropped":
			panic(http.ErrAbortHandler) // net/http closes the connection and logs nothing
		case "slow":
			select {
			case <-time.After(p.cfg.Latency):
			case <-r.Context().Done():
				return
			}
			fallthrough
		default:
			fmt.Fprintf(w, `{"status":"accepted","id":"%d"}`, d.ID)
		}
	}
}

// process decides what happens to one send and records it, all under the lock, so two
// requests with one key can never both be delivered.
func (p *Provider) process(channelName, key, to string, complete bool) (outcome string, d Delivery) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c := p.channels[channelName]
	defer func() { c.stats.Outcomes[outcome]++ }()

	now := p.now()
	if s := now.Unix(); s != c.second {
		c.second, c.inSecond = s, 0
	}
	c.inSecond++
	c.stats.PeakPerSecond = max(c.stats.PeakPerSecond, c.inSecond)

	switch {
	case c.inSecond > cmp.Or(p.cfg.Limit, 100):
		return "rate_limited", d
	case key == "":
		return "missing_idempotency_key", d
	case !complete:
		return "invalid_request", d
	case !validRecipient[channelName].MatchString(to) || p.roll("to/"+to) < p.cfg.Invalid:
		return "invalid_recipient", d
	}

	p.attempts[key]++
	outcome = p.fate(key, p.attempts[key])
	if outcome == "throttled" || outcome == "error_before" {
		return outcome, d
	}
	if i, delivered := p.byKey[key]; delivered {
		c.stats.DuplicatesSuppressed++
		return outcome, p.ledger[i]
	}
	d = Delivery{ID: len(p.ledger) + 1, Key: key, Channel: channelName, To: to, At: now}
	p.byKey[key] = len(p.ledger)
	p.ledger = append(p.ledger, d)
	c.stats.Delivered++
	c.perRecipient[to]++
	c.stats.MaxPerRecipient = max(c.stats.MaxPerRecipient, c.perRecipient[to])
	return outcome, d
}

// fate picks the failure of one attempt: the rates are laid end to end on 0 to 1 and the
// attempt's roll lands in one of them, or past them all.
func (p *Provider) fate(key string, attempt int) string {
	u := p.roll(fmt.Sprintf("key/%d/%s", attempt, key))
	for _, f := range []struct {
		name string
		rate float64
	}{
		{"throttled", p.cfg.Throttle},
		{"error_before", p.cfg.ErrorBefore},
		{"error_after", p.cfg.ErrorAfter},
		{"dropped", p.cfg.Drop},
		{"slow", p.cfg.Slow},
	} {
		if u < f.rate {
			return f.name
		}
		u -= f.rate
	}
	return "ok"
}

// roll turns the seed and a name into a number from 0 up to 1, the same one every time.
// A hash and not a seeded generator: a generator's next number depends on arrival order.
func (p *Provider) roll(name string) float64 {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d/%s", p.cfg.Seed, name))
	return float64(binary.BigEndian.Uint64(sum[:])>>11) / (1 << 53)
}
