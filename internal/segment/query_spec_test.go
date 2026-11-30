//go:build integration

// Spec tests for work item 5, integration entries: the compiled query against real Postgres.
//
// The fixture that db.Open loads, as these tests read it:
//
//	id  city      events, by age at the time of Open
//	1   İstanbul  add_to_cart 3 days
//	2   İstanbul  add_to_cart 10 days, purchase 60 days
//	3   İstanbul  add_to_cart 29 days
//	4   İstanbul  add_to_cart 5 days, purchase 4 days
//	5   Ankara    add_to_cart 2 days
//	6   İzmir     product_view 1 day
//
// Consent is not part of a rule and not part of this query, so users without consent are in
// the expected ids. The tests share one database and must not run in parallel.
//
// It uses compile and hostile from segment_spec_test.go.
package segment_test

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// checkAudience compiles the conditions as one rule, runs the text with the args on the pool
// and compares the ids with want. The order of the rows is not defined, so both sides are
// sorted first; an id that is returned twice then shows as a difference.
func checkAudience(t *testing.T, pool *pgxpool.Pool, conds []segment.Condition, want []int64) {
	t.Helper()
	sql, args := compile(t, segment.Rule{Conditions: conds})
	rows, err := pool.Query(t.Context(), sql, args...)
	if err != nil {
		t.Fatalf("running the compiled query: %v\n%s", err, sql)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatalf("reading the ids: %v\n%s", err, sql)
	}
	slices.Sort(got)
	if !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("the query returned the ids %v, want %v\n%s", got, want, sql)
	}
}

// Spec: each condition type returns exactly the expected ids, including negation.
func TestQueryReturnsExactlyTheMatchingUsers(t *testing.T) {
	pool := db.Open(t)
	cases := []struct {
		name  string
		conds []segment.Condition
		want  []int64
	}{
		{"eq: a city with several users",
			[]segment.Condition{{Field: "city", Op: segment.OpEq, Value: "İstanbul"}},
			[]int64{1, 2, 3, 4}},
		{"eq: a city with one user",
			[]segment.Condition{{Field: "city", Op: segment.OpEq, Value: "Ankara"}},
			[]int64{5}},
		{"eq: a value that is not in the database matches nobody",
			[]segment.Condition{{Field: "city", Op: segment.OpEq, Value: "Bursa"}},
			nil},
		{"eq: another letter case does not equal",
			[]segment.Condition{{Field: "city", Op: segment.OpEq, Value: "istanbul"}},
			nil},
		{"eq: a hostile string is a value that matches nobody",
			[]segment.Condition{{Field: "city", Op: segment.OpEq, Value: hostile[0]}},
			nil},

		{"in: two cities",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"Ankara", "İzmir"}}},
			[]int64{5, 6}},
		{"in: a list decoded from JSON",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", "İzmir"}}},
			[]int64{5, 6}},
		{"in: a list of one",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"İstanbul"}}},
			[]int64{1, 2, 3, 4}},
		{"in: every city",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"İstanbul", "Ankara", "İzmir"}}},
			[]int64{1, 2, 3, 4, 5, 6}},
		{"in: an element that is not in the database adds nobody",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"Ankara", "Bursa"}}},
			[]int64{5}},
		{"in: only values that are not in the database",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"Bursa", "Adana"}}},
			nil},
		{"in: a hostile string is one more element that matches nobody",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []any{hostile[0], "İzmir"}}},
			[]int64{6}},

		{"did: add_to_cart within 30 days, a product_view does not count",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)}},
			[]int64{1, 2, 3, 4, 5}},
		{"did: add_to_cart within 7 days leaves out the older events",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(7)}},
			[]int64{1, 4, 5}},
		{"did: add_to_cart within 1 day",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(1)}},
			nil},
		{"did: add_to_cart within 365 days",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(365)}},
			[]int64{1, 2, 3, 4, 5}},
		{"did: purchase within 30 days leaves out the purchase of 60 days ago",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDid, WithinDays: new(30)}},
			[]int64{4}},
		{"did: purchase within 365 days",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDid, WithinDays: new(365)}},
			[]int64{2, 4}},

		{"did_not: add_to_cart within 30 days",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(30)}},
			[]int64{6}},
		{"did_not: add_to_cart within 7 days takes in the users with older events only",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(7)}},
			[]int64{2, 3, 6}},
		{"did_not: add_to_cart within 1 day",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(1)}},
			[]int64{1, 2, 3, 4, 5, 6}},
		{"did_not: purchase within 30 days takes in the purchase of 60 days ago",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)}},
			[]int64{1, 2, 3, 5, 6}},
		{"did_not: purchase within 365 days",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(365)}},
			[]int64{1, 3, 5, 6}},

		{"all conditions hold: the rule of the brief in the case",
			[]segment.Condition{
				{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)},
			},
			[]int64{1, 2, 3}},
		{"all conditions hold: in and did_not",
			[]segment.Condition{
				{Field: "city", Op: segment.OpIn, Value: []string{"Ankara", "İzmir"}},
				{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(30)},
			},
			[]int64{6}},
		{"all conditions hold: did and did_not on one field, over different days",
			[]segment.Condition{
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(7)},
			},
			[]int64{2, 3}},
		{"all conditions hold: did on two fields",
			[]segment.Condition{
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				{Field: "purchase", Op: segment.OpDid, WithinDays: new(365)},
			},
			[]int64{2, 4}},
		{"all conditions hold: two cities at once match nobody",
			[]segment.Condition{
				{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
				{Field: "city", Op: segment.OpEq, Value: "Ankara"},
			},
			nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkAudience(t, pool, tc.conds, tc.want)
		})
	}
}

// Spec: negation. A user with no events at all matches did_not, and never did.
func TestQueryDidNotMatchesAUserWithNoEvents(t *testing.T) {
	pool := db.Open(t)
	var id int64
	err := pool.QueryRow(t.Context(), `
		INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
		VALUES ('Deniz', 'deniz@example.com', '+900000000007', 'Bursa', true, true)
		RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatalf("adding a user without events: %v", err)
	}

	cases := []struct {
		name  string
		conds []segment.Condition
		want  []int64
	}{
		{"did_not add_to_cart takes the user in",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(365)}},
			[]int64{6, id}},
		{"did_not purchase takes the user in",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)}},
			[]int64{1, 2, 3, 5, 6, id}},
		{"did add_to_cart leaves the user out",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(365)}},
			[]int64{1, 2, 3, 4, 5}},
		{"the city of the user and did_not",
			[]segment.Condition{
				{Field: "city", Op: segment.OpEq, Value: "Bursa"},
				{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(1)},
			},
			[]int64{id}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkAudience(t, pool, tc.conds, tc.want)
		})
	}
}

// Spec: the day boundary. An event counts when it occurred later than now() minus WithinDays
// days. The purchases added here lie one hour on each side of the 30 day and of the 1 day
// boundary; the fixture adds a purchase of 4 days ago (user 4) and one of 60 days ago (user 2).
func TestQueryDayBoundary(t *testing.T) {
	pool := db.Open(t)
	_, err := pool.Exec(t.Context(), `
		INSERT INTO events (user_id, type, occurred_at) VALUES
			(1, 'purchase', now() - interval '30 days' + interval '1 hour'),
			(3, 'purchase', now() - interval '30 days' - interval '1 hour'),
			(5, 'purchase', now() - interval '1 day' + interval '1 hour'),
			(6, 'purchase', now() - interval '1 day' - interval '1 hour')`)
	if err != nil {
		t.Fatalf("adding the events at the boundary: %v", err)
	}

	cases := []struct {
		name  string
		conds []segment.Condition
		want  []int64
	}{
		{"did 1 day: 23 hours ago is inside, 25 hours ago is outside",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDid, WithinDays: new(1)}},
			[]int64{5}},
		{"did_not 1 day: the negation",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(1)}},
			[]int64{1, 2, 3, 4, 6}},
		{"did 2 days: 25 hours ago is inside",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDid, WithinDays: new(2)}},
			[]int64{5, 6}},
		{"did 29 days: an hour less than 30 days ago is outside",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDid, WithinDays: new(29)}},
			[]int64{4, 5, 6}},
		{"did 30 days: an hour less than 30 days ago is inside, an hour more is outside",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDid, WithinDays: new(30)}},
			[]int64{1, 4, 5, 6}},
		{"did_not 30 days: the negation",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)}},
			[]int64{2, 3}},
		{"did 31 days: an hour more than 30 days ago is inside",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDid, WithinDays: new(31)}},
			[]int64{1, 3, 4, 5, 6}},
		{"did_not 31 days: the negation",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(31)}},
			[]int64{2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkAudience(t, pool, tc.conds, tc.want)
		})
	}
}

// Spec: a user with several matching events appears once. After the events added here user 1
// has four add_to_cart and two purchase events inside 30 days, and user 2 has three purchases,
// all older than 30 days.
func TestQueryReturnsAUserOnceHoweverManyEventsMatch(t *testing.T) {
	pool := db.Open(t)
	_, err := pool.Exec(t.Context(), `
		INSERT INTO events (user_id, type, occurred_at) VALUES
			(1, 'add_to_cart', now() - interval '1 day'),
			(1, 'add_to_cart', now() - interval '2 days'),
			(1, 'add_to_cart', now() - interval '4 days'),
			(1, 'purchase',    now() - interval '1 day'),
			(1, 'purchase',    now() - interval '2 days'),
			(2, 'purchase',    now() - interval '90 days'),
			(2, 'purchase',    now() - interval '120 days')`)
	if err != nil {
		t.Fatalf("adding the extra events: %v", err)
	}

	cases := []struct {
		name  string
		conds []segment.Condition
		want  []int64
	}{
		{"four matching events of one type",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)}},
			[]int64{1, 2, 3, 4, 5}},
		{"matching events of two types",
			[]segment.Condition{
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				{Field: "purchase", Op: segment.OpDid, WithinDays: new(30)},
			},
			[]int64{1, 4}},
		{"one event field in two conditions",
			[]segment.Condition{
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(7)},
			},
			[]int64{1, 4, 5}},
		{"with attribute conditions",
			[]segment.Condition{
				{Field: "city", Op: segment.OpIn, Value: []string{"İstanbul", "Ankara"}},
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				{Field: "purchase", Op: segment.OpDid, WithinDays: new(365)},
			},
			[]int64{1, 2, 4}},
		{"did_not, with several events outside the days",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)}},
			[]int64{2, 3, 5, 6}},
		{"did_not leaves out a user with several matching events",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(30)}},
			[]int64{6}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkAudience(t, pool, tc.conds, tc.want)
		})
	}
}
