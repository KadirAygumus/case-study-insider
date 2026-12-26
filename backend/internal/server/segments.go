package server

import (
	"errors"
	"io"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// A rule that lists all 81 cities takes about 1 KB.
const maxRuleBytes = 16 * 1024

// Not an official status. nginx uses it too, so the request log shows neither a
// success nor a server error when a client leaves early.
const statusClientClosedRequest = 499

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
		body, err := io.ReadAll(http.MaxBytesReader(c.Response(), c.Request().Body, maxRuleBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				return sendError(c, http.StatusRequestEntityTooLarge, "request is larger than 16 KB")
			}
			return sendError(c, http.StatusBadRequest, "could not read the request")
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

func sendError(c *echo.Context, status int, message string) error {
	return c.JSON(status, map[string]string{"error": message})
}
