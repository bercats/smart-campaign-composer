package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// scenarioBrief returns the ready-made brief of the scenario with this label.
func scenarioBrief(t *testing.T, label string) string {
	t.Helper()
	for _, s := range llm.Scenarios {
		if s.Label == label {
			return s.Brief
		}
	}
	t.Fatalf("no scenario is labelled %q", label)
	return ""
}

// Every rule the demo writes is valid where İstanbul exists, with or without a marker, and
// only the "not applied" scenario leaves a part of the brief out.
func TestDemoRulesAreValid(t *testing.T) {
	allowed := segment.Values{"city": {"Ankara", "İstanbul"}}
	briefs := map[string]string{"no marker": "anything at all"}
	for _, s := range llm.Scenarios {
		briefs[s.Label] = s.Brief
	}
	for name, b := range briefs {
		text, err := (&llm.Demo{}).GenerateRule(context.Background(), llm.RuleRequest{Brief: b})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var rule segment.Rule
		if err := json.Unmarshal([]byte(text), &rule); err != nil {
			t.Fatalf("%s: the reply is not a rule: %v", name, err)
		}
		if problems := segment.Validate(rule, allowed); len(problems) != 0 {
			t.Errorf("%s: the rule is refused: %v", name, problems)
		}
		if want := name == "Part of the brief can't be applied"; want != (len(rule.Unmapped) > 0) {
			t.Errorf("%s: unmapped is %q", name, rule.Unmapped)
		}
	}
}

// The copy streams in pieces that join to the reply. The two message scenarios write an SMS
// that is too long for any first name: one until it gets feedback, the other every time.
func TestDemoContentScenarios(t *testing.T) {
	for name, tc := range map[string]struct {
		brief               string
		longFirst, longNext bool
	}{
		"no marker":      {"anything at all", false, false},
		"second attempt": {scenarioBrief(t, "Messages need a second attempt"), true, false},
		"three failures": {scenarioBrief(t, "Messages fail three times"), true, true},
	} {
		for _, attempt := range []struct {
			feedback []string
			long     bool
		}{{nil, tc.longFirst}, {[]string{"The SMS is too long."}, tc.longNext}} {
			var pieces []string
			text, err := (&llm.Demo{}).StreamContent(context.Background(),
				llm.ContentRequest{Brief: tc.brief, Feedback: attempt.feedback},
				func(piece string) { pieces = append(pieces, piece) })
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if len(pieces) < 2 || strings.Join(pieces, "") != text {
				t.Fatalf("%s: %d pieces do not join to the reply", name, len(pieces))
			}
			var content struct {
				SMS          string `json:"sms"`
				EmailSubject string `json:"email_subject"`
				EmailBody    string `json:"email_body"`
			}
			if err := json.Unmarshal([]byte(text), &content); err != nil || content.EmailSubject == "" || content.EmailBody == "" {
				t.Fatalf("%s: the reply is not the three texts: %v, %+v", name, err, content)
			}
			// With a one-letter name in place of the variable.
			n := utf8.RuneCountInString(strings.ReplaceAll(content.SMS, "{{first_name}}", "A"))
			if attempt.long != (n > 160) {
				t.Errorf("%s, feedback %v: the SMS is %d characters, want over 160: %v", name, attempt.feedback, n, attempt.long)
			}
		}
	}
}

// A cancelled context stops the demo's waiting.
func TestDemoStopsWhenTheContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	demo := &llm.Demo{Delay: 1 << 40} // about 18 minutes: the test would hang if it waited
	if _, err := demo.GenerateRule(ctx, llm.RuleRequest{}); !errors.Is(err, context.Canceled) {
		t.Errorf("GenerateRule: want context.Canceled, got %v", err)
	}
	if _, err := demo.StreamContent(ctx, llm.ContentRequest{}, func(string) {}); !errors.Is(err, context.Canceled) {
		t.Errorf("StreamContent: want context.Canceled, got %v", err)
	}
}
