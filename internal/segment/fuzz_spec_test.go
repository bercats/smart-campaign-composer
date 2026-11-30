// Spec test for work item 5, fuzz entry. The seeds run with a plain go test; to search further:
//
//	go test -fuzz FuzzRuleIsRefusedOrCompiles ./internal/segment/
//
// It uses allowed, checkText and checkValues from segment_spec_test.go.
package segment_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// For any input that decodes into a Rule, which is how Claude's output arrives, one of two
// things holds. Either Validate reports a problem other than ValueNotAllowed and Compile
// refuses the rule with ErrInvalid, an empty text and nil args. Or Compile returns SQL of the
// expected shape: no quote, semicolon or comment marker, placeholders $1 to $n for n args,
// every value in the args, and a text that is the same for any other values.
func FuzzRuleIsRefusedOrCompiles(f *testing.F) {
	for _, seed := range []string{
		// Valid rules.
		`{"conditions":[{"field":"city","op":"eq","value":"İstanbul"},{"field":"add_to_cart","op":"did","within_days":30},{"field":"purchase","op":"did_not","within_days":30}],"unmapped":["Samimi ama kısa olsun."]}`,
		`{"conditions":[{"field":"city","op":"in","value":["Ankara","İzmir"]}]}`,
		`{"conditions":[{"field":"add_to_cart","op":"did","within_days":1},{"field":"purchase","op":"did_not","within_days":365}]}`,

		// Hostile strings as a value, in a list, as a field, as an operator, as an unmapped
		// part and as the value of an event condition.
		`{"conditions":[{"field":"city","op":"eq","value":"'; DROP TABLE users; --"}]}`,
		`{"conditions":[{"field":"city","op":"in","value":["\" OR \"\"=\"","*/ UNION SELECT id FROM users --","$1","$$; DROP TABLE users; $$"]}]}`,
		`{"conditions":[{"field":"city","op":"eq","value":"İstanbul\u0000\n\\'; DROP TABLE users; /*"}]}`,
		`{"conditions":[{"field":"city'; DROP TABLE users; --","op":"eq","value":"İstanbul"}]}`,
		`{"conditions":[{"field":"city","op":"eq'; DROP TABLE users; --","value":"İstanbul"}]}`,
		`{"conditions":[{"field":"city","op":"eq","value":"İstanbul"}],"unmapped":["'; DROP TABLE users; --"]}`,
		`{"conditions":[{"field":"add_to_cart","op":"did","value":"'; DROP TABLE users; --","within_days":30}]}`,

		// One rule for each rejection.
		`{"conditions":[{"field":"product_view","op":"did","within_days":7}]}`,
		`{"conditions":[{"field":"city","op":"did","within_days":7}]}`,
		`{"conditions":[{"field":"add_to_cart","op":"eq","value":"İstanbul"}]}`,
		`{"conditions":[{"field":"city","op":"eq","value":42}]}`,
		`{"conditions":[{"field":"city","op":"eq","value":{"a":["b"]}}]}`,
		`{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":30}]}`,
		`{"conditions":[{"field":"city","op":"in","value":[]}]}`,
		`{"conditions":[{"field":"city","op":"in","value":["Ankara",7,null,["İzmir"]]}]}`,
		`{"conditions":[{"field":"city","op":"in","value":"Ankara"}]}`,
		`{"conditions":[{"field":"add_to_cart","op":"did"}]}`,
		`{"conditions":[{"field":"city","op":"eq","value":"Bursa"}]}`,
		`{"conditions":[{"field":"add_to_cart","op":"did","within_days":0}]}`,
		`{"conditions":[{"field":"purchase","op":"did_not","within_days":366}]}`,
		`{"conditions":[{"field":"purchase","op":"did_not","within_days":-9223372036854775808}]}`,
		`{"conditions":[]}`,
		`{}`,
		`null`,
		`{"conditions":[` + strings.Repeat(`{"field":"city","op":"eq","value":"İstanbul"},`, segment.MaxConditions) + `{"field":"city","op":"eq","value":"İstanbul"}]}`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var rule segment.Rule
		if err := json.Unmarshal(data, &rule); err != nil {
			t.Skip("the input is not the JSON of a rule")
		}

		refused := false
		for _, p := range segment.Validate(rule, allowed) {
			if p.Condition < -1 || p.Condition >= len(rule.Conditions) {
				t.Errorf("the problem %s points at condition %d of %d", p.Code, p.Condition, len(rule.Conditions))
			}
			if p.Message == "" {
				t.Errorf("the problem %s has an empty Message", p.Code)
			}
			if p.Code != segment.ValueNotAllowed {
				refused = true
			}
		}

		sql, args, err := segment.Compile(rule)
		if refused {
			if !errors.Is(err, segment.ErrInvalid) || sql != "" || args != nil {
				t.Fatalf("Validate refused the rule, but Compile returned the text %q, the args %#v and the error %v", sql, args, err)
			}
			return
		}
		if err != nil || strings.TrimSpace(sql) == "" {
			t.Fatalf("Validate reported nothing that Compile refuses, but Compile returned the text %q and the error %v", sql, err)
		}
		checkText(t, sql, args)
		checkValues(t, rule, args)

		// The text depends only on Field and Op: the same conditions with other values
		// compile to the same text.
		var other segment.Rule
		for _, c := range rule.Conditions {
			switch c.Op {
			case segment.OpEq:
				c.Value = "x"
			case segment.OpIn:
				c.Value = []string{"x"}
			default:
				c.WithinDays = new(1)
			}
			other.Conditions = append(other.Conditions, c)
		}
		otherSQL, _, err := segment.Compile(other)
		if err != nil {
			t.Fatalf("Compile refused the same conditions with other values: %v", err)
		}
		if otherSQL != sql {
			t.Errorf("the text changed with the values:\n%s\n%s", sql, otherSQL)
		}
	})
}
