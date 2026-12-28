// Package mockprovider pretends to be the company that delivers SMS and email. It
// runs as its own program, and the rest of the app only talks to it over HTTP.
package mockprovider

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v5"
)

// Message is one request to send something.
type Message struct {
	Key     string `json:"-"` // from the Idempotency-Key header
	Channel string `json:"channel"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// Store remembers what was sent.
type Store interface {
	// Find returns false if nothing was sent with this key.
	Find(ctx context.Context, key string) (Message, bool, error)
	// Save returns the message that has this key. That is another one if it was
	// there first.
	Save(ctx context.Context, m Message) (Message, error)
}

var (
	phone = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	email = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)
)

type provider struct {
	store     Store
	nextFault func() Fault
	limit     *limiter
	refused   atomic.Int64 // how many 429s were sent
}

// New returns the provider's HTTP API. Every new
// message asks nextFault what goes wrong.
func New(store Store, nextFault func() Fault) *echo.Echo {
	p := &provider{store: store, nextFault: nextFault, limit: newLimiter()}
	e := echo.New()
	e.POST("/messages", p.send)
	return e
}

func (p *provider) send(c *echo.Context) error {
	ctx := c.Request().Context()
	var m Message
	if err := json.NewDecoder(c.Request().Body).Decode(&m); err != nil {
		return refuse(c, http.StatusBadRequest, "the request isn't valid JSON")
	}
	m.Key = c.Request().Header.Get("Idempotency-Key")
	if err := check(m); err != nil {
		return refuse(c, http.StatusBadRequest, err.Error())
	}

	if wait := p.limit.take(m.Channel); wait > 0 {
		return p.tooMany(c, wait)
	}

	// This comes before the faults. Otherwise a message that was already sent could be
	// reported as rejected.
	sent, found, err := p.store.Find(ctx, m.Key)
	if err != nil {
		return p.broken(c, err)
	}
	if found {
		return accept(c, sent, m)
	}

	fault := p.nextFault()
	if fault.Kind != None {
		slog.Info("something goes wrong on purpose", "fault", fault.Kind, "wait", fault.Wait, "key", m.Key)
	}
	switch fault.Kind {
	case RateLimit:
		return p.tooMany(c, fault.Wait)
	case Error:
		status := http.StatusInternalServerError
		if rand.IntN(2) == 0 {
			status = http.StatusServiceUnavailable
		}
		return refuse(c, status, "temporary error, try again")
	case Reject:
		return refuse(c, http.StatusBadRequest, "nobody can be reached at this address")
	}

	if sent, err = p.store.Save(ctx, m); err != nil {
		return p.broken(c, err)
	}

	switch fault.Kind {
	case Drop:
		// Go closes the connection without an answer.
		panic(http.ErrAbortHandler)
	case Slow:
		select {
		case <-time.After(fault.Wait):
		case <-ctx.Done():
		}
	}
	return accept(c, sent, m)
}

func check(m Message) error {
	switch {
	case m.Key == "":
		return errors.New("the Idempotency-Key header is missing")
	case m.Channel != "sms" && m.Channel != "email":
		return errors.New("the channel must be sms or email")
	case m.Body == "":
		return errors.New("the body is empty")
	case m.Channel == "sms" && !phone.MatchString(m.To):
		return errors.New("this isn't a phone number")
	case m.Channel == "email" && !email.MatchString(m.To):
		return errors.New("this isn't an email address")
	}
	return nil
}

// accept answers the first request and its repeats in the same way.
func accept(c *echo.Context, sent, requested Message) error {
	if sent != requested {
		return refuse(c, http.StatusUnprocessableEntity, "this key was used for another message")
	}
	return c.JSON(http.StatusAccepted, map[string]string{"status": "accepted"})
}

// tooMany writes Retry-After in seconds and as a date in turn, because real
// providers use both. Neither can hold parts of a second, so it rounds up.
func (p *provider) tooMany(c *echo.Context, wait time.Duration) error {
	const almostASecond = time.Second - 1
	retryAfter := strconv.Itoa(int((wait + almostASecond) / time.Second))
	if p.refused.Add(1)%2 == 0 {
		at := time.Now().Add(wait + almostASecond).Truncate(time.Second)
		retryAfter = at.UTC().Format(http.TimeFormat)
	}
	c.Response().Header().Set("Retry-After", retryAfter)
	return refuse(c, http.StatusTooManyRequests, "too many requests")
}

func (p *provider) broken(c *echo.Context, err error) error {
	slog.Error("provider failed", "error", err)
	return refuse(c, http.StatusInternalServerError, "temporary error, try again")
}

func refuse(c *echo.Context, status int, reason string) error {
	return c.JSON(status, map[string]string{"error": reason})
}
