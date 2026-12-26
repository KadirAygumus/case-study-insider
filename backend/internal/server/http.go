package server

import (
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

func sendError(c *echo.Context, status int, message string) error {
	return c.JSON(status, map[string]string{"error": message})
}
