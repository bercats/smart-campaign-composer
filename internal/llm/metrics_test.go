package llm

import (
	"context"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// The loop counts every call under its purpose: how it ended, and why a complete reply was
// refused. A reply that was cut off is an outcome and not a validation failure.
func TestTheLoopCountsItsCalls(t *testing.T) {
	calls := func(outcome string) prometheus.Counter { return callsTotal.WithLabelValues("rule", outcome) }
	failures := func(reason string) prometheus.Counter { return validationFailuresTotal.WithLabelValues("rule", reason) }
	watched := []struct {
		name    string
		counter prometheus.Counter
		want    float64
	}{
		{"calls accepted", calls("accepted"), 1},
		{"calls invalid", calls("invalid"), 2},
		{"calls truncated", calls("truncated"), 1},
		{"calls refused", calls("refused"), 1},
		{"failures invalid_reply", failures("invalid_reply"), 1},
		{"failures no_conditions", failures("no_conditions"), 1},
		{"failures truncated", failures("truncated"), 0},
	}
	before := make([]float64, len(watched))
	for i, w := range watched {
		before[i] = testutil.ToFloat64(w.counter)
	}

	ctx := context.Background()
	allowed := segment.Values{"city": {"Ankara"}}
	// Not JSON, no condition and cut off: three attempts, and no rule. Then one that is accepted.
	model := &Scripted{Replies: []Reply{
		{Text: `no`},
		{Text: `{"conditions":[],"unmapped":[]}`},
		{Err: ErrTruncated},
		{Text: `{"conditions":[{"field":"city","op":"eq","value":"Ankara","within_days":null}],"unmapped":[]}`},
	}}
	if _, err := Rule(ctx, model, "a brief", allowed); err == nil {
		t.Fatal("three replies that were not accepted gave a rule")
	}
	if _, err := Rule(ctx, model, "a brief", allowed); err != nil {
		t.Fatal(err)
	}
	if _, err := Rule(ctx, &Scripted{Replies: []Reply{{Err: ErrRefused}}}, "a brief", allowed); err == nil {
		t.Fatal("a refusal gave a rule")
	}

	for i, w := range watched {
		if got := testutil.ToFloat64(w.counter) - before[i]; got != w.want {
			t.Errorf("%s moved by %v, want %v", w.name, got, w.want)
		}
	}
}
