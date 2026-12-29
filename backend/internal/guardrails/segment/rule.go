// Package segment checks a segment rule before anything can use it.
package segment

import "slices"

// Field is what a condition looks at.
type Field string

const (
	City     Field = "city"
	CartAdd  Field = "cart_add"
	Purchase Field = "purchase"
)

// Op is how a condition compares its field.
type Op string

const (
	In            Op = "in"              // the city is one of Values
	WithinDays    Op = "within_days"     // it happened in the last Days days
	NotWithinDays Op = "not_within_days" // it didn't happen in the last Days days
)

// Condition uses Values with a city, and Days with a cart add or a purchase.
type Condition struct {
	Field  Field    `json:"field"`
	Op     Op       `json:"op"`
	Values []string `json:"values"`
	Days   int      `json:"days"`
}

// Rule is a segment rule that passed the guardrail. Its field is private, so code
// outside this folder can only get a rule with conditions from NewRule or ParseRule.
type Rule struct {
	conditions []Condition
}

// Conditions returns the conditions. A person has to match all of them. It is a
// copy, so changing it can't change a checked rule.
func (r Rule) Conditions() []Condition {
	return clone(r.conditions)
}

// clone also turns missing Values into an empty list, so that they are never null in
// JSON.
func clone(conditions []Condition) []Condition {
	copied := slices.Clone(conditions)
	for i := range copied {
		copied[i].Values = append([]string{}, copied[i].Values...)
	}
	return copied
}
