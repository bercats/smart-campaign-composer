package llm

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bercats/smart-campaign-composer/internal/content"
)

// extract feeds the pieces to a fields and returns what it emitted: the text of each field
// joined, and the order in which the fields were named.
func extract(t *testing.T, pieces []string) (content.Content, []string) {
	t.Helper()
	got := map[string]string{}
	var order []string
	f := &fields{emit: func(field, text string) {
		if text == "" {
			t.Errorf("an empty piece was emitted for %s", field)
		}
		if len(order) == 0 || order[len(order)-1] != field {
			order = append(order, field)
		}
		got[field] += text
	}}
	for _, piece := range pieces {
		f.write(piece)
	}
	return content.Content{SMS: got["sms"], EmailSubject: got["email_subject"], EmailBody: got["email_body"]}, order
}

// decoded is what encoding/json makes of the complete text: what the pieces have to add up to.
func decoded(t *testing.T, text string) content.Content {
	t.Helper()
	var c content.Content
	if err := json.Unmarshal([]byte(text), &c); err != nil {
		t.Fatalf("the text is not the JSON of the copy: %v", err)
	}
	return c
}

// The deltas Claude really sent (item 6's recording): they cut between the two braces of
// {{first_name}} and down to a single letter.
func TestFieldsFromTheRecordedStream(t *testing.T) {
	file, err := os.Open("testdata/content.sse")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var pieces []string
	for lines := bufio.NewScanner(file); lines.Scan(); {
		var event struct {
			Delta struct {
				Text string `json:"text"`
			} `json:"delta"`
		}
		if data, ok := strings.CutPrefix(lines.Text(), "data: "); ok && json.Unmarshal([]byte(data), &event) == nil && event.Delta.Text != "" {
			pieces = append(pieces, event.Delta.Text)
		}
	}
	if len(pieces) < 10 {
		t.Fatalf("the recording holds %d text deltas", len(pieces))
	}
	got, order := extract(t, pieces)
	if want := decoded(t, strings.Join(pieces, "")); got != want || want.SMS == "" || want.EmailBody == "" {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if strings.Join(order, ",") != "sms,email_subject,email_body" {
		t.Errorf("the fields came as %v, want each as one run in the order Claude writes them", order)
	}
}

// Whatever the cut, the pieces add up to the decoded text: inside a key, inside the variable,
// inside every kind of escape, and between the two halves of an emoji written as escapes.
func TestFieldsWithACutAnywhere(t *testing.T) {
	const text = `{ "sms" : "Selam {{first_name}}, \"%30\" a\\b\/c\té \u00e7ok \ud83d\ude00 iyi 😀" ,` +
		`"email_subject":"Sepetin \u0131\u015f\u0131l","ignored":"x","email_body":"Bir\n\n\u0130ki\\u0041 {{first_name}}"}`
	want := decoded(t, text)
	if !strings.Contains(want.SMS, "çok 😀 iyi 😀") || !strings.Contains(want.EmailBody, `\u0041`) {
		t.Fatalf("the fixture does not hold the escapes it is meant to: %+v", want)
	}
	check := func(name string, pieces []string) {
		if got, _ := extract(t, pieces); got != want {
			t.Errorf("%s:\ngot  %+v\nwant %+v", name, got, want)
		}
	}
	var letters []string
	for i, r := range text {
		letters = append(letters, string(r))
		if i > 0 {
			check("cut at byte "+text[:i], []string{text[:i], text[i:]})
		}
	}
	check("one letter at a time", letters)
	check("whole", []string{text})
	if !utf8.ValidString(want.SMS) {
		t.Errorf("the SMS is not valid UTF-8")
	}
}

// A reply that is cut off, or is not the copy at all, yields what could be read and no panic.
func TestFieldsOfAnIncompleteReply(t *testing.T) {
	for text, want := range map[string]content.Content{
		`{"sms":"Selam {{first_na`:      {SMS: "Selam {{first_na"},
		`{"sms":"yarım \u00`:            {SMS: "yarım "},
		`{"sms":"yarım \ud83d`:          {SMS: "yarım "},
		`{"sms":"a","email_sub`:         {SMS: "a"},
		`{"sms":12,"email_subject":"b"`: {EmailSubject: "b"},
		`I cannot write this.`:          {},
		``:                              {},
	} {
		if got, _ := extract(t, []string{text}); got != want {
			t.Errorf("%q: got %+v, want %+v", text, got, want)
		}
	}
}
