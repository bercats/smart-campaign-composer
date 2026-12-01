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
