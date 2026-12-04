package llm_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// A brief whose only audience is a city nobody lives in: the model's honest reply has no
// condition. Asked again, it made one up (purchased in the last 365 days), so Rule must not ask.
func TestRuleDoesNotAskAgainWhenNothingApplies(t *testing.T) {
	model := &llm.Scripted{Replies: []llm.Reply{
		{Text: `{"conditions":[],"unmapped":["users that live in Elazığ"]}`},
		{Text: `{"conditions":[{"field":"purchase","op":"did","value":null,"within_days":365}],"unmapped":["users that live in Elazığ"]}`},
	}}
	rule, err := llm.Rule(context.Background(), model, "a brief", segment.Values{"city": {"Ankara"}})

	var nothing *llm.NothingApplies
	if !errors.As(err, &nothing) || !slices.Equal(nothing.Unmapped, []string{"users that live in Elazığ"}) {
		t.Fatalf("want a NothingApplies that quotes the part, got %v", err)
	}
	if len(rule.Conditions) != 0 || len(model.RuleRequests) != 1 {
		t.Fatalf("want no rule after one call, got %+v after %d calls", rule, len(model.RuleRequests))
	}
}

// Postgres cannot store the character \u0000, and JSON can write it. A reply that holds one is
// asked for again, like any other the database could not take: stored as it is, it would be a
// 500 for the marketer. The reply here has no condition, the shape that ends the loop first.
func TestRuleAsksAgainForAReplyThatCannotBeStored(t *testing.T) {
	model := &llm.Scripted{Replies: []llm.Reply{
		{Text: `{"conditions":[],"unmapped":["premium\u0000 members"]}`},
		{Text: `{"conditions":[{"field":"city","op":"eq","value":"Ankara"}],"unmapped":[]}`},
	}}
	rule, err := llm.Rule(context.Background(), model, "a brief", segment.Values{"city": {"Ankara"}})
	if err != nil || len(rule.Conditions) != 1 {
		t.Fatalf("want the second reply's rule, got %+v, %v", rule, err)
	}
	if len(model.RuleRequests) != 2 || len(model.RuleRequests[1].Feedback) != 1 {
		t.Fatalf("want a second call that carries one reason, got %+v", model.RuleRequests)
	}
}

// Told that its rule selects nobody, the model quotes something to get past: "all our users",
// or the whole brief. That is not the answer above, so it stays an invalid attempt.
func TestRuleTakesNothingAppliesOnlyFromAReplyNobodyPushed(t *testing.T) {
	pushed := `{"conditions":[],"unmapped":["all our users"]}`
	model := &llm.Scripted{Replies: []llm.Reply{{Text: `{"conditions":[],"unmapped":[]}`}, {Text: pushed}, {Text: pushed}}}
	_, err := llm.Rule(context.Background(), model, "a brief", segment.Values{"city": {"Ankara"}})

	var failed *llm.Failed
	if !errors.As(err, &failed) || len(model.RuleRequests) != 3 {
		t.Fatalf("want a Failed after three calls, got %v after %d calls", err, len(model.RuleRequests))
	}
}
