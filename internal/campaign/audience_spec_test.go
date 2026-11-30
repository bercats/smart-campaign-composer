//go:build integration

package campaign_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// Spec tests for work item 5, entry "The consent filter is applied per channel", through
// campaign.CountAudience.
//
// The fixture db.Open loads, as far as these tests rely on it:
//
//	id  first name        city      SMS  email  add_to_cart  purchase
//	1   Ayşe              İstanbul  yes  yes    3 days ago   never
//	2   Mehmet            İstanbul  no   yes    10 days ago  60 days ago
//	3   Gülizar Nurhayat  İstanbul  yes  no     29 days ago  never
//	4   Can               İstanbul  yes  yes    5 days ago   4 days ago
//	5   Elif              Ankara    yes  yes    2 days ago   never
//	6   Zeynep            İzmir     no   no     never        never
//
// Every rule uses only the city and the 30-day window of the case's example brief, so no test
// depends on which other cities or windows the catalog allows.

var days30 = 30

var (
	inIstanbul     = segment.Condition{Field: "city", Op: segment.OpEq, Value: "İstanbul"}
	cartIn30       = segment.Condition{Field: "add_to_cart", Op: segment.OpDid, WithinDays: &days30}
	noCartIn30     = segment.Condition{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: &days30}
	purchaseIn30   = segment.Condition{Field: "purchase", Op: segment.OpDid, WithinDays: &days30}
	noPurchaseIn30 = segment.Condition{Field: "purchase", Op: segment.OpDidNot, WithinDays: &days30}
)

// The rules, and whom each matches on the fixture as it is loaded:
//
//	ruleBrief       Ayşe, Mehmet, Gülizar Nurhayat (the case's example brief)
//	ruleIstanbul    Ayşe, Mehmet, Gülizar Nurhayat, Can
//	ruleOnlyCan     Can
//	ruleOnlyZeynep  Zeynep
//	ruleNoPurchase  everyone but Can
//	ruleNobody      nobody
var (
	ruleBrief      = segment.Rule{Conditions: []segment.Condition{inIstanbul, cartIn30, noPurchaseIn30}}
	ruleIstanbul   = segment.Rule{Conditions: []segment.Condition{inIstanbul}}
	ruleOnlyCan    = segment.Rule{Conditions: []segment.Condition{inIstanbul, purchaseIn30}}
	ruleOnlyZeynep = segment.Rule{Conditions: []segment.Condition{noCartIn30}}
	ruleNoPurchase = segment.Rule{Conditions: []segment.Condition{noPurchaseIn30}}
	ruleNobody     = segment.Rule{Conditions: []segment.Condition{inIstanbul, noCartIn30}}
)

func TestCountAudienceAppliesConsentPerChannel(t *testing.T) {
	// setup is one statement, run after db.Open has loaded the fixture. Empty leaves the
	// fixture as it is.
	cases := []struct {
		name    string
		setup   string
		rule    segment.Rule
		matched int64
		sms     campaign.Reach
		email   campaign.Reach
	}{
		// The fixture as it is loaded.
		{
			name:    "the brief's rule: SMS and email each reach two of the three matched users, and not the same two",
			rule:    ruleBrief,
			matched: 3,
			sms:     campaign.Reach{Reachable: 2, NoConsent: 1},
			email:   campaign.Reach{Reachable: 2, NoConsent: 1},
		},
		{
			name:    "only matched users are split: Elif and Zeynep are outside the rule and in no count",
			rule:    ruleIstanbul,
			matched: 4,
			sms:     campaign.Reach{Reachable: 3, NoConsent: 1},
			email:   campaign.Reach{Reachable: 3, NoConsent: 1},
		},
		{
			name:    "a matched user with both consents is reachable on both channels",
			rule:    ruleOnlyCan,
			matched: 1,
			sms:     campaign.Reach{Reachable: 1, NoConsent: 0},
			email:   campaign.Reach{Reachable: 1, NoConsent: 0},
		},
		{
			name:    "a matched user with no consent is still matched, and reachable on neither channel",
			rule:    ruleOnlyZeynep,
			matched: 1,
			sms:     campaign.Reach{Reachable: 0, NoConsent: 1},
			email:   campaign.Reach{Reachable: 0, NoConsent: 1},
		},
		{
			name:    "a user without consent for both channels counts once in Matched",
			rule:    ruleNoPurchase,
			matched: 5,
			sms:     campaign.Reach{Reachable: 3, NoConsent: 2},
			email:   campaign.Reach{Reachable: 3, NoConsent: 2},
		},
		{
			name:    "nobody matches: every count is zero",
			rule:    ruleNobody,
			matched: 0,
			sms:     campaign.Reach{Reachable: 0, NoConsent: 0},
			email:   campaign.Reach{Reachable: 0, NoConsent: 0},
		},
		// Consent changed after loading. The fixture is symmetric between the channels; these
		// cases are not, so they tell SMS consent from email consent.
		{
			name:    "SMS consent only: reachable by SMS, no consent for email",
			setup:   "UPDATE users SET email_consent = false WHERE id = 4",
			rule:    ruleOnlyCan,
			matched: 1,
			sms:     campaign.Reach{Reachable: 1, NoConsent: 0},
			email:   campaign.Reach{Reachable: 0, NoConsent: 1},
		},
		{
			name:    "email consent only: reachable by email, no consent for SMS",
			setup:   "UPDATE users SET sms_consent = false WHERE id = 4",
			rule:    ruleOnlyCan,
			matched: 1,
			sms:     campaign.Reach{Reachable: 0, NoConsent: 1},
			email:   campaign.Reach{Reachable: 1, NoConsent: 0},
		},
		{
			name:    "withdrawing SMS consent moves the user to SMS.NoConsent and leaves email alone",
			setup:   "UPDATE users SET sms_consent = false WHERE id = 1",
			rule:    ruleBrief,
			matched: 3,
			sms:     campaign.Reach{Reachable: 1, NoConsent: 2},
			email:   campaign.Reach{Reachable: 2, NoConsent: 1},
		},
		{
			name:    "withdrawing email consent moves the user to Email.NoConsent and leaves SMS alone",
			setup:   "UPDATE users SET email_consent = false WHERE id = 1",
			rule:    ruleBrief,
			matched: 3,
			sms:     campaign.Reach{Reachable: 2, NoConsent: 1},
			email:   campaign.Reach{Reachable: 1, NoConsent: 2},
		},
		{
			name:    "nobody consents to SMS: SMS reaches no one, Matched and email are unchanged",
			setup:   "UPDATE users SET sms_consent = false",
			rule:    ruleBrief,
			matched: 3,
			sms:     campaign.Reach{Reachable: 0, NoConsent: 3},
			email:   campaign.Reach{Reachable: 2, NoConsent: 1},
		},
		{
			name:    "nobody consents to email: email reaches no one, Matched and SMS are unchanged",
			setup:   "UPDATE users SET email_consent = false",
			rule:    ruleBrief,
			matched: 3,
			sms:     campaign.Reach{Reachable: 2, NoConsent: 1},
			email:   campaign.Reach{Reachable: 0, NoConsent: 3},
		},
		{
			name:    "everybody consents to both: no matched user is lost on either channel",
			setup:   "UPDATE users SET sms_consent = true, email_consent = true",
			rule:    ruleBrief,
			matched: 3,
			sms:     campaign.Reach{Reachable: 3, NoConsent: 0},
			email:   campaign.Reach{Reachable: 3, NoConsent: 0},
		},
		{
			name:    "nobody consents to anything: the rule still matches the same users",
			setup:   "UPDATE users SET sms_consent = false, email_consent = false",
			rule:    ruleBrief,
			matched: 3,
			sms:     campaign.Reach{Reachable: 0, NoConsent: 3},
			email:   campaign.Reach{Reachable: 0, NoConsent: 3},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := db.Open(t)
			if tc.setup != "" {
				if _, err := pool.Exec(t.Context(), tc.setup); err != nil {
					t.Fatalf("setup %q: %v", tc.setup, err)
				}
			}
			got, err := campaign.CountAudience(t.Context(), pool, tc.rule)
			if err != nil {
				t.Fatalf("CountAudience: %v", err)
			}
			if got.Matched != tc.matched {
				t.Errorf("Matched = %d, want %d", got.Matched, tc.matched)
			}
			if got.SMS != tc.sms {
				t.Errorf("SMS = %+v, want %+v", got.SMS, tc.sms)
			}
			if got.Email != tc.email {
				t.Errorf("Email = %+v, want %+v", got.Email, tc.email)
			}
		})
	}
}

func TestCountAudienceSampleListsMatchedUsersWithTheirConsent(t *testing.T) {
	ayse := campaign.Person{FirstName: "Ayşe", City: "İstanbul", SMSConsent: true, EmailConsent: true}
	mehmet := campaign.Person{FirstName: "Mehmet", City: "İstanbul", SMSConsent: false, EmailConsent: true}
	gulizar := campaign.Person{FirstName: "Gülizar Nurhayat", City: "İstanbul", SMSConsent: true, EmailConsent: false}
	can := campaign.Person{FirstName: "Can", City: "İstanbul", SMSConsent: true, EmailConsent: true}
	elif := campaign.Person{FirstName: "Elif", City: "Ankara", SMSConsent: true, EmailConsent: true}
	ayseWithoutSMS := ayse
	ayseWithoutSMS.SMSConsent = false

	// setup is one statement, run after db.Open has loaded the fixture. Empty leaves the
	// fixture as it is.
	cases := []struct {
		name    string
		setup   string
		rule    segment.Rule
		matched int64
		sample  []campaign.Person
	}{
		{
			name:    "a matched user without consent for a channel is listed, with the consent for each channel, lowest id first",
			rule:    ruleBrief,
			matched: 3,
			sample:  []campaign.Person{ayse, mehmet, gulizar},
		},
		{
			// The UPDATE writes a new version of row 1, so the order of the rows on disk is
			// no longer the order of the ids.
			name:    "consent is shown as it is in the database now, and a rewritten row keeps its place by id",
			setup:   "UPDATE users SET sms_consent = false WHERE id = 1",
			rule:    ruleBrief,
			matched: 3,
			sample:  []campaign.Person{ayseWithoutSMS, mehmet, gulizar},
		},
		{
			// Without purchase events ruleNoPurchase matches all six users.
			name:    "more than five match: the five lowest ids are listed and Matched counts all six",
			setup:   "DELETE FROM events WHERE type = 'purchase'",
			rule:    ruleNoPurchase,
			matched: 6,
			sample:  []campaign.Person{ayse, mehmet, gulizar, can, elif},
		},
		{
			name:    "nobody matches: empty, not nil",
			rule:    ruleNobody,
			matched: 0,
			sample:  []campaign.Person{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := db.Open(t)
			if tc.setup != "" {
				if _, err := pool.Exec(t.Context(), tc.setup); err != nil {
					t.Fatalf("setup %q: %v", tc.setup, err)
				}
			}
			got, err := campaign.CountAudience(t.Context(), pool, tc.rule)
			if err != nil {
				t.Fatalf("CountAudience: %v", err)
			}
			if got.Matched != tc.matched {
				t.Errorf("Matched = %d, want %d", got.Matched, tc.matched)
			}
			if got.Sample == nil {
				t.Errorf("Sample is nil, want a non-nil slice")
			}
			if !slices.Equal(got.Sample, tc.sample) {
				t.Errorf("Sample = %+v, want %+v", got.Sample, tc.sample)
			}
		})
	}
}

func TestCountAudienceRefusesARuleSegmentCompileRefuses(t *testing.T) {
	cases := []struct {
		name string
		rule segment.Rule
	}{
		{
			name: "sms_consent is not a field of a rule",
			rule: segment.Rule{Conditions: []segment.Condition{
				inIstanbul,
				{Field: "sms_consent", Op: segment.OpEq, Value: "true"},
			}},
		},
		{
			name: "email_consent is not a field of a rule",
			rule: segment.Rule{Conditions: []segment.Condition{
				inIstanbul,
				{Field: "email_consent", Op: segment.OpEq, Value: "true"},
			}},
		},
		{
			name: "a rule without conditions is refused, it does not match everyone",
			rule: segment.Rule{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := db.Open(t)
			_, err := campaign.CountAudience(t.Context(), pool, tc.rule)
			if !errors.Is(err, segment.ErrInvalid) {
				t.Errorf("CountAudience error = %v, want an error for which errors.Is(err, segment.ErrInvalid) holds", err)
			}
		})
	}
}
