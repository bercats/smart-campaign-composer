// Spec tests for work item 5, unit entries: Validate and Compile, without a database.
//
// The helpers at the end of this file state the contract of Compile once. The fuzz and the
// integration spec tests of this package use them as well.
package segment_test

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// A Problem is the typed error of a rejection, so it must be an error.
var _ error = segment.Problem{}

// allowed stands for the city values that are present in the database.
var allowed = segment.Values{"city": {"İstanbul", "Ankara", "İzmir"}}

// hostile holds strings that would change the query if one of them became SQL text.
var hostile = []string{
	`'; DROP TABLE users; --`,
	`İstanbul' OR '1'='1`,
	`" OR ""="`,
	`x'); DELETE FROM users; /*`,
	`*/ UNION SELECT id FROM users --`,
	`\'; DROP TABLE users; --`,
	`$1`,
	`$99`,
	`$$; DROP TABLE users; $$`,
	"İstanbul\x00'; DROP TABLE users; --",
	"İstanbul\n'; DROP TABLE users; --",
}

// validRules are rules that Validate accepts with allowed and that Compile accepts.
var validRules = []struct {
	name string
	rule segment.Rule
}{
	{"city equals a value", segment.Rule{Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
	}}},
	{"city is one of a list decoded from JSON", segment.Rule{Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", "İzmir"}},
	}}},
	{"city is one of a []string", segment.Rule{Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpIn, Value: []string{"Ankara", "İzmir"}},
	}}},
	{"city is one of a list of one", segment.Rule{Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpIn, Value: []any{"İzmir"}},
	}}},
	{"added to cart within days", segment.Rule{Conditions: []segment.Condition{
		{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
	}}},
	{"did not purchase within days", segment.Rule{Conditions: []segment.Condition{
		{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)},
	}}},
	{"the least days", segment.Rule{Conditions: []segment.Condition{
		{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(segment.MinDays)},
	}}},
	{"the most days", segment.Rule{Conditions: []segment.Condition{
		{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(segment.MaxDays)},
	}}},
	{"the rule of the brief in the case", segment.Rule{Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
		{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
		{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)},
	}}},
	{"one field in several conditions", segment.Rule{Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpIn, Value: []any{"İstanbul", "Ankara"}},
		{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
		{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
		{Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: new(7)},
	}}},
	{"the most conditions", segment.Rule{Conditions: conditions(segment.MaxConditions)}},
	{"with unmapped parts of the brief", segment.Rule{
		Conditions: []segment.Condition{
			{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
		},
		Unmapped: []string{"Samimi ama kısa olsun."},
	}},
}

// Spec: valid rules compile.

func TestValidRulesCompile(t *testing.T) {
	for _, tc := range validRules {
		t.Run(tc.name, func(t *testing.T) {
			checkProblems(t, segment.Validate(tc.rule, allowed), nil)
			compile(t, tc.rule)
		})
	}
}

func TestRuleDecodedFromJSONCompiles(t *testing.T) {
	const doc = `{
		"conditions": [
			{"field": "city", "op": "in", "value": ["İstanbul", "Ankara"], "within_days": null},
			{"field": "add_to_cart", "op": "did", "value": null, "within_days": 30},
			{"field": "purchase", "op": "did_not", "within_days": 45}
		],
		"unmapped": ["Samimi ama kısa olsun."]
	}`
	var rule segment.Rule
	if err := json.Unmarshal([]byte(doc), &rule); err != nil {
		t.Fatalf("decoding the rule: %v", err)
	}
	if len(rule.Conditions) != 3 {
		t.Fatalf("decoded %d conditions, want 3", len(rule.Conditions))
	}
	checkProblems(t, segment.Validate(rule, allowed), nil)
	sql, args := compile(t, rule)
	checkText(t, sql, args)
	checkValues(t, rule, args)
}

// Spec: each rejection returns the right typed error.

// One condition, one problem: the first check that fails, in the order unknown field,
// operator, value type, days range. Compile refuses every one of these rules.
func TestValidateRejectsACondition(t *testing.T) {
	cases := []struct {
		name string
		cond segment.Condition
		want segment.Code
	}{
		{"unknown field: a name that is not in the catalog",
			segment.Condition{Field: "country", Op: segment.OpEq, Value: "TR"}, segment.UnknownField},
		{"unknown field: no name",
			segment.Condition{Op: segment.OpEq, Value: "İstanbul"}, segment.UnknownField},
		{"unknown field: a users column that is not in the catalog",
			segment.Condition{Field: "email", Op: segment.OpEq, Value: "ayse@example.com"}, segment.UnknownField},
		{"unknown field: an events.type that is not in the catalog",
			segment.Condition{Field: "product_view", Op: segment.OpDid, WithinDays: new(30)}, segment.UnknownField},
		{"unknown field: a catalog name with a table in front",
			segment.Condition{Field: "users.city", Op: segment.OpEq, Value: "İstanbul"}, segment.UnknownField},
		{"unknown field: a catalog name with SQL behind it",
			segment.Condition{Field: "city = 'İstanbul' OR 1=1; --", Op: segment.OpEq, Value: "İstanbul"}, segment.UnknownField},
		{"unknown field: reported before the operator and the value",
			segment.Condition{Field: "country", Op: "like", Value: 42, WithinDays: new(0)}, segment.UnknownField},

		{"operator not allowed: did on an attribute",
			segment.Condition{Field: "city", Op: segment.OpDid, WithinDays: new(30)}, segment.OperatorNotAllowed},
		{"operator not allowed: did_not on an attribute",
			segment.Condition{Field: "city", Op: segment.OpDidNot, WithinDays: new(30)}, segment.OperatorNotAllowed},
		{"operator not allowed: eq on an event",
			segment.Condition{Field: "add_to_cart", Op: segment.OpEq, Value: "İstanbul"}, segment.OperatorNotAllowed},
		{"operator not allowed: in on an event",
			segment.Condition{Field: "purchase", Op: segment.OpIn, Value: []any{"İstanbul"}}, segment.OperatorNotAllowed},
		{"operator not allowed: an operator that does not exist",
			segment.Condition{Field: "city", Op: "like", Value: "İst%"}, segment.OperatorNotAllowed},
		{"operator not allowed: no operator",
			segment.Condition{Field: "city", Value: "İstanbul"}, segment.OperatorNotAllowed},
		{"operator not allowed: reported before the value and the days",
			segment.Condition{Field: "add_to_cart", Op: segment.OpEq, Value: 42, WithinDays: new(0)}, segment.OperatorNotAllowed},

		{"wrong value type: eq with a number",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: 42.0}, segment.WrongValueType},
		{"wrong value type: eq with a boolean",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: true}, segment.WrongValueType},
		{"wrong value type: eq without a value",
			segment.Condition{Field: "city", Op: segment.OpEq}, segment.WrongValueType},
		{"wrong value type: eq with a list",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: []any{"İstanbul"}}, segment.WrongValueType},
		{"wrong value type: eq with a []string",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: []string{"İstanbul"}}, segment.WrongValueType},
		{"wrong value type: eq with an object",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: map[string]any{"city": "İstanbul"}}, segment.WrongValueType},
		{"wrong value type: eq with days set",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: "İstanbul", WithinDays: new(30)}, segment.WrongValueType},
		{"wrong value type: eq with days set, reported before the allowed set",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: "Bursa", WithinDays: new(30)}, segment.WrongValueType},
		{"wrong value type: in with a string",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: "İstanbul"}, segment.WrongValueType},
		{"wrong value type: in without a value",
			segment.Condition{Field: "city", Op: segment.OpIn}, segment.WrongValueType},
		{"wrong value type: in with an empty list",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{}}, segment.WrongValueType},
		{"wrong value type: in with an empty []string",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []string{}}, segment.WrongValueType},
		{"wrong value type: in with an element that is not a string",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", 7.0}}, segment.WrongValueType},
		{"wrong value type: in with a null element",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", nil}}, segment.WrongValueType},
		{"wrong value type: in with a nested list",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{[]any{"Ankara"}}}, segment.WrongValueType},
		{"wrong value type: in with days set",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{"Ankara"}, WithinDays: new(30)}, segment.WrongValueType},
		{"wrong value type: did without days",
			segment.Condition{Field: "add_to_cart", Op: segment.OpDid}, segment.WrongValueType},
		{"wrong value type: did_not without days",
			segment.Condition{Field: "purchase", Op: segment.OpDidNot}, segment.WrongValueType},
		{"wrong value type: did with a value",
			segment.Condition{Field: "add_to_cart", Op: segment.OpDid, Value: "İstanbul", WithinDays: new(30)}, segment.WrongValueType},
		{"wrong value type: did_not with a value",
			segment.Condition{Field: "purchase", Op: segment.OpDidNot, Value: []any{"İstanbul"}, WithinDays: new(30)}, segment.WrongValueType},
		{"wrong value type: reported before the days range",
			segment.Condition{Field: "add_to_cart", Op: segment.OpDid, Value: "İstanbul", WithinDays: new(0)}, segment.WrongValueType},

		{"days out of range: did, one below MinDays",
			segment.Condition{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(segment.MinDays - 1)}, segment.DaysOutOfRange},
		{"days out of range: did, one above MaxDays",
			segment.Condition{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(segment.MaxDays + 1)}, segment.DaysOutOfRange},
		{"days out of range: did, negative",
			segment.Condition{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(-30)}, segment.DaysOutOfRange},
		{"days out of range: did_not, one below MinDays",
			segment.Condition{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(segment.MinDays - 1)}, segment.DaysOutOfRange},
		{"days out of range: did_not, one above MaxDays",
			segment.Condition{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(segment.MaxDays + 1)}, segment.DaysOutOfRange},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rule := segment.Rule{Conditions: []segment.Condition{tc.cond}}
			checkProblems(t, segment.Validate(rule, allowed), []segment.Problem{{Code: tc.want, Condition: 0}})
			checkRefused(t, rule)
		})
	}
}

// Problems of the whole rule come first with Condition -1, then one per condition in order.
// Compile refuses every one of these rules.
func TestValidateRejectsARule(t *testing.T) {
	oneTooMany := conditions(segment.MaxConditions + 1)
	oneTooManyOneUnknown := conditions(segment.MaxConditions + 1)
	oneTooManyOneUnknown[3].Field = "country"

	cases := []struct {
		name string
		rule segment.Rule
		want []segment.Problem
	}{
		{"no conditions: a nil list",
			segment.Rule{},
			[]segment.Problem{{Code: segment.NoConditions, Condition: -1}}},
		{"no conditions: an empty list",
			segment.Rule{Conditions: []segment.Condition{}},
			[]segment.Problem{{Code: segment.NoConditions, Condition: -1}}},
		{"no conditions: only unmapped parts",
			segment.Rule{Unmapped: []string{"Samimi ama kısa olsun."}},
			[]segment.Problem{{Code: segment.NoConditions, Condition: -1}}},
		{"too many conditions: one more than MaxConditions",
			segment.Rule{Conditions: oneTooMany},
			[]segment.Problem{{Code: segment.TooManyConditions, Condition: -1}}},
		{"too many conditions: the conditions are still checked",
			segment.Rule{Conditions: oneTooManyOneUnknown},
			[]segment.Problem{
				{Code: segment.TooManyConditions, Condition: -1},
				{Code: segment.UnknownField, Condition: 3},
			}},
		{"every problem, one per condition, in the order of the conditions",
			segment.Rule{Conditions: []segment.Condition{
				{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
				{Field: "country", Op: segment.OpEq, Value: "TR"},
				{Field: "add_to_cart", Op: segment.OpEq, Value: "İstanbul"},
				{Field: "city", Op: segment.OpIn, Value: []any{}},
				{Field: "city", Op: segment.OpEq, Value: "Bursa"},
				{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(segment.MaxDays + 1)},
				{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)},
			}},
			[]segment.Problem{
				{Code: segment.UnknownField, Condition: 1},
				{Code: segment.OperatorNotAllowed, Condition: 2},
				{Code: segment.WrongValueType, Condition: 3},
				{Code: segment.ValueNotAllowed, Condition: 4},
				{Code: segment.DaysOutOfRange, Condition: 5},
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkProblems(t, segment.Validate(tc.rule, allowed), tc.want)
			checkRefused(t, tc.rule)
		})
	}
}

// A value outside the allowed set is a problem for Validate only. Compile needs no database
// values: it accepts the rule, and the value is an argument that matches nobody.
func TestValidateRejectsAValueOutsideTheAllowedSet(t *testing.T) {
	cases := []struct {
		name string
		cond segment.Condition
	}{
		{"eq: a city that is not in the database",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: "Bursa"}},
		{"eq: another letter case",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: "istanbul"}},
		{"eq: another spelling",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: "Istanbul"}},
		{"eq: space around an allowed value",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: " İstanbul "}},
		{"eq: an empty string",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: ""}},
		{"eq: a hostile string",
			segment.Condition{Field: "city", Op: segment.OpEq, Value: hostile[0]}},
		{"in: the only element",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{"Bursa"}}},
		{"in: one element among allowed ones",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", "Bursa", "İzmir"}}},
		{"in: the last element of a []string",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []string{"İstanbul", "Bursa"}}},
		{"in: an empty string among allowed ones",
			segment.Condition{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", ""}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rule := segment.Rule{Conditions: []segment.Condition{tc.cond}}
			checkProblems(t, segment.Validate(rule, allowed), []segment.Problem{{Code: segment.ValueNotAllowed, Condition: 0}})
			sql, args := compile(t, rule)
			checkText(t, sql, args)
			checkValues(t, rule, args)
		})
	}
}

func TestValidateFieldWithoutAllowedValuesAllowsNoValue(t *testing.T) {
	cases := []struct {
		name   string
		values segment.Values
	}{
		{"nil values", nil},
		{"empty values", segment.Values{}},
		{"an entry for another field only", segment.Values{"add_to_cart": {"İstanbul", "Ankara"}}},
		{"an entry without values", segment.Values{"city": {}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := []segment.Problem{{Code: segment.ValueNotAllowed, Condition: 0}}
			eq := segment.Rule{Conditions: []segment.Condition{{Field: "city", Op: segment.OpEq, Value: "İstanbul"}}}
			checkProblems(t, segment.Validate(eq, tc.values), want)
			in := segment.Rule{Conditions: []segment.Condition{{Field: "city", Op: segment.OpIn, Value: []any{"İstanbul", "Ankara"}}}}
			checkProblems(t, segment.Validate(in, tc.values), want)
		})
	}
}

// A field name is only a key into the catalog and an operator is one of four: a hostile
// string in either place is refused, and Compile returns no text at all.
func TestHostileFieldAndOperatorAreRefused(t *testing.T) {
	for _, h := range hostile {
		t.Run(strconv.Quote(h), func(t *testing.T) {
			field := segment.Rule{Conditions: []segment.Condition{{Field: h, Op: segment.OpEq, Value: "İstanbul"}}}
			checkProblems(t, segment.Validate(field, allowed), []segment.Problem{{Code: segment.UnknownField, Condition: 0}})
			checkRefused(t, field)

			op := segment.Rule{Conditions: []segment.Condition{{Field: "city", Op: h, Value: "İstanbul"}}}
			checkProblems(t, segment.Validate(op, allowed), []segment.Problem{{Code: segment.OperatorNotAllowed, Condition: 0}})
			checkRefused(t, op)
		})
	}
}

// Spec: no value from the rule appears in the SQL text.

func TestCompileNoValueAppearsInTheText(t *testing.T) {
	rule := segment.Rule{
		Conditions: []segment.Condition{
			{Field: "city", Op: segment.OpEq, Value: "Zonguldak"},
			{Field: "city", Op: segment.OpIn, Value: []any{"Kastamonu", "Çanakkale"}},
			{Field: "city", Op: segment.OpIn, Value: []string{"Gaziantep"}},
			{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(173)},
			{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(289)},
		},
		Unmapped: []string{"Tekirdağ"},
	}
	sql, args := compile(t, rule)
	// The number of a placeholder is not a value: $17 followed by 3 must not read as 173.
	text := placeholder.ReplaceAllLiteralString(sql, "?")
	for _, v := range []string{"Zonguldak", "Kastamonu", "Çanakkale", "Gaziantep", "173", "289", "Tekirdağ"} {
		if strings.Contains(text, v) {
			t.Errorf("the text holds the value %q:\n%s", v, sql)
		}
	}
	checkText(t, sql, args)
	checkValues(t, rule, args)
}

// Two rules that differ only in Value or WithinDays compile to the same text.
func TestCompileTextDependsOnlyOnFieldAndOp(t *testing.T) {
	cases := []struct {
		name string
		a, b []segment.Condition
	}{
		{"another value for eq",
			[]segment.Condition{{Field: "city", Op: segment.OpEq, Value: "İstanbul"}},
			[]segment.Condition{{Field: "city", Op: segment.OpEq, Value: "Ankara"}}},
		{"a longer list for in",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"Ankara"}}},
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"Ankara", "İzmir", "Bursa"}}}},
		{"a list decoded from JSON and a []string",
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", "İzmir"}}},
			[]segment.Condition{{Field: "city", Op: segment.OpIn, Value: []string{"Ankara", "İzmir"}}}},
		{"the least and the most days for did",
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(segment.MinDays)}},
			[]segment.Condition{{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(segment.MaxDays)}}},
		{"the least and the most days for did_not",
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(segment.MinDays)}},
			[]segment.Condition{{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(segment.MaxDays)}}},
		{"every value of the rule of the brief",
			[]segment.Condition{
				{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)},
			},
			[]segment.Condition{
				{Field: "city", Op: segment.OpEq, Value: "İzmir"},
				{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(7)},
				{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(90)},
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := compile(t, segment.Rule{Conditions: tc.a})
			b, _ := compile(t, segment.Rule{Conditions: tc.b})
			if a != b {
				t.Errorf("the text changed with the values:\n%s\n%s", a, b)
			}
		})
	}
}

// Spec: the placeholder count equals the argument count.

// checkText also holds the rest of that sentence of the contract: no quote, no semicolon,
// no comment marker.
func TestCompilePlaceholderCountEqualsArgumentCount(t *testing.T) {
	for _, tc := range validRules {
		t.Run(tc.name, func(t *testing.T) {
			sql, args := compile(t, tc.rule)
			if len(args) == 0 {
				t.Errorf("Compile returned no arguments, but every rule has a value")
			}
			checkText(t, sql, args)
		})
	}
}

// Spec: hostile strings such as '; DROP TABLE users; -- stay in the arguments.

func TestCompileHostileStringsStayInArgs(t *testing.T) {
	want, _ := compile(t, segment.Rule{Conditions: []segment.Condition{
		{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
		{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", "İzmir"}},
		{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
	}})
	for _, h := range hostile {
		t.Run(strconv.Quote(h), func(t *testing.T) {
			rule := segment.Rule{
				Conditions: []segment.Condition{
					{Field: "city", Op: segment.OpEq, Value: h},
					{Field: "city", Op: segment.OpIn, Value: []any{"Ankara", h}},
					{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
				},
				Unmapped: []string{h},
			}
			checkProblems(t, segment.Validate(rule, allowed), []segment.Problem{
				{Code: segment.ValueNotAllowed, Condition: 0},
				{Code: segment.ValueNotAllowed, Condition: 1},
			})
			sql, args := compile(t, rule)
			if sql != want {
				t.Errorf("the text changed with a hostile value:\n got %s\nwant %s", sql, want)
			}
			checkText(t, sql, args)
			checkValues(t, rule, args)
		})
	}
}

// Helpers.

// conditions returns n valid event conditions, each with its own number of days.
func conditions(n int) []segment.Condition {
	c := make([]segment.Condition, n)
	for i := range c {
		c[i] = segment.Condition{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(i + 1)}
	}
	return c
}

// compile returns the text and the args of a rule that Compile must accept.
func compile(t *testing.T, r segment.Rule) (string, []any) {
	t.Helper()
	sql, args, err := segment.Compile(r)
	if err != nil {
		t.Fatalf("Compile refused the rule: %v", err)
	}
	if strings.TrimSpace(sql) == "" {
		t.Fatalf("Compile returned an empty text and no error")
	}
	return sql, args
}

// checkRefused reports it when Compile does not refuse the rule the way it promises: an
// error that is ErrInvalid, an empty text and nil args.
func checkRefused(t *testing.T, r segment.Rule) {
	t.Helper()
	sql, args, err := segment.Compile(r)
	if !errors.Is(err, segment.ErrInvalid) {
		t.Errorf("Compile returned the error %v, want one that is ErrInvalid", err)
	}
	if sql != "" || args != nil {
		t.Errorf("Compile returned the text %q and the args %#v for a rule it must refuse, want an empty text and nil args", sql, args)
	}
}

// checkProblems compares what Validate returned with the wanted problems: Code and Condition,
// in order. Of a Message it asks only that it is there.
func checkProblems(t *testing.T, got, want []segment.Problem) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("Validate returned %d problems, want %d\n got %#v\nwant %#v", len(got), len(want), got, want)
		return
	}
	for i := range want {
		if got[i].Code != want[i].Code || got[i].Condition != want[i].Condition {
			t.Errorf("problem %d is %s at condition %d, want %s at condition %d",
				i, got[i].Code, got[i].Condition, want[i].Code, want[i].Condition)
		}
		if got[i].Message == "" {
			t.Errorf("problem %d (%s) has an empty Message", i, got[i].Code)
		}
	}
}

var placeholder = regexp.MustCompile(`\$[0-9]+`)

// checkText reports every way the text breaks what Compile promises about it: no quote, no
// semicolon, no comment marker, and placeholders $1 to $n without a gap, n being len(args).
func checkText(t *testing.T, sql string, args []any) {
	t.Helper()
	for _, s := range []string{"'", `"`, ";", "--", "/*"} {
		if strings.Contains(sql, s) {
			t.Errorf("the text holds %s:\n%s", s, sql)
		}
	}
	used := map[int]bool{}
	for _, p := range placeholder.FindAllString(sql, -1) {
		n, err := strconv.Atoi(p[1:])
		if err != nil || n < 1 || n > len(args) {
			t.Errorf("the text refers to %s, but there are %d arguments:\n%s", p, len(args), sql)
			continue
		}
		used[n] = true
	}
	for n := 1; n <= len(args); n++ {
		if !used[n] {
			t.Errorf("the text never refers to $%d, but there are %d arguments:\n%s", n, len(args), sql)
		}
	}
}

// checkValues reports every value of the rule that args does not hold in the form Compile
// promises: a string for OpEq, one []string with the whole list for OpIn, an int for
// WithinDays, and the events.type of an event condition as a string. The contract does not
// fix the order inside the list, so a list is compared without regard to order.
func checkValues(t *testing.T, r segment.Rule, args []any) {
	t.Helper()
	for i, c := range r.Conditions {
		switch c.Op {
		case segment.OpEq:
			s, ok := c.Value.(string)
			if !ok || !slices.Contains(args, any(s)) {
				t.Errorf("condition %d: the value %#v is not a string in the args %#v", i, c.Value, args)
			}
		case segment.OpIn:
			want, ok := c.Value.([]string)
			if list, isAny := c.Value.([]any); isAny {
				ok = true
				for _, e := range list {
					s, isString := e.(string)
					ok = ok && isString
					want = append(want, s)
				}
			}
			held := slices.ContainsFunc(args, func(a any) bool {
				got, isList := a.([]string)
				return isList && slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want)))
			})
			if !ok || !held {
				t.Errorf("condition %d: the list %#v is not one []string in the args %#v", i, c.Value, args)
			}
		case segment.OpDid, segment.OpDidNot:
			if c.WithinDays == nil || !slices.Contains(args, any(*c.WithinDays)) {
				t.Errorf("condition %d: the number of days is not an int in the args %#v", i, args)
			}
			if !slices.Contains(args, any(c.Field)) {
				t.Errorf("condition %d: the events.type %q is not a string in the args %#v", i, c.Field, args)
			}
		default:
			t.Errorf("condition %d: a rule with the operator %q compiled", i, c.Op)
		}
	}
}
