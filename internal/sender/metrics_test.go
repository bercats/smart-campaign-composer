//go:build integration

package sender

import (
	"context"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/bercats/smart-campaign-composer/internal/db"
)

// An attempt is counted by what it made of the message, a failure by its reason, and an
// attempt whose end was not written as lost. The queue depth is the open rows as they are.
func TestTheWorkerCountsItsAttempts(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO campaigns (brief) VALUES ('a draft');
		INSERT INTO messages (campaign_id, user_id, channel) VALUES (1, 1, 'sms'), (1, 2, 'sms'), (1, 3, 'sms'), (1, 4, 'sms'), (1, 1, 'email')`); err != nil {
		t.Fatal(err)
	}
	claimed, err := Claim(ctx, pool, "sms", 10)
	if err != nil || len(claimed) != 4 {
		t.Fatalf("claimed %d messages, %v", len(claimed), err)
	}

	depth := `
# HELP send_queue_depth Messages that are not final yet, by channel and status: pending, sending, retry.
# TYPE send_queue_depth gauge
send_queue_depth{channel="email",status="pending"} 1
send_queue_depth{channel="email",status="retry"} 0
send_queue_depth{channel="email",status="sending"} 0
send_queue_depth{channel="sms",status="pending"} 0
send_queue_depth{channel="sms",status="retry"} 0
send_queue_depth{channel="sms",status="sending"} 4
`
	if err := testutil.CollectAndCompare(QueueDepth(pool), strings.NewReader(depth)); err != nil {
		t.Error(err)
	}

	attempts := func(result string) prometheus.Counter { return attemptsTotal.WithLabelValues("sms", result) }
	watched := []struct {
		name    string
		counter prometheus.Counter
		want    float64
	}{
		{"attempts sent", attempts(Sent), 2},
		{"attempts retry", attempts(Retry), 1},
		{"attempts gave_up", attempts(GaveUp), 1},
		{"attempts skipped", attempts(Skipped), 1},
		{"attempts lost", attempts(lost), 1},
		{"retries", retriesTotal.WithLabelValues("sms"), 1},
	}
	before := make([]float64, len(watched))
	for i, w := range watched {
		before[i] = testutil.ToFloat64(w.counter)
	}

	w := worker{db: pool}
	w.finalize(ctx, claimed[0], Action{Status: Sent})
	w.finalize(ctx, claimed[1], Action{Status: Retry})
	w.finalize(ctx, claimed[2], Action{Status: Failed, Reason: GaveUp})
	w.finalize(ctx, claimed[3], Action{Status: Skipped})
	w.finalize(ctx, claimed[0], Action{Status: Sent}) // the row is final: this write changes nothing
	again, err := Claim(ctx, pool, "sms", 10)         // the retry, due at once
	if err != nil || len(again) != 1 || again[0].Attempts != 2 {
		t.Fatalf("the second claim took %+v, %v", again, err)
	}
	w.finalize(ctx, again[0], Action{Status: Sent})

	for i, w := range watched {
		if got := testutil.ToFloat64(w.counter) - before[i]; got != w.want {
			t.Errorf("%s moved by %v, want %v", w.name, got, w.want)
		}
	}
}
