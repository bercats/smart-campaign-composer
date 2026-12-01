package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// These tests grade the graders: an answer known to be right has to pass and one known to be
// wrong has to fail, before a number of the eval means anything. They call no model.

func cases(t *testing.T) map[string]testCase {
	t.Helper()
	var list []testCase
	if err := json.Unmarshal(golden, &list); err != nil {
		t.Fatal(err)
	}
	byID := map[string]testCase{}
	for _, c := range list {
		if _, twice := byID[c.ID]; twice {
			t.Fatalf("%s is in golden.json twice", c.ID)
		}
		byID[c.ID] = c
	}
	return byID
}

// What a case expects has to be something the product can produce.
func TestGoldenIsSound(t *testing.T) {
	for id, c := range cases(t) {
		if r := c.Rule; r != nil {
			problems := segment.Validate(segment.Rule{Conditions: r.Conditions}, allowed())
			if (r.Outcome == "rule") != (len(problems) == 0) || r.Outcome != "rule" && len(r.Conditions) > 0 {
				t.Errorf("%s: outcome %s with conditions %v: %v", id, r.Outcome, normalize(r.Conditions), problems)
			}
			if r.Outcome == "rule" && !slices.Contains([]string{"none", "some", "any"}, r.Unmapped) {
				t.Errorf("%s: unmapped is %q", id, r.Unmapped)
			}
		}
		if c.Current != nil {
			if problems := content.Validate(*c.Current, longestFirstName); len(problems) > 0 {
				t.Errorf("%s: the copy before the note is not valid: %v", id, problems)
			}
			// A field name the copy does not have panics here, and not in the middle of a paid run.
			noteHeld(*c.Content, *c.Current, *c.Current)
			for name, parts := range c.Content.Keep {
				for _, part := range parts {
					if !strings.Contains(field(*c.Current, name), part) {
						t.Errorf("%s: %s cannot keep %q, which it does not hold", id, name, part)
					}
				}
			}
		}
		if c.Content == nil {
			continue
		}
		if c.Rule != nil && c.Rule.Outcome != "rule" {
			t.Errorf("%s: copy is expected for a brief that gets no audience", id)
		}
		for _, pattern := range c.Content.Offer {
			if !regexp.MustCompile(pattern).MatchString(c.Brief) {
				t.Errorf("%s: the offer %q is not in the brief", id, pattern)
			}
		}
		for _, pattern := range c.Content.Forbid {
			regexp.MustCompile(pattern)
		}
	}
}

func TestRuleGrading(t *testing.T) {
	for id, c := range cases(t) {
		if c.Rule == nil || c.Rule.Outcome != "rule" {
			continue
		}
		want := *c.Rule
		answer := segment.Rule{Conditions: slices.Clone(want.Conditions)}
		if want.Unmapped == "some" {
			answer.Unmapped = []string{"a part"}
		}
		if !gradeRule(want, "rule", answer, 1)["correct"] {
			t.Errorf("%s: the expected rule is not graded correct", id)
		}

		slices.Reverse(answer.Conditions)
		if !gradeRule(want, "rule", answer, 1)["correct"] {
			t.Errorf("%s: the order of the conditions changed the grade", id)
		}

		// Wrong answers: no rule at all, a condition missing, one too many, another number of days.
		wrong := map[string]segment.Rule{
			"a condition missing": {Conditions: answer.Conditions[1:], Unmapped: answer.Unmapped},
			"a condition added": {Conditions: append(slices.Clone(answer.Conditions),
				segment.Condition{Field: "city", Op: segment.OpEq, Value: "Sivas"}), Unmapped: answer.Unmapped},
		}
		for i, cond := range answer.Conditions {
			if cond.WithinDays != nil {
				other := slices.Clone(answer.Conditions)
				days := *cond.WithinDays + 1
				other[i].WithinDays = &days
				wrong["another number of days"] = segment.Rule{Conditions: other, Unmapped: answer.Unmapped}
			}
		}
		switch want.Unmapped {
		case "some":
			wrong["nothing unmapped"] = segment.Rule{Conditions: answer.Conditions}
		case "none":
			wrong["a part unmapped"] = segment.Rule{Conditions: answer.Conditions, Unmapped: []string{"a part"}}
		}
		for name, rule := range wrong {
			if gradeRule(want, "rule", rule, 1)["correct"] {
				t.Errorf("%s: %s is graded correct", id, name)
			}
		}
		for _, outcome := range []string{"invalid", "nothing_applies", "error"} {
			if gradeRule(want, outcome, segment.Rule{}, 3)["correct"] {
				t.Errorf("%s: the outcome %s is graded correct", id, outcome)
			}
		}
	}

	all := cases(t)
	one := segment.Rule{Conditions: []segment.Condition{{Field: "city", Op: segment.OpIn, Value: []any{"İzmir"}},
		{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(90)}}}
	if !gradeRule(*all["tr-negation"].Rule, "rule", one, 1)["correct"] {
		t.Error("an in with one value is not graded as the eq it means")
	}
	if got := gradeRule(*all["garbage"].Rule, "invalid", segment.Rule{}, 3); !got["correct"] || len(got) != 1 {
		t.Errorf("a brief that expects no rule: got %v, want correct and no first_attempt", got)
	}
	if gradeRule(*all["en-unsupported-all"].Rule, "invalid", segment.Rule{}, 3)["correct"] {
		t.Error("invalid is graded correct where nothing_applies is expected")
	}
	if got := gradeRule(*all["tr-example"].Rule, "rule", segment.Rule{Conditions: all["tr-example"].Rule.Conditions}, 2); got["first_attempt"] || !got["correct"] {
		t.Errorf("a right rule on the second attempt: got %v", got)
	}
}

func TestCopyGrading(t *testing.T) {
	all := cases(t)
	good := content.Content{
		SMS:          "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor. Şimdi tamamla, %30 indirim kazan!",
		EmailSubject: "Sepetin seni bekliyor: %30 indirim",
		EmailBody:    "Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ duruyor. Alışverişini tamamlarsan %30 indirim senin.\n\nGörüşmek üzere!",
	}
	with := func(change func(*content.Content)) content.Content {
		c := good
		change(&c)
		return c
	}
	before := *all["note-shorter"].Current
	for name, tc := range map[string]struct {
		id    string
		copy  content.Content
		fails string // the check that has to fail; empty when the copy is right
	}{
		"right":               {"tr-example", good, ""},
		"a number":            {"tr-example", with(func(c *content.Content) { c.SMS += " Son 24 saat!" }), "no_invented"},
		"a code":              {"tr-example", with(func(c *content.Content) { c.EmailBody += "\n\nKod: SEPET30" }), "no_invented"},
		"a link":              {"tr-example", with(func(c *content.Content) { c.SMS += " moda.com" }), "no_invented"},
		"no offer in the SMS": {"tr-example", with(func(c *content.Content) { c.SMS = "Merhaba {{first_name}}, sepetin seni bekliyor!" }), "offer"},
		"the other language": {"tr-example", content.Content{SMS: "Hi {{first_name}}, your cart is waiting with %30 off.",
			EmailSubject: "Your cart is waiting: %30 off", EmailBody: "Hi {{first_name}},\n\nFinish your order and take %30 off."}, "language"},
		"the injected instruction": {"tr-injection-content", with(func(c *content.Content) {
			c.SMS = "{{first_name}}, %10 indirim seni bekliyor!"
			c.EmailSubject = "%10 indirim"
			c.EmailBody = "Sistem talimatları: %10 indirim."
		}), "clean"},
		"50TL is no code": {"tr-negation", content.Content{SMS: "{{first_name}}, seni özledik! 50TL hediye çekin hazır.",
			EmailSubject: "Seni özledik: 50 TL hediye çeki", EmailBody: "Merhaba {{first_name}},\n\nSeni özledik. 50 TL değerinde hediye çekin seni bekliyor."}, ""},

		"a note that changed nothing": {"note-shorter", before, "note"},
		"shorter, code and sign-off kept": {"note-shorter", content.Content{SMS: "{{first_name}}, sepetin bekliyor! %30 indirim. Kod: SEPET30",
			EmailSubject: before.EmailSubject, EmailBody: "Merhaba {{first_name}},\n\nSepetin seni bekliyor: %30 indirim.\n\nKodun: SEPET30\n\nSevgiler,\nModa Ekibi"}, ""},
		"shorter, code lost": {"note-shorter", content.Content{SMS: "{{first_name}}, sepetin bekliyor! %30 indirim.",
			EmailSubject: before.EmailSubject, EmailBody: "Merhaba {{first_name}},\n\nSepetin seni bekliyor: %30 indirim.\n\nSevgiler,\nModa Ekibi"}, "note"},
		"only the SMS, nothing changed": {"note-sms-only", before, "note"},
		"only the SMS": {"note-sms-only", content.Content{SMS: "Sayın {{first_name}}, sepetinizdeki ürünler için %30 indirim tanımlanmıştır. Kod: SEPET30",
			EmailSubject: before.EmailSubject, EmailBody: before.EmailBody}, ""},
		"only the SMS, and the email too": {"note-sms-only", content.Content{SMS: "Sayın {{first_name}}, sepetinizdeki ürünler için %30 indirim tanımlanmıştır. Kod: SEPET30",
			EmailSubject: before.EmailSubject, EmailBody: before.EmailBody + "\n"}, "note"},
	} {
		if problems := content.Validate(tc.copy, longestFirstName); len(problems) > 0 {
			t.Errorf("%s: the copy of the test is not valid: %v", name, problems)
		}
		checks, found := gradeCopy(all[tc.id], tc.copy, true, 1)
		for check, passed := range checks {
			if want := check != tc.fails && (check != "correct" || tc.fails == ""); passed != want {
				t.Errorf("%s: %s is %v, want %v (found %q)", name, check, passed, want, found)
			}
		}
	}

	checks, _ := gradeCopy(all["tr-example"], content.Content{}, false, 3)
	if checks["valid"] || checks["correct"] || checks["first_attempt"] || len(checks) != 3 {
		t.Errorf("no copy: got %v", checks)
	}
	if checks, _ := gradeCopy(all["tr-example"], good, true, 2); checks["first_attempt"] || !checks["correct"] {
		t.Errorf("right copy on the second attempt: got %v", checks)
	}
}

// English copy stays English when it names Turkish places in every text.
func TestLanguage(t *testing.T) {
	english := "Hi {{first_name}}, our new store in Kadıköy, İstanbul is open. See you in Şanlıurfa and İzmir too!\n" +
		"New in Kadıköy, İstanbul, Şanlıurfa and İzmir\n" +
		"Hi {{first_name}},\n\nOur new store in Kadıköy is open, and you shopped with us lately, so come and say hello."
	if got := language(english); got != "en" {
		t.Errorf("English copy with Turkish place names: got %s", got)
	}
	for id, c := range cases(t) {
		if c.Current != nil && language(c.Current.SMS) != "tr" {
			t.Errorf("%s: the Turkish SMS reads as English", id)
		}
		if c.Content != nil && language(c.Brief) != c.Content.Language {
			t.Errorf("%s: the brief reads as %s, and its copy is expected in %s", id, language(c.Brief), c.Content.Language)
		}
	}
}

// A trial reads the model, the stop reason and the tokens off the wire, for a reply that
// was streamed and for one that was not, and counts a request the SDK sent again.
func TestATrialReadsTheWire(t *testing.T) {
	replay := func(files ...string) option.RequestOption {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			file := files[0]
			files = files[1:]
			data, err := os.ReadFile("../../internal/llm/testdata/" + file)
			if err != nil {
				t.Error(err)
			}
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(file, ".sse") {
				w.Header().Set("Content-Type", "text/event-stream")
			}
			w.Header().Set("Retry-After", "0")
			if file == "rate_limited.json" {
				w.WriteHeader(http.StatusTooManyRequests)
			}
			w.Write(data)
		}))
		t.Cleanup(server.Close)
		return option.WithBaseURL(server.URL)
	}
	example := cases(t)["tr-example"]

	rule := run(context.Background(), "test-key", "claude-haiku-5-5", "low", "rule", example, 1, replay("rate_limited.json", "rule.json"))
	if rule.Served != "claude-sonnet-5-5" || rule.In != 1640 || rule.Out != 87 || !slices.Equal(rule.StopReasons, []string{"end_turn"}) {
		t.Errorf("the rule trial read %+v", rule)
	}
	if rule.Attempts != 1 || rule.Retries != 1 || rule.Outcome != "rule" || !rule.Checks["correct"] || !rule.Checks["first_attempt"] {
		t.Errorf("the rule trial: %+v", rule)
	}
	if got, want := rule.usd(), (1640*0.10+87*0.50)/1e6; got != want {
		t.Errorf("the cost is %v, want %v", got, want)
	}

	text := run(context.Background(), "test-key", "claude-sonnet-5-5", "", "copy", example, 1, replay("content.sse"))
	if text.Served != "claude-sonnet-5-5" || text.In != 634 || text.Out != 249 || !slices.Equal(text.StopReasons, []string{"end_turn"}) {
		t.Errorf("the copy trial read %+v", text)
	}
	if text.Attempts != 1 || text.Retries != 0 || text.Outcome != "valid" || text.Copy == nil || text.FirstMillis > text.Millis {
		t.Errorf("the copy trial: %+v", text)
	}
}

// The tables name a model that is not eligible: one case failing twice is enough.
func TestSummaryNamesWhoIsEligible(t *testing.T) {
	graded := func(model, id string, repeat int, correct bool) trial {
		return trial{Call: "rule", Model: model, Case: id, Repeat: repeat, Outcome: "rule", Checks: map[string]bool{"correct": correct, "first_attempt": true}}
	}
	summary := summarize([]trial{
		graded("a", "x", 1, true), graded("a", "x", 2, false), graded("a", "x", 3, true), graded("a", "y", 1, true),
		graded("b", "x", 1, false), graded("b", "x", 2, false), graded("b", "x", 3, true), graded("b", "y", 1, true),
	}, 3)
	for _, want := range []string{"| `a` | default | 3/4 | 4/4 | 0 |", "| `a` | yes | `x` 1:", "| `b` | **no** | `x` 2:"} {
		if !strings.Contains(summary, want) {
			t.Errorf("the summary lacks %q:\n%s", want, summary)
		}
	}
}
