// Spec tests of internal/content: work item 7 of docs/PLAN.md, written from the package's doc
// comments before the implementation exists.
//
// A Problem's Message is wording. These tests hold it only to what the contract says: it is
// never empty, and the Message of an unknown variable quotes that variable as it is written.

package content_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bercats/smart-campaign-composer/internal/content"
)

// longName is a first name of 20 code points. The boundary cases are built on that number.
const longName = "Abdurrahman Muhammed"

// shortName is a first name of 4 code points in 5 bytes: ş takes two.
const shortName = "Ayşe"

// checkNames stops a test whose cases are built on the lengths of the two first names when a
// name is not that long.
func checkNames(t *testing.T) {
	t.Helper()
	if n := utf8.RuneCountInString(longName); n != 20 {
		t.Fatalf("fixture: longName is %d code points, the cases are built on 20", n)
	}
	if n, b := utf8.RuneCountInString(shortName), len(shortName); n != 4 || b != 5 {
		t.Fatalf("fixture: shortName is %d code points in %d bytes, the cases are built on 4 in 5", n, b)
	}
}

// lengths is what Measure returns for an SMS and a subject of that many code points. The limits
// are the numbers of docs/CASE.md.
func lengths(sms, subject int) content.Lengths {
	return content.Lengths{
		SMS:          content.Length{Length: sms, Limit: 160},
		EmailSubject: content.Length{Length: subject, Limit: 80},
	}
}

// problem is what a test expects of one content.Problem. Quotes is the text its Message has to
// hold: for an unknown variable, the variable as it is written.
type problem struct {
	Field  string
	Code   content.Code
	Limit  int
	Actual int
	Quotes string
}

// assertProblems compares the whole result of Validate: how many problems, and each one's
// Field, Code, Limit and Actual, in order.
func assertProblems(t *testing.T, got []content.Problem, want []problem) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("Validate returned %d problems, want %d\n got: %#v\nwant: %#v", len(got), len(want), got, want)
		return
	}
	for i, w := range want {
		g := got[i]
		if g.Field != w.Field || g.Code != w.Code || g.Limit != w.Limit || g.Actual != w.Actual {
			t.Errorf("problem %d is {Field: %q, Code: %q, Limit: %d, Actual: %d}, want {Field: %q, Code: %q, Limit: %d, Actual: %d}",
				i, g.Field, g.Code, g.Limit, g.Actual, w.Field, w.Code, w.Limit, w.Actual)
		}
		if g.Message == "" {
			t.Errorf("problem %d (%s, %s) has an empty Message", i, w.Field, w.Code)
		}
		if !strings.Contains(g.Message, w.Quotes) {
			t.Errorf("problem %d (%s, %s): the Message %q does not quote %s", i, w.Field, w.Code, g.Message, w.Quotes)
		}
	}
}

// fields are the three texts of a Content, in the order in which Validate reports them. with
// returns copy that holds text in that field and has no problem in the other two.
var fields = []struct {
	name string
	with func(text string) content.Content
}{
	{content.FieldSMS, func(text string) content.Content {
		return content.Content{SMS: text, EmailSubject: "Kampanya", EmailBody: "Merhaba"}
	}},
	{content.FieldEmailSubject, func(text string) content.Content {
		return content.Content{SMS: "Merhaba", EmailSubject: text, EmailBody: "Merhaba"}
	}},
	{content.FieldEmailBody, func(text string) content.Content {
		return content.Content{SMS: "Merhaba", EmailSubject: "Kampanya", EmailBody: text}
	}},
}

// Render replaces only the exact text {{first_name}} and leaves everything else as it is.
func TestRender(t *testing.T) {
	cases := []struct {
		name      string
		text      string
		firstName string
		want      string
	}{
		{
			name:      "the known variable becomes the first name",
			text:      "Merhaba {{first_name}}!",
			firstName: "Ayşe",
			want:      "Merhaba Ayşe!",
		},
		{
			name:      "every occurrence is replaced",
			text:      "{{first_name}}, sana özel: {{first_name}}{{first_name}}",
			firstName: "Ayşe",
			want:      "Ayşe, sana özel: AyşeAyşe",
		},
		{
			name:      "an empty first name leaves nothing in its place",
			text:      "Merhaba {{first_name}}!",
			firstName: "",
			want:      "Merhaba !",
		},
		{
			name:      "a text without a variable comes back as it is",
			text:      "İndirim başladı.",
			firstName: "Ayşe",
			want:      "İndirim başladı.",
		},
		{
			name:      "another variable is not replaced",
			text:      "Sayın {{last_name}}",
			firstName: "Ayşe",
			want:      "Sayın {{last_name}}",
		},
		{
			name:      "the known name with spaces inside the braces is not replaced",
			text:      "Merhaba {{ first_name }}",
			firstName: "Ayşe",
			want:      "Merhaba {{ first_name }}",
		},
		{
			name:      "the known name in another case is not replaced",
			text:      "Merhaba {{First_Name}} {{FIRST_NAME}}",
			firstName: "Ayşe",
			want:      "Merhaba {{First_Name}} {{FIRST_NAME}}",
		},
		{
			name:      "a Go template field is not evaluated",
			text:      "Merhaba {{.Foo}}",
			firstName: "Ayşe",
			want:      "Merhaba {{.Foo}}",
		},
		{
			name:      "Go template actions are not evaluated",
			text:      `{{if .Admin}}x{{end}} {{printf "%s" .Secret}} {{template "t"}}`,
			firstName: "Ayşe",
			want:      `{{if .Admin}}x{{end}} {{printf "%s" .Secret}} {{template "t"}}`,
		},
		{
			name:      "a Go template action that is never ended is not an error",
			text:      "{{range .Users}}{{first_name}}",
			firstName: "Ayşe",
			want:      "{{range .Users}}Ayşe",
		},
		{
			name:      "a script tag is not escaped and not removed",
			text:      `<script>alert("x")</script>`,
			firstName: "Ayşe",
			want:      `<script>alert("x")</script>`,
		},
		{
			name:      "HTML around the variable is not escaped",
			text:      `<b>{{first_name}}</b> & <a href="x">`,
			firstName: "Ayşe",
			want:      `<b>Ayşe</b> & <a href="x">`,
		},
		{
			name:      "single braces are not the variable",
			text:      "Merhaba {first_name}",
			firstName: "Ayşe",
			want:      "Merhaba {first_name}",
		},
		{
			name:      "one closing brace short is not the variable",
			text:      "Merhaba {{first_name}",
			firstName: "Ayşe",
			want:      "Merhaba {{first_name}",
		},
		{
			name:      "three braces hold the variable between two braces that stay",
			text:      "Merhaba {{{first_name}}}",
			firstName: "Ayşe",
			want:      "Merhaba {Ayşe}",
		},
		{
			name:      "the first name is not escaped",
			text:      "Merhaba {{first_name}}",
			firstName: `<script>alert(1)</script> & "x"`,
			want:      `Merhaba <script>alert(1)</script> & "x"`,
		},
		{
			name:      "a first name that holds the variable is not read again",
			text:      "Merhaba {{first_name}}!",
			firstName: "<{{first_name}}>",
			want:      "Merhaba <{{first_name}}>!",
		},
		{
			name:      "a first name that holds a Go template field goes in as it is",
			text:      "Merhaba {{first_name}}",
			firstName: "{{.Foo}}",
			want:      "Merhaba {{.Foo}}",
		},
		{
			name:      "what is left around an empty first name is not read again",
			text:      "{{first_{{first_name}}name}}",
			firstName: "",
			want:      "{{first_name}}",
		},
		{
			name:      "bytes that are not UTF-8 come back as they are",
			text:      "\xff{{first_name}}\xfe",
			firstName: "Ayşe",
			want:      "\xffAyşe\xfe",
		},
		{
			name:      "line breaks and tabs come back as they are",
			text:      "Merhaba {{first_name}},\r\n\r\n\tİndirim başladı.\n",
			firstName: "Ayşe",
			want:      "Merhaba Ayşe,\r\n\r\n\tİndirim başladı.\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := content.Render(tc.text, tc.firstName); got != tc.want {
				t.Errorf("Render(%q, %q) = %q, want %q", tc.text, tc.firstName, got, tc.want)
			}
		})
	}
}

// Measure counts the code points of each limited text as the recipient with the longest first
// name receives it, and reports each next to its limit.
func TestMeasure(t *testing.T) {
	checkNames(t)
	cases := []struct {
		name      string
		sms       string
		subject   string
		firstName string
		want      content.Lengths
	}{
		{"a text without a variable is as long as it is written", "Merhaba", "Kampanya", longName, lengths(7, 8)},
		{"the first name is filled in before counting", "Merhaba {{first_name}}", "{{first_name}}{{first_name}}", longName, lengths(28, 40)},
		{"a first name of 4 code points in 5 bytes adds 4", "Merhaba {{first_name}}", "{{first_name}}", shortName, lengths(12, 4)},
		{"an empty first name adds nothing", "Merhaba {{first_name}}", "{{first_name}}!", "", lengths(8, 1)},
		{"an unknown variable counts as it is written", "{{last_name}}", "{{ first_name }}", longName, lengths(13, 16)},
		{"a malformed brace counts as it is written", "{first_name}", "{{first_name}", longName, lengths(12, 13)},
		{"nothing is trimmed", " a ", "\ta\n", longName, lengths(3, 3)},
		{"empty texts are 0, each next to its limit", "", "", longName, lengths(0, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := content.Content{SMS: tc.sms, EmailSubject: tc.subject, EmailBody: "Merhaba"}
			if got := content.Measure(c, tc.firstName); got != tc.want {
				t.Errorf("Measure(%+v, %q) = %+v, want %+v", c, tc.firstName, got, tc.want)
			}
		})
	}
}

// An SMS of 160 code points fits and one of 161 is too long, counted as the recipient with the
// longest first name receives it.
func TestSMSFitsAt160AndIsTooLongAt161(t *testing.T) {
	checkNames(t)
	tooLong := []problem{{Field: content.FieldSMS, Code: content.TooLong, Limit: 160, Actual: 161}}
	cases := []struct {
		name      string
		text      string
		firstName string
		written   int // code points of the text as it is written
		received  int // code points of the text with firstName filled in
		want      []problem
	}{
		{
			name:      "without a variable, 160 fit",
			text:      strings.Repeat("a", 160),
			firstName: longName,
			written:   160,
			received:  160,
		},
		{
			name:      "without a variable, 161 are too long",
			text:      strings.Repeat("a", 161),
			firstName: longName,
			written:   161,
			received:  161,
			want:      tooLong,
		},
		{
			name:      "with the variable, 154 as written are 160 with a first name of 20 and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 140),
			firstName: longName,
			written:   154,
			received:  160,
		},
		{
			name:      "with the variable, 155 as written are 161 with a first name of 20 and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 141),
			firstName: longName,
			written:   155,
			received:  161,
			want:      tooLong,
		},
		{
			name:      "with the variable, 170 as written are 160 in 161 bytes with a first name of 4 and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 156),
			firstName: shortName,
			written:   170,
			received:  160,
		},
		{
			name:      "with the variable, 171 as written are 161 with a first name of 4 and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 157),
			firstName: shortName,
			written:   171,
			received:  161,
			want:      tooLong,
		},
		{
			name:      "with the variable twice, 148 as written are 160 with a first name of 20 and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 120) + "{{first_name}}",
			firstName: longName,
			written:   148,
			received:  160,
		},
		{
			name:      "with the variable twice, 149 as written are 161 with a first name of 20 and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 121) + "{{first_name}}",
			firstName: longName,
			written:   149,
			received:  161,
			want:      tooLong,
		},
		{
			name:      "with the variable, 174 as written are 160 with an empty first name and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 160),
			firstName: "",
			written:   174,
			received:  160,
		},
		{
			name:      "with the variable, 175 as written are 161 with an empty first name and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 161),
			firstName: "",
			written:   175,
			received:  161,
			want:      tooLong,
		},
		{
			name:      "nothing is trimmed: 160 that end in a space fit",
			text:      strings.Repeat("a", 159) + " ",
			firstName: longName,
			written:   160,
			received:  160,
		},
		{
			name:      "nothing is trimmed: 161 that end in a space are too long",
			text:      strings.Repeat("a", 160) + " ",
			firstName: longName,
			written:   161,
			received:  161,
			want:      tooLong,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if n := utf8.RuneCountInString(tc.text); n != tc.written {
				t.Fatalf("fixture: the text is %d code points as written, the case says %d", n, tc.written)
			}
			c := content.Content{SMS: tc.text, EmailSubject: "Kampanya", EmailBody: "Merhaba"}
			want := content.Length{Length: tc.received, Limit: 160}
			if got := content.Measure(c, tc.firstName).SMS; got != want {
				t.Errorf("Measure reports the SMS as %+v, want %+v", got, want)
			}
			assertProblems(t, content.Validate(c, tc.firstName), tc.want)
		})
	}
}

// An email subject of 80 code points fits and one of 81 is too long. The known variable is
// allowed in the subject and counts towards its length as it does in the SMS.
func TestSubjectFitsAt80AndIsTooLongAt81(t *testing.T) {
	checkNames(t)
	tooLong := []problem{{Field: content.FieldEmailSubject, Code: content.TooLong, Limit: 80, Actual: 81}}
	cases := []struct {
		name      string
		text      string
		firstName string
		written   int // code points of the text as it is written
		received  int // code points of the text with firstName filled in
		want      []problem
	}{
		{
			name:      "without a variable, 80 fit",
			text:      strings.Repeat("a", 80),
			firstName: longName,
			written:   80,
			received:  80,
		},
		{
			name:      "without a variable, 81 are too long",
			text:      strings.Repeat("a", 81),
			firstName: longName,
			written:   81,
			received:  81,
			want:      tooLong,
		},
		{
			name:      "with the variable, 74 as written are 80 with a first name of 20 and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 60),
			firstName: longName,
			written:   74,
			received:  80,
		},
		{
			name:      "with the variable, 75 as written are 81 with a first name of 20 and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 61),
			firstName: longName,
			written:   75,
			received:  81,
			want:      tooLong,
		},
		{
			name:      "with the variable, 90 as written are 80 in 81 bytes with a first name of 4 and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 76),
			firstName: shortName,
			written:   90,
			received:  80,
		},
		{
			name:      "with the variable, 91 as written are 81 with a first name of 4 and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 77),
			firstName: shortName,
			written:   91,
			received:  81,
			want:      tooLong,
		},
		{
			name:      "with the variable twice, 68 as written are 80 with a first name of 20 and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 40) + "{{first_name}}",
			firstName: longName,
			written:   68,
			received:  80,
		},
		{
			name:      "with the variable twice, 69 as written are 81 with a first name of 20 and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 41) + "{{first_name}}",
			firstName: longName,
			written:   69,
			received:  81,
			want:      tooLong,
		},
		{
			name:      "with the variable, 94 as written are 80 with an empty first name and fit",
			text:      "{{first_name}}" + strings.Repeat("a", 80),
			firstName: "",
			written:   94,
			received:  80,
		},
		{
			name:      "with the variable, 95 as written are 81 with an empty first name and are too long",
			text:      "{{first_name}}" + strings.Repeat("a", 81),
			firstName: "",
			written:   95,
			received:  81,
			want:      tooLong,
		},
		{
			name:      "nothing is trimmed: 80 that end in a space fit",
			text:      strings.Repeat("a", 79) + " ",
			firstName: longName,
			written:   80,
			received:  80,
		},
		{
			name:      "nothing is trimmed: 81 that end in a space are too long",
			text:      strings.Repeat("a", 80) + " ",
			firstName: longName,
			written:   81,
			received:  81,
			want:      tooLong,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if n := utf8.RuneCountInString(tc.text); n != tc.written {
				t.Fatalf("fixture: the text is %d code points as written, the case says %d", n, tc.written)
			}
			c := content.Content{SMS: "Merhaba", EmailSubject: tc.text, EmailBody: "Merhaba"}
			want := content.Length{Length: tc.received, Limit: 80}
			if got := content.Measure(c, tc.firstName).EmailSubject; got != want {
				t.Errorf("Measure reports the subject as %+v, want %+v", got, want)
			}
			assertProblems(t, content.Validate(c, tc.firstName), tc.want)
		})
	}
}

// Each Turkish letter here is one code point in two bytes. The emoji is one code point in four
// bytes and two UTF-16 units. Counting bytes or UTF-16 units refuses the texts that fit.
func TestTurkishLettersAndEmojiCountAsOneEach(t *testing.T) {
	for _, letter := range []string{"ş", "ğ", "ı", "İ", "ö", "ü", "ç", "\U0001F600"} {
		r, _ := utf8.DecodeRuneInString(letter)
		t.Run(fmt.Sprintf("%U", r), func(t *testing.T) {
			if n, b := utf8.RuneCountInString(letter), len(letter); n != 1 || b < 2 {
				t.Fatalf("fixture: %q is %d code points in %d bytes, the case needs 1 code point in 2 bytes or more", letter, n, b)
			}

			fits := content.Content{
				SMS:          strings.Repeat(letter, 160),
				EmailSubject: strings.Repeat(letter, 80),
				EmailBody:    "Merhaba",
			}
			if got, want := content.Measure(fits, longName), lengths(160, 80); got != want {
				t.Errorf("160 in the SMS and 80 in the subject: Measure = %+v, want %+v", got, want)
			}
			assertProblems(t, content.Validate(fits, longName), nil)

			over := content.Content{
				SMS:          strings.Repeat(letter, 161),
				EmailSubject: strings.Repeat(letter, 81),
				EmailBody:    "Merhaba",
			}
			if got, want := content.Measure(over, longName), lengths(161, 81); got != want {
				t.Errorf("161 in the SMS and 81 in the subject: Measure = %+v, want %+v", got, want)
			}
			assertProblems(t, content.Validate(over, longName), []problem{
				{Field: content.FieldSMS, Code: content.TooLong, Limit: 160, Actual: 161},
				{Field: content.FieldEmailSubject, Code: content.TooLong, Limit: 80, Actual: 81},
			})
		})
	}
}

// An emoji written as several code points counts as that many. A flag is two, so 80 flags fill
// an SMS and 40 fill a subject. Counting what the eye sees allows one flag too many.
func TestFlagCountsAsItsTwoCodePoints(t *testing.T) {
	const flag = "\U0001F1F9\U0001F1F7" // the flag of Türkiye: two regional indicators
	if n := utf8.RuneCountInString(flag); n != 2 {
		t.Fatalf("fixture: the flag is %d code points, the case is built on 2", n)
	}

	fits := content.Content{
		SMS:          strings.Repeat(flag, 80),
		EmailSubject: strings.Repeat(flag, 40),
		EmailBody:    "Merhaba",
	}
	if got, want := content.Measure(fits, longName), lengths(160, 80); got != want {
		t.Errorf("80 flags in the SMS and 40 in the subject: Measure = %+v, want %+v", got, want)
	}
	assertProblems(t, content.Validate(fits, longName), nil)

	over := content.Content{
		SMS:          strings.Repeat(flag, 81),
		EmailSubject: strings.Repeat(flag, 41),
		EmailBody:    "Merhaba",
	}
	if got, want := content.Measure(over, longName), lengths(162, 82); got != want {
		t.Errorf("81 flags in the SMS and 41 in the subject: Measure = %+v, want %+v", got, want)
	}
	assertProblems(t, content.Validate(over, longName), []problem{
		{Field: content.FieldSMS, Code: content.TooLong, Limit: 160, Actual: 162},
		{Field: content.FieldEmailSubject, Code: content.TooLong, Limit: 80, Actual: 82},
	})
}

// The email body has no limit and is never too long.
func TestEmailBodyHasNoLimit(t *testing.T) {
	c := content.Content{
		SMS:          "Merhaba",
		EmailSubject: "Kampanya",
		EmailBody:    strings.Repeat("Merhaba {{first_name}}.\n\n", 1000),
	}
	assertProblems(t, content.Validate(c, longName), nil)
}

// The known variable is allowed in all three fields at once, the subject included.
func TestCopyWithTheKnownVariableInAllThreeFieldsHasNoProblem(t *testing.T) {
	c := content.Content{
		SMS:          "Merhaba {{first_name}}, yaz indirimi başladı!",
		EmailSubject: "{{first_name}}, yaz indirimi başladı",
		EmailBody:    "Merhaba {{first_name}},\n\nYaz indirimi başladı.\n\nİyi alışverişler!",
	}
	assertProblems(t, content.Validate(c, longName), nil)
}

// A text that breaks no rule has no problem, whichever field it is in. Variables are looked for
// in the text as it is written, never in a first name.
func TestTextWithoutAProblemIsAllowedInEveryField(t *testing.T) {
	cases := []struct {
		name      string
		text      string
		firstName string
	}{
		{"one letter", "a", longName},
		{"white space around the text", " \tMerhaba\n", longName},
		{"the known variable", "Merhaba {{first_name}}", longName},
		{"the known variable twice", "{{first_name}}, merhaba {{first_name}}", longName},
		{"the known variable and nothing else", "{{first_name}}", longName},
		{"an unknown variable in the first name, not in the text", "Merhaba {{first_name}}", "{{last_name}}"},
		{"a malformed brace in the first name, not in the text", "Merhaba {{first_name}}", "{Ayşe"},
	}
	for _, f := range fields {
		for _, tc := range cases {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) {
				assertProblems(t, content.Validate(f.with(tc.text), tc.firstName), nil)
			})
		}
	}
}

// A field that is empty, or holds only white space as strings.TrimSpace sees it, has one
// problem, Required, and no other.
func TestEmptyFieldIsRequiredAndNothingElse(t *testing.T) {
	cases := []struct{ name, text string }{
		{"empty", ""},
		{"one space", " "},
		{"tabs and line breaks", " \t\r\n"},
		{"a no-break space, which strings.TrimSpace trims", " "},
		{"161 spaces are not too long as well", strings.Repeat(" ", 161)},
	}
	for _, f := range fields {
		for _, tc := range cases {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) {
				want := []problem{{Field: f.name, Code: content.Required}}
				assertProblems(t, content.Validate(f.with(tc.text), longName), want)
			})
		}
	}
}

// Every variable but {{first_name}}, written exactly like that, is unknown: one problem for
// each different one in a field, in the order in which they first appear, each quoted in its
// Message as it is written.
func TestUnknownVariableIsAProblemInEveryField(t *testing.T) {
	cases := []struct {
		name    string
		text    string
		unknown []string // the variables Validate reports, in this order
	}{
		{"another name", "Sayın {{last_name}}", []string{"{{last_name}}"}},
		{"the known name with spaces inside the braces", "Merhaba {{ first_name }}", []string{"{{ first_name }}"}},
		{"the known name in another case", "Merhaba {{First_Name}}", []string{"{{First_Name}}"}},
		{"a Go template field", "Merhaba {{.Foo}}", []string{"{{.Foo}}"}},
		{"nothing between the braces", "Merhaba {{}}", []string{"{{}}"}},
		{"next to the known variable, which is no problem", "{{first_name}} {{last_name}}", []string{"{{last_name}}"}},
		{"the same one twice is one problem", "{{last_name}} ve {{last_name}}", []string{"{{last_name}}"}},
		{"two different ones come in the order they first appear", "{{city}}, {{last_name}}, {{city}}", []string{"{{city}}", "{{last_name}}"}},
	}
	for _, f := range fields {
		for _, tc := range cases {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) {
				var want []problem
				for _, v := range tc.unknown {
					want = append(want, problem{Field: f.name, Code: content.UnknownVariable, Quotes: v})
				}
				assertProblems(t, content.Validate(f.with(tc.text), longName), want)
			})
		}
	}
}

// A brace that belongs to no variable is malformed. A field has one such problem, however many
// of those braces it holds, and the known variable next to them is no problem.
func TestMalformedBracesAreOneProblemInEveryField(t *testing.T) {
	cases := []struct{ name, text string }{
		{"single braces", "Merhaba {first_name}"},
		{"one closing brace short", "Merhaba {{first_name}"},
		{"one opening brace short", "Merhaba {first_name}}"},
		{"never closed", "Merhaba {{first_name"},
		{"never opened", "Merhaba first_name}}"},
		{"three braces around the known variable", "Merhaba {{{first_name}}}"},
		{"one brace after the known variable", "Merhaba {{first_name}}}"},
		{"a lone opening brace", "Fiyat { 100 TL"},
		{"a lone closing brace", "Fiyat } 100 TL"},
		{"many malformed braces are one problem", "{first_name} {last_name} }{"},
	}
	for _, f := range fields {
		for _, tc := range cases {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) {
				want := []problem{{Field: f.name, Code: content.MalformedVariable}}
				assertProblems(t, content.Validate(f.with(tc.text), longName), want)
			})
		}
	}
}

// A problem hides no other, in another field or in the same one. The fields come in the order
// SMS, subject, body, and within a field: too long, then each unknown variable, then malformed.
func TestAllProblemsAreReportedTogether(t *testing.T) {
	checkNames(t)

	// 1 + 147 + 13 = 161 code points. No known variable, so it is received as it is written.
	// The malformed brace comes before the unknown variable in the text.
	smsOver := "{" + strings.Repeat("a", 147) + "{{last_name}}"
	// 8 + 73 = 81 code points, received as it is written.
	subjectOver := "{{.Foo}}" + strings.Repeat("a", 73)
	// 14 + 13 + 128 = 155 code points as written, 20 + 13 + 128 = 161 with longName.
	smsNamed := "{{first_name}}{{last_name}}" + strings.Repeat("a", 128)
	// 14 + 1 + 60 = 75 code points as written, 20 + 1 + 60 = 81 with longName.
	subjectNamed := "{{first_name}}{" + strings.Repeat("a", 60)
	for text, written := range map[string]int{smsOver: 161, subjectOver: 81, smsNamed: 155, subjectNamed: 75} {
		if n := utf8.RuneCountInString(text); n != written {
			t.Fatalf("fixture: %q is %d code points as written, the cases are built on %d", text, n, written)
		}
	}

	cases := []struct {
		name string
		c    content.Content
		want []problem
	}{
		{
			name: "one field with every kind: too long, unknown, malformed, wherever they are in the text",
			c:    content.Content{SMS: smsOver, EmailSubject: "Kampanya", EmailBody: "Merhaba"},
			want: []problem{
				{Field: content.FieldSMS, Code: content.TooLong, Limit: 160, Actual: 161},
				{Field: content.FieldSMS, Code: content.UnknownVariable, Quotes: "{{last_name}}"},
				{Field: content.FieldSMS, Code: content.MalformedVariable},
			},
		},
		{
			name: "every field with several: SMS first, then the subject, then the body",
			c:    content.Content{SMS: smsOver, EmailSubject: subjectOver, EmailBody: "Merhaba {{ first_name }}, {indirim}"},
			want: []problem{
				{Field: content.FieldSMS, Code: content.TooLong, Limit: 160, Actual: 161},
				{Field: content.FieldSMS, Code: content.UnknownVariable, Quotes: "{{last_name}}"},
				{Field: content.FieldSMS, Code: content.MalformedVariable},
				{Field: content.FieldEmailSubject, Code: content.TooLong, Limit: 80, Actual: 81},
				{Field: content.FieldEmailSubject, Code: content.UnknownVariable, Quotes: "{{.Foo}}"},
				{Field: content.FieldEmailBody, Code: content.UnknownVariable, Quotes: "{{ first_name }}"},
				{Field: content.FieldEmailBody, Code: content.MalformedVariable},
			},
		},
		{
			name: "too long with the first name filled in, next to a variable problem of the text as written",
			c:    content.Content{SMS: smsNamed, EmailSubject: subjectNamed, EmailBody: "Merhaba"},
			want: []problem{
				{Field: content.FieldSMS, Code: content.TooLong, Limit: 160, Actual: 161},
				{Field: content.FieldSMS, Code: content.UnknownVariable, Quotes: "{{last_name}}"},
				{Field: content.FieldEmailSubject, Code: content.TooLong, Limit: 80, Actual: 81},
				{Field: content.FieldEmailSubject, Code: content.MalformedVariable},
			},
		},
		{
			name: "an empty field hides no problem of the other fields",
			c:    content.Content{SMS: " ", EmailSubject: strings.Repeat("a", 81), EmailBody: "Merhaba {{city}}"},
			want: []problem{
				{Field: content.FieldSMS, Code: content.Required},
				{Field: content.FieldEmailSubject, Code: content.TooLong, Limit: 80, Actual: 81},
				{Field: content.FieldEmailBody, Code: content.UnknownVariable, Quotes: "{{city}}"},
			},
		},
		{
			name: "three empty fields are three problems",
			c:    content.Content{},
			want: []problem{
				{Field: content.FieldSMS, Code: content.Required},
				{Field: content.FieldEmailSubject, Code: content.Required},
				{Field: content.FieldEmailBody, Code: content.Required},
			},
		},
		{
			name: "the same unknown variable in two fields is a problem in each",
			c:    content.Content{SMS: "Merhaba {{city}}", EmailSubject: "{{city}} için", EmailBody: "Merhaba"},
			want: []problem{
				{Field: content.FieldSMS, Code: content.UnknownVariable, Quotes: "{{city}}"},
				{Field: content.FieldEmailSubject, Code: content.UnknownVariable, Quotes: "{{city}}"},
			},
		},
		{
			name: "an unknown variable inside three braces is unknown and malformed",
			c:    content.Content{SMS: "Merhaba {{{last_name}}}", EmailSubject: "Kampanya", EmailBody: "Merhaba"},
			want: []problem{
				{Field: content.FieldSMS, Code: content.UnknownVariable, Quotes: "{{last_name}}"},
				{Field: content.FieldSMS, Code: content.MalformedVariable},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertProblems(t, content.Validate(tc.c, longName), tc.want)
		})
	}
}
