package campaign

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// Audience is who a rule matches and whom each channel can reach after consent.
type Audience struct {
	Matched int64 `json:"matched"` // users the rule matches, with or without consent
	SMS     Reach `json:"sms"`
	Email   Reach `json:"email"`
	// Sample holds up to five matched users, lowest id first. It is empty, never nil, when
	// nobody matches.
	Sample []Person `json:"sample"`
}

// Reach splits the matched users by their consent for one channel: Reachable + NoConsent = Matched.
type Reach struct {
	Reachable int64 `json:"reachable"`  // matched users who consented to this channel
	NoConsent int64 `json:"no_consent"` // matched users who did not
}

// Person is one sample user. It carries no email address and no phone number.
type Person struct {
	FirstName    string `json:"first_name"`
	City         string `json:"city"`
	SMSConsent   bool   `json:"sms_consent"`
	EmailConsent bool   `json:"email_consent"`
}

var errNotImplemented = errors.New("campaign: not implemented")

// CountAudience counts the users the rule matches, as they are in the database now. Nothing is
// stored. Consent is applied here, per channel, and never by the rule: a matched user without
// SMS consent counts in SMS.NoConsent and can still count in Email.Reachable.
//
// The rule is compiled with segment.Compile and run in a read-only transaction with a
// statement timeout. A rule that segment.Compile refuses returns its error, for which
// errors.Is(err, segment.ErrInvalid) holds.
func CountAudience(ctx context.Context, db *pgxpool.Pool, rule segment.Rule) (Audience, error) {
	return Audience{}, errNotImplemented
}
