package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

const (
	// MaxAttempts is the most attempts Rule and Content make.
	MaxAttempts = 3
	// MaxTokens is what Rule and Content ask for on their first call. After a reply that was
	// cut off they ask for twice as much.
	MaxTokens = 8192
)

// Failed is the error of Rule and of Content when no reply was accepted: after MaxAttempts
// attempts, or after a second reply that was cut off.
type Failed struct {
	// Attempts holds one entry per attempt, in order: why that attempt's reply was not accepted.
	//
	//   - A reply that the validator refused: the problems, in Validate's order. Each is a
	//     segment.Problem from Rule and a content.Problem from Content, which errors.As finds.
	//   - A reply that did not decode into a segment.Rule, or into a content.Content, or that
	//     cannot be stored (see Rule): one error that is neither such a Problem nor ErrTruncated.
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
//   - Invalid: the reply did not decode, or segment.Validate reported problems, or a text of
//     its Unmapped holds the character U+0000, which JSON can write and the database cannot
//     store. When an attempt is left, the next call carries the reply's text in Rejected, and
//     in Feedback the Message of every problem in Validate's order, or one sentence when the
//     reply did not decode or cannot be stored. Feedback holds the reasons of the latest
//     invalid reply only.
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
	schema := segment.Schema(allowed)
	var rule segment.Rule
	err := loop(ctx, "rule",
		func(a attempt) (string, error) {
			return c.GenerateRule(ctx, RuleRequest{Brief: brief, Schema: schema, Rejected: a.rejected, Feedback: a.feedback, MaxTokens: a.maxTokens})
		},
		func(text string, a attempt) ([]error, error) {
			rule = segment.Rule{}
			if json.Unmarshal([]byte(text), &rule) != nil {
				// A sentence, like a Problem's Message: it is sent back to the model as it is.
				return []error{errors.New("The reply is not the JSON of a rule.")}, nil
			}
			// Before the answer below, which ends the loop. A value of a condition needs no such
			// check: Validate takes only the allowed values.
			if strings.ContainsRune(strings.Join(rule.Unmapped, ""), 0) {
				return []error{errNUL}, nil
			}
			if len(rule.Conditions) == 0 && len(rule.Unmapped) > 0 && len(a.feedback) == 0 {
				return nil, &NothingApplies{Unmapped: rule.Unmapped}
			}
			var reasons []error
			for _, p := range segment.Validate(rule, allowed) {
				reasons = append(reasons, p)
			}
			return reasons, nil
		}, nil)
	if err != nil {
		return segment.Rule{}, err
	}
	return rule, nil
}

// errNUL is why a reply that holds the character U+0000 is not accepted: saving it would fail.
// A sentence, like a Problem's Message: it is sent back to the model as it is.
var errNUL = errors.New(`The reply holds the character \u0000, which cannot be stored. Write it without.`)

// attempt is what one call of the loop carries from the calls before it.
type attempt struct {
	n         int // from 1 to MaxAttempts
	rejected  string
	feedback  []string
	maxTokens int
}

// loop is the policy that the comment of Rule describes, for both calls: Rule and Content.
//
// call asks the model once. check decodes and validates a complete reply: it returns why the
// reply is not accepted, nothing when it is, or an error that ends the loop at once. again,
// when it is not nil, hears that attempt n was not accepted and that another one follows.
//
// loop returns nil when check accepted a reply, and what check made of that reply is the
// caller's to keep.
//
// purpose, rule or content, is the label under which loop counts every call for /metrics:
// how it ended, how long it took, and why a complete reply was not accepted.
func loop(ctx context.Context, purpose string, call func(attempt) (string, error), check func(text string, a attempt) ([]error, error), again func(n int, reasons []error)) error {
	ended := func(outcome string) { callsTotal.WithLabelValues(purpose, outcome).Inc() }
	a := attempt{maxTokens: MaxTokens}
	failed := &Failed{}
	for a.n = 1; a.n <= MaxAttempts; a.n++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		start := time.Now()
		text, err := call(a)
		callSeconds.WithLabelValues(purpose).Observe(time.Since(start).Seconds())
		var reasons []error
		cutOff := errors.Is(err, ErrTruncated)
		switch {
		case cutOff:
			ended("truncated")
			reasons = []error{err}
		case err != nil:
			ended(outcomeOf(err))
			return err
		default:
			if reasons, err = check(text, a); err != nil || reasons == nil {
				ended("accepted") // an error of check is an answer too: NothingApplies
				return err
			}
			ended("invalid")
			for _, reason := range reasons {
				validationFailuresTotal.WithLabelValues(purpose, reasonCode(reason)).Inc()
			}
		}
		failed.Attempts = append(failed.Attempts, reasons)
		switch {
		case !cutOff:
			a.rejected, a.feedback = text, nil
			for _, reason := range reasons {
				a.feedback = append(a.feedback, reason.Error()) // a Problem's Error is its Message
			}
		case a.maxTokens > MaxTokens: // already doubled: this is the second reply cut off
			return failed
		default:
			a.maxTokens = 2 * MaxTokens
		}
		if again != nil && a.n < MaxAttempts {
			again(a.n, reasons)
		}
	}
	return failed
}
