// Package composer turns the marketer's request into a campaign proposal, or
// changes the campaign they have. The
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

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"
)

const (
	maxTextLength = 2000

	// Turns for proposals, questions and mistakes, on top of the counts.
	spareTurns = 5
)

//go:embed prompts/compose.md
var instructions string

type (
	Limits = tools.Limits
	Result = tools.Result
)

// Request is what the marketer wrote. Nothing is stored between requests, so a
// marketer who answers a question sends the first text again with the answers.
type Request struct {
	Text    string
	Answers []Answer

	// Campaign is the one on the marketer's screen, or nil. They may want to
	// change it.
	Campaign *Campaign
}

// Campaign can have texts that are too long, because fixing that is a good reason
// to ask for a change.
type Campaign struct {
	Rule json.RawMessage `json:"rule"`
	content.Draft
}

type Answer struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// RequestError says what is wrong with the marketer's request.
type RequestError struct{ reason string }

func (e RequestError) Error() string { return e.reason }

var (
	ErrLLM      = errors.New("the LLM failed")
	ErrNoAnswer = tools.ErrNoAnswer

	// ErrRefused is for an LLM that doesn't want to answer.
	ErrRefused = errors.New("the LLM refused to answer")
)

type Composer struct {
	llm    LLM
	people audience.Store
	limits Limits
	now    func() time.Time

	screener      LLM // nil when the check is off
	screenTimeout time.Duration
}

func New(llm LLM, people audience.Store, limits Limits) *Composer {
	return &Composer{llm: llm, people: people, limits: limits, now: time.Now, screenTimeout: screenTimeout}
}

// LLM is the name of the model that answers.
func (c *Composer) LLM() string { return c.llm.Name() }

// Compose lets the model call tools until it asks the marketer something or
// proposes a campaign.
func (c *Composer) Compose(ctx context.Context, request Request) (Result, error) {
	return c.compose(ctx, request, false, func(Update) {})
}

// ComposeLive does the same, and calls show whenever there is something new to see.
func (c *Composer) ComposeLive(ctx context.Context, request Request, show func(Update)) (Result, error) {
	return c.compose(ctx, request, true, show)
}

func (c *Composer) compose(ctx context.Context, request Request, stream bool, show func(Update)) (Result, error) {
	if err := c.check(request); err != nil {
		return Result{}, err
	}
	campaign, err := checkCampaign(request.Campaign)
	if err != nil {
		return Result{}, err
	}
	text, err := c.requestAsJSON(request)
	if err != nil {
		return Result{}, err
	}

	// Leaving early also stops the check.
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	screening := c.startScreening(ctx, text)

	updates := updates{show: show}
	conversation := c.llm.Start(Task{
		Instructions: instructions,
		Tools:        tools.All,
		Request:      text,
		Stream:       stream,
		Writing:      updates.writing,
	})
	session := tools.NewSession(c.people, c.limits, len(request.Answers), campaign)
	var reply Reply
	for range c.limits.Counts + spareTurns {
		updates.send(Update{Step: Thinking})
		calls, err := conversation.Next(ctx, reply)
		if err != nil {
			return Result{}, fmt.Errorf("%w: %w", ErrLLM, err)
		}
		reply = Reply{}
		if len(calls) == 0 {
			reply.Text = "Answer by calling one of the tools."
		}
		for _, call := range calls {
			if call.Name == tools.CountPeople {
				updates.send(Update{Step: Counting})
			}
			output, err := session.Run(ctx, call.Name, call.Input)
			var wrong tools.Mistake
			if err != nil && !errors.As(err, &wrong) {
				return Result{}, err
			}
			if session.Done() {
				verdict := screening()
				session.Result.Suspicious, session.Result.ScreenErr = verdict.suspicious, verdict.err
				return session.Result, nil
			}
			if err != nil {
				output = wrong.Error()
			}
			reply.Results = append(reply.Results, ToolResult{CallID: call.ID, Content: output, IsError: err != nil})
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

// checkCampaign returns the parts that a rewrite keeps.
func checkCampaign(campaign *Campaign) (*tools.Campaign, error) {
	if campaign == nil {
		return nil, nil
	}
	if len(campaign.Rule) == 0 {
		return nil, RequestError{"campaign: rule is missing"}
	}
	rule, err := segment.ParseRule(campaign.Rule)
	if err != nil {
		return nil, RequestError{"campaign: " + err.Error()}
	}
	if err := content.CheckChannels(campaign.Channels); err != nil {
		return nil, RequestError{"campaign: " + err.Error()}
	}
	return &tools.Campaign{Rule: rule, Channels: campaign.Channels}, nil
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
		Today    string    `json:"today"`
		Request  string    `json:"request"`
		Answers  []Answer  `json:"answers"`
		Campaign *Campaign `json:"campaign"`
	}{audience.PeriodStart(c.now(), 0).Format(time.DateOnly), request.Text, request.Answers, request.Campaign})
	return string(text), err
}
