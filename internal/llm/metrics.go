package llm

import (
	"context"
	"errors"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// What the api's /metrics says about the model layer. The validation loop counts, so the rule
// and the copy are counted in one place, whichever Client answers: with the demo fake these
// are the fake's calls.
var (
	callsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "llm_calls_total",
		Help: "Calls to the model, by purpose (rule, content) and by how the call ended: accepted, invalid, truncated, refused, unavailable, timeout, cancelled, error.",
	}, []string{"purpose", "outcome"})
	validationFailuresTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "llm_validation_failures_total",
		Help: "Reasons a complete reply was not accepted, by purpose and by problem code of docs/API.md. A reply can have several.",
	}, []string{"purpose", "reason"})
	callSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "llm_call_duration_seconds",
		Help:    "How long a call to the model took, from the request to the end of its reply, by purpose.",
		Buckets: prometheus.ExponentialBuckets(0.25, 2, 10), // 0.25 s to 128 s: a generation gives up after two minutes
	}, []string{"purpose"})
)

// outcomeOf names how a call that returned an error ended, for callsTotal. A reply that was
// cut off is counted by the loop, which knows it as an attempt.
func outcomeOf(err error) string {
	switch {
	case errors.Is(err, ErrRefused):
		return "refused"
	case errors.Is(err, ErrUnavailable):
		return "unavailable"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "cancelled" // the marketer pressed Stop or left
	}
	return "error"
}

// reasonCode names why a complete reply was not accepted, in the problem codes of docs/API.md.
func reasonCode(reason error) string {
	var rule segment.Problem
	var copy content.Problem
	switch {
	case errors.As(reason, &rule):
		return string(rule.Code)
	case errors.As(reason, &copy):
		return string(copy.Code)
	}
	return "invalid_reply" // it did not decode
}
