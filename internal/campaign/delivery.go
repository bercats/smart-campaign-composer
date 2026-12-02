package campaign

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Totals are a campaign's messages summed over both channels. Total leaves out the skipped
// ones: it is the number of messages that were to be sent.
type Totals struct {
	Total  int `json:"total"`
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}

// Delivery is how far the sending of an approved campaign is, counted from its message rows.
type Delivery struct {
	Totals
	Channels map[string]*ChannelDelivery `json:"channels"` // sms and email, always both
	// Failures holds the failed messages by channel and reason, the largest count first.
	Failures []Failure `json:"failures"`
}

// ChannelDelivery counts the messages of one channel by status, with one exception: a message
// whose retry is with the worker right now counts under Retry, not under Sending. It failed
// once and is being tried again, whether it waits for its time or for its answer. So Sending
// holds first attempts only, and Retry does not flicker each time a retry goes out.
type ChannelDelivery struct {
	Pending int `json:"pending"`
	Sending int `json:"sending"`
	Retry   int `json:"retry"`
	Sent    int `json:"sent"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
	// RatePerSecond is the messages sent in the last five seconds, or since the approval when
	// that is shorter, by the second. It is 0 unless the campaign is sending.
	RatePerSecond int `json:"rate_per_second"`
}

// Failure is the number of messages of a channel that failed for one reason: rejected,
// gave_up or too_long, the codes the worker writes to last_error.
type Failure struct {
	Channel string `json:"channel"`
	Reason  string `json:"reason"`
	Count   int    `json:"count"`
}

// Snapshot is one event of the dashboard stream: the three fields of the campaign that move
// while it is being sent, under the names they have there.
type Snapshot struct {
	Status      string     `json:"status"`
	CompletedAt *time.Time `json:"completed_at"`
	Delivery    *Delivery  `json:"delivery"` // null until the campaign is approved
}

// Progress returns the campaign's snapshot as the database has it now. It is one statement,
// so the status and the counts belong to the same moment: a snapshot never says completed
// over a message that is still open.
func Progress(ctx context.Context, db *pgxpool.Pool, id int64) (Snapshot, error) {
	// One row for each (channel, status, reason) the campaign has messages in, and one row
	// without a channel for a campaign that has none. No row at all is no campaign.
	rows, _ := db.Query(ctx, `
		SELECT c.status, c.completed_at, c.approved_at IS NOT NULL,
		       coalesce(extract(epoch FROM least(now() - c.approved_at, interval '5 seconds')), 0)::float8,
		       m.channel,
		       CASE WHEN m.status = 'sending' AND m.attempts > 1 THEN 'retry' ELSE m.status END AS shown,
		       CASE WHEN m.status = 'failed' THEN coalesce(m.last_error, '') ELSE '' END AS reason,
		       count(m.id),
		       count(m.id) FILTER (WHERE m.sent_at > now() - interval '5 seconds')
		FROM campaigns c LEFT JOIN messages m ON m.campaign_id = c.id
		WHERE c.id = $1
		GROUP BY c.id, m.channel, shown, reason`, id)
	var (
		snap            Snapshot
		approved        bool
		window          float64 // seconds the rate is measured over
		channel, status *string
		reason          string
		n, recent       int
	)
	d := &Delivery{Channels: map[string]*ChannelDelivery{"sms": {}, "email": {}}, Failures: []Failure{}}
	tag, err := pgx.ForEachRow(rows, []any{&snap.Status, &snap.CompletedAt, &approved, &window, &channel, &status, &reason, &n, &recent}, func() error {
		if channel == nil {
			return nil
		}
		c := d.Channels[*channel]
		switch *status {
		case "pending":
			c.Pending += n
		case "sending":
			c.Sending += n
		case "retry":
			c.Retry += n
		case "sent":
			c.Sent += n
			if snap.Status == "sending" && window > 0 {
				c.RatePerSecond = int(math.Round(float64(recent) / window))
			}
		case "failed":
			c.Failed += n
			d.Failures = append(d.Failures, Failure{Channel: *channel, Reason: reason, Count: n})
		case "skipped":
			c.Skipped += n
		}
		return nil
	})
	if err != nil {
		return Snapshot{}, err
	}
	if tag.RowsAffected() == 0 {
		return Snapshot{}, ErrNotFound
	}
	if !approved {
		return snap, nil
	}
	for _, c := range d.Channels {
		d.Total += c.Pending + c.Sending + c.Retry + c.Sent + c.Failed
		d.Sent += c.Sent
		d.Failed += c.Failed
	}
	// Ties in a fixed order, sms first as on the page, so the list does not jump between
	// two snapshots.
	slices.SortFunc(d.Failures, func(a, b Failure) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(b.Channel, a.Channel), cmp.Compare(a.Reason, b.Reason))
	})
	snap.Delivery = d
	return snap, nil
}
