package segment

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

// maxDays keeps out numbers that can't come from a real request.
const maxDays = 3650

// ParseRule is the guardrail between untrusted JSON and the database. It returns
// an error for anything it doesn't know, instead of skipping it and reaching the
// wrong people.
func ParseRule(data []byte) (Rule, error) {
	var input struct {
		Conditions []Condition `json:"conditions"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&input); err != nil {
		return Rule{}, fmt.Errorf("read rule as JSON: %w", err)
	}
	// Decode stops after the first value, so check that nothing follows it.
	if _, err := dec.Token(); err != io.EOF {
		return Rule{}, errors.New("unexpected text after the rule")
	}

	// Without conditions the rule would match everyone.
	if len(input.Conditions) == 0 {
		return Rule{}, errors.New("rule has no conditions")
	}
	for i, c := range input.Conditions {
		if err := c.check(); err != nil {
			return Rule{}, fmt.Errorf("condition %d: %w", i+1, err)
		}
		repeats := func(other Condition) bool { return other.Field == c.Field && other.Op == c.Op }
		if slices.ContainsFunc(input.Conditions[:i], repeats) {
			return Rule{}, fmt.Errorf("condition %d: repeats %s %s", i+1, c.Field, c.Op)
		}
	}
	return Rule{conditions: input.Conditions}, nil
}

func (c Condition) check() error {
	switch c.Field {
	case City:
		return c.checkCity()
	case CartAdd, Purchase:
		return c.checkEvent()
	default:
		return fmt.Errorf("unknown field %q", c.Field)
	}
}

func (c Condition) checkCity() error {
	if c.Op != In {
		return fmt.Errorf("%s can't be used with %q", c.Field, c.Op)
	}
	if c.Days != 0 {
		return fmt.Errorf("%s can't have days", c.Field)
	}
	if len(c.Values) == 0 {
		return fmt.Errorf("%s needs at least one value", c.Field)
	}
	for _, city := range c.Values {
		if !slices.Contains(cities, city) {
			return fmt.Errorf("unknown city %q", city)
		}
	}
	return nil
}

func (c Condition) checkEvent() error {
	if c.Op != WithinDays && c.Op != NotWithinDays {
		return fmt.Errorf("%s can't be used with %q", c.Field, c.Op)
	}
	if len(c.Values) != 0 {
		return fmt.Errorf("%s can't have values", c.Field)
	}
	if c.Days < 1 || c.Days > maxDays {
		return fmt.Errorf("days must be between 1 and %d, not %d", maxDays, c.Days)
	}
	return nil
}
