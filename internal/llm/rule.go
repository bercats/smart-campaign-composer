package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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

func (f *Failed) Error() string {
	return fmt.Sprintf("llm: no reply was accepted in %d attempts", len(f.Attempts))
}

// NothingApplies is the error of Rule when the model answers that no condition can express
// what the brief says about the recipients. It is an answer, not a failure: the caller decides
// what an audience that nothing selects means.
type NothingApplies struct {
	// Unmapped quotes those parts of the brief. It is never empty.
	Unmapped []string
}

func (n *NothingApplies) Error() string {
	return fmt.Sprintf("llm: no condition can express %q", n.Unmapped)
}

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
// A reply that decodes into a rule with no condition and at least one Unmapped part is not an
// attempt either, as long as no invalid reply came before it. It is the model's answer, not a
// mistake to correct: sent back with "it needs at least one", the model invents a condition
// the brief never asked for. It ends the loop at once, and Rule returns a *NothingApplies with
// those parts. After an invalid reply the same rule is invalid too: a model that was told its
// rule selects nobody quotes whatever gets it past, the whole brief included.
//
// Rule looks at ctx before every call. When ctx is done, it returns the error of ctx without
// calling c.
func Rule(ctx context.Context, c Client, brief string, allowed segment.Values) (segment.Rule, error) {
	req := RuleRequest{Brief: brief, Schema: segment.Schema(allowed), MaxTokens: MaxTokens}
	failed := &Failed{}
	for len(failed.Attempts) < MaxAttempts {
		if err := ctx.Err(); err != nil {
			return segment.Rule{}, err
		}
		text, err := c.GenerateRule(ctx, req)
		if errors.Is(err, ErrTruncated) {
			failed.Attempts = append(failed.Attempts, []error{err})
			if req.MaxTokens > MaxTokens { // already doubled: this is the second reply cut off
				break
			}
			req.MaxTokens = 2 * MaxTokens
			continue
		}
		if err != nil {
			return segment.Rule{}, err
		}

		var rule segment.Rule
		var reasons []error
		if json.Unmarshal([]byte(text), &rule) != nil {
			// A sentence, like a Problem's Message: it is sent back to the model as it is.
			reasons = []error{errors.New("The reply is not the JSON of a rule.")}
		} else if len(rule.Conditions) == 0 && len(rule.Unmapped) > 0 && len(req.Feedback) == 0 {
			return segment.Rule{}, &NothingApplies{Unmapped: rule.Unmapped}
		} else {
			for _, p := range segment.Validate(rule, allowed) {
				reasons = append(reasons, p)
			}
		}
		if reasons == nil {
			return rule, nil
		}
		failed.Attempts = append(failed.Attempts, reasons)
		req.Rejected, req.Feedback = text, nil
		for _, reason := range reasons {
			req.Feedback = append(req.Feedback, reason.Error()) // a Problem's Error is its Message
		}
	}
	return segment.Rule{}, failed
}
