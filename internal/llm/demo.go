package llm

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// Demo is the Client for running without an API key. Its replies are canned and slowed down,
// so that every screen can be seen working. A marker in the brief selects a scenario. Without
// one, the reply is the rule and the copy of the case's example brief, whatever the brief says.
//
// Which attempt a call belongs to is read from the request: Feedback is empty on a first one.
// So a Demo holds no state and can serve any number of campaigns at once.
type Demo struct {
	// Delay is the pause before each piece of the copy. A rule takes twenty times as long.
	Delay time.Duration
}

var _ Client = (*Demo)(nil)

// Scenario is one state the demo can show: its label for the menu, and a ready-made brief
// that carries the marker.
type Scenario struct {
	Label string `json:"label"`
	Brief string `json:"brief"`
}

const (
	markRetry    = "[demo: second attempt]"
	markFail     = "[demo: three failures]"
	markNobody   = "[demo: nobody]"
	markUnmapped = "[demo: not applied]"

	exampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
)

// Scenarios is the list /health serves in fake mode. The labels are the design brief's (H8).
var Scenarios = []Scenario{
	{"Messages need a second attempt", exampleBrief + " " + markRetry},
	{"Messages fail three times", exampleBrief + " " + markFail},
	{"Nobody to send to", "Bugün sepetine ürün ekleyen kullanıcılara ücretsiz kargo fırsatını duyur. " + markNobody},
	{"Part of the brief can't be applied", "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki premium üyelere %30 indirim hatırlatması gönder. " + markUnmapped},
}

func (d *Demo) GenerateRule(ctx context.Context, req RuleRequest) (string, error) {
	if err := pause(ctx, 20*d.Delay); err != nil {
		return "", err
	}
	rule := segment.Rule{Unmapped: []string{}, Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
		{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
		{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)},
	}}
	switch {
	case strings.Contains(req.Brief, markNobody):
		// Valid, and empty on any data: nobody added to the cart today and not for a year.
		rule.Conditions = []segment.Condition{
			{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(1)},
			{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(365)},
		}
	case strings.Contains(req.Brief, markUnmapped):
		rule.Unmapped = []string{"premium üyelere"}
	}
	text, err := json.Marshal(rule)
	return string(text), err
}

// longSMS is over 160 characters with any first name.
const longSMS = "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! Bu hafta sonuna kadar geçerli %30 indirim fırsatını kaçırma, " +
	"alışverişini hemen tamamla ve favori ürünlerine indirimli fiyatlarla kavuş. İyi alışverişler dileriz!"

func (d *Demo) StreamContent(ctx context.Context, req ContentRequest, emit func(text string)) (string, error) {
	content := struct { // a struct, not a map: the fields are written in this order, as Claude writes them
		SMS          string `json:"sms"`
		EmailSubject string `json:"email_subject"`
		EmailBody    string `json:"email_body"`
	}{
		SMS:          "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirim fırsatını kaçırma.",
		EmailSubject: "Sepetin için %30 indirim seni bekliyor",
		EmailBody: "Merhaba {{first_name}},\n\n" +
			"Sepetine eklediğin ürünler hâlâ seni bekliyor. Bu hafta sonuna kadar %30 indirimle alışverişini tamamlayabilirsin.\n\n" +
			"Görüşmek üzere!",
	}
	if strings.Contains(req.Brief, markFail) || strings.Contains(req.Brief, markRetry) && len(req.Feedback) == 0 {
		content.SMS = longSMS
	}
	text, err := json.Marshal(content)
	if err != nil {
		return "", err
	}
	letters := []rune(string(text)) // cut between code points, never inside a multi-byte letter
	for i := 0; i < len(letters); i += 4 {
		if err := pause(ctx, d.Delay); err != nil {
			return string(letters[:i]), err
		}
		emit(string(letters[i:min(i+4, len(letters))]))
	}
	return string(text), nil
}

// pause waits for d, or returns the error of ctx when ctx is done first.
func pause(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
