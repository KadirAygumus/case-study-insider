package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// Room for the longest request with all its questions and answers.
const maxComposeKB = 64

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
}

type proposalResponse struct {
	Rule ruleResponse `json:"rule"`
	content.Draft
	Notes []string      `json:"notes"`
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
// can be a changed version of the campaign on their screen. It saves nothing.
func composeCampaign(assistant *composer.Composer) echo.HandlerFunc {
	return func(c *echo.Context) error {
		body, status, err := readBody(c, maxComposeKB)
		if err != nil {
			return sendError(c, status, err.Error())
		}
		var request composeRequest
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&request); err != nil {
			return sendError(c, http.StatusBadRequest, "read request as JSON: "+err.Error())
		}

		// This context is cancelled when the client leaves, which stops the work.
		ctx := c.Request().Context()
		result, err := assistant.Compose(ctx, composer.Request{Text: request.Request, Answers: request.Answers, Campaign: request.Campaign})
		if ctx.Err() != nil {
			return c.NoContent(statusClientClosedRequest)
		}
		if err != nil {
			return sendComposeError(c, err)
		}
		return c.JSON(http.StatusOK, newComposeResponse(assistant.LLM(), result))
	}
}

// sendComposeError only logs why the model or the database failed, because that
// can contain connection details.
func sendComposeError(c *echo.Context, err error) error {
	var bad composer.RequestError
	if errors.As(err, &bad) {
		return sendError(c, http.StatusBadRequest, bad.Error())
	}
	c.Logger().Error("compose failed", "error", err)
	switch {
	case errors.Is(err, composer.ErrLLM):
		return sendError(c, http.StatusBadGateway, "the assistant can't be reached")
	case errors.Is(err, composer.ErrNoAnswer):
		return sendError(c, http.StatusBadGateway, "the assistant gave no valid answer")
	default:
		return sendError(c, http.StatusInternalServerError, "could not prepare the campaign")
	}
}

func newComposeResponse(llm string, result composer.Result) composeResponse {
	response := composeResponse{LLM: llm, Question: result.Question, Counts: []countResponse{}}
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
			Reach: reachResponse(proposal.Reach),
		}
	}
	return response
}
