package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
)

// Limits keep the model from working forever. Counts is for one request to the
// API, and Questions for everything the marketer answers about one campaign.
type Limits struct {
	Counts    int
	Questions int
}

// Result has either a question for the marketer or a proposal. Counts are all the
// rules the model tried, so the marketer can see when it changed one.
type Result struct {
	Question string
	Proposal *Proposal
	Counts   []Count

	// Suspicious means that the request seems to contain instructions for the AI, and
	// ScreenErr that nobody could check it. The composer sets both.
	Suspicious bool
	ScreenErr  error
}

// Proposal has passed every check. Reach is counted here, not copied from the
// model.
type Proposal struct {
	Rule    segment.Rule
	Content content.Content
	Reach   audience.Reach
	Notes   []string

	// Reply is what the chat shows. It can be empty.
	Reply string
}

type Count struct {
	Rule  segment.Rule
	Reach audience.Reach
}

// Campaign is what the marketer already has on the screen, without its texts.
type Campaign struct {
	Rule     segment.Rule
	Channels content.Channels
}

// Mistake is an error the model can correct, so it should get the reason back.
type Mistake struct{ error }

// ErrNoAnswer means that the model had its last try.
var ErrNoAnswer = errors.New("the LLM gave no valid answer")

// Session runs the tools for one request, and remembers what they did.
type Session struct {
	Result Result

	people    audience.Store
	limits    Limits
	answers   int
	campaign  *Campaign
	proposals int
}

// NewSession needs to know how many questions the marketer already answered, and
// which campaign they have, or nil.
func NewSession(people audience.Store, limits Limits, answers int, campaign *Campaign) *Session {
	return &Session{people: people, limits: limits, answers: answers, campaign: campaign}
}

// Done reports whether there is something to show the marketer.
func (s *Session) Done() bool { return s.Result.Question != "" || s.Result.Proposal != nil }

// Run returns what the model should read next.
func (s *Session) Run(ctx context.Context, name string, input json.RawMessage) (string, error) {
	switch name {
	case countPeopleTool.Name:
		return s.countPeople(ctx, input)
	case askMarketerTool.Name:
		return "", s.askMarketer(input)
	case proposeCampaignTool.Name:
		return "", s.proposeCampaign(ctx, input)
	case rewriteMessagesTool.Name:
		return "", s.rewriteMessages(ctx, input)
	default:
		return "", Mistake{fmt.Errorf("unknown tool %q", name)}
	}
}

func decode(input json.RawMessage, target any) error {
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("read input as JSON: %w", err)
	}
	return nil
}
