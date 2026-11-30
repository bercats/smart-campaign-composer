package llm

import (
	"context"
	"errors"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

const (
	// MaxAttempts is the most attempts Rule makes.
	MaxAttempts = 3
	// MaxTokens is what Rule asks for on its first call. After a reply that was cut off it
	// asks for twice as much.
	MaxTokens = 8192
)

// Failed is the error of Rule when no reply was accepted: after MaxAttempts attempts, or after
// a second reply that was cut off.
type Failed struct {
	// Attempts holds one entry per attempt, in order: why that attempt's reply was not accepted.
	//
	//   - A reply that segment.Validate refused: the problems, in Validate's order. Each is a
	//     segment.Problem, which errors.As finds.
	//   - A reply that did not decode into a segment.Rule: one error that is not a
	//     segment.Problem and not ErrTruncated.
	//   - A reply that was cut off: one error for which errors.Is(err, ErrTruncated) holds.
	//
	// No entry is empty.
	Attempts [][]error
}

func (f *Failed) Error() string { return "llm: no reply was accepted" }

var errNotImplemented = errors.New("llm: not implemented")

// Rule asks c for a rule for the brief until segment.Validate accepts one, and returns that
// rule.
//
// Every call is c.GenerateRule with Brief set to brief and Schema set to
// segment.Schema(allowed). The first call has an empty Rejected, no Feedback, and MaxTokens
// set to the constant MaxTokens.
//
// A reply is accepted when its text decodes with encoding/json into a segment.Rule and
// segment.Validate(rule, allowed) reports no problem. Rule then returns that rule with a nil
// error and does not call c again.
//
// A reply that is not accepted is one attempt, and so is a reply that was cut off. Rule makes
// at most MaxAttempts attempts.
//
//   - Invalid: the reply did not decode, or segment.Validate reported problems. When an
//     attempt is left, the next call carries the reply's text in Rejected, and in Feedback the
//     Message of every problem in Validate's order, or one sentence when the reply did not
//     decode. Feedback holds the reasons of the latest invalid reply only.
//   - Cut off: c returned ErrTruncated. The first time, when an attempt is left, the next call
//     has MaxTokens set to twice the constant MaxTokens, with Rejected and Feedback as they
//     were in the call that was cut off. MaxTokens stays doubled in every later call. A second
//     reply that is cut off ends the loop at once, even when an attempt is left.
//
// When the loop ends without an accepted reply, Rule returns a zero segment.Rule and a
// *Failed that holds every attempt.
//
// Some errors of c are not attempts. They end the loop at once, Rule returns them so that
// errors.Is still finds them, and the error is not a *Failed, whatever attempts came before:
//
//   - ErrRefused. A refusal is not retried.
//   - ErrUnavailable, and any other error. Retrying a transport failure is the business of
//     the Client, not of the loop.
//
// Rule looks at ctx before every call. When ctx is done, it returns the error of ctx without
// calling c.
func Rule(ctx context.Context, c Client, brief string, allowed segment.Values) (segment.Rule, error) {
	return segment.Rule{}, errNotImplemented
}
