package content

import (
	_ "embed"
	"html/template"
	"regexp"
	"strings"
)

// The layout is a placeholder. Item 15 replaces the file with the layout of the design
// handoff, and this code stays.
//
//go:embed email.html
var layoutHTML string

var layout = template.Must(template.New("email").Parse(layoutHTML))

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
	err := layout.Execute(&html, map[string]any{"Subject": subject, "Paragraphs": paragraphs})
	return html.String(), err
}
