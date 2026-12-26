// Package composer turns the marketer's request into a campaign proposal. The
// model chooses its next step by calling a tool, and every call is checked here.
package composer

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KadirAygumus/case-study-insider/backend/internal/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/message"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

const (
	maxTextLength = 2000

	// Turns for questions and mistakes, on top of the counts and the proposals.
	spareTurns = 3
)

//go:embed prompts/instructions.md
var instructions string

// Limits keep the model from working forever. Counts is for one request to the
// API, and Questions for everything the marketer answers about one campaign.
type Limits struct {
	Counts    int
	Questions int
}

// Request is what the marketer wrote. Nothing is stored between requests, so a
// marketer who answers a question sends the first text again with the answers.
type Request struct {
	Text    string
	Answers []Answer
}

type Answer struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// Result has either a question for the marketer or a proposal. Counts are all the
// rules the model tried, so the marketer can see when it changed one.
type Result struct {
	Question string
	Proposal *Proposal
	Counts   []Count
}

// Proposal has passed every check. Reach is counted here, not copied from the
// model.
type Proposal struct {
	Rule    segment.Rule
	Message message.Message
	Reach   audience.Reach
	Notes   []string
}

type Count struct {
	Rule  segment.Rule
	Reach audience.Reach
}

// RequestError says what is wrong with the marketer's request.
type RequestError struct{ reason string }

func (e RequestError) Error() string { return e.reason }

var (
	ErrLLM      = errors.New("the LLM failed")
	ErrNoAnswer = errors.New("the LLM gave no valid answer")
)

type Composer struct {
	llm    LLM
	people audience.Store
	limits Limits
	now    func() time.Time
}

func New(llm LLM, people audience.Store, limits Limits) *Composer {
	return &Composer{llm: llm, people: people, limits: limits, now: time.Now}
}

// LLM is the name of the model that answers.
func (c *Composer) LLM() string { return c.llm.Name() }

// Compose lets the model call tools until it asks the marketer something or
// proposes a campaign.
func (c *Composer) Compose(ctx context.Context, request Request) (Result, error) {
	if err := c.check(request); err != nil {
		return Result{}, err
	}
	text, err := c.requestAsJSON(request)
	if err != nil {
		return Result{}, err
	}

	conversation := c.llm.Start(instructions, tools, text)
	work := work{Composer: c, answers: len(request.Answers)}
	var reply Reply
	for range c.limits.Counts + maxProposals + spareTurns {
		calls, err := conversation.Next(ctx, reply)
		if err != nil {
			return Result{}, fmt.Errorf("%w: %w", ErrLLM, err)
		}
		reply = Reply{}
		if len(calls) == 0 {
			reply.Text = "Answer by calling one of the tools."
		}
		for _, call := range calls {
			content, err := work.run(ctx, call)
			var wrong mistake
			if err != nil && !errors.As(err, &wrong) {
				return Result{}, err
			}
			if work.done() {
				return work.result, nil
			}
			if err != nil {
				content = wrong.Error()
			}
			reply.Results = append(reply.Results, ToolResult{CallID: call.ID, Content: content, IsError: err != nil})
		}
	}
	return Result{}, ErrNoAnswer
}

func (c *Composer) check(request Request) error {
	if len(request.Answers) > c.limits.Questions {
		return RequestError{fmt.Sprintf("at most %d answers are allowed", c.limits.Questions)}
	}
	if err := checkLength("request", request.Text); err != nil {
		return err
	}
	for _, answer := range request.Answers {
		if err := errors.Join(checkLength("question", answer.Question), checkLength("answer", answer.Answer)); err != nil {
			return err
		}
	}
	return nil
}

func checkLength(name, text string) error {
	if strings.TrimSpace(text) == "" {
		return RequestError{name + " is empty"}
	}
	if utf8.RuneCountInString(text) > maxTextLength {
		return RequestError{fmt.Sprintf("%s is longer than %d characters", name, maxTextLength)}
	}
	return nil
}

// requestAsJSON keeps the marketer's text apart from our instructions: inside a
// JSON string it can't look like anything but data.
func (c *Composer) requestAsJSON(request Request) (string, error) {
	text, err := json.Marshal(struct {
		Today   string   `json:"today"`
		Request string   `json:"request"`
		Answers []Answer `json:"answers"`
	}{audience.PeriodStart(c.now(), 0).Format(time.DateOnly), request.Text, request.Answers})
	return string(text), err
}

// work is what happened so far in one call to Compose.
type work struct {
	*Composer
	answers   int
	proposals int
	result    Result
}

func (w *work) done() bool { return w.result.Question != "" || w.result.Proposal != nil }
