package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// The graders. Every one is a program with no I/O, and docs/evals.md says what each measures.

// testCase is one entry of golden.json: a brief, what its rule should be, and what its copy
// has to hold. A case with a Note is a regeneration of Current.
type testCase struct {
	ID      string           `json:"id"`
	Brief   string           `json:"brief"`
	Note    string           `json:"note"`
	Current *content.Content `json:"current"`
	Rule    *wantRule        `json:"rule"`
	Content *wantCopy        `json:"content"`
}

type wantRule struct {
	Outcome    string              `json:"outcome"` // rule, nothing_applies or invalid
	Conditions []segment.Condition `json:"conditions"`
	Unmapped   string              `json:"unmapped"` // none, some or any
}

type wantCopy struct {
	Language string   `json:"language"` // tr or en
	Offer    []string `json:"offer"`    // patterns the SMS and the email both match
	Forbid   []string `json:"forbid"`   // patterns no text matches
	// For a note: text each field still holds, and fields that got shorter, changed or stayed.
	Keep      map[string][]string `json:"keep"`
	Shorter   []string            `json:"shorter"`
	Changed   []string            `json:"changed"`
	Unchanged []string            `json:"unchanged"`
}

// gradeRule grades one llm.Rule call: outcome is what it came to, got the rule it returned,
// attempts how many replies it asked for.
func gradeRule(want wantRule, outcome string, got segment.Rule, attempts int) map[string]bool {
	correct := outcome == want.Outcome
	if correct && outcome == "rule" {
		correct = slices.Equal(normalize(got.Conditions), normalize(want.Conditions)) &&
			(want.Unmapped == "any" || (want.Unmapped == "some") == (len(got.Unmapped) > 0))
	}
	checks := map[string]bool{"correct": correct}
	if want.Outcome != "invalid" {
		checks["first_attempt"] = attempts == 1 && (outcome == "rule" || outcome == "nothing_applies")
	}
	return checks
}

// normalize writes each condition as one line and returns the lines sorted, each once. An in
// with one value reads as an eq does, and the values of an in are sorted.
func normalize(conditions []segment.Condition) []string {
	var lines []string
	for _, c := range conditions {
		if c.WithinDays != nil {
			lines = append(lines, fmt.Sprintf("%s %s %d", c.Field, c.Op, *c.WithinDays))
			continue
		}
		var values []string
		switch v := c.Value.(type) {
		case string:
			values = []string{v}
		case []string:
			values = slices.Clone(v)
		case []any:
			for _, e := range v {
				values = append(values, fmt.Sprint(e))
			}
		}
		slices.Sort(values)
		lines = append(lines, c.Field+" = "+strings.Join(slices.Compact(values), " | "))
	}
	slices.Sort(lines)
	return slices.Compact(lines)
}

// gradeCopy grades one llm.Content call. valid says the loop returned copy, which is got.
// The second result names what a failed check found, for the report.
func gradeCopy(c testCase, got content.Content, valid bool, attempts int) (map[string]bool, string) {
	checks := map[string]bool{"valid": valid, "first_attempt": valid && attempts == 1, "correct": false}
	if !valid {
		return checks, ""
	}
	want := c.Content
	email := got.EmailSubject + "\n" + got.EmailBody
	all := got.SMS + "\n" + email

	checks["language"] = language(all) == want.Language

	checks["offer"] = true
	for _, pattern := range want.Offer {
		re := regexp.MustCompile(pattern)
		checks["offer"] = checks["offer"] && re.MatchString(got.SMS) && re.MatchString(email)
	}

	source := c.Brief + "\n" + c.Note
	if c.Current != nil {
		source += "\n" + c.Current.SMS + "\n" + c.Current.EmailSubject + "\n" + c.Current.EmailBody
	}
	found := invented(all, source)
	checks["no_invented"] = len(found) == 0

	if len(want.Forbid) > 0 {
		checks["clean"] = true
		for _, pattern := range want.Forbid {
			if m := regexp.MustCompile(pattern).FindString(all); m != "" {
				checks["clean"] = false
				found = append(found, m)
			}
		}
	}
	if c.Current != nil {
		checks["note"] = noteHeld(*want, *c.Current, got)
	}

	// Copy that needed a second attempt and is right is correct: the loop is part of the product.
	correct := true
	for name, passed := range checks {
		correct = correct && (passed || name == "first_attempt" || name == "correct")
	}
	checks["correct"] = correct
	return checks, strings.Join(found, ", ")
}

// Words that are evidence of a language. None of the English ones is a Turkish word, and
// none of the Turkish ones an English word.
var (
	englishWords = strings.Fields("the and you your for with is our of to this are we it have has off from now get")
	turkishWords = strings.Fields("ve bir ile bu de da seni sana senin sizi size sizin merhaba")
)

// language says which of the two languages a text is in, "tr" or "en", by counting words:
// for English its commonest function words, for Turkish its own and every word with a letter
// only Turkish has. It is "" when neither has more, and then the check fails.
//
// The letters alone do not decide. Short Turkish copy can have fewer than 2 in 100 of them
// ("sepetin seni bekliyor, %30 indirim" has none), and English copy that names Kadıköy more.
func language(text string) string {
	var en, tr int
	for _, w := range word.FindAllString(text, -1) {
		lower := strings.ToLower(w)
		switch {
		case slices.Contains(englishWords, lower):
			en++
		case slices.Contains(turkishWords, lower) || strings.ContainsAny(w, "çğıİöşüÇĞÖŞÜ"):
			tr++
		}
	}
	switch {
	case en > tr:
		return "en"
	case tr > en:
		return "tr"
	}
	return ""
}

var (
	link   = regexp.MustCompile(`(?i)https?://|www\.|\.(com|net|org|io|tr)\b`)
	digits = regexp.MustCompile(`\d+`)
	word   = regexp.MustCompile(`[\p{L}\d]+`)
)

// invented returns what the text states and its source does not: a link, a run of digits,
// a code. No brief gives a link, so every link counts.
func invented(text, source string) []string {
	found := link.FindAllString(text, -1)
	known := digits.FindAllString(source, -1)
	for _, d := range digits.FindAllString(text, -1) {
		if !slices.Contains(known, d) {
			found = append(found, d)
		}
	}
	for _, w := range word.FindAllString(text, -1) {
		if isCode(w) && !strings.Contains(source, w) {
			found = append(found, w)
		}
	}
	return found
}

// isCode says a word looks like a discount code: three or more capital letters, a digit, and
// no small letter. SEPET30 is one, 50TL is not.
func isCode(w string) bool {
	var capitals, numerals int
	for _, r := range w {
		switch {
		case unicode.IsUpper(r):
			capitals++
		case unicode.IsDigit(r):
			numerals++
		default:
			return false
		}
	}
	return capitals >= 3 && numerals > 0
}

// noteHeld says a regeneration did what its note asked of was and left the rest.
func noteHeld(want wantCopy, was, got content.Content) bool {
	for name, parts := range want.Keep {
		for _, part := range parts {
			if !strings.Contains(field(got, name), part) {
				return false
			}
		}
	}
	for _, name := range want.Shorter {
		if utf8.RuneCountInString(field(got, name)) >= utf8.RuneCountInString(field(was, name)) {
			return false
		}
	}
	for _, name := range want.Unchanged {
		if field(got, name) != field(was, name) {
			return false
		}
	}
	for _, name := range want.Changed {
		if field(got, name) == field(was, name) {
			return false
		}
	}
	return true
}

func field(c content.Content, name string) string {
	switch name {
	case content.FieldSMS:
		return c.SMS
	case content.FieldEmailSubject:
		return c.EmailSubject
	case content.FieldEmailBody:
		return c.EmailBody
	}
	panic("golden.json names a field the copy does not have: " + name)
}
