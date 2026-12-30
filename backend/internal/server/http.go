package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/labstack/echo/v5"
)

// Not an official status. nginx uses it too, so the request log shows neither a
// success nor a server error when a client leaves early.
const statusClientClosedRequest = 499

// readBody returns the status to answer with when reading fails.
func readBody(c *echo.Context, maxKB int64) (body []byte, status int, err error) {
	body, err = io.ReadAll(http.MaxBytesReader(c.Response(), c.Request().Body, maxKB*1024))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return nil, http.StatusRequestEntityTooLarge, fmt.Errorf("request is larger than %d KB", maxKB)
	}
	if err != nil {
		return nil, http.StatusBadRequest, errors.New("could not read the request")
	}
	return body, http.StatusOK, nil
}

// readJSON refuses fields it doesn't know, so that a typo isn't ignored. It returns
// the status to answer with when reading fails.
func readJSON(c *echo.Context, maxKB int64, into any) (status int, err error) {
	body, status, err := readBody(c, maxKB)
	if err != nil {
		return status, err
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return http.StatusBadRequest, fmt.Errorf("read request as JSON: %w", err)
	}
	return http.StatusOK, nil
}

func sendError(c *echo.Context, status int, message string) error {
	return c.JSON(status, map[string]string{"error": message})
}

// jsonLines is an answer with one JSON object on each line, sent as soon as it is known.
const jsonLines = "application/x-ndjson"

type lineWriter struct {
	c *echo.Context
	// started means that the status and the headers are already on their way.
	started bool
}

// send ignores errors, because a client that left also cancels the request.
func (w *lineWriter) send(line any) {
	response := w.c.Response()
	if !w.started {
		w.started = true
		response.Header().Set("Content-Type", jsonLines)
		response.Header().Set("Cache-Control", "no-store")
		// Otherwise nginx collects the lines first.
		response.Header().Set("X-Accel-Buffering", "no")
	}
	_ = json.NewEncoder(response).Encode(line)
	_ = http.NewResponseController(response).Flush()
}
