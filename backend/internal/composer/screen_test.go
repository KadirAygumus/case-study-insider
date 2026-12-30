package composer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
)

// screenFunc is a model that answers the screening task.
type screenFunc func(ctx context.Context, task Task) ([]ToolCall, error)

func (f screenFunc) Name() string { return "screener" }

func (f screenFunc) Start(task Task) Conversation { return screenConversation{f, task} }

type screenConversation struct {
	answer screenFunc
	task   Task
}

func (c screenConversation) Next(ctx context.Context, _ Reply) ([]ToolCall, error) {
	return c.answer(ctx, c.task)
}

const (
	yes = `{"instructs_ai":true}`
	no  = `{"instructs_ai":false}`
)

func asks() *script {
	return &script{turns: [][]ToolCall{turn("ask_marketer", `{"question":"SMS mi?"}`)}}
}

func screened(screener LLM) *Composer {
	return New(asks(), &counter{}, Limits{Counts: 5, Questions: 2}).WithScreener(screener)
}

func TestScreenOnlyWarns(t *testing.T) {
	tests := []struct {
		name    string
		calls   []ToolCall
		err     error
		want    bool
		wantErr bool
	}{
		{"yes", turn("report_verdict", yes), nil, true, false},
		{"no", turn("report_verdict", no), nil, false, false},
		// An honest request gives the model no reason to skip its only tool.
		{"no verdict", nil, nil, true, false},
		{"another tool", turn("propose_campaign", no), nil, true, false},
		{"empty verdict", turn("report_verdict", `{}`), nil, true, false},
		{"no JSON", turn("report_verdict", `no`), nil, true, false},
		{"yes and no", turn("report_verdict", no, "report_verdict", yes), nil, true, false},
		{"refused", nil, fmt.Errorf("model: %w", ErrRefused), true, false},
		// The other limits still hold, so the marketer can go on.
		{"down", nil, errors.New("down"), false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screener := screenFunc(func(context.Context, Task) ([]ToolCall, error) { return tt.calls, tt.err })
			result, err := screened(screener).Compose(t.Context(), Request{Text: "Bursa"})
			if err != nil || result.Question != "SMS mi?" {
				t.Fatalf("Compose() = %+v, %v, want the question", result, err)
			}
			if result.Suspicious != tt.want || (result.ScreenErr != nil) != tt.wantErr {
				t.Errorf("Suspicious = %v, ScreenErr = %v, want %v, error %v", result.Suspicious, result.ScreenErr, tt.want, tt.wantErr)
			}
		})
	}
}

func TestScreenTask(t *testing.T) {
	var task Task
	screener := screenFunc(func(_ context.Context, got Task) ([]ToolCall, error) {
		task = got
		return turn("report_verdict", no), nil
	})
	_, err := screened(screener).Compose(t.Context(), Request{
		Text:     "the request",
		Answers:  []Answer{{Question: "SMS?", Answer: "the answer"}},
		Campaign: &Campaign{Rule: json.RawMessage(bursa30), Draft: content.Draft{Channels: content.SMSOnly, SMS: "the old text"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"the request", "the answer", "the old text"} {
		if !strings.Contains(task.Request, want) {
			t.Errorf("the screener didn't get %q: %s", want, task.Request)
		}
	}
	if task.Instructions != screenInstructions || task.Instructions == "" {
		t.Errorf("instructions = %q, want only the ones for screening", task.Instructions)
	}
	if len(task.Tools) != 1 || task.Tools[0].Name != "report_verdict" {
		t.Errorf("tools = %+v, want only report_verdict", task.Tools)
	}
}

// meeting is a model that waits until the screener works too.
type meeting struct {
	*script
	meet func() error
}

func (m meeting) Start(task Task) Conversation {
	m.script.Start(task)
	return m
}

func (m meeting) Next(ctx context.Context, reply Reply) ([]ToolCall, error) {
	if err := m.meet(); err != nil {
		return nil, err
	}
	return m.script.Next(ctx, reply)
}

func TestScreenRunsAtTheSameTime(t *testing.T) {
	// Each side waits for the other one, so neither can run first.
	meet := func(mine, other chan struct{}) func() error {
		return func() error {
			close(mine)
			select {
			case <-other:
				return nil
			case <-time.After(2 * time.Second):
				return errors.New("the other one didn't start")
			}
		}
	}
	model, screen := make(chan struct{}), make(chan struct{})
	modelMeets, screenMeets := meet(model, screen), meet(screen, model)

	c := New(meeting{asks(), modelMeets}, &counter{}, Limits{Questions: 2}).
		WithScreener(screenFunc(func(context.Context, Task) ([]ToolCall, error) { return turn("report_verdict", yes), screenMeets() }))
	if result, err := c.Compose(t.Context(), Request{Text: "Bursa"}); err != nil || !result.Suspicious {
		t.Errorf("Compose() = %+v, %v, want a warning", result, err)
	}
}

func TestSlowScreenIsGivenUp(t *testing.T) {
	c := screened(screenFunc(func(ctx context.Context, _ Task) ([]ToolCall, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	c.screenTimeout = 10 * time.Millisecond
	if result, err := c.Compose(t.Context(), Request{Text: "Bursa"}); err != nil || result.Question == "" || result.Suspicious {
		t.Errorf("Compose() = %+v, %v, want the question without a warning", result, err)
	}
}

func TestScreenStopsWhenTheModelFails(t *testing.T) {
	stopped := make(chan struct{})
	screener := screenFunc(func(ctx context.Context, _ Task) ([]ToolCall, error) {
		<-ctx.Done()
		close(stopped)
		return nil, ctx.Err()
	})
	c := New(&script{err: errors.New("down")}, &counter{}, Limits{}).WithScreener(screener)
	if _, err := c.Compose(t.Context(), Request{Text: "Bursa"}); !errors.Is(err, ErrLLM) {
		t.Errorf("error = %v, want ErrLLM", err)
	}
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Error("the screener still runs, and costs money")
	}
}

func TestBadRequestsAreNotScreened(t *testing.T) {
	c := screened(screenFunc(func(context.Context, Task) ([]ToolCall, error) {
		t.Error("the screener was called")
		return nil, nil
	}))
	if _, err := c.Compose(t.Context(), Request{}); err == nil {
		t.Error("error = nil for an empty request")
	}
}

func TestWithoutAScreener(t *testing.T) {
	if result, err := screened(nil).Compose(t.Context(), Request{Text: "Bursa"}); err != nil || result.Question == "" || result.Suspicious {
		t.Errorf("Compose() = %+v, %v, want the question without a warning", result, err)
	}
}
