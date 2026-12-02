package content_test

import (
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/content"
)

// The text of an email is data in the layout: markup and template syntax in it come out as
// text. Blank lines make paragraphs, and a line break inside one stays.
func TestEmailEscapesTheTextAndKeepsItsParagraphs(t *testing.T) {
	html, err := content.Email(`%30 <b>indirim</b> & "fırsat"`,
		"Merhaba Ayşe,\r\n\r\n<script>alert(1)</script> {{.Foo}}\n \n\nİlk satır\nİkinci satır\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<title>%30 &lt;b&gt;indirim&lt;/b&gt; &amp; &#34;fırsat&#34;</title>",
		">Merhaba Ayşe,</p>",
		">&lt;script&gt;alert(1)&lt;/script&gt; {{.Foo}}</p>",
		">İlk satır<br>İkinci satır</p>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the email does not hold %q:\n%s", want, html)
		}
	}
	if n := strings.Count(html, "<p "); n != 3 {
		t.Errorf("%d paragraphs, want 3:\n%s", n, html)
	}
	if strings.Contains(html, "<script") || strings.Contains(html, "<b>") {
		t.Errorf("text became markup:\n%s", html)
	}
}

// The Outlook wrapper is a comment, and html/template drops the comments of a layout without
// a word. Each half is in the email once, around the paragraphs, and the same text in a
// subject or a body stays text.
func TestEmailKeepsTheOutlookWrapper(t *testing.T) {
	const (
		open  = `<!--[if mso]><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" align="center"><tr><td><![endif]-->`
		close = `<!--[if mso]></td></tr></table><![endif]-->`
	)
	html, err := content.Email("<!--[if mso]> konu", "İlk\n\n<!--[if mso]><table><![endif]--> son")
	if err != nil {
		t.Fatal(err)
	}
	for _, half := range []string{open, close} {
		if n := strings.Count(html, half); n != 1 {
			t.Errorf("%q is in the email %d times, want 1:\n%s", half, n, html)
		}
	}
	if o, c := strings.Index(html, open), strings.Index(html, close); o > strings.Index(html, "<p ") || c < strings.LastIndex(html, "</p>") {
		t.Errorf("the wrapper is not around the paragraphs:\n%s", html)
	}
	// Two comments are the wrapper's own. A third would be campaign text that became markup.
	if n := strings.Count(html, "<!--"); n != 2 {
		t.Errorf("%d comments, want the wrapper's 2:\n%s", n, html)
	}
	for _, want := range []string{"<title>&lt;!--[if mso]&gt; konu</title>", ">&lt;!--[if mso]&gt;&lt;table&gt;&lt;![endif]--&gt; son</p>"} {
		if !strings.Contains(html, want) {
			t.Errorf("the email does not hold %q:\n%s", want, html)
		}
	}
}
