package campaign

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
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

// CountAudience counts the users the rule matches, as they are in the database now. Nothing is
// stored. Consent is applied here, per channel, and never by the rule: a matched user without
// SMS consent counts in SMS.NoConsent and can still count in Email.Reachable.
//
// The rule is compiled with segment.Compile and run in a read-only transaction with a
// statement timeout. A rule that segment.Compile refuses returns its error, for which
// errors.Is(err, segment.ErrInvalid) holds.
func CountAudience(ctx context.Context, db *pgxpool.Pool, rule segment.Rule) (Audience, error) {
	matching, args, err := segment.Compile(rule)
	if err != nil {
		return Audience{}, err
	}
	var a Audience
	err = readOnly(ctx, db, func(tx pgx.Tx) error {
		// The compiled query returns each matching id once, and users is read once per id, so a
		// user with many events is counted once.
		var sms, email int64
		err := tx.QueryRow(ctx, `
			SELECT count(*), count(*) FILTER (WHERE sms_consent), count(*) FILTER (WHERE email_consent)
			FROM users WHERE id IN (`+matching+`)`, args...).Scan(&a.Matched, &sms, &email)
		if err != nil {
			return err
		}
		a.SMS = Reach{Reachable: sms, NoConsent: a.Matched - sms}
		a.Email = Reach{Reachable: email, NoConsent: a.Matched - email}

		rows, _ := tx.Query(ctx, `
			SELECT first_name, city, sms_consent, email_consent
			FROM users WHERE id IN (`+matching+`) ORDER BY id LIMIT 5`, args...)
		a.Sample, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Person]) // empty, not nil, without rows
		return err
	})
	return a, err
}

// recipients is the audience of an approved campaign, read from its messages: who was matched
// when it was approved, whatever the users and their events are now. Only the name and the
// city of a sample person are read from users.
func recipients(ctx context.Context, db *pgxpool.Pool, id int64) (Audience, error) {
	var a Audience
	err := readOnly(ctx, db, func(tx pgx.Tx) error {
		var sms, email int64
		err := tx.QueryRow(ctx, `
			SELECT count(DISTINCT user_id),
			       count(*) FILTER (WHERE channel = 'sms' AND status <> 'skipped'),
			       count(*) FILTER (WHERE channel = 'email' AND status <> 'skipped')
			FROM messages WHERE campaign_id = $1`, id).Scan(&a.Matched, &sms, &email)
		if err != nil {
			return err
		}
		a.SMS = Reach{Reachable: sms, NoConsent: a.Matched - sms}
		a.Email = Reach{Reachable: email, NoConsent: a.Matched - email}

		rows, _ := tx.Query(ctx, `
			SELECT u.first_name, u.city,
			       bool_or(m.channel = 'sms' AND m.status <> 'skipped'),
			       bool_or(m.channel = 'email' AND m.status <> 'skipped')
			FROM messages m JOIN users u ON u.id = m.user_id
			WHERE m.campaign_id = $1
			GROUP BY u.id ORDER BY u.id LIMIT 5`, id)
		a.Sample, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Person])
		return err
	})
	return a, err
}

// readOnly is where an audience is read, and the only place a compiled rule runs on its own.
// Read only, so a rule can change nothing even if the compiler were wrong. Repeatable read, so
// everything fn reads is one snapshot.
func readOnly(ctx context.Context, db *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	return pgx.BeginTxFunc(ctx, db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = 5000`); err != nil { // milliseconds
			return err
		}
		return fn(tx)
	})
}

// LongestFirstName returns the first name with the most code points among the users the
// campaign's rule matches now, with or without consent. It is what content.Validate measures
// with, so that the copy fits everyone. The campaign has to have a rule with a condition.
func LongestFirstName(ctx context.Context, db *pgxpool.Pool, id int64) (string, error) {
	var rule segment.Rule
	if err := db.QueryRow(ctx, `SELECT rule FROM campaigns WHERE id = $1`, id).Scan(&rule); err != nil {
		return "", err
	}
	matching, args, err := segment.Compile(rule)
	if err != nil {
		return "", err
	}
	var name string
	err = readOnly(ctx, db, func(tx pgx.Tx) error {
		// char_length counts code points, as content.Measure does. The name breaks a tie, so the
		// answer is the same on every call.
		err := tx.QueryRow(ctx, `
			SELECT first_name FROM users WHERE id IN (`+matching+`)
			ORDER BY char_length(first_name) DESC, first_name LIMIT 1`, args...).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // nobody matches: no name
		}
		return err
	})
	return name, err
}

// AllowedValues loads what segment.Validate checks values against: for each Attribute field
// of the catalog, the values present in users and the field's Known ones, sorted, each once.
func AllowedValues(ctx context.Context, db *pgxpool.Pool) (segment.Values, error) {
	values := segment.Values{}
	for _, f := range segment.Catalog {
		if f.Kind != segment.Attribute {
			continue
		}
		// Column is a constant of the catalog, never part of a rule.
		rows, _ := db.Query(ctx, `SELECT DISTINCT `+f.Column+` FROM users ORDER BY 1`)
		list, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
		list = append(list, f.Known...)
		slices.Sort(list)
		values[f.Name] = slices.Compact(list)
	}
	return values, nil
}
