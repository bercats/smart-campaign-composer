package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// Spec tests of llm.Rule, the validation loop, on llm.Scripted.
//
// What segment.Validate says about a reply is asked of segment.Validate, with the same allowed
// values. Its wording is never written here.

const ruleBrief = "Users in İstanbul who added to cart in the last 30 days and did not buy"

var ruleAllowed = segment.Values{"city": {"İstanbul", "Ankara", "İzmir"}}

const (
	// Valid rules. The first is the case's own example.
	ruleValid             = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null},{"field":"add_to_cart","op":"did","value":null,"within_days":30},{"field":"purchase","op":"did_not","value":null,"within_days":30}],"unmapped":[]}`
	ruleValidWithUnmapped = `{"conditions":[{"field":"city","op":"in","value":["İstanbul","Ankara"],"within_days":null}],"unmapped":["under 30 years old"]}`

	// Rules that decode and that segment.Validate refuses.
	ruleUnknownField   = `{"conditions":[{"field":"shoe_size","op":"eq","value":"42","within_days":null}],"unmapped":[]}`
	ruleCityNotAllowed = `{"conditions":[{"field":"city","op":"eq","value":"Atlantis","within_days":null}],"unmapped":[]}`
	ruleDaysOutOfRange = `{"conditions":[{"field":"purchase","op":"did","value":null,"within_days":400}],"unmapped":[]}`
	ruleNoConditions   = `{"conditions":[],"unmapped":[]}`
	ruleTwoProblems    = `{"conditions":[{"field":"city","op":"eq","value":"Atlantis","within_days":null},{"field":"purchase","op":"did","value":null,"within_days":400}],"unmapped":[]}`

	// Replies that do not decode into a segment.Rule.
	ruleNotJSON    = `I could not write a rule for this brief.`
	ruleWrongShape = `{"conditions":"everyone","unmapped":[]}`

	// The part of a reply that arrived before it was cut off.
	rulePartial = `{"conditions":[{"field":"city","op":"eq","val`
)

// A reply that was cut off, with ErrTruncated as it is and as a Client may wrap it.
var (
	ruleCutOff        = llm.Reply{Text: rulePartial, Err: llm.ErrTruncated}
	ruleCutOffWrapped = llm.Reply{Text: rulePartial, Err: fmt.Errorf("%w: stop_reason max_tokens", llm.ErrTruncated)}
)

// ruleReasons returns why an invalid reply fixture is invalid: the problems segment.Validate
// reports for it, or nil when the fixture does not decode into a segment.Rule.
func ruleReasons(t *testing.T, text string) []segment.Problem {
	t.Helper()
	undecodable := text == ruleNotJSON || text == ruleWrongShape
	var r segment.Rule
	if err := json.Unmarshal([]byte(text), &r); (err != nil) != undecodable {
		t.Fatalf("fixture %q: json.Unmarshal returned %v, and the fixture is meant for the opposite", text, err)
	}
	if undecodable {
		return nil
	}
	problems := segment.Validate(r, ruleAllowed)
	if len(problems) == 0 {
		t.Fatalf("fixture %q is meant to be invalid, and segment.Validate accepts it", text)
	}
	return problems
}

// ruleCall is what one request to the Client must carry besides the brief and the schema.
type ruleCall struct {
	// rejected is the invalid reply the request must carry in Rejected, with that reply's
	// reasons in Feedback. Empty means an empty Rejected and no Feedback.
	rejected string
	// maxTokens is the MaxTokens the request must carry.
	maxTokens int
}

// ruleScenario is one run of llm.Rule on a Scripted.
type ruleScenario struct {
	name    string
	replies []llm.Reply
	// calls are the requests Rule must make, in order: it consumes replies[:len(calls)] and
	// leaves the rest in the queue.
	calls []ruleCall
	// failed says Rule must return a *llm.Failed with one entry per consumed reply. When it is
	// false, Rule must return the rule of the last consumed reply and a nil error.
	failed bool
}

func (sc ruleScenario) run(t *testing.T) {
	// Cloned: sc.replies is read again below, whatever Scripted does to its queue.
	c := &llm.Scripted{Replies: slices.Clone(sc.replies)}
	got, err := llm.Rule(context.Background(), c, ruleBrief, ruleAllowed)

	consumed := sc.replies[:len(sc.calls)]
	if sc.failed {
		checkRuleFailed(t, got, err, consumed)
	} else {
		if err != nil {
			t.Fatalf("Rule returned the error %v, want a nil error and the rule of reply %d", err, len(consumed))
		}
		accepted := consumed[len(consumed)-1].Text
		var want segment.Rule
		if err := json.Unmarshal([]byte(accepted), &want); err != nil {
			t.Fatalf("fixture %q does not decode: %v", accepted, err)
		}
		if problems := segment.Validate(want, ruleAllowed); len(problems) != 0 {
			t.Fatalf("fixture %q is meant to be valid, and segment.Validate reports %v", accepted, problems)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Rule returned %+v, want the rule decoded from the accepted reply, %+v", got, want)
		}
	}
	checkRuleCalls(t, c, sc.calls)
}

// checkRuleFailed fails unless Rule returned the zero rule and a *llm.Failed whose Attempts
// hold, in order, why each of the consumed replies was not accepted.
func checkRuleFailed(t *testing.T, got segment.Rule, err error, consumed []llm.Reply) {
	t.Helper()
	var failed *llm.Failed
	if !errors.As(err, &failed) || failed == nil {
		t.Fatalf("Rule returned the error %v (%T), want a *llm.Failed", err, err)
	}
	if !reflect.DeepEqual(got, segment.Rule{}) {
		t.Errorf("Rule returned the rule %+v next to a *llm.Failed, want the zero rule", got)
	}
	if len(failed.Attempts) != len(consumed) {
		t.Fatalf("Failed.Attempts has %d entries, want %d, one per attempt: %v", len(failed.Attempts), len(consumed), failed.Attempts)
	}
	for i, reply := range consumed {
		attempt := failed.Attempts[i]
		if reply.Err != nil {
			if len(attempt) != 1 || !errors.Is(attempt[0], llm.ErrTruncated) {
				t.Errorf("Failed.Attempts[%d] = %v, want one error that is llm.ErrTruncated: the reply was cut off", i, attempt)
			}
			continue
		}
		reasons := ruleReasons(t, reply.Text)
		if reasons == nil {
			var p segment.Problem
			if len(attempt) != 1 || attempt[0] == nil || errors.As(attempt[0], &p) || errors.Is(attempt[0], llm.ErrTruncated) {
				t.Errorf("Failed.Attempts[%d] = %v, want one error that is neither a segment.Problem nor llm.ErrTruncated: the reply did not decode", i, attempt)
			}
			continue
		}
		if len(attempt) != len(reasons) {
			t.Errorf("Failed.Attempts[%d] = %v, want the %d problems of segment.Validate, %v", i, attempt, len(reasons), reasons)
			continue
		}
		for j, want := range reasons {
			var p segment.Problem
			if !errors.As(attempt[j], &p) || p != want {
				t.Errorf("Failed.Attempts[%d][%d] = %v, want the segment.Problem %+v", i, j, attempt[j], want)
			}
		}
	}
}

// checkRuleCalls fails unless Rule made exactly the calls of want, all of them to GenerateRule,
// each with the brief and with segment.Schema of the allowed values.
func checkRuleCalls(t *testing.T, c *llm.Scripted, want []ruleCall) {
	t.Helper()
	if len(c.ContentRequests) != 0 {
		t.Errorf("Rule called StreamContent %d times, want calls to GenerateRule only", len(c.ContentRequests))
	}
	if len(c.RuleRequests) != len(want) {
		t.Fatalf("Rule called GenerateRule %d times, want %d", len(c.RuleRequests), len(want))
	}
	schema := segment.Schema(ruleAllowed)
	for i, w := range want {
		req := c.RuleRequests[i]
		if req.Brief != ruleBrief {
			t.Errorf("call %d: Brief = %q, want the brief as it was given, %q", i+1, req.Brief, ruleBrief)
		}
		if !reflect.DeepEqual(req.Schema, schema) {
			t.Errorf("call %d: Schema = %v, want segment.Schema of the allowed values, %v", i+1, req.Schema, schema)
		}
		if req.MaxTokens != w.maxTokens {
			t.Errorf("call %d: MaxTokens = %d, want %d", i+1, req.MaxTokens, w.maxTokens)
		}
		if req.Rejected != w.rejected {
			t.Errorf("call %d: Rejected = %q, want %q", i+1, req.Rejected, w.rejected)
		}
		if w.rejected == "" {
			if len(req.Feedback) != 0 {
				t.Errorf("call %d: Feedback = %q, want none: no invalid reply came before", i+1, req.Feedback)
			}
			continue
		}
		reasons := ruleReasons(t, w.rejected)
		if reasons == nil {
			if len(req.Feedback) != 1 || req.Feedback[0] == "" {
				t.Errorf("call %d: Feedback = %q, want one sentence: the rejected reply did not decode", i+1, req.Feedback)
			}
			continue
		}
		messages := make([]string, len(reasons))
		for j, p := range reasons {
			messages[j] = p.Message
		}
		if !slices.Equal(req.Feedback, messages) {
			t.Errorf("call %d: Feedback = %q, want the messages of segment.Validate in its order, %q", i+1, req.Feedback, messages)
		}
	}
}

// Spec: valid on the first attempt.
func TestRuleAcceptsAValidFirstReply(t *testing.T) {
	tests := []ruleScenario{
		{
			name:    "the rule is returned after one call, which has no Rejected, no Feedback and MaxTokens",
			replies: []llm.Reply{{Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}},
		},
		{
			name:    "a valid rule that names unmapped parts of the brief is accepted as it is",
			replies: []llm.Reply{{Text: ruleValidWithUnmapped}},
			calls:   []ruleCall{{"", llm.MaxTokens}},
		},
	}
	for _, sc := range tests {
		t.Run(sc.name, sc.run)
	}
}

// Spec: invalid then valid, and the second call's feedback contains the validator's message.
func TestRuleRetriesAnInvalidReplyWithItsReasonsAsFeedback(t *testing.T) {
	if n := len(ruleReasons(t, ruleTwoProblems)); n != 2 {
		t.Fatalf("fixture ruleTwoProblems has %d problems, want 2", n)
	}
	tests := []ruleScenario{
		{
			name:    "a rule the validator refuses: the second call carries the reply and the validator's message",
			replies: []llm.Reply{{Text: ruleUnknownField}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleUnknownField, llm.MaxTokens}},
		},
		{
			name:    "a rule with two problems: the feedback holds both messages, in the validator's order",
			replies: []llm.Reply{{Text: ruleTwoProblems}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleTwoProblems, llm.MaxTokens}},
		},
		{
			name:    "a reply that is not JSON: the second call carries the reply and one sentence",
			replies: []llm.Reply{{Text: ruleNotJSON}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleNotJSON, llm.MaxTokens}},
		},
		{
			name:    "JSON that does not decode into a rule: the second call carries the reply and one sentence",
			replies: []llm.Reply{{Text: ruleWrongShape}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleWrongShape, llm.MaxTokens}},
		},
		{
			name:    "valid on the third attempt: the feedback holds the reasons of the latest invalid reply only",
			replies: []llm.Reply{{Text: ruleUnknownField}, {Text: ruleTwoProblems}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleUnknownField, llm.MaxTokens}, {ruleTwoProblems, llm.MaxTokens}},
		},
		{
			name:    "a reply that does not decode after a refused rule: one sentence, without the earlier messages",
			replies: []llm.Reply{{Text: ruleCityNotAllowed}, {Text: ruleNotJSON}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleCityNotAllowed, llm.MaxTokens}, {ruleNotJSON, llm.MaxTokens}},
		},
		{
			name:    "a refused rule after a reply that does not decode: the validator's messages, without the earlier sentence",
			replies: []llm.Reply{{Text: ruleNotJSON}, {Text: ruleDaysOutOfRange}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleNotJSON, llm.MaxTokens}, {ruleDaysOutOfRange, llm.MaxTokens}},
		},
	}
	for _, sc := range tests {
		t.Run(sc.name, sc.run)
	}
}

// Spec: three invalid attempts return a failure that lists each reason.
//
// A valid reply waits fourth in every queue: Rule must not ask for it.
func TestRuleFailsAfterThreeInvalidReplies(t *testing.T) {
	tests := []ruleScenario{
		{
			name:    "three rules the validator refuses, each for its own reason",
			replies: []llm.Reply{{Text: ruleUnknownField}, {Text: ruleCityNotAllowed}, {Text: ruleDaysOutOfRange}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleUnknownField, llm.MaxTokens}, {ruleCityNotAllowed, llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "the same invalid rule three times is three attempts",
			replies: []llm.Reply{{Text: ruleNoConditions}, {Text: ruleNoConditions}, {Text: ruleNoConditions}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleNoConditions, llm.MaxTokens}, {ruleNoConditions, llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "an attempt with two problems lists both, in the validator's order",
			replies: []llm.Reply{{Text: ruleTwoProblems}, {Text: ruleUnknownField}, {Text: ruleTwoProblems}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleTwoProblems, llm.MaxTokens}, {ruleUnknownField, llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "three replies that do not decode: each attempt is one error that is not a segment.Problem",
			replies: []llm.Reply{{Text: ruleNotJSON}, {Text: ruleWrongShape}, {Text: ruleNotJSON}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleNotJSON, llm.MaxTokens}, {ruleWrongShape, llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "replies that do not decode around a refused rule: each attempt keeps its own kind of reason",
			replies: []llm.Reply{{Text: ruleNotJSON}, {Text: ruleDaysOutOfRange}, {Text: ruleWrongShape}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleNotJSON, llm.MaxTokens}, {ruleDaysOutOfRange, llm.MaxTokens}},
			failed:  true,
		},
	}
	for _, sc := range tests {
		t.Run(sc.name, sc.run)
	}
}

// Spec: truncated output is retried once, and the retry asks for a larger max_tokens.
func TestRuleRetriesACutOffReplyOnceWithTwiceMaxTokens(t *testing.T) {
	tests := []ruleScenario{
		{
			name:    "cut off, then valid: the retry asks for twice MaxTokens and, like the call that was cut off, has no Rejected and no Feedback",
			replies: []llm.Reply{ruleCutOff, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {"", 2 * llm.MaxTokens}},
		},
		{
			name:    "an ErrTruncated the Client wrapped is a reply that was cut off",
			replies: []llm.Reply{ruleCutOffWrapped, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {"", 2 * llm.MaxTokens}},
		},
		{
			name:    "invalid, cut off, valid: the retry carries the Rejected and Feedback of the call that was cut off, not the partial reply",
			replies: []llm.Reply{{Text: ruleUnknownField}, ruleCutOff, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleUnknownField, llm.MaxTokens}, {ruleUnknownField, 2 * llm.MaxTokens}},
		},
		{
			name:    "cut off, invalid, valid: MaxTokens stays doubled in the later call",
			replies: []llm.Reply{ruleCutOff, {Text: ruleCityNotAllowed}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {"", 2 * llm.MaxTokens}, {ruleCityNotAllowed, 2 * llm.MaxTokens}},
		},
		{
			name:    "cut off, invalid, invalid: the reply that was cut off is one of the three attempts",
			replies: []llm.Reply{ruleCutOff, {Text: ruleUnknownField}, {Text: ruleDaysOutOfRange}, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {"", 2 * llm.MaxTokens}, {ruleUnknownField, 2 * llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "invalid, invalid, cut off: no attempt is left, so there is no retry",
			replies: []llm.Reply{{Text: ruleUnknownField}, {Text: ruleCityNotAllowed}, ruleCutOff, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleUnknownField, llm.MaxTokens}, {ruleCityNotAllowed, llm.MaxTokens}},
			failed:  true,
		},
	}
	for _, sc := range tests {
		t.Run(sc.name, sc.run)
	}
}

// Spec: a second truncation returns a failure, with attempts left or not.
//
// A valid reply waits at the end of every queue: Rule must not ask for it.
func TestRuleFailsOnASecondCutOffReply(t *testing.T) {
	tests := []ruleScenario{
		{
			name:    "cut off twice in a row: the loop ends after two attempts, with one left",
			replies: []llm.Reply{ruleCutOff, ruleCutOff, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {"", 2 * llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "cut off twice in a row, the errors wrapped by the Client",
			replies: []llm.Reply{ruleCutOffWrapped, ruleCutOffWrapped, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {"", 2 * llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "invalid, cut off, cut off: the second truncation is the last attempt",
			replies: []llm.Reply{{Text: ruleUnknownField}, ruleCutOff, ruleCutOff, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {ruleUnknownField, llm.MaxTokens}, {ruleUnknownField, 2 * llm.MaxTokens}},
			failed:  true,
		},
		{
			name:    "cut off, invalid, cut off: the two need not be in a row",
			replies: []llm.Reply{ruleCutOff, {Text: ruleCityNotAllowed}, ruleCutOff, {Text: ruleValid}},
			calls:   []ruleCall{{"", llm.MaxTokens}, {"", 2 * llm.MaxTokens}, {ruleCityNotAllowed, 2 * llm.MaxTokens}},
			failed:  true,
		},
	}
	for _, sc := range tests {
		t.Run(sc.name, sc.run)
	}
}

// checkRuleEndsOnClientError scripts clientErr at each point of the loop and fails unless Rule
// returns an error that errors.Is finds as target, that is not a *llm.Failed, and calls no more.
func checkRuleEndsOnClientError(t *testing.T, clientErr, target error) {
	t.Helper()
	tests := []struct {
		name   string
		before []llm.Reply
	}{
		{"on the first call", nil},
		{"after one invalid reply", []llm.Reply{{Text: ruleUnknownField}}},
		{"after two invalid replies, on the last attempt", []llm.Reply{{Text: ruleUnknownField}, {Text: ruleNotJSON}}},
		{"after a reply that was cut off", []llm.Reply{ruleCutOff}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// The failing call carries a valid rule as its text and a valid reply waits behind
			// it: the error ends the loop whatever came with it, and nothing is asked again.
			replies := append(slices.Clone(tc.before), llm.Reply{Text: ruleValid, Err: clientErr}, llm.Reply{Text: ruleValid})
			c := &llm.Scripted{Replies: replies}
			_, err := llm.Rule(context.Background(), c, ruleBrief, ruleAllowed)
			if !errors.Is(err, target) {
				t.Fatalf("Rule returned the error %v, want one that errors.Is finds as %v", err, target)
			}
			var failed *llm.Failed
			if errors.As(err, &failed) {
				t.Errorf("Rule returned a *llm.Failed, want the Client's error: it is not an attempt")
			}
			if got, want := len(c.RuleRequests), len(tc.before)+1; got != want {
				t.Errorf("Rule called the Client %d times, want %d: the error ends the loop at once", got, want)
			}
		})
	}
}

// Spec: a refusal is not retried.
func TestRuleDoesNotRetryARefusal(t *testing.T) {
	t.Run("ErrRefused", func(t *testing.T) {
		checkRuleEndsOnClientError(t, llm.ErrRefused, llm.ErrRefused)
	})
	t.Run("ErrRefused wrapped by the Client", func(t *testing.T) {
		checkRuleEndsOnClientError(t, fmt.Errorf("%w: stop_reason refusal", llm.ErrRefused), llm.ErrRefused)
	})
}

// Spec: a transport error surfaces without consuming an attempt.
func TestRuleReturnsATransportErrorWithoutCountingAnAttempt(t *testing.T) {
	t.Run("ErrUnavailable", func(t *testing.T) {
		checkRuleEndsOnClientError(t, llm.ErrUnavailable, llm.ErrUnavailable)
	})
	t.Run("ErrUnavailable wrapped by the Client", func(t *testing.T) {
		checkRuleEndsOnClientError(t, fmt.Errorf("%w: status 529", llm.ErrUnavailable), llm.ErrUnavailable)
	})
	t.Run("an error that is none of the package's", func(t *testing.T) {
		other := errors.New("connection reset by peer")
		checkRuleEndsOnClientError(t, other, other)
	})
}

// Spec: cancelling the context stops the loop. Here the context is done before the first call.
func TestRuleDoesNotCallTheClientWhenTheContextIsDone(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	expired, stop := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer stop()

	tests := []struct {
		name string
		ctx  context.Context
		want error
	}{
		{"cancelled before the first call", cancelled, context.Canceled},
		{"deadline passed before the first call", expired, context.DeadlineExceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := &llm.Scripted{Replies: []llm.Reply{{Text: ruleValid}}}
			_, err := llm.Rule(tc.ctx, c, ruleBrief, ruleAllowed)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Rule returned the error %v, want the error of the context, %v", err, tc.want)
			}
			if len(c.RuleRequests) != 0 {
				t.Errorf("Rule called the Client %d times, want no call: the context was done", len(c.RuleRequests))
			}
		})
	}
}

// cancellingClient cancels the loop's context during every call. Scripted does not look at
// ctx, so this is the only way to cancel between two calls.
type cancellingClient struct {
	*llm.Scripted
	cancel context.CancelFunc
}

func (c cancellingClient) GenerateRule(ctx context.Context, req llm.RuleRequest) (string, error) {
	text, err := c.Scripted.GenerateRule(ctx, req)
	c.cancel()
	return text, err
}

// Spec: cancelling the context stops the loop. Here it is cancelled during a call whose reply
// would otherwise be retried.
func TestRuleStopsWhenTheContextIsCancelledDuringACall(t *testing.T) {
	tests := []struct {
		name  string
		reply llm.Reply
	}{
		{"during a call that returned a rule the validator refuses", llm.Reply{Text: ruleUnknownField}},
		{"during a call that returned a reply that does not decode", llm.Reply{Text: ruleNotJSON}},
		{"during a call that was cut off", ruleCutOff},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			// A valid reply waits second: Rule must not ask for it.
			s := &llm.Scripted{Replies: []llm.Reply{tc.reply, {Text: ruleValid}}}
			_, err := llm.Rule(ctx, cancellingClient{s, cancel}, ruleBrief, ruleAllowed)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Rule returned the error %v, want the error of the context, %v", err, context.Canceled)
			}
			if len(s.RuleRequests) != 1 {
				t.Errorf("Rule called the Client %d times, want 1: the context was cancelled during the first call", len(s.RuleRequests))
			}
		})
	}
}
