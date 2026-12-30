package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// CountPeople is the name of the tool that counts.
const CountPeople = "count_people"

var countPeopleTool = Tool{
	Name:        CountPeople,
	Description: "Counts the people who match a rule, and how many of them agreed to get SMS, email and both.",
	Schema:      ruleSchema,
}

func (s *Session) countPeople(ctx context.Context, input json.RawMessage) (string, error) {
	left := s.limits.Counts - len(s.Result.Counts)
	if left <= 0 {
		return "", Mistake{errors.New("no counts left, so ask the marketer or propose a campaign")}
	}
	rule, err := segment.ParseRule(input)
	if err != nil {
		return "", Mistake{err}
	}
	reach, err := s.people.CountReach(ctx, rule)
	if err != nil {
		return "", err
	}
	s.Result.Counts = append(s.Result.Counts, Count{Rule: rule, Reach: reach})
	return fmt.Sprintf(`{"matched":%d,"sms":%d,"email":%d,"both":%d,"counts_left":%d}`,
		reach.Matched, reach.SMS, reach.Email, reach.Both, left-1), nil
}
