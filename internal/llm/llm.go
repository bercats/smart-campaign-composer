// Package llm is the application's only way to a language model.
//
// A model's reply is data. It stays text until the validation loop of this package has decoded
// and validated it, and only then does the rest of the application see it.
//
// A Client is one call to a model. There are three: the Claude adapter, the demo fake for
// running without an API key, and Scripted for tests. Rule and Content are the validation
// loop over a Client, for the rule and for the copy.
package llm

import (
	"context"
	"errors"

	"github.com/bercats/smart-campaign-composer/internal/content"
)

// The errors of a Client. Check them with errors.Is.
var (
	// ErrRefused means the model declined the request. It is never retried.
	ErrRefused = errors.New("llm: the model declined the request")
	// ErrTruncated means the reply reached MaxTokens and was cut off before it was complete.
	ErrTruncated = errors.New("llm: the reply was cut off before it was complete")
	// ErrUnavailable means the model could not be reached, timed out, answered with an error
	// or rejected the API key. The Client has already retried what can be retried.
	ErrUnavailable = errors.New("llm: the model is unavailable")
)

// Client is one call to a model. Its methods take the brief, the catalog, the campaign's own
// copy and feedback, and nothing else: there is no parameter through which recipient data
// could reach a model.
//
// Both methods return the model's reply as text. The reply is meant to be JSON, and nothing
// has checked it. A call that fails returns one of these, for which errors.Is holds:
//
//   - ErrRefused.
//   - ErrTruncated. The text returned with it is the part of the reply that arrived.
//   - ErrUnavailable.
//   - The error of ctx, when ctx is done.
type Client interface {
	// GenerateRule asks for a segment rule for the brief: the JSON of a segment.Rule.
	GenerateRule(ctx context.Context, req RuleRequest) (string, error)
	// StreamContent asks for the campaign's copy for the brief: a JSON object with the texts
	// sms, email_subject and email_body. emit receives the reply piece by piece, in order,
	// while it arrives. The pieces joined are the text that is returned.
	StreamContent(ctx context.Context, req ContentRequest, emit func(text string)) (string, error)
}

// RuleRequest is everything a model is given to write a rule.
type RuleRequest struct {
	// Brief is the marketer's brief as written. A Client passes it to the model as data.
	Brief string
	// Schema is the JSON Schema of a rule, generated from the catalog: segment.Schema.
	Schema map[string]any
	// Rejected is the previous reply, which was not accepted. It is empty on a first call.
	Rejected string
	// Feedback says why Rejected was not accepted, one sentence per reason.
	Feedback []string
	// MaxTokens is the most tokens the reply may use.
	MaxTokens int
}

// ContentRequest is everything a model is given to write the copy.
type ContentRequest struct {
	// Brief is the marketer's brief as written. A Client passes it to the model as data.
	Brief string
	// Note is what the marketer asked of this version, such as "Shorter". It is empty when
	// they asked for nothing. A Client passes it to the model as data, like the brief.
	Note string
	// Current is the copy as it is saved, which Note is about: the model changes these texts
	// as Note asks and does not start again from the brief. It is nil when there is no Note
	// or no copy yet. Its variables are as written, {{first_name}} and never a name.
	Current *content.Content
	// Rejected is the previous reply, which was not accepted. It is empty on a first call.
	Rejected string
	// Feedback says why Rejected was not accepted, one sentence per reason.
	Feedback []string
	// MaxTokens is the most tokens the reply may use.
	MaxTokens int
}
