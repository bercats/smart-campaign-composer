package sender

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// What the worker's /metrics says about sending. An attempt is counted where it ends, in
// worker.finalize, and a request where it is made, in worker.send.
var (
	attemptsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "send_attempts_total",
		Help: "Attempts at a message that ended, by channel and by what the attempt made of the message: sent, retry, rejected, gave_up, too_long, skipped. lost is an attempt whose end was not written: the database refused, or the reaper had taken the claim back.",
	}, []string{"channel", "result"})
	retriesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "send_retries_total",
		Help: "Attempts that were not the first of their message, by channel.",
	}, []string{"channel"})
	sendSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "send_duration_seconds",
		Help:    "How long a request to the provider took, by channel. A request without an answer counts with the time it was waited for.",
		Buckets: prometheus.ExponentialBuckets(0.005, 2, 11), // 5 ms to 5.12 s: the request timeout is 5 s
	}, []string{"channel"})
)

// lost is the result of an attempt whose end was not written.
const lost = "lost"

// QueueDepth is the gauge send_queue_depth: the open messages by channel and status, counted
// in the database each time /metrics is read. The command registers it, since the counters
// above need no database and this does.
func QueueDepth(db *pgxpool.Pool) prometheus.Collector {
	return queueDepth{db}
}

type queueDepth struct{ db *pgxpool.Pool }

var queueDepthDesc = prometheus.NewDesc("send_queue_depth",
	"Messages that are not final yet, by channel and status: pending, sending, retry.", []string{"channel", "status"}, nil)

func (q queueDepth) Describe(ch chan<- *prometheus.Desc) { ch <- queueDepthDesc }

// Collect reports nothing when the database does not answer, and the scrape still succeeds.
func (q queueDepth) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	depth := map[[2]string]float64{}
	for _, channel := range []string{"sms", "email"} {
		for _, status := range []string{"pending", "sending", "retry"} {
			depth[[2]string{channel, status}] = 0 // an empty queue is zeros, not missing series
		}
	}
	rows, _ := q.db.Query(ctx, `
		SELECT channel, status, count(*) FROM messages
		WHERE status IN ('pending', 'sending', 'retry') GROUP BY channel, status`)
	var channel, status string
	var n float64
	if _, err := pgx.ForEachRow(rows, []any{&channel, &status, &n}, func() error {
		depth[[2]string{channel, status}] = n
		return nil
	}); err != nil {
		slog.Error("queue depth", "err", err)
		return
	}
	for key, n := range depth {
		ch <- prometheus.MustNewConstMetric(queueDepthDesc, prometheus.GaugeValue, n, key[0], key[1])
	}
}
