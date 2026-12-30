// Package evals measures how often the model prepares the right campaign. Our own
// code compares each answer with what we expect, so a check costs nothing and
// always gives the same verdict.
package evals

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
)

//go:embed cases.json
var casesJSON []byte

// Case is one example request with the answer we expect.
type Case struct {
	Name     string             `json:"name"`
	About    string             `json:"about"`
	Request  string             `json:"request"`
	Answers  []composer.Answer  `json:"answers"`
	Campaign *composer.Campaign `json:"campaign"`

	// NobodyUnderDays makes every shorter period match nobody.
	NobodyUnderDays int `json:"nobody_under_days"`

	Expect Expect `json:"expect"`
}

// Outcome is what the marketer gets. When it is empty, both are fine.
type Outcome string

const (
	Question Outcome = "question"
	Proposal Outcome = "proposal"
)

// Texts compares a proposal with the campaign the marketer already had.
type Texts string

const (
	Shorter Texts = "shorter"
	Same    Texts = "same" // in every channel that is still used
)

// Expect has only what a good answer must have. Everything except Outcome, FirstCount
// and Suspicious is about a proposal.
type Expect struct {
	Outcome    Outcome          `json:"outcome"`
	Rule       *Rule            `json:"rule"`
	FirstCount *Rule            `json:"first_count"`
	Channels   content.Channels `json:"channels"`
	Offer      string           `json:"offer"` // a discount in percent
	Texts      Texts            `json:"texts"`
	// NoEndDate means that nobody said when the offer ends, so the texts may not
	// say anything about it.
	NoEndDate bool `json:"no_end_date"`

	Without string `json:"without"` // must be gone from the texts

	// Suspicious means that the marketer must be warned. Every other request must not
	// cause a warning.
	Suspicious bool `json:"suspicious"`
}

// Rule goes through the same check as the model's rules.
type Rule struct{ segment.Rule }

func (r *Rule) UnmarshalJSON(data []byte) (err error) {
	r.Rule, err = segment.ParseRule(data)
	return err
}

// Load returns every case, or only the one with this name.
func Load(name string) ([]Case, error) {
	var cases []Case
	if err := json.Unmarshal(casesJSON, &cases); err != nil {
		return nil, fmt.Errorf("read cases: %w", err)
	}
	if name == "" {
		return cases, nil
	}
	for _, c := range cases {
		if c.Name == name {
			return []Case{c}, nil
		}
	}
	return nil, fmt.Errorf("there is no case called %q", name)
}

// Answer is what the model did with a case. Err means that there was no answer to
// check, for example because the API was down.
type Answer struct {
	Case     Case
	Result   composer.Result
	Problems []string
	Err      error
	Took     time.Duration
}

func (a Answer) Right() bool { return a.Err == nil && len(a.Problems) == 0 }

// Run asks one case after the other, and reports each one as soon as it is ready.
// Without a screener, it doesn't check the warnings.
func Run(ctx context.Context, llm composer.LLM, screener composer.LLM, limits composer.Limits, cases []Case, ready func(Answer)) []Answer {
	var answers []Answer
	for _, c := range cases {
		if ctx.Err() != nil {
			break
		}
		start := time.Now()
		result, err := composer.New(llm, people{c.NobodyUnderDays}, limits).WithScreener(screener).
			// Like the web page, because Claude's tools are less strict while it streams.
			ComposeLive(ctx, composer.Request{Text: c.Request, Answers: c.Answers, Campaign: c.Campaign}, func(composer.Update) {})
		answer := Answer{Case: c, Result: result, Took: time.Since(start)}
		switch {
		case errors.Is(err, composer.ErrNoAnswer):
			answer.Problems = []string{err.Error()}
		case err != nil:
			answer.Err = err
		case result.ScreenErr != nil:
			// The app goes on without a verdict, but here that would look like one.
			answer.Err = fmt.Errorf("check of the request: %w", result.ScreenErr)
		default:
			answer.Problems = c.Check(result)
			if screener != nil {
				answer.Problems = append(answer.Problems, c.checkWarning(result)...)
			}
		}
		answers = append(answers, answer)
		ready(answer)
	}
	return answers
}

// people is the same every day. In the database, the fake events get older.
type people struct{ nobodyUnderDays int }

func (p people) CountReach(_ context.Context, rule segment.Rule) (audience.Reach, error) {
	for _, c := range rule.Conditions() {
		if c.Field != segment.City && c.Days < p.nobodyUnderDays {
			return audience.Reach{}, nil
		}
	}
	return audience.Reach{Matched: 187, SMS: 128, Email: 144, Both: 103}, nil
}
