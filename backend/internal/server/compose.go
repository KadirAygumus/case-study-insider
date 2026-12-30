package server

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"
)

// Room for the longest request with all its questions and answers, and for a long email.
const maxCampaignKB = 64

type composeRequest struct {
	Request string            `json:"request"`
	Answers []composer.Answer `json:"answers"`

	// Campaign is the one on the screen, when the marketer wants to change it.
	Campaign *composer.Campaign `json:"campaign"`
}

// composeResponse has either a question or a proposal.
type composeResponse struct {
	LLM      string            `json:"llm"`
	Question string            `json:"question"`
	Proposal *proposalResponse `json:"proposal"`
	Counts   []countResponse   `json:"counts"`

	// Suspicious asks the page to warn that the request may contain instructions for
	// the AI.
	Suspicious bool `json:"suspicious"`
}

type proposalResponse struct {
	Rule ruleResponse `json:"rule"`
	content.Draft
	Notes []string      `json:"notes"`
	Reply string        `json:"reply"`
	Reach reachResponse `json:"reach"`
}

type countResponse struct {
	Rule  ruleResponse  `json:"rule"`
	Reach reachResponse `json:"reach"`
}

// ruleResponse has the form that /segments/preview accepts.
type ruleResponse struct {
	Conditions []segment.Condition `json:"conditions"`
}

// composeCampaign turns the marketer's request into a question or a proposal, which
// can be a changed version of the campaign on their screen. It saves nothing. A client
// that accepts lines can watch while the texts are written.
func composeCampaign(assistant *composer.Composer) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var request composeRequest
		if status, err := readJSON(c, maxCampaignKB, &request); err != nil {
			return sendError(c, status, err.Error())
		}

		// This context is cancelled when the client leaves, which stops the work.
		ctx := c.Request().Context()
		input := composer.Request{Text: request.Request, Answers: request.Answers, Campaign: request.Campaign}
		if c.Request().Header.Get("Accept") == jsonLines {
			return composeLive(c, assistant, input)
		}
		result, err := assistant.Compose(ctx, input)
		if ctx.Err() != nil {
			return c.NoContent(statusClientClosedRequest)
		}
		if err != nil {
			status, message := explainComposeError(c, err)
			return sendError(c, status, message)
		}
		return c.JSON(http.StatusOK, newComposeResponse(assistant.LLM(), result))
	}
}

// composeLine is one line of a live answer. The last one has the result or an error.
type composeLine struct {
	// Type is a composer.Step, "result" or "error".
	Type string `json:"type"`
	// Texts are not checked. Only the ones in the result are.
	Texts  *tools.Texts     `json:"texts,omitempty"`
	Result *composeResponse `json:"result,omitempty"`
	Error  string           `json:"error,omitempty"`
}

func composeLive(c *echo.Context, assistant *composer.Composer, request composer.Request) error {
	ctx := c.Request().Context()
	lines := lineWriter{c: c}
	result, err := assistant.ComposeLive(ctx, request, func(update composer.Update) {
		line := composeLine{Type: string(update.Step)}
		if update.Step == composer.WritingTexts {
			line.Texts = &update.Texts
		}
		lines.send(line)
	})
	switch {
	case ctx.Err() != nil:
		return nil
	case err == nil:
		response := newComposeResponse(assistant.LLM(), result)
		lines.send(composeLine{Type: "result", Result: &response})
		return nil
	}
	status, message := explainComposeError(c, err)
	if !lines.started {
		return sendError(c, status, message)
	}
	// It is too late for a status, because the answer started with 200.
	lines.send(composeLine{Type: "error", Error: message})
	return nil
}

// explainComposeError only logs why the model or the database failed, because that
// can contain connection details.
func explainComposeError(c *echo.Context, err error) (status int, message string) {
	var bad composer.RequestError
	if errors.As(err, &bad) {
		return http.StatusBadRequest, bad.Error()
	}
	c.Logger().Error("compose failed", "error", err)
	switch {
	case errors.Is(err, composer.ErrLLM):
		return http.StatusBadGateway, "the assistant can't be reached"
	case errors.Is(err, composer.ErrNoAnswer):
		return http.StatusBadGateway, "the assistant gave no valid answer"
	default:
		return http.StatusInternalServerError, "could not prepare the campaign"
	}
}

func newComposeResponse(llm string, result composer.Result) composeResponse {
	response := composeResponse{LLM: llm, Question: result.Question, Counts: []countResponse{}, Suspicious: result.Suspicious}
	for _, count := range result.Counts {
		response.Counts = append(response.Counts, countResponse{
			Rule:  ruleResponse{count.Rule.Conditions()},
			Reach: reachResponse(count.Reach),
		})
	}
	if proposal := result.Proposal; proposal != nil {
		response.Proposal = &proposalResponse{
			Rule:  ruleResponse{proposal.Rule.Conditions()},
			Draft: proposal.Content.Draft(),
			Notes: proposal.Notes,
			Reply: proposal.Reply,
			Reach: reachResponse(proposal.Reach),
		}
	}
	return response
}
