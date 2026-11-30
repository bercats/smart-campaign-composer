// Package segment turns a segment rule into an audience query. It does no I/O.
//
// A rule is data that came from Claude. Nothing in it ever becomes SQL text: a field name is
// only a key into the catalog, and every value travels as a query argument.
package segment

import "errors"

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

	says, saysNot string // Describe's wording
}

// Catalog is the one table behind Validate, Compile, Describe and Schema: every field a rule
// may name. A field is added only when a brief needs it.
var Catalog = []Field{
	{Name: "city", Kind: Attribute, Column: "city", Ops: []string{OpEq, OpIn}, says: "Live in"},
	{Name: "add_to_cart", Kind: Event, Ops: []string{OpDid, OpDidNot}, says: "Added to cart", saysNot: "Did not add to cart"},
	{Name: "purchase", Kind: Event, Ops: []string{OpDid, OpDidNot}, says: "Purchased", saysNot: "Did not purchase"},
}

// Values holds, for each Attribute field name, the values present in the database. The
// package does no I/O, so the caller loads them.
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

var errNotImplemented = errors.New("segment: not implemented")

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
	return nil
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
	return "", nil, errNotImplemented
}

// Describe returns the condition as a sentence fragment that completes "People who …":
// "Live in İstanbul", "Live in Ankara or İzmir", "Added to cart in the last 30 days",
// "Did not purchase in the last 30 days". For a condition Compile would refuse it returns "".
func Describe(c Condition) string {
	return ""
}

// Schema returns the JSON Schema of a Rule for Claude's structured output, generated from the
// catalog, with allowed as the values each Attribute field can take.
func Schema(allowed Values) map[string]any {
	return nil
}
