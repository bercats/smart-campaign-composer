package segment_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// Ordinary tests for the two functions the spec tests do not cover.

func TestDescribe(t *testing.T) {
	days := func(n int) *int { return &n }
	for want, c := range map[string]segment.Condition{
		"Live in İstanbul":                       {Field: "city", Op: segment.OpEq, Value: "İstanbul"},
		"Live in Ankara":                         {Field: "city", Op: segment.OpIn, Value: []string{"Ankara"}},
		"Live in Ankara or İzmir":                {Field: "city", Op: segment.OpIn, Value: []any{"Ankara", "İzmir"}},
		"Live in İstanbul, Ankara or İzmir":      {Field: "city", Op: segment.OpIn, Value: []string{"İstanbul", "Ankara", "İzmir"}},
		"Added to cart in the last 30 days":      {Field: "add_to_cart", Op: segment.OpDid, WithinDays: days(30)},
		"Did not add to cart in the last 7 days": {Field: "add_to_cart", Op: segment.OpDidNot, WithinDays: days(7)},
		"Did not purchase in the last 30 days":   {Field: "purchase", Op: segment.OpDidNot, WithinDays: days(30)},
		"Purchased in the last day":              {Field: "purchase", Op: segment.OpDid, WithinDays: days(1)},
	} {
		if got := segment.Describe(c); got != want {
			t.Errorf("Describe(%+v) = %q, want %q", c, got, want)
		}
	}
	for name, c := range map[string]segment.Condition{
		"unknown field":      {Field: "age", Op: segment.OpEq, Value: "30"},
		"operator not known": {Field: "city", Op: segment.OpDid, Value: "İstanbul"},
		"event without days": {Field: "purchase", Op: segment.OpDid},
	} {
		if got := segment.Describe(c); got != "" {
			t.Errorf("%s: Describe = %q, want an empty string for a condition Compile refuses", name, got)
		}
	}
}

// Structured outputs accept only part of JSON Schema: every object closed with all its
// properties required, and no numeric, length or array-size keyword.
func TestSchemaFitsStructuredOutputs(t *testing.T) {
	schema := segment.Schema(segment.Values{"city": {"Ankara", "İstanbul"}})
	text, err := json.Marshal(schema)
	if err != nil || schema == nil {
		t.Fatalf("Schema must be a JSON value, got %v (error %v)", schema, err)
	}

	var consts, enums []any
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case []any:
			for _, e := range v {
				walk(path, e)
			}
		case map[string]any:
			for _, banned := range []string{"minimum", "maximum", "multipleOf", "minLength", "maxLength", "minItems", "maxItems", "pattern"} {
				if _, ok := v[banned]; ok {
					t.Errorf("%s uses %q, which structured outputs do not support", path, banned)
				}
			}
			if enum, ok := v["enum"].([]any); ok {
				if len(enum) == 0 {
					t.Errorf("%s has an empty enum", path)
				}
				enums = append(enums, enum...)
			}
			if c, ok := v["const"]; ok {
				consts = append(consts, c)
			}
			if props, ok := v["properties"].(map[string]any); ok {
				if v["additionalProperties"] != false {
					t.Errorf("%s is an object without additionalProperties: false", path)
				}
				required, _ := v["required"].([]any)
				if len(required) != len(props) {
					t.Errorf("%s requires %v, want every one of its %d properties", path, required, len(props))
				}
			}
			for key, e := range v {
				walk(path+"/"+key, e)
			}
		}
	}
	var decoded any // walk what Claude receives, not the Go value
	if err := json.Unmarshal(text, &decoded); err != nil {
		t.Fatal(err)
	}
	walk("", decoded)

	for _, f := range segment.Catalog {
		if !slices.Contains(consts, any(f.Name)) {
			t.Errorf("field %q is not in the schema", f.Name)
		}
		for _, op := range f.Ops {
			if !slices.Contains(consts, any(op)) && !slices.Contains(enums, any(op)) {
				t.Errorf("operator %q of field %q is not in the schema", op, f.Name)
			}
		}
	}
	for _, city := range []string{"Ankara", "İstanbul"} {
		if !slices.Contains(enums, any(city)) {
			t.Errorf("allowed city %q is not an enum value", city)
		}
	}

	// Without known values there is nothing to enumerate, and an empty enum is not valid.
	if text, err := json.Marshal(segment.Schema(nil)); err != nil || string(text) == "null" {
		t.Fatalf("Schema(nil) must still be a schema, got %s (error %v)", text, err)
	} else if err := json.Unmarshal(text, &decoded); err == nil {
		walk("", decoded)
	}
}

// The known cities are typed by hand: 81 provinces, each once, the seed's six among them.
func TestKnownCitiesAreThe81Provinces(t *testing.T) {
	known := segment.Catalog[0].Known
	if unique := slices.Compact(slices.Sorted(slices.Values(known))); len(known) != 81 || len(unique) != 81 {
		t.Fatalf("want 81 different provinces, got %d names, %d different", len(known), len(unique))
	}
	for _, city := range []string{"İstanbul", "Ankara", "İzmir", "Bursa", "Antalya", "Adana", "Elazığ", "Muğla"} {
		if !slices.Contains(known, city) {
			t.Errorf("%q is not a known city", city)
		}
	}
}
