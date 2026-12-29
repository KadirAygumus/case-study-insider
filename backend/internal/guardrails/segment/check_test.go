package segment

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseRuleReadsEveryCondition(t *testing.T) {
	// The example from the case brief: people in İstanbul who added something to
	// their cart in the last 30 days but didn't buy.
	rule, err := ParseRule([]byte(`{"conditions": [
		{"field": "city", "op": "in", "values": ["İstanbul"]},
		{"field": "cart_add", "op": "within_days", "days": 30},
		{"field": "purchase", "op": "not_within_days", "days": 30}
	]}`))
	if err != nil {
		t.Fatalf("ParseRule() error = %v", err)
	}

	want := []Condition{
		{Field: City, Op: In, Values: []string{"İstanbul"}},
		{Field: CartAdd, Op: WithinDays, Values: []string{}, Days: 30},
		{Field: Purchase, Op: NotWithinDays, Values: []string{}, Days: 30},
	}
	if got := rule.Conditions(); !reflect.DeepEqual(got, want) {
		t.Errorf("Conditions() = %+v, want %+v", got, want)
	}
}

func TestCheckedRuleCannotBeChanged(t *testing.T) {
	rule, err := ParseRule([]byte(`{"conditions": [{"field": "city", "op": "in", "values": ["Van"]}]}`))
	if err != nil {
		t.Fatalf("ParseRule() error = %v", err)
	}

	conditions := rule.Conditions()
	conditions[0].Values[0] = "Londra"
	conditions[0] = Condition{Field: "email"}

	want := []Condition{{Field: City, Op: In, Values: []string{"Van"}}}
	if got := rule.Conditions(); !reflect.DeepEqual(got, want) {
		t.Errorf("Conditions() = %+v after changing the returned list, want %+v", got, want)
	}
}

func TestParseRuleAccepts(t *testing.T) {
	tests := []struct {
		name       string
		conditions string
	}{
		{"several cities", `{"field": "city", "op": "in", "values": ["İzmir", "Ankara"]}`},
		{"shortest period", `{"field": "purchase", "op": "within_days", "days": 1}`},
		{"longest period", `{"field": "purchase", "op": "within_days", "days": 3650}`},
		{"bought in the last 90 days but not in the last 30",
			`{"field": "purchase", "op": "within_days", "days": 90},
			 {"field": "purchase", "op": "not_within_days", "days": 30}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseRule([]byte(`{"conditions": [` + tt.conditions + `]}`)); err != nil {
				t.Errorf("ParseRule() error = %v, want nil", err)
			}
		})
	}
}

func TestParseRuleRejectsBadConditions(t *testing.T) {
	tests := []struct {
		name       string
		conditions string
		reason     string // must be in the error, so a case can't pass for another reason
	}{
		{"no conditions", ``, "no conditions"},
		{"unknown field", `{"field": "email", "op": "in", "values": ["ayse@example.com"]}`, `field "email"`},
		{"SQL as a field", `{"field": "city) OR (1=1", "op": "in", "values": ["İstanbul"]}`, "unknown field"},
		{"unknown key", `{"field": "city", "op": "in", "values": ["İstanbul"], "sql": "1=1"}`, `"sql"`},

		{"SQL as a city", `{"field": "city", "op": "in", "values": ["' OR 1=1 --"]}`, "unknown city"},
		{"misspelled city", `{"field": "city", "op": "in", "values": ["Istanbul"]}`, `city "Istanbul"`},
		{"one unknown city", `{"field": "city", "op": "in", "values": ["İstanbul", "Londra"]}`, `city "Londra"`},
		{"empty city list", `{"field": "city", "op": "in", "values": []}`, "at least one"},
		{"city with an event op", `{"field": "city", "op": "within_days", "values": ["İstanbul"]}`, `"within_days"`},
		{"city with days", `{"field": "city", "op": "in", "values": ["İstanbul"], "days": 30}`, "days"},

		{"event with a city op", `{"field": "purchase", "op": "in", "days": 30}`, `"in"`},
		{"event with values", `{"field": "purchase", "op": "within_days", "days": 30, "values": ["x"]}`, "values"},
		{"missing days", `{"field": "purchase", "op": "within_days"}`, "between 1 and 3650"},
		{"zero days", `{"field": "purchase", "op": "within_days", "days": 0}`, "between 1 and 3650"},
		{"negative days", `{"field": "purchase", "op": "within_days", "days": -30}`, "between 1 and 3650"},
		{"too many days", `{"field": "purchase", "op": "within_days", "days": 3651}`, "between 1 and 3650"},
		{"part of a day", `{"field": "purchase", "op": "within_days", "days": 1.5}`, "JSON"},
		{"days as text", `{"field": "purchase", "op": "within_days", "days": "30"}`, "JSON"},

		{"repeated condition",
			`{"field": "cart_add", "op": "within_days", "days": 30},
			 {"field": "cart_add", "op": "within_days", "days": 7}`, "condition 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseRule([]byte(`{"conditions": [` + tt.conditions + `]}`))
			checkReason(t, err, tt.reason)
		})
	}
}

func TestParseRuleRejectsBadInput(t *testing.T) {
	const valid = `{"conditions": [{"field": "purchase", "op": "within_days", "days": 30}]}`

	tests := []struct {
		name   string
		input  string
		reason string
	}{
		{"nothing", ``, "JSON"},
		{"SQL", `SELECT * FROM users`, "JSON"},
		{"empty object", `{}`, "no conditions"},
		{"null", `null`, "no conditions"},
		{"a second rule", valid + valid, "after the rule"},
		{"text after the rule", valid + `; DROP TABLE users`, "after the rule"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseRule([]byte(tt.input))
			checkReason(t, err, tt.reason)
		})
	}
}

func checkReason(t *testing.T, err error, reason string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("ParseRule() error = %v, want one that mentions %q", err, reason)
	}
}

func TestNewRuleRunsTheSameChecks(t *testing.T) {
	bursa := Condition{Field: City, Op: In, Values: []string{"Bursa"}}
	for name, conditions := range map[string][]Condition{
		"no conditions": nil,
		"unknown city":  {{Field: City, Op: In, Values: []string{"Atlantis"}}},
		"repeated":      {bursa, bursa},
	} {
		if rule, err := NewRule(conditions); err == nil {
			t.Errorf("%s: NewRule() = %+v, want an error", name, rule)
		}
	}
}

func TestChangingTheInputCannotChangeACheckedRule(t *testing.T) {
	conditions := []Condition{{Field: City, Op: In, Values: []string{"Bursa"}}}
	rule, err := NewRule(conditions)
	if err != nil {
		t.Fatalf("NewRule() error = %v", err)
	}
	conditions[0].Values[0] = "Atlantis"
	conditions[0].Op = WithinDays

	got := rule.Conditions()
	if len(got) != 1 || got[0].Op != In || got[0].Values[0] != "Bursa" {
		t.Errorf("Conditions() = %+v, want Bursa", got)
	}
}

// The web page gets these conditions as JSON, and null isn't a list.
func TestConditionWithoutValuesHasAnEmptyList(t *testing.T) {
	for _, values := range []string{``, `, "values": null`, `, "values": []`} {
		rule, err := ParseRule([]byte(`{"conditions": [{"field": "cart_add", "op": "within_days", "days": 30` + values + `}]}`))
		if err != nil {
			t.Fatalf("ParseRule() error = %v", err)
		}
		if got := rule.Conditions()[0].Values; got == nil || len(got) != 0 {
			t.Errorf("with %q: Values = %#v, want an empty list", values, got)
		}
	}
}
