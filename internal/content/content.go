// Package content is a campaign's copy: what it may hold, how long it may be, and how a
// recipient's first name gets into it. It does no I/O.
//
// The copy is text that Claude or the marketer wrote. It is never parsed as a template. The
// only thing ever replaced in it is the exact text {{first_name}}.
//
// # Variables
//
// A variable is two opening braces, then any text that holds no brace, then two closing
// braces. {{first_name}}, {{last_name}}, {{ first_name }}, {{.Foo}} and {{}} are variables.
// A text is read from left to right, and a brace belongs to at most one variable.
//
// One variable is known: {{first_name}}, written exactly like that. Every other variable is
// unknown, and so is {{ first_name }} with its spaces.
//
// A brace that belongs to no variable is malformed: both braces of {first_name}, all three of
// {{first_name}, and the outer two of {{{first_name}}}, which holds the variable
// {{first_name}} between them.
package content

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The limits of a text as a recipient receives it, in Unicode code points.
const (
	SMSLimit     = 160
	SubjectLimit = 80
)

// The fields of a Content, as a Problem and docs/API.md name them.
const (
	FieldSMS          = "sms"
	FieldEmailSubject = "email_subject"
	FieldEmailBody    = "email_body"
)

// Content is the copy for both channels, as Claude writes it and as a campaign stores it.
type Content struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	// EmailBody is plain text. A blank line separates two paragraphs.
	EmailBody string `json:"email_body"`
}

// Lengths is how long the limited texts are for the recipient with the longest first name,
// in the shape of docs/API.md. The email body has no limit and is not measured.
type Lengths struct {
	SMS          Length `json:"sms"`
	EmailSubject Length `json:"email_subject"`
}

// Length is the length of one text next to its limit, both in Unicode code points.
type Length struct {
	Length int `json:"length"`
	Limit  int `json:"limit"`
}

// Code names the check a Problem failed. The values are the problem codes of docs/API.md.
type Code string

const (
	Required          Code = "required"
	TooLong           Code = "too_long"
	UnknownVariable   Code = "unknown_variable"
	MalformedVariable Code = "malformed_variable"
)

// Problem is one reason the copy is refused.
type Problem struct {
	// Field is the text the problem is in: FieldSMS, FieldEmailSubject or FieldEmailBody.
	Field string
	Code  Code
	// Message is one or two English sentences that say what is wrong and what is allowed. It
	// is shown to the marketer and sent back to Claude as feedback. It is never empty.
	Message string
	// Limit and Actual are set for TooLong: the field's limit, and its length as Measure
	// counts it. For every other code both are 0.
	Limit, Actual int
}

func (p Problem) Error() string { return p.Message }

// Validate returns every problem of the copy, for an audience whose longest first name is
// longestFirstName. An empty result means the copy can be stored, and sent to everyone in
// that audience.
//
// The problems of SMS come first, then those of EmailSubject, then those of EmailBody. A
// problem hides no other: not in another field, and not in the same one.
//
// A field that is empty, or holds only white space as strings.TrimSpace sees it, has one
// problem, Required, and no other.
//
// Every other field has a problem for each of these that applies, in this order:
//
//  1. TooLong, in SMS and in EmailSubject: the Length that Measure reports is above the
//     Limit. Limit and Actual hold those two numbers. EmailBody has no limit and is never
//     TooLong.
//  2. UnknownVariable: one problem for each different unknown variable in the field, in the
//     order in which they first appear. An unknown variable that appears twice in a field is
//     one problem. The Message quotes the variable as it is written.
//  3. MalformedVariable: the field holds a brace that belongs to no variable. It is one
//     problem, however many such braces the field holds.
//
// Variables are looked for in the text as it is written, never in a first name. The known
// variable is allowed in all three fields, and it is not a problem in any. In EmailSubject
// it counts towards the length as it does in SMS.
//
// longestFirstName is the first name with the most code points among the campaign's
// audience. The caller loads it. Validate uses it as it is, an empty one included.
func Validate(c Content, longestFirstName string) []Problem {
	lengths := Measure(c, longestFirstName)
	var problems []Problem
	for _, f := range []struct {
		field, name, text string
		length            *Length // nil for a text without a limit
	}{
		{FieldSMS, "The SMS", c.SMS, &lengths.SMS},
		{FieldEmailSubject, "The email subject", c.EmailSubject, &lengths.EmailSubject},
		{FieldEmailBody, "The email body", c.EmailBody, nil},
	} {
		add := func(p Problem) {
			p.Field = f.field
			problems = append(problems, p)
		}
		if strings.TrimSpace(f.text) == "" {
			add(Problem{Code: Required, Message: f.name + " is empty. Write a text for it."})
			continue
		}
		if l := f.length; l != nil && l.Length > l.Limit {
			withName := ""
			if strings.Contains(f.text, known) {
				withName = " with the longest first name in the audience"
			}
			add(Problem{Code: TooLong, Limit: l.Limit, Actual: l.Length,
				Message: fmt.Sprintf("%s is %d characters%s. The limit is %d.", f.name, l.Length, withName, l.Limit)})
		}
		var unknown []string
		for _, v := range variable.FindAllString(f.text, -1) {
			if v != known && !slices.Contains(unknown, v) {
				unknown = append(unknown, v)
				add(Problem{Code: UnknownVariable, Message: v + " is not a variable you can use. Only " + known + " is available."})
			}
		}
		// Without its variables, the text holds only the braces that belong to none.
		if strings.ContainsAny(variable.ReplaceAllString(f.text, ""), "{}") {
			add(Problem{Code: MalformedVariable,
				// Worded for a brace typed by itself too, not only for a variable that went wrong.
				Message: f.name + " has a { or } outside a variable. Braces are only for " + known + ": remove the brace, or write the variable in full."})
		}
	}
	return problems
}

// known is the whitelist: the one variable Render replaces.
const known = "{{first_name}}"

// variable finds the variables of a text, known or not, from left to right.
var variable = regexp.MustCompile(`\{\{[^{}]*\}\}`)

// Measure returns the length of SMS and of EmailSubject for the recipient with the longest
// first name, each with its limit: SMSLimit and SubjectLimit.
//
// The length of a text is the number of Unicode code points of Render(text,
// longestFirstName). A letter counts as one whatever its size in bytes or in UTF-16: ş is
// one, and so is an emoji that is one code point. An emoji written as several code points,
// such as a flag, counts as that many. Nothing is trimmed, and an unknown variable or a
// malformed brace counts as it is written.
func Measure(c Content, longestFirstName string) Lengths {
	return Lengths{
		SMS:          Length{Length: utf8.RuneCountInString(Render(c.SMS, longestFirstName)), Limit: SMSLimit},
		EmailSubject: Length{Length: utf8.RuneCountInString(Render(c.EmailSubject, longestFirstName)), Limit: SubjectLimit},
	}
}

// Render returns the text as one recipient receives it: every {{first_name}} is replaced
// with firstName.
//
// Only that exact text is replaced. Everything else comes back as it is, byte for byte: an
// unknown variable such as {{last_name}}, {{ first_name }} or {{.Foo}}, a malformed brace,
// and HTML such as <script>. The text is never parsed as a template of any kind.
//
// firstName goes in as it is. It is not escaped, and it is not read again: a first name
// that holds {{first_name}} stays in the result as written. The result is plain text. What
// builds HTML from it does the escaping.
func Render(text, firstName string) string {
	return strings.ReplaceAll(text, known, firstName) // one pass: what it puts in is not read again
}
