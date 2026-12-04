package llm_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/llm"
)

// The loop itself is guarded by the locked tests of Rule, which runs on the same code. These
// tests are about what Content adds: the copy's validator, the note with the copy it is
// about, and the events.

const (
	copyValid   = `{"sms":"Selam {{first_name}}!","email_subject":"Sepetin seni bekliyor","email_body":"Merhaba {{first_name}},\n\nGörüşmek üzere!"}`
	copyUnknown = `{"sms":"Selam {{last_name}}!","email_subject":"Sepetin seni bekliyor","email_body":"Merhaba"}`
)

// saved is the copy as the campaign has it, with a marketer's edit in it.
var saved = content.Content{SMS: "{{first_name}}, kod SEPET30", EmailSubject: "Konu", EmailBody: "Gövde"}

// copyTooLong is 161 characters for a first name of 4, and fits for none.
var copyTooLong = `{"sms":"{{first_name}}` + strings.Repeat("a", 157) + `","email_subject":"Sepetin seni bekliyor","email_body":"Merhaba"}`

// trace runs Content on the script and returns what it returned with a line per event: the
// attempts, the fields of the draft as runs, and the codes of each rejection.
func trace(t *testing.T, c *llm.Scripted) (content.Content, []string, error) {
	t.Helper()
	var events []string
	got, err := llm.Content(context.Background(), c, "the brief", "Shorter", &saved, "Ayşe", func(e llm.Event) {
		line := fmt.Sprintf("attempt %d", e.Attempt)
		switch {
		case e.Text != "":
			line = fmt.Sprintf("draft %d %s", e.Attempt, e.Field)
		case e.Rejected != nil:
			line = fmt.Sprintf("rejected %d", e.Attempt)
			for _, reason := range e.Rejected {
				var p content.Problem
				switch {
				case errors.As(reason, &p):
					line += fmt.Sprintf(" %s:%s", p.Field, p.Code)
				case errors.Is(reason, llm.ErrTruncated):
					line += " truncated"
				default:
					line += " undecodable"
				}
			}
		}
		if len(events) == 0 || events[len(events)-1] != line {
			events = append(events, line)
		}
	})
	return got, events, err
}

func TestContentAcceptsValidCopyAndReportsItsDraft(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{{Text: copyValid}}}
	got, events, err := trace(t, c)
	want := content.Content{SMS: "Selam {{first_name}}!", EmailSubject: "Sepetin seni bekliyor", EmailBody: "Merhaba {{first_name}},\n\nGörüşmek üzere!"}
	if err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	if want := []string{"attempt 1", "draft 1 sms", "draft 1 email_subject", "draft 1 email_body"}; !slices.Equal(events, want) {
		t.Errorf("events %q, want %q", events, want)
	}
	if len(c.ContentRequests) != 1 {
		t.Fatalf("%d calls, want 1", len(c.ContentRequests))
	}
	if r := c.ContentRequests[0]; r.Brief != "the brief" || r.Note != "Shorter" || r.Rejected != "" || r.Feedback != nil || r.MaxTokens != llm.MaxTokens {
		t.Errorf("the first request: %+v", r)
	}
	if r := c.ContentRequests[0]; r.Current == nil || *r.Current != saved {
		t.Errorf("a note travels with the copy it is about, got %+v", r.Current)
	}
}

// Without a note new copy is wanted: the saved copy stays out of the request, so the model
// writes from the brief and not from what is there.
func TestContentWithoutANoteLeavesTheSavedCopyOut(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{{Text: copyValid}}}
	if _, err := llm.Content(context.Background(), c, "the brief", "", &saved, "Ayşe", func(llm.Event) {}); err != nil {
		t.Fatal(err)
	}
	if r := c.ContentRequests[0]; r.Current != nil || r.Note != "" {
		t.Errorf("the request: note %q, current %+v", r.Note, r.Current)
	}
}

// Copy the validator refuses goes back with the validator's own sentence, and the page hears
// why before the next attempt begins.
func TestContentRetriesWithTheValidatorsMessage(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{{Text: copyTooLong}, {Text: copyValid}}}
	got, events, err := trace(t, c)
	if err != nil || got.SMS != "Selam {{first_name}}!" {
		t.Fatalf("got %+v, %v", got, err)
	}
	want := []string{
		"attempt 1", "draft 1 sms", "draft 1 email_subject", "draft 1 email_body", "rejected 1 sms:too_long",
		"attempt 2", "draft 2 sms", "draft 2 email_subject", "draft 2 email_body",
	}
	if !slices.Equal(events, want) {
		t.Errorf("events %q, want %q", events, want)
	}
	var refused content.Content
	refused.SMS = "{{first_name}}" + strings.Repeat("a", 157)
	refused.EmailSubject, refused.EmailBody = "Sepetin seni bekliyor", "Merhaba"
	problems := content.Validate(refused, "Ayşe")
	if len(problems) != 1 || len(c.ContentRequests) != 2 {
		t.Fatalf("%d problems and %d calls, want 1 and 2", len(problems), len(c.ContentRequests))
	}
	if r := c.ContentRequests[1]; r.Rejected != copyTooLong || !slices.Equal(r.Feedback, []string{problems[0].Message}) || r.Note != "Shorter" {
		t.Errorf("the second request: rejected %.30q, feedback %q, note %q", r.Rejected, r.Feedback, r.Note)
	}
	if r := c.ContentRequests[1]; r.Current == nil || *r.Current != saved {
		t.Errorf("a retry still carries the saved copy, got %+v", r.Current)
	}
}

// After three refused replies the failure lists each attempt's reasons. The page hears of the
// first two rejections only: no attempt follows the third.
// As for the rule: copy that holds \u0000 passes content.Validate and cannot be saved.
func TestContentAsksAgainForAReplyThatCannotBeStored(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{
		{Text: `{"sms":"Selam\u0000 {{first_name}}!","email_subject":"Konu","email_body":"Merhaba"}`},
		{Text: copyValid},
	}}
	got, events, err := trace(t, c)
	if err != nil || got.SMS != "Selam {{first_name}}!" {
		t.Fatalf("want the second reply's copy, got %+v, %v", got, err)
	}
	if !slices.Contains(events, "rejected 1 undecodable") || len(c.ContentRequests) != 2 || len(c.ContentRequests[1].Feedback) != 1 {
		t.Fatalf("want a second call that carries one reason, got events %q and %d calls", events, len(c.ContentRequests))
	}
}

func TestContentFailsAfterThreeRefusedReplies(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{{Text: copyTooLong}, {Text: "not JSON"}, {Text: copyUnknown}}}
	got, events, err := trace(t, c)
	var failed *llm.Failed
	if !errors.As(err, &failed) || got != (content.Content{}) || len(failed.Attempts) != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}
	var last content.Problem
	if len(failed.Attempts[2]) != 1 || !errors.As(failed.Attempts[2][0], &last) || last.Code != content.UnknownVariable || last.Field != content.FieldSMS {
		t.Errorf("the last attempt's reasons: %v", failed.Attempts[2])
	}
	want := []string{
		"attempt 1", "draft 1 sms", "draft 1 email_subject", "draft 1 email_body", "rejected 1 sms:too_long",
		"attempt 2", "rejected 2 undecodable",
		"attempt 3", "draft 3 sms", "draft 3 email_subject", "draft 3 email_body",
	}
	if !slices.Equal(events, want) {
		t.Errorf("events %q, want %q", events, want)
	}
}

// A reply that was cut off is told to the page like a rejection, and its part is the draft.
func TestContentRetriesACutOffReplyWithMoreTokens(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{{Text: `{"sms":"Selam {{fi`, Err: llm.ErrTruncated}, {Text: copyValid}}}
	_, events, err := trace(t, c)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"attempt 1", "draft 1 sms", "rejected 1 truncated", "attempt 2", "draft 2 sms", "draft 2 email_subject", "draft 2 email_body"}
	if !slices.Equal(events, want) {
		t.Errorf("events %q, want %q", events, want)
	}
	if len(c.ContentRequests) != 2 || c.ContentRequests[1].MaxTokens != 2*llm.MaxTokens {
		t.Errorf("the retry asks for %d tokens, want %d", c.ContentRequests[len(c.ContentRequests)-1].MaxTokens, 2*llm.MaxTokens)
	}
}

// The demo's two message scenarios produce their states through the real validator: a second
// attempt that is accepted, and three that are not.
func TestDemoMessageScenariosThroughTheLoop(t *testing.T) {
	run := func(label string) (content.Content, error) {
		return llm.Content(context.Background(), &llm.Demo{}, scenarioBrief(t, label), "", nil, "Abdurrahman Muhammed", func(llm.Event) {})
	}
	if got, err := run("Messages need a second attempt"); err != nil || got.SMS == "" {
		t.Errorf("second attempt: %+v, %v", got, err)
	}
	var failed *llm.Failed
	if _, err := run("Messages fail three times"); !errors.As(err, &failed) || len(failed.Attempts) != llm.MaxAttempts {
		t.Errorf("three failures: %v", err)
	}
	if got, err := llm.Content(context.Background(), &llm.Demo{}, "no marker", "", nil, "Abdurrahman Muhammed", func(llm.Event) {}); err != nil || got.EmailBody == "" {
		t.Errorf("no marker: %+v, %v", got, err)
	}
}
