// Package segment turns a segment rule into an audience query. It does no I/O.
//
// A rule is data that came from Claude. Nothing in it ever becomes SQL text: a field name is
// only a key into the catalog, and every value travels as a query argument.
package segment

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	// MaxConditions is the most conditions a rule may hold. The least is one.
	MaxConditions = 10
	// MinDays and MaxDays bound an event condition's WithinDays, both inclusive.
	MinDays = 1
	MaxDays = 365
)

// The operators. Attribute fields take OpEq and OpIn, event fields take OpDid and OpDidNot.
const (
	OpEq     = "eq"      // the user's value equals Value
	OpIn     = "in"      // the user's value is one of the list in Value
	OpDid    = "did"     // the user has at least one such event in the last WithinDays days
	OpDidNot = "did_not" // the user has no such event in the last WithinDays days
)

// Rule is a segment: the users for whom every condition holds. It is decoded from JSON with
// encoding/json, both as Claude's output and as a campaign's stored rule.
type Rule struct {
	Conditions []Condition `json:"conditions"`
	// Unmapped quotes the parts of the brief the rule could not express. It is shown to the
	// marketer as a warning and has no effect on Validate or Compile.
	Unmapped []string `json:"unmapped"`
}

// Condition is one check on one catalog field.
type Condition struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	// Value is a string for OpEq, a list of strings for OpIn, and nil for an event field.
	// A list is a []any whose elements are all strings, which is what encoding/json decodes,
	// or a []string.
	Value any `json:"value"`
	// WithinDays is set for an event field and nil for an attribute field.
	WithinDays *int `json:"within_days"`
}

// Kind says what a catalog field is about.
type Kind int

const (
	// Attribute is a column of users, compared with OpEq or OpIn.
	Attribute Kind = iota
	// Event is a type of event, checked with OpDid or OpDidNot over a number of days.
	Event
)

// Field is one row of the catalog.
type Field struct {
	Name string // the name a rule uses; for an Event it is also the events.type value
	Kind Kind
	// Column is the users column of an Attribute. It is empty for an Event.
	Column string
	Ops    []string // the operators a rule may use with this field
	// Known holds values of an Attribute that a rule may use although no user has them. Such a
	// rule matches nobody. Validate and Schema do not read it: the caller adds it to Values.
	Known []string

	says, saysNot string // Describe's wording
}

// Catalog is the one table behind Validate, Compile, Describe and Schema: every field a rule
// may name. A field is added only when a brief needs it.
var Catalog = []Field{
	{Name: "city", Kind: Attribute, Column: "city", Ops: []string{OpEq, OpIn}, Known: provinces, says: "Live in"},
	{Name: "add_to_cart", Kind: Event, Ops: []string{OpDid, OpDidNot}, says: "Added to cart", saysNot: "Did not add to cart"},
	{Name: "purchase", Kind: Event, Ops: []string{OpDid, OpDidNot}, says: "Purchased", saysNot: "Did not purchase"},
}

// provinces are Turkey's 81, in the order of their plate codes. With them a brief for a city
// nobody lives in becomes a rule that matches nobody. Without them the city could only be
// quoted in Unmapped, and the audience would ignore it.
// shortcut: Turkey only, replace with a table of the places the business serves when it has users elsewhere.
var provinces = []string{
	"Adana", "Adıyaman", "Afyonkarahisar", "Ağrı", "Amasya", "Ankara", "Antalya", "Artvin", "Aydın",
	"Balıkesir", "Bilecik", "Bingöl", "Bitlis", "Bolu", "Burdur", "Bursa", "Çanakkale", "Çankırı",
	"Çorum", "Denizli", "Diyarbakır", "Edirne", "Elazığ", "Erzincan", "Erzurum", "Eskişehir", "Gaziantep",
	"Giresun", "Gümüşhane", "Hakkâri", "Hatay", "Isparta", "Mersin", "İstanbul", "İzmir", "Kars",
	"Kastamonu", "Kayseri", "Kırklareli", "Kırşehir", "Kocaeli", "Konya", "Kütahya", "Malatya", "Manisa",
	"Kahramanmaraş", "Mardin", "Muğla", "Muş", "Nevşehir", "Niğde", "Ordu", "Rize", "Sakarya",
	"Samsun", "Siirt", "Sinop", "Sivas", "Tekirdağ", "Tokat", "Trabzon", "Tunceli", "Şanlıurfa",
	"Uşak", "Van", "Yozgat", "Zonguldak", "Aksaray", "Bayburt", "Karaman", "Kırıkkale", "Batman",
	"Şırnak", "Bartın", "Ardahan", "Iğdır", "Yalova", "Karabük", "Kilis", "Osmaniye", "Düzce",
}

// Values holds, for each Attribute field name, the values a rule may use: those present in
// the database and the field's Known ones. The package does no I/O, so the caller loads them.
type Values map[string][]string

// Code names the check a Problem failed. The values are the problem codes of docs/API.md.
type Code string

const (
	UnknownField       Code = "unknown_field"
	OperatorNotAllowed Code = "operator_not_allowed"
	WrongValueType     Code = "wrong_value_type"
	ValueNotAllowed    Code = "value_not_allowed"
	DaysOutOfRange     Code = "days_out_of_range"
	NoConditions       Code = "no_conditions"
	TooManyConditions  Code = "too_many_conditions"
)

// Problem is one reason a rule is refused.
type Problem struct {
	Code Code
	// Condition is the index into Rule.Conditions, or -1 for a problem of the whole rule.
	Condition int
	// Message is one English sentence that says what is wrong and what is allowed. It is
	// shown to the marketer and sent back to Claude as feedback. It is never empty.
	Message string
}

func (p Problem) Error() string { return p.Message }

// ErrInvalid is returned by Compile for a rule it refuses.
var ErrInvalid = errors.New("segment: the rule is not valid")

// Validate returns every problem of the rule. An empty result means the rule is valid.
//
// Problems of the whole rule come first, with Condition -1:
//
//   - NoConditions: the rule has no condition. It would mean everyone.
//   - TooManyConditions: the rule has more than MaxConditions conditions. The conditions are
//     still checked.
//
// Then at most one problem per condition, in the order of the conditions. A condition's
// problem is the first of these checks that fails:
//
//  1. UnknownField: Field is not the Name of a Catalog field.
//  2. OperatorNotAllowed: Op is not among the field's Ops.
//  3. WrongValueType: Value or WithinDays has the wrong type for the operator.
//     OpEq needs a string Value and a nil WithinDays.
//     OpIn needs a Value that is a list of one or more strings, and a nil WithinDays.
//     OpDid and OpDidNot need a nil Value and a WithinDays that is set.
//  4. ValueNotAllowed, for an Attribute field: the Value of OpEq, or any element of the list
//     of OpIn, is not in allowed[Field]. Values are compared exactly. A field with no entry
//     in allowed allows no value.
//     DaysOutOfRange, for an Event field: WithinDays is below MinDays or above MaxDays.
func Validate(r Rule, allowed Values) []Problem {
	var problems []Problem
	if p := checkSize(r); p != nil {
		problems = append(problems, *p)
	}
	for i, c := range r.Conditions {
		f, values, p := check(c)
		if p == nil {
			for _, v := range values {
				if !slices.Contains(allowed[f.Name], v) {
					p = &Problem{Code: ValueNotAllowed, Message: fmt.Sprintf("No user has the %s %q.", f.Name, v)}
					break
				}
			}
		}
		if p != nil {
			p.Condition = i
			problems = append(problems, *p)
		}
	}
	return problems
}

// checkSize is the check of the whole rule.
func checkSize(r Rule) *Problem {
	switch n := len(r.Conditions); {
	case n == 0:
		// Not "it needs at least one": as feedback, that made the model invent a condition.
		return &Problem{Code: NoConditions, Condition: -1, Message: "The brief does not say who should receive the campaign."}
	case n > MaxConditions:
		return &Problem{Code: TooManyConditions, Condition: -1,
			Message: fmt.Sprintf("The rule has %d conditions. It can hold at most %d.", n, MaxConditions)}
	}
	return nil
}

// check runs checks 1 to 3 and the days range on one condition: everything that needs no
// database values. Validate, Compile and Describe all go through it, so they cannot disagree.
// values holds the Value of an Attribute condition as strings.
func check(c Condition) (f Field, values []string, p *Problem) {
	i := slices.IndexFunc(Catalog, func(f Field) bool { return f.Name == c.Field })
	if i < 0 {
		names := make([]string, len(Catalog))
		for i, f := range Catalog {
			names[i] = f.Name
		}
		return f, nil, &Problem{Code: UnknownField,
			Message: fmt.Sprintf("There is no field %q. The fields are %s.", c.Field, strings.Join(names, ", "))}
	}
	f = Catalog[i]
	if !slices.Contains(f.Ops, c.Op) {
		return f, nil, &Problem{Code: OperatorNotAllowed,
			Message: fmt.Sprintf("The field %s does not take the operator %q. It takes %s.", f.Name, c.Op, strings.Join(f.Ops, " or "))}
	}

	ok := false
	switch c.Op {
	case OpEq:
		var s string
		s, ok = c.Value.(string)
		values = []string{s}
		ok = ok && c.WithinDays == nil
	case OpIn:
		switch list := c.Value.(type) {
		case []string:
			values, ok = slices.Clone(list), true
		case []any:
			ok = true
			for _, e := range list {
				s, isString := e.(string)
				ok = ok && isString
				values = append(values, s)
			}
		}
		ok = ok && len(values) > 0 && c.WithinDays == nil
	case OpDid, OpDidNot:
		ok = c.Value == nil && c.WithinDays != nil
	}
	if !ok {
		needs := map[string]string{
			OpEq:     "one text value and no within_days",
			OpIn:     "a list of one or more text values and no within_days",
			OpDid:    "within_days and no value",
			OpDidNot: "within_days and no value",
		}[c.Op]
		return f, nil, &Problem{Code: WrongValueType,
			Message: fmt.Sprintf("The operator %s on %s needs %s.", c.Op, f.Name, needs)}
	}
	if f.Kind == Event && (*c.WithinDays < MinDays || *c.WithinDays > MaxDays) {
		return f, nil, &Problem{Code: DaysOutOfRange,
			Message: fmt.Sprintf("within_days is %d on %s. It must be between %d and %d.", *c.WithinDays, f.Name, MinDays, MaxDays)}
	}
	return f, values, nil
}

// Compile turns a rule into a query for the ids of the users it matches. It needs no
// database values.
//
// It refuses a rule for which Validate would report any problem other than ValueNotAllowed:
// it returns an empty text, nil args and an error for which errors.Is(err, ErrInvalid) holds.
// A value that is not in the database is not refused here. It matches nobody.
//
// Otherwise the error is nil, and:
//
//   - The text is a single SELECT statement that returns one bigint column: the id of every
//     user for whom all conditions hold. A user is returned once, however many of their events
//     match. The order of the rows is not defined.
//   - The text depends only on the Field and Op of each condition, in order. Two rules that
//     differ only in Value or WithinDays compile to the same text, so no value of a rule can be
//     part of it.
//   - The text holds no quote character (' or "), no semicolon and no comment marker (-- or
//     /*). It refers to arguments as $1 to $n without a gap, where n is len(args).
//   - Every value of the rule is in args: a string for the Value of OpEq, one []string holding
//     the whole list for OpIn, an int for WithinDays. args holds more than the rule's values:
//     the events.type of an event condition is an argument too.
//
// What a condition means:
//
//   - OpEq: the user's column equals Value.
//   - OpIn: the user's column equals one element of the list.
//   - OpDid: the user has at least one event of the field's type that occurred later than the
//     database's now() minus WithinDays days. An event that is exactly that old, or older, is
//     outside.
//   - OpDidNot: the user has no such event. A user with no events at all matches.
//
// Consent is not part of a rule and not part of this query. The caller applies it.
func Compile(r Rule) (sql string, args []any, err error) {
	if p := checkSize(r); p != nil {
		return "", nil, fmt.Errorf("%w: %s", ErrInvalid, p.Message)
	}
	// Everything written to the text is a constant of this function or a Column of the
	// catalog. Whatever came with the rule goes through arg.
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	var text strings.Builder
	text.WriteString("SELECT u.id FROM users u WHERE ")
	for i, c := range r.Conditions {
		f, values, p := check(c)
		if p != nil {
			return "", nil, fmt.Errorf("%w: condition %d: %s", ErrInvalid, i, p.Message)
		}
		if i > 0 {
			text.WriteString(" AND ")
		}
		switch c.Op {
		case OpEq:
			text.WriteString("u." + f.Column + " = " + arg(values[0]))
		case OpIn:
			text.WriteString("u." + f.Column + " = ANY(" + arg(values) + ")")
		case OpDid, OpDidNot:
			if c.Op == OpDidNot {
				text.WriteString("NOT ")
			}
			text.WriteString("EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = " + arg(f.Name) +
				" AND e.occurred_at > now() - make_interval(days => " + arg(*c.WithinDays) + "))")
		}
	}
	return text.String(), args, nil
}

// Describe returns the condition as a sentence fragment that completes "People who …":
// "Live in İstanbul", "Live in Ankara or İzmir", "Added to cart in the last 30 days",
// "Did not purchase in the last 30 days". For a condition Compile would refuse it returns "".
func Describe(c Condition) string {
	f, values, p := check(c)
	switch {
	case p != nil:
		return ""
	case f.Kind == Attribute:
		if last := len(values) - 1; last > 0 {
			return f.says + " " + strings.Join(values[:last], ", ") + " or " + values[last]
		}
		return f.says + " " + values[0]
	}
	says := f.says
	if c.Op == OpDidNot {
		says = f.saysNot
	}
	if *c.WithinDays == 1 {
		return says + " in the last day"
	}
	return fmt.Sprintf("%s in the last %d days", says, *c.WithinDays)
}

// Schema returns the JSON Schema of a Rule for Claude's structured output, generated from the
// catalog, with allowed as the values each Attribute field can take.
//
// Structured outputs take only part of JSON Schema: no numeric or length bounds, every object
// closed with all of its properties required. So the bounds are stated in descriptions and
// enforced by Validate, and each kind of condition is its own variant instead of one object
// with optional properties.
func Schema(allowed Values) map[string]any {
	object := func(properties map[string]any) map[string]any {
		return map[string]any{
			"type":                 "object",
			"properties":           properties,
			"required":             slices.Sorted(maps.Keys(properties)),
			"additionalProperties": false,
		}
	}
	var variants []any
	for _, f := range Catalog {
		if f.Kind == Event {
			variants = append(variants, object(map[string]any{
				"field": map[string]any{"const": f.Name},
				"op":    map[string]any{"type": "string", "enum": f.Ops},
				"within_days": map[string]any{"type": "integer",
					"description": fmt.Sprintf("Whole days counted back from now, %d to %d.", MinDays, MaxDays)},
			}))
			continue
		}
		value := map[string]any{"type": "string"}
		if len(allowed[f.Name]) > 0 { // an empty enum is not a valid schema
			value["enum"] = allowed[f.Name]
		}
		variants = append(variants,
			object(map[string]any{
				"field": map[string]any{"const": f.Name},
				"op":    map[string]any{"const": OpEq},
				"value": value,
			}),
			object(map[string]any{
				"field": map[string]any{"const": f.Name},
				"op":    map[string]any{"const": OpIn},
				"value": map[string]any{"type": "array", "items": value, "description": "One or more values."},
			}))
	}
	return object(map[string]any{
		"conditions": map[string]any{
			"type":        "array",
			"description": fmt.Sprintf("At most %d conditions. A person is in the segment when every one holds.", MaxConditions),
			"items":       map[string]any{"anyOf": variants},
		},
		"unmapped": map[string]any{
			"type":        "array",
			"description": "Each part of the brief that says who should receive the campaign and that no condition can express, quoted as written. Empty when the conditions cover it.",
			"items":       map[string]any{"type": "string"},
		},
	})
}
