package server

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
)

// A rule that lists all 81 cities takes about 1 KB.
const maxRuleKB = 16

type reachResponse struct {
	Matched int `json:"matched"`
	SMS     int `json:"sms"`
	Email   int `json:"email"`
	Both    int `json:"both"`
}

// previewSegment counts the people a rule matches. It says what is wrong with a
// bad rule, but only logs why a count failed, because that can contain connection
// details.
func previewSegment(people audience.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		body, status, err := readBody(c, maxRuleKB)
		if err != nil {
			return sendError(c, status, err.Error())
		}

		rule, err := segment.ParseRule(body)
		if err != nil {
			return sendError(c, http.StatusBadRequest, err.Error())
		}

		// This context is cancelled when the client leaves, which stops the count.
		ctx := c.Request().Context()
		reach, err := people.CountReach(ctx, rule)
		if ctx.Err() != nil {
			return c.NoContent(statusClientClosedRequest)
		}
		if err != nil {
			c.Logger().Error("segment preview failed", "error", err)
			return sendError(c, http.StatusInternalServerError, "could not count people")
		}
		return c.JSON(http.StatusOK, reachResponse(reach))
	}
}
