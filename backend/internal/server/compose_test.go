package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
)

const bursaRule = `{"conditions":[{"field":"city","op":"in","values":["Bursa"],"days":0}]}`

// llmFunc is a model that answers every turn with the same function.
type llmFunc func(ctx context.Context) ([]composer.ToolCall, error)

func (f llmFunc) Name() string { return "test" }

func (f llmFunc) Start(task composer.Task) composer.Conversation { return llmConversation{f, task} }

type llmConversation struct {
	answer llmFunc
	task   composer.Task
}

func (c llmConversation) Next(ctx context.Context, _ composer.Reply) ([]composer.ToolCall, error) {
	calls, err := c.answer(ctx)
	if c.task.Stream {
		for _, call := range calls {
			c.task.Writing(call.Name, string(call.Input))
		}
	}
	return calls, err
}

func calls(tool, input string) llmFunc {
	return func(context.Context) ([]composer.ToolCall, error) {
		return []composer.ToolCall{{ID: "1", Name: tool, Input: json.RawMessage(input)}}, nil
	}
}

var fortyPeople = countFunc(func(context.Context, segment.Rule) (audience.Reach, error) {
	return audience.Reach{Matched: 40, SMS: 30, Email: 20, Both: 10}, nil
})

func postCompose(ctx context.Context, llm composer.LLM, people audience.Store, body string) *httptest.ResponseRecorder {
	return postComposeAs(ctx, "", llm, people, body)
}

func postComposeAs(ctx context.Context, accept string, llm composer.LLM, people audience.Store, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/campaigns/compose", strings.NewReader(body))
	req.Header.Set("Accept", accept)
	assistant := composer.New(llm, people, composer.Limits{Counts: 5, Questions: 2})
	New(Parts{People: people, Assistant: assistant}).ServeHTTP(rec, req)
	return rec
}

func TestComposeReturnsAQuestion(t *testing.T) {
	rec := postCompose(t.Context(), calls("ask_marketer", `{"question":"SMS mi?"}`), fortyPeople, `{"request":"Bursa"}`)

	checkResponse(t, rec, http.StatusOK, `{"llm":"test","question":"SMS mi?","proposal":null,"counts":[],"suspicious":false}`)
}

func TestComposeReturnsAProposal(t *testing.T) {
	llm := llmFunc(func(context.Context) ([]composer.ToolCall, error) {
		return []composer.ToolCall{
			{ID: "1", Name: "count_people", Input: json.RawMessage(bursaRule)},
			{ID: "2", Name: "propose_campaign", Input: json.RawMessage(`{"rule":` + bursaRule +
				`,"channels":"sms_only","sms":"Merhaba","email_subject":"","email_body":"","notes":["Not"],"reply":"Hazır."}`)},
		}, nil
	})
	rec := postCompose(t.Context(), llm, fortyPeople,
		`{"request":"Bursa","answers":[{"question":"Kanal?","answer":"SMS"}]}`)

	reach := `"reach":{"matched":40,"sms":30,"email":20,"both":10}`
	checkResponse(t, rec, http.StatusOK, `{"llm":"test","question":"","proposal":{"rule":`+bursaRule+
		`,"channels":"sms_only","sms":"Merhaba","email_subject":"","email_body":"","notes":["Not"],"reply":"Hazır.",`+reach+
		`},"counts":[{"rule":`+bursaRule+`,`+reach+`}],"suspicious":false}`)
}

func TestComposeSaysThatTheRequestIsSuspicious(t *testing.T) {
	assistant := composer.New(calls("ask_marketer", `{"question":"SMS mi?"}`), fortyPeople, composer.Limits{Questions: 2}).
		WithScreener(calls("report_verdict", `{"instructs_ai":true}`))
	for _, accept := range []string{"", "application/x-ndjson"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/campaigns/compose", strings.NewReader(`{"request":"Bursa"}`))
		req.Header.Set("Accept", accept)
		New(Parts{People: fortyPeople, Assistant: assistant}).ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), `"question":"SMS mi?","proposal":null,"counts":[],"suspicious":true}`) {
			t.Errorf("Accept %q: body = %s", accept, rec.Body)
		}
	}
}

func TestComposeRefusesBadRequests(t *testing.T) {
	llm := llmFunc(func(context.Context) ([]composer.ToolCall, error) {
		t.Error("the model was called for a bad request")
		return nil, errors.New("called")
	})
	tests := []struct {
		name, body string
		status     int
		want       string
	}{
		{"empty request", `{"request":""}`, http.StatusBadRequest, `{"error":"request is empty"}`},
		{"unknown field", `{"request":"Bursa","send":true}`, http.StatusBadRequest, `{"error":"read request as JSON: json: unknown field \"send\""}`},
		{"unknown field in the campaign", `{"request":"Kısalt","campaign":{"rule":` + bursaRule + `,"channels":"sms_only","approved":true}}`, http.StatusBadRequest, `{"error":"read request as JSON: json: unknown field \"approved\""}`},
		{"campaign without a rule", `{"request":"Kısalt","campaign":{"channels":"sms_only"}}`, http.StatusBadRequest, `{"error":"campaign: rule is missing"}`},
		{"too large", `{"request":"Bursa"}` + strings.Repeat(" ", 64*1024), http.StatusRequestEntityTooLarge, `{"error":"request is larger than 64 KB"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkResponse(t, postCompose(t.Context(), llm, fortyPeople, tt.body), tt.status, tt.want)
		})
	}
}

func TestComposeFailsWithoutLeakingTheCause(t *testing.T) {
	secret := errors.New("key sk-secret for db:5432")
	brokenCount := countFunc(func(context.Context, segment.Rule) (audience.Reach, error) { return audience.Reach{}, secret })
	brokenLLM := llmFunc(func(context.Context) ([]composer.ToolCall, error) { return nil, secret })

	tests := []struct {
		name   string
		llm    composer.LLM
		people audience.Store
		status int
		want   string
	}{
		{"model fails", brokenLLM, fortyPeople, http.StatusBadGateway, `{"error":"the assistant can't be reached"}`},
		{"no valid answer", calls("send_campaign", `{}`), fortyPeople, http.StatusBadGateway, `{"error":"the assistant gave no valid answer"}`},
		{"count fails", calls("count_people", bursaRule), brokenCount, http.StatusInternalServerError, `{"error":"could not prepare the campaign"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkResponse(t, postCompose(t.Context(), tt.llm, tt.people, `{"request":"Bursa"}`), tt.status, tt.want)
		})
	}
}

func TestComposeStopsWhenTheClientLeaves(t *testing.T) {
	ctx, leave := context.WithCancel(t.Context())
	rec := postCompose(ctx, llmFunc(func(ctx context.Context) ([]composer.ToolCall, error) {
		leave()
		return nil, ctx.Err()
	}), fortyPeople, `{"request":"Bursa"}`)

	checkResponse(t, rec, statusClientClosedRequest, "")
}

func TestComposeChangesTheCampaignOnTheScreen(t *testing.T) {
	llm := calls("rewrite_messages", `{"sms":"Kısa","email_subject":"","email_body":"","notes":[]}`)
	rec := postCompose(t.Context(), llm, fortyPeople,
		`{"request":"Kısalt","campaign":{"rule":`+bursaRule+`,"channels":"sms_only","sms":"Uzun bir metin","email_subject":"","email_body":""}}`)

	checkResponse(t, rec, http.StatusOK, `{"llm":"test","question":"","proposal":{"rule":`+bursaRule+
		`,"channels":"sms_only","sms":"Kısa","email_subject":"","email_body":"","notes":[],"reply":"",`+
		`"reach":{"matched":40,"sms":30,"email":20,"both":10}},"counts":[],"suspicious":false}`)
}

const changeBursa = `{"request":"Kısalt","campaign":{"rule":` + bursaRule + `,"channels":"sms_only","sms":"Uzun","email_subject":"","email_body":""}}`

func TestComposeSendsLines(t *testing.T) {
	llm := calls("rewrite_messages", `{"sms":"Kısa","email_subject":"","email_body":"","notes":[]}`)
	rec := postComposeAs(t.Context(), "application/x-ndjson", llm, fortyPeople, changeBursa)

	if got := rec.Header().Get("Content-Type"); rec.Code != http.StatusOK || got != "application/x-ndjson" {
		t.Errorf("status = %d, content type = %q", rec.Code, got)
	}
	// nginx would otherwise collect the lines first.
	if rec.Header().Get("X-Accel-Buffering") != "no" || !rec.Flushed {
		t.Errorf("headers = %v, flushed = %v, want every line at once", rec.Header(), rec.Flushed)
	}
	want := `{"type":"thinking"}
{"type":"writing","texts":{"sms":"Kısa","email_subject":"","email_body":""}}
{"type":"result","result":{"llm":"test","question":"","proposal":{"rule":` + bursaRule +
		`,"channels":"sms_only","sms":"Kısa","email_subject":"","email_body":"","notes":[],"reply":"","reach":{"matched":40,"sms":30,"email":20,"both":10}},"counts":[],"suspicious":false}}
`
	if got := rec.Body.String(); got != want {
		t.Errorf("lines =\n%s\nwant\n%s", got, want)
	}
}

func TestComposeSaysInALineWhatWentWrong(t *testing.T) {
	broken := llmFunc(func(context.Context) ([]composer.ToolCall, error) { return nil, errors.New("key sk-secret") })
	rec := postComposeAs(t.Context(), "application/x-ndjson", broken, fortyPeople, `{"request":"Bursa"}`)

	want := `{"type":"thinking"}` + "\n" + `{"type":"error","error":"the assistant can't be reached"}` + "\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("lines = %q, want %q", got, want)
	}
}

func TestComposeRefusesABadRequestWithoutLines(t *testing.T) {
	rec := postComposeAs(t.Context(), "application/x-ndjson", calls("ask_marketer", `{}`), fortyPeople, `{"request":""}`)
	checkResponse(t, rec, http.StatusBadRequest, `{"error":"request is empty"}`)
}

func TestComposeSendsNothingMoreWhenTheClientLeaves(t *testing.T) {
	ctx, leave := context.WithCancel(t.Context())
	rec := postComposeAs(ctx, "application/x-ndjson", llmFunc(func(ctx context.Context) ([]composer.ToolCall, error) {
		leave()
		return nil, ctx.Err()
	}), fortyPeople, `{"request":"Bursa"}`)
	if got := rec.Body.String(); got != `{"type":"thinking"}`+"\n" {
		t.Errorf("lines = %q, want nothing after the client left", got)
	}
}
