package content

import (
	_ "embed"
	"html/template"
	"regexp"
	"strings"
)

// The layout of the design handoff, design/email/email-layout.html, with its placeholders as
// template actions. It has no lang attribute: a campaign has no language field.
//
//go:embed email.html
var layoutHTML string

var layout = template.Must(template.New("email").Parse(layoutHTML))

// The two halves of the handoff's Outlook wrapper, lines 13 and 29 of its layout: a table of
// 600 pixels that only Outlook reads, which is what holds the width there. html/template
// removes every comment from a layout's own text, and this one with it, so the halves reach
// the layout as values. They are text of this code and never of a campaign.
const (
	outlookOpen  template.HTML = `<!--[if mso]><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" align="center"><tr><td><![endif]-->`
	outlookClose template.HTML = `<!--[if mso]></td></tr></table><![endif]-->`
)

// blankLines is what separates two paragraphs: one empty line or more.
var blankLines = regexp.MustCompile(`\n([ \t]*\n)+`)

// Email returns the HTML of one email: the subject and the body as one recipient receives
// them, which is after Render, set into the layout.
//
// Both are plain text. They reach the layout as data of an html/template, so whatever they
// hold is escaped, and text never becomes markup. A blank line in the body separates two
// paragraphs, and a line break inside a paragraph stays a line break.
func Email(subject, body string) (string, error) {
	var paragraphs [][]string // each paragraph as its lines
	for _, paragraph := range blankLines.Split(strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n")), -1) {
		paragraphs = append(paragraphs, strings.Split(paragraph, "\n"))
	}
	var html strings.Builder
	err := layout.Execute(&html, map[string]any{
		"Subject": subject, "Paragraphs": paragraphs, "OutlookOpen": outlookOpen, "OutlookClose": outlookClose,
	})
	return html.String(), err
}
