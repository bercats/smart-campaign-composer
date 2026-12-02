package sender_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/sender"
)

// specPolicyFixed is the policy most of these tests use. Its backoff ceilings are 100 ms, 200 ms,
// 400 ms and 800 ms on attempts 1 to 4, and Cap, 1 s, from attempt 5 on.
var specPolicyFixed = sender.Policy{MaxAttempts: 8, Base: 100 * time.Millisecond, Cap: time.Second}

// specPolicyRandoms are the values the injected random source is fixed at: both ends of [0, 1)
// and two in between.
var specPolicyRandoms = []float64{0, 0.25, 0.5, math.Nextafter(1, 0)}

// specPolicyRandom is an injected random source that always returns v.
func specPolicyRandom(v float64) func() float64 {
	return func() float64 { return v }
}

// specPolicyBackoff requires p.Next(o, attempt, random) to be a Retry with full jitter under
// ceiling, for each of specPolicyRandoms: Delay is time.Duration(random() × float64(ceiling)),
// so at least 0 and below ceiling.
func specPolicyBackoff(t *testing.T, p sender.Policy, o sender.Outcome, attempt int, ceiling time.Duration) {
	t.Helper()
	for _, r := range specPolicyRandoms {
		got := p.Next(o, attempt, specPolicyRandom(r))
		if got.Status != sender.Retry || got.Reason != "" {
			t.Errorf("Next(%+v, attempt %d) = %+v, want a Retry without a Reason", o, attempt, got)
			continue
		}
		if got.Delay < 0 || got.Delay >= ceiling {
			t.Errorf("Next(%+v, attempt %d) with random() = %v: Delay %v, want at least 0 and below the ceiling %v", o, attempt, r, got.Delay, ceiling)
		}
		if want := time.Duration(r * float64(ceiling)); got.Delay != want {
			t.Errorf("Next(%+v, attempt %d) with random() = %v: Delay %v, want %v, random() × the ceiling %v", o, attempt, r, got.Delay, want, ceiling)
		}
	}
}

func TestNextGivesTheActionForEachOutcomeAndAttempt(t *testing.T) {
	const (
		sent = iota
		again
		rejected
	)
	statuses := []struct {
		name   string
		status int
		kind   int
	}{
		{"no answer", 0, again},
		{"100, a 1xx", 100, rejected},
		{"199, the last status below 2xx", 199, rejected},
		{"200, the first 2xx", 200, sent},
		{"201", 201, sent},
		{"204", 204, sent},
		{"299, the last 2xx", 299, sent},
		{"300, the first status above 2xx", 300, rejected},
		{"304, a 3xx", 304, rejected},
		{"399, the last 3xx", 399, rejected},
		{"400, the first 4xx", 400, rejected},
		{"401", 401, rejected},
		{"404", 404, rejected},
		{"422", 422, rejected},
		{"428, the status below 429", 428, rejected},
		{"429", 429, again},
		{"430, the status above 429", 430, rejected},
		{"499, the last 4xx", 499, rejected},
		{"500, the first 5xx", 500, again},
		{"502", 502, again},
		{"503", 503, again},
		{"504", 504, again},
		{"599, the last 5xx", 599, again},
		{"600, the first status above 5xx", 600, rejected},
	}
	p := specPolicyFixed
	attempts := []struct {
		name    string
		attempt int
	}{
		{"the first attempt", 1},
		{"the second attempt", 2},
		{"the last attempt below MaxAttempts", p.MaxAttempts - 1},
		{"attempt MaxAttempts", p.MaxAttempts},
		{"the first attempt above MaxAttempts", p.MaxAttempts + 1},
		{"an attempt far above MaxAttempts", 1000},
	}
	for _, s := range statuses {
		for _, a := range attempts {
			want, rule := sender.Action{Status: sender.Sent}, "is Sent"
			switch {
			case s.kind == rejected:
				want, rule = sender.Action{Status: sender.Failed, Reason: sender.Rejected}, "is Failed with Rejected"
			case s.kind == again && a.attempt >= p.MaxAttempts:
				want, rule = sender.Action{Status: sender.Failed, Reason: sender.GaveUp}, "is Failed with GaveUp"
			case s.kind == again:
				want, rule = sender.Action{Status: sender.Retry}, "is a Retry"
			}
			t.Run(fmt.Sprintf("%s on %s %s", s.name, a.name, rule), func(t *testing.T) {
				got := p.Next(sender.Outcome{Status: s.status}, a.attempt, specPolicyRandom(0.5))
				if got.Status != want.Status || got.Reason != want.Reason {
					t.Fatalf("Next(status %d, attempt %d) = %+v, want Status %q and Reason %q", s.status, a.attempt, got, want.Status, want.Reason)
				}
				if want.Status == sender.Retry {
					// The exact Delay of a Retry is the subject of the tests below.
					if got.Delay < 0 || got.Delay > p.Cap {
						t.Errorf("Next(status %d, attempt %d): Delay %v, want from 0 to Cap %v", s.status, a.attempt, got.Delay, p.Cap)
					}
					return
				}
				if got.Delay != 0 {
					t.Errorf("Next(status %d, attempt %d): Delay %v, want 0 with Status %q", s.status, a.attempt, got.Delay, got.Status)
				}
			})
		}
	}
}

func TestNextWithDefaultPolicyGivesAMessageEightAttempts(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		attempt int
		want    string
		reason  string
	}{
		{"a 500 on attempt 1 is a Retry", 500, 1, sender.Retry, ""},
		{"a 500 on attempt 7, the last below MaxAttempts, is a Retry", 500, 7, sender.Retry, ""},
		{"a 500 on attempt 8 is Failed with GaveUp", 500, 8, sender.Failed, sender.GaveUp},
		{"no answer on attempt 7 is a Retry", 0, 7, sender.Retry, ""},
		{"no answer on attempt 8 is Failed with GaveUp", 0, 8, sender.Failed, sender.GaveUp},
		{"a 429 on attempt 9, above MaxAttempts, is Failed with GaveUp", 429, 9, sender.Failed, sender.GaveUp},
		{"a 200 on attempt 8 is Sent", 200, 8, sender.Sent, ""},
		{"a 400 on attempt 1 is Failed with Rejected", 400, 1, sender.Failed, sender.Rejected},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := sender.DefaultPolicy.Next(sender.Outcome{Status: c.status}, c.attempt, specPolicyRandom(0.5))
			if got.Status != c.want || got.Reason != c.reason {
				t.Errorf("DefaultPolicy.Next(status %d, attempt %d) = %+v, want Status %q and Reason %q", c.status, c.attempt, got, c.want, c.reason)
			}
		})
	}
}

func TestNextDelayStaysWithinItsBoundsOnEachAttempt(t *testing.T) {
	exact := sender.Policy{MaxAttempts: 8, Base: 125 * time.Millisecond, Cap: time.Second}
	above := sender.Policy{MaxAttempts: 8, Base: 2 * time.Second, Cap: time.Second}
	cases := []struct {
		name    string
		policy  sender.Policy
		attempt int
		ceiling time.Duration
	}{
		{"attempt 1: the ceiling is Base", specPolicyFixed, 1, 100 * time.Millisecond},
		{"attempt 2: Base doubled", specPolicyFixed, 2, 200 * time.Millisecond},
		{"attempt 3: Base times 4", specPolicyFixed, 3, 400 * time.Millisecond},
		{"attempt 4: Base times 8, the last ceiling below Cap", specPolicyFixed, 4, 800 * time.Millisecond},
		{"attempt 5: Base times 16 is above Cap, so Cap", specPolicyFixed, 5, time.Second},
		{"attempt 6: Cap", specPolicyFixed, 6, time.Second},
		{"attempt 7, the last below MaxAttempts: Cap", specPolicyFixed, 7, time.Second},
		{"one doubling below a Cap that is reached exactly", exact, 3, 500 * time.Millisecond},
		{"Base times 8 is exactly Cap", exact, 4, time.Second},
		{"the attempt after Cap was reached exactly: Cap", exact, 5, time.Second},
		{"a Base above Cap: Cap on the first attempt", above, 1, time.Second},
		{"DefaultPolicy attempt 1: 1 s", sender.DefaultPolicy, 1, time.Second},
		{"DefaultPolicy attempt 2: 2 s", sender.DefaultPolicy, 2, 2 * time.Second},
		{"DefaultPolicy attempt 3: 4 s", sender.DefaultPolicy, 3, 4 * time.Second},
		{"DefaultPolicy attempt 4: 8 s", sender.DefaultPolicy, 4, 8 * time.Second},
		{"DefaultPolicy attempt 5: 16 s", sender.DefaultPolicy, 5, 16 * time.Second},
		{"DefaultPolicy attempt 6: 32 s", sender.DefaultPolicy, 6, 32 * time.Second},
		{"DefaultPolicy attempt 7, its last retry: Base times 64 is above Cap, so Cap, 1 min", sender.DefaultPolicy, 7, time.Minute},
	}
	// Each outcome that can be tried again backs off the same way.
	outcomes := []sender.Outcome{{Status: 0}, {Status: 429}, {Status: 500}, {Status: 503}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, o := range outcomes {
				specPolicyBackoff(t, c.policy, o, c.attempt, c.ceiling)
			}
		})
	}
}

func TestNextCeilingNeverPassesCapAndNeverOverflows(t *testing.T) {
	// With this Base, Base × 2^(attempt-1) is above Cap from attempt 5 on and no longer fits
	// 64 bits from attempt 38 on.
	p := sender.Policy{MaxAttempts: math.MaxInt, Base: 100 * time.Millisecond, Cap: time.Second}
	var attempts []int
	for attempt := 5; attempt <= 200; attempt++ {
		attempts = append(attempts, attempt)
	}
	attempts = append(attempts, 1000, 1<<16, math.MaxInt32, math.MaxInt-1)
	for _, attempt := range attempts {
		specPolicyBackoff(t, p, sender.Outcome{Status: 503}, attempt, p.Cap)
		if t.Failed() {
			t.Fatalf("attempt %d: the ceiling must be Cap, %v, from attempt 5 on, however large the attempt is", attempt, p.Cap)
		}
	}
}

func TestNextHonoursRetryAfterAndCapsIt(t *testing.T) {
	// The backoff ceilings of this policy are 100 ms, 200 ms, 400 ms and 800 ms on attempts 1 to 4.
	p := sender.Policy{MaxAttempts: 5, Base: 100 * time.Millisecond, Cap: 10 * time.Second}
	retry := func(d time.Duration) sender.Action { return sender.Action{Status: sender.Retry, Delay: d} }
	gaveUp := sender.Action{Status: sender.Failed, Reason: sender.GaveUp}

	cases := []struct {
		name       string
		policy     sender.Policy
		status     int
		retryAfter time.Duration
		attempt    int
		want       sender.Action
	}{
		{"a Retry-After below Cap is the Delay as it is", p, 429, time.Second, 1, retry(time.Second)},
		{"it is not shortened to the backoff ceiling of the attempt", p, 429, 5 * time.Second, 1, retry(5 * time.Second)},
		{"it is not lengthened to the backoff of the attempt", p, 429, time.Millisecond, 4, retry(time.Millisecond)},
		{"the shortest Retry-After above 0 is honoured", p, 429, 1, 1, retry(1)},
		{"one nanosecond below Cap is the Delay as it is", p, 429, p.Cap - 1, 2, retry(p.Cap - 1)},
		{"a Retry-After equal to Cap is the Delay", p, 429, p.Cap, 2, retry(p.Cap)},
		{"one nanosecond above Cap is capped", p, 429, p.Cap + 1, 2, retry(p.Cap)},
		{"an hour is capped", p, 429, time.Hour, 3, retry(p.Cap)},
		{"on the last attempt below MaxAttempts it is still a Retry", p, 429, 2 * time.Second, 4, retry(2 * time.Second)},
		{"on attempt MaxAttempts the message is Failed with GaveUp whatever Retry-After says", p, 429, 2 * time.Second, 5, gaveUp},
		{"above MaxAttempts likewise", p, 429, 2 * time.Second, 6, gaveUp},
		{"a 200 with a Retry-After is Sent, without a Delay", p, 200, 2 * time.Second, 1, sender.Action{Status: sender.Sent}},
		{"a 400 with a Retry-After is Failed with Rejected, without a Delay", p, 400, 2 * time.Second, 1, sender.Action{Status: sender.Failed, Reason: sender.Rejected}},
		{"DefaultPolicy honours a Retry-After of one second", sender.DefaultPolicy, 429, time.Second, 1, retry(time.Second)},
		{"DefaultPolicy honours one of a minute, its Cap", sender.DefaultPolicy, 429, time.Minute, 1, retry(time.Minute)},
		{"DefaultPolicy caps a longer one at a minute", sender.DefaultPolicy, 429, 61 * time.Second, 4, retry(time.Minute)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o := sender.Outcome{Status: c.status, RetryAfter: c.retryAfter}
			// Whatever the random source returns: a Retry-After is not jittered.
			for _, r := range specPolicyRandoms {
				if got := c.policy.Next(o, c.attempt, specPolicyRandom(r)); got != c.want {
					t.Errorf("Next(%+v, attempt %d) with random() = %v is %+v, want %+v", o, c.attempt, r, got, c.want)
				}
			}
		})
	}

	ignored := []struct {
		name       string
		status     int
		retryAfter time.Duration
		attempt    int
		ceiling    time.Duration
	}{
		{"a 429 without a Retry-After backs off", 429, 0, 1, 100 * time.Millisecond},
		{"a 429 without a Retry-After backs off on a later attempt too", 429, 0, 3, 400 * time.Millisecond},
		{"a 500 with a Retry-After backs off: only that of a 429 is honoured", 500, 3 * time.Second, 1, 100 * time.Millisecond},
		{"a 503 with a Retry-After backs off", 503, 3 * time.Second, 2, 200 * time.Millisecond},
	}
	for _, c := range ignored {
		t.Run(c.name, func(t *testing.T) {
			specPolicyBackoff(t, p, sender.Outcome{Status: c.status, RetryAfter: c.retryAfter}, c.attempt, c.ceiling)
		})
	}
}
