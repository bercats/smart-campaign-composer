package llm

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/bercats/smart-campaign-composer/internal/content"
)

// Event is one thing Content reports while it runs. Which of the three it is shows in what
// is set.
type Event struct {
	// Attempt is the attempt the event belongs to, from 1 to MaxAttempts. With nothing else
	// set, that attempt begins now.
	Attempt int
	// Field and Text are a piece of the attempt's draft: text to add to the field
	// (content.FieldSMS, content.FieldEmailSubject or content.FieldEmailBody). The draft has
	// not been validated.
	Field, Text string
	// Rejected says why the attempt was not accepted, as its entry of Failed.Attempts does. It
	// is set only when another attempt follows.
	Rejected []error
}

// Content asks c for the copy of the brief until content.Validate accepts it for an audience
// whose longest first name is longestFirstName, and returns that copy.
//
// It is the loop of Rule with the copy in place of the rule: the same attempts, the same
// feedback, and the same answer to a reply that was cut off, to a refusal, to any other error
// and to a ctx that is done. Every call is c.StreamContent with the brief and with note, the
// marketer's wish for this version, which may be empty. A reply is accepted when its text
// decodes with encoding/json into a content.Content, content.Validate reports no problem and
// no text holds the character U+0000, which the database cannot store.
//
// current is the copy as it is saved, or nil when there is none. A note is about that copy,
// so with a note every call carries current too, and "Shorter" means shorter than it is.
// Without a note new copy is wanted, and current is left out.
//
// on hears every Event in the order it happens: an attempt begins, its draft arrives piece
// by piece, and, when it was not accepted and another follows, why.
func Content(ctx context.Context, c Client, brief, note string, current *content.Content, longestFirstName string, on func(Event)) (content.Content, error) {
	if note == "" {
		current = nil
	}
	var accepted content.Content
	err := loop(ctx, "content",
		func(a attempt) (string, error) {
			on(Event{Attempt: a.n})
			draft := fields{emit: func(field, text string) { on(Event{Attempt: a.n, Field: field, Text: text}) }}
			return c.StreamContent(ctx, ContentRequest{Brief: brief, Note: note, Current: current, Rejected: a.rejected, Feedback: a.feedback, MaxTokens: a.maxTokens}, draft.write)
		},
		func(text string, _ attempt) ([]error, error) {
			accepted = content.Content{}
			if json.Unmarshal([]byte(text), &accepted) != nil {
				// A sentence, like a Problem's Message: it is sent back to the model as it is.
				return []error{errors.New("The reply is not the JSON of the three texts.")}, nil
			}
			if strings.ContainsRune(accepted.SMS+accepted.EmailSubject+accepted.EmailBody, 0) {
				return []error{errNUL}, nil
			}
			var reasons []error
			for _, p := range content.Validate(accepted, longestFirstName) {
				reasons = append(reasons, p)
			}
			return reasons, nil
		},
		func(n int, reasons []error) { on(Event{Attempt: n, Rejected: reasons}) })
	if err != nil {
		return content.Content{}, err
	}
	return accepted, nil
}
