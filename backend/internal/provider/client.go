// Package provider sends messages to the SMS and email company over HTTP.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

const (
	connectTimeout = 2 * time.Second
	answerTimeout  = 5 * time.Second

	// defaultWait is for a 429 without a Retry-After that we understand.
	defaultWait = time.Second
	// maxWait keeps a mistake by the provider from stopping a channel for days.
	maxWait = time.Hour

	maxReason = 200 // characters
	maxAnswer = 4 << 10
)

type Client struct {
	url     string
	http    *http.Client
	timeout time.Duration
}

var _ delivery.Provider = (*Client)(nil)

// New takes the address of the provider, such as http://mock-provider:8081.
func New(baseURL string) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// Shorter than the timeout for the answer, so we can tell a provider that is
	// down from one that is slow.
	transport.DialContext = (&net.Dialer{Timeout: connectTimeout}).DialContext
	// The default of 2 would open a new connection for almost every message.
	transport.MaxIdleConnsPerHost = 100
	return &Client{
		url: strings.TrimRight(baseURL, "/") + "/messages",
		http: &http.Client{
			Transport: transport,
			// A redirect is no answer that we know.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		timeout: answerTimeout,
	}
}

func (c *Client) Send(ctx context.Context, o delivery.Outgoing) delivery.Answer {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	body, err := json.Marshal(map[string]string{
		"channel": string(o.Channel), "to": o.To, "subject": o.Subject, "body": o.Body,
	})
	if err != nil {
		return delivery.Answer{Kind: delivery.Rejected, Reason: err.Error()}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return delivery.Answer{Kind: delivery.Unreachable, Reason: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", o.Key)
	// Without GetBody, Go can't repeat the request by itself. It would do that when a
	// connection drops, because of the Idempotency-Key.
	req.GetBody = nil

	resp, err := c.http.Do(req)
	if err != nil {
		return withoutAnswer(err)
	}
	defer resp.Body.Close()
	// Reading it also lets the connection be used again.
	text, _ := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))

	switch resp.StatusCode {
	case http.StatusAccepted:
		return delivery.Answer{Kind: delivery.Accepted}
	case http.StatusUnprocessableEntity:
		slog.Error("a key was used for two different messages, which is a bug on our side", "key", o.Key)
		return delivery.Answer{Kind: delivery.Rejected, Reason: reason(resp.StatusCode, text)}
	case http.StatusBadRequest:
		return delivery.Answer{Kind: delivery.Rejected, Reason: reason(resp.StatusCode, text)}
	case http.StatusTooManyRequests:
		return delivery.Answer{
			Kind: delivery.TooMany, Reason: reason(resp.StatusCode, text), RetryAfter: retryAfter(resp.Header),
		}
	default:
		// Also for answers such as 401 or 404. Those are a mistake in our settings, so
		// they shouldn't fail a whole campaign at once.
		return delivery.Answer{Kind: delivery.Unclear, Reason: reason(resp.StatusCode, text)}
	}
}

func withoutAnswer(err error) delivery.Answer {
	var failed *net.OpError
	if errors.As(err, &failed) && failed.Op == "dial" {
		return delivery.Answer{Kind: delivery.Unreachable, Reason: "the provider can't be reached"}
	}
	return delivery.Answer{Kind: delivery.Unclear, Reason: "no answer from the provider"}
}

// reason uses the provider's own words if it sent any.
func reason(status int, answer []byte) string {
	var problem struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(answer, &problem) != nil || problem.Error == "" {
		return fmt.Sprintf("status %d", status)
	}
	text := []rune(problem.Error)
	if len(text) > maxReason {
		text = text[:maxReason]
	}
	return fmt.Sprintf("status %d: %s", status, string(text))
}

// retryAfter reads both forms of the header: seconds, or a date.
func retryAfter(h http.Header) time.Duration {
	value := h.Get("Retry-After")
	if seconds, err := strconv.Atoi(value); err == nil {
		if seconds < 0 {
			return defaultWait
		}
		// Compared before it is multiplied, because that could overflow.
		if seconds > int(maxWait/time.Second) {
			return maxWait
		}
		return time.Duration(seconds) * time.Second
	}
	at, err := http.ParseTime(value)
	if err != nil {
		return defaultWait
	}
	// Measured on the provider's clock, because ours may differ.
	now, err := http.ParseTime(h.Get("Date"))
	if err != nil {
		now = time.Now()
	}
	return min(max(at.Sub(now), 0), maxWait)
}
