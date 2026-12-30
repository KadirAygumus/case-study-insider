package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"
)

const (
	thinking = `{"type":"thinking","thinking":"","signature":"signed-by-claude"}`
	toolUse  = `{"type":"tool_use","id":"toolu_1","name":"count_people","input":{"conditions":[]}}`
)

// answer is a response from Claude with these content blocks.
func answer(stopReason string, blocks ...string) string {
	return `{"id":"msg_1","type":"message","role":"assistant","model":"claude-test","stop_reason":"` + stopReason +
		`","stop_sequence":null,"content":[` + strings.Join(blocks, ",") + `],"usage":{"input_tokens":10,"output_tokens":5}}`
}

// asStream sends an answer the way the API does: every tool input in small pieces.
func asStream(t *testing.T, answer string) string {
	t.Helper()
	var message map[string]any
	if err := json.Unmarshal([]byte(answer), &message); err != nil {
		t.Fatal(err)
	}
	var stream strings.Builder
	send := func(event map[string]any) {
		data, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&stream, "event: %s\ndata: %s\n\n", event["type"], data)
	}

	blocks, reason := message["content"].([]any), message["stop_reason"]
	message["content"], message["stop_reason"] = []any{}, nil
	send(map[string]any{"type": "message_start", "message": message})
	for i, block := range blocks {
		block := block.(map[string]any)
		var deltas []map[string]any
		switch block["type"] {
		case "tool_use":
			// A string is an input that isn't valid JSON.
			input, isText := block["input"].(string)
			if !isText {
				data, _ := json.Marshal(block["input"])
				input = string(data)
			}
			for piece := range slices.Chunk([]rune(input), 5) {
				deltas = append(deltas, map[string]any{"type": "input_json_delta", "partial_json": string(piece)})
			}
			block["input"] = map[string]any{}
		case "thinking":
			deltas = append(deltas, map[string]any{"type": "signature_delta", "signature": block["signature"]})
			block["signature"] = ""
		case "text":
			deltas = append(deltas, map[string]any{"type": "text_delta", "text": block["text"]})
			block["text"] = ""
		}
		send(map[string]any{"type": "content_block_start", "index": i, "content_block": block})
		for _, delta := range deltas {
			send(map[string]any{"type": "content_block_delta", "index": i, "delta": delta})
		}
		send(map[string]any{"type": "content_block_stop", "index": i})
	}
	send(map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": reason, "stop_sequence": nil},
		"usage": map[string]any{"output_tokens": 5}})
	send(map[string]any{"type": "message_stop"})
	return stream.String()
}

type request struct {
	apiKey string
	body   map[string]any
}

// fakeClaude gives these answers in order and keeps the requests it got. Asking
// more often than that fails the test.
func fakeClaude(t *testing.T, answers ...string) (*LLM, *[]request) {
	t.Helper()
	var requests []request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		got := request{apiKey: strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")}
		if err := json.Unmarshal(data, &got.body); err != nil {
			t.Errorf("request isn't JSON: %v", err)
		}
		requests = append(requests, got)
		if r.URL.Path != "/v1/messages" || len(requests) > len(answers) {
			t.Errorf("unexpected request %d to %s", len(requests), r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		next := answers[len(requests)-1]
		if got.body["stream"] == true {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, asStream(t, next))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, next)
	}))
	t.Cleanup(server.Close)
	return New("test-key", "claude-test", "low", option.WithBaseURL(server.URL)), &requests
}

func task() composer.Task {
	return composer.Task{Instructions: "Help the marketer.", Tools: tools.All, Request: `{"request":"Bursa"}`}
}

func startLive(llm *LLM, writing composer.Writing) composer.Conversation {
	live := task()
	live.Stream, live.Writing = true, writing
	return llm.Start(live)
}

// bothWays runs a test with a complete answer and with one that arrives in pieces,
// because the rest of the app may not notice a difference.
func bothWays(t *testing.T, test func(t *testing.T, start func(*LLM) composer.Conversation)) {
	t.Run("complete", func(t *testing.T) {
		test(t, func(llm *LLM) composer.Conversation { return llm.Start(task()) })
	})
	t.Run("stream", func(t *testing.T) {
		test(t, func(llm *LLM) composer.Conversation { return startLive(llm, func(string, string) {}) })
	})
}

// asJSON turns a value into the form it has in a request, to compare the two.
func asJSON(t *testing.T, value any) any {
	t.Helper()
	data, ok := value.(string)
	if !ok {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		data = string(encoded)
	}
	var result any
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestFirstRequest(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		llm, requests := fakeClaude(t, answer("tool_use", thinking, toolUse))

		calls, err := start(llm).Next(t.Context(), composer.Reply{})
		if err != nil {
			t.Fatalf("Next() error = %v", err)
		}
		if len(calls) != 1 || calls[0].ID != "toolu_1" || calls[0].Name != "count_people" || string(calls[0].Input) != `{"conditions":[]}` {
			t.Errorf("calls = %+v, want the count_people call", calls)
		}
		if llm.Name() != "claude-test" {
			t.Errorf("Name() = %q, want the model", llm.Name())
		}

		got := (*requests)[0]
		if got.apiKey != "test-key" {
			t.Errorf("API key = %q", got.apiKey)
		}
		if got.body["model"] != "claude-test" || !reflect.DeepEqual(got.body["output_config"], asJSON(t, `{"effort":"low"}`)) {
			t.Errorf("model = %v, output_config = %v", got.body["model"], got.body["output_config"])
		}
		system := got.body["system"].([]any)[0].(map[string]any)
		if system["text"] != "Help the marketer." || system["cache_control"] == nil {
			t.Errorf("system = %v, want cached instructions", system)
		}
		message := got.body["messages"].([]any)[0].(map[string]any)
		if text := message["content"].([]any)[0].(map[string]any)["text"]; message["role"] != "user" || text != `{"request":"Bursa"}` {
			t.Errorf("first message = %v", message)
		}

		sent := got.body["tools"].([]any)
		if len(sent) != len(tools.All) {
			t.Fatalf("%d tools, want %d", len(sent), len(tools.All))
		}
		for i, tool := range tools.All {
			got := sent[i].(map[string]any)
			// Strict makes Claude follow the schema, which has to arrive unchanged. But the
			// API holds back the input of a strict tool, so texts to watch can't be strict.
			watched := tool.WritesTexts && strings.HasSuffix(t.Name(), "/stream")
			if got["name"] != tool.Name || got["description"] != tool.Description ||
				got["strict"] != !watched || got["eager_input_streaming"] != watched ||
				!reflect.DeepEqual(got["input_schema"], asJSON(t, tool.Schema)) {
				t.Errorf("tool %s arrived as %v", tool.Name, got)
			}
		}
	})
}

func TestResultsContinueTheConversation(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		second := strings.Replace(toolUse, "toolu_1", "toolu_2", 1)
		llm, requests := fakeClaude(t, answer("tool_use", thinking, toolUse, second), answer("tool_use", toolUse))
		conversation := start(llm)

		if _, err := conversation.Next(t.Context(), composer.Reply{}); err != nil {
			t.Fatalf("Next() error = %v", err)
		}
		_, err := conversation.Next(t.Context(), composer.Reply{Results: []composer.ToolResult{
			{CallID: "toolu_1", Content: "40 people"},
			{CallID: "toolu_2", Content: "rule has no conditions", IsError: true},
		}})
		if err != nil {
			t.Fatalf("second Next() error = %v", err)
		}

		messages := (*requests)[1].body["messages"].([]any)
		if len(messages) != 3 {
			t.Fatalf("%d messages, want the request, Claude's turn and the results", len(messages))
		}
		// Claude refuses a conversation in which its own thinking was changed.
		if got := messages[1].(map[string]any)["content"]; !reflect.DeepEqual(got, asJSON(t, "["+thinking+","+toolUse+","+second+"]")) {
			t.Errorf("Claude's turn = %v, want it unchanged", got)
		}
		want := asJSON(t, `[
		{"type":"tool_result","tool_use_id":"toolu_1","content":[{"type":"text","text":"40 people"}]},
		{"type":"tool_result","tool_use_id":"toolu_2","content":[{"type":"text","text":"rule has no conditions"}],"is_error":true}]`)
		if got := messages[2].(map[string]any)["content"]; !reflect.DeepEqual(got, want) {
			t.Errorf("results = %v, want %v", got, want)
		}
	})
}

func TestTextWithoutAToolCall(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		llm, requests := fakeClaude(t, answer("end_turn", `{"type":"text","text":"Merhaba!"}`), answer("tool_use", toolUse))
		conversation := start(llm)

		calls, err := conversation.Next(t.Context(), composer.Reply{})
		if err != nil || len(calls) != 0 {
			t.Fatalf("Next() = %v, %v, want no calls", calls, err)
		}
		if _, err := conversation.Next(t.Context(), composer.Reply{Text: "Use a tool."}); err != nil {
			t.Fatalf("second Next() error = %v", err)
		}
		last := (*requests)[1].body["messages"].([]any)[2].(map[string]any)["content"].([]any)[0].(map[string]any)
		if last["text"] != "Use a tool." {
			t.Errorf("last message = %v, want the reminder", last)
		}
	})
}

// A tool call in an answer that stopped early can be incomplete.
func TestAnswersThatStoppedEarlyAreNotUsed(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		for _, reason := range []string{"refusal", "max_tokens", "model_context_window_exceeded", "something_new"} {
			t.Run(reason, func(t *testing.T) {
				llm, _ := fakeClaude(t, answer(reason, toolUse))

				calls, err := start(llm).Next(t.Context(), composer.Reply{})
				if err == nil || !strings.Contains(err.Error(), reason) || len(calls) != 0 {
					t.Errorf("Next() = %v, %v, want an error with %q", calls, err, reason)
				}
			})
		}
	})
}

// The composer treats a refusal differently from an answer that broke off.
func TestRefusal(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		for reason, want := range map[string]bool{"refusal": true, "max_tokens": false} {
			llm, _ := fakeClaude(t, answer(reason))
			if _, err := start(llm).Next(t.Context(), composer.Reply{}); errors.Is(err, composer.ErrRefused) != want {
				t.Errorf("%s: error = %v, want ErrRefused = %v", reason, err, want)
			}
		}
	})
}

func TestUsageAddsUpEveryAnswer(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		// The API also charges for an answer that breaks the schema.
		cached := strings.Replace(answer("schema_enforcement_failed"), `"input_tokens":10`, `"input_tokens":1,"cache_creation_input_tokens":20,"cache_read_input_tokens":300`, 1)
		llm, _ := fakeClaude(t, cached, answer("tool_use", toolUse))
		if _, err := start(llm).Next(t.Context(), composer.Reply{}); err != nil {
			t.Fatal(err)
		}
		if got, want := llm.Usage(), (Usage{Input: 11, CacheWrite: 20, CacheRead: 300, Output: 10}); got != want {
			t.Errorf("Usage() = %+v, want %+v", got, want)
		}
	})
}

func TestAnswerThatBreaksTheSchemaIsAskedForAgain(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		broken := answer("schema_enforcement_failed", toolUse)

		llm, requests := fakeClaude(t, broken, answer("tool_use", toolUse))
		calls, err := start(llm).Next(t.Context(), composer.Reply{})
		if err != nil || len(calls) != 1 {
			t.Errorf("Next() = %v, %v, want the call from the second answer", calls, err)
		}
		if !reflect.DeepEqual((*requests)[0].body, (*requests)[1].body) {
			t.Error("the second request is different from the first")
		}

		llm, _ = fakeClaude(t, broken, broken)
		if calls, err := start(llm).Next(t.Context(), composer.Reply{}); err == nil {
			t.Errorf("Next() = %v, want an error after two broken answers", calls)
		}
	})
}

func TestErrorsFromTheAPI(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`)
		}))
		defer server.Close()

		_, err := start(New("secret-key", "claude-test", "low", option.WithBaseURL(server.URL))).Next(t.Context(), composer.Reply{})
		if err == nil || !strings.Contains(err.Error(), "invalid x-api-key") {
			t.Errorf("Next() error = %v, want the reason from the API", err)
		}
		// This error is logged.
		if err != nil && strings.Contains(err.Error(), "secret-key") {
			t.Errorf("the error contains the API key: %v", err)
		}
	})
}

func TestLeavingStopsTheRequest(t *testing.T) {
	bothWays(t, func(t *testing.T, start func(*LLM) composer.Conversation) {
		ctx, leave := context.WithCancel(t.Context())
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			// The server only notices that the client left after reading the request.
			io.Copy(io.Discard, r.Body)
			leave()
			<-r.Context().Done()
		}))
		defer server.Close()

		_, err := start(New("test-key", "claude-test", "low", option.WithBaseURL(server.URL))).Next(ctx, composer.Reply{})
		if err == nil || ctx.Err() == nil {
			t.Errorf("Next() error = %v, want the request to stop", err)
		}
	})
}

func TestPassesOnTheInputWhileClaudeWrites(t *testing.T) {
	second := `{"type":"tool_use","id":"toolu_2","name":"rewrite_messages","input":{"sms":"Merhaba"}}`
	llm, _ := fakeClaude(t, answer("tool_use", thinking, toolUse, second))

	got := map[string][]string{}
	_, err := startLive(llm, func(tool, input string) { got[tool] = append(got[tool], input) }).Next(t.Context(), composer.Reply{})
	if err != nil {
		t.Fatal(err)
	}
	// An empty input clears what an earlier try has written.
	want := map[string][]string{
		"count_people":     {"", `{"con`, `{"conditio`, `{"conditions":[`, `{"conditions":[]}`},
		"rewrite_messages": {"", `{"sms`, `{"sms":"Me`, `{"sms":"Merhaba`, `{"sms":"Merhaba"}`},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("inputs = %q, want %q", got, want)
	}
}

// Without strict, Claude can write something that isn't JSON. It can't be sent back.
func TestInputThatIsNotJSONIsAskedForAgain(t *testing.T) {
	broken := answer("tool_use", `{"type":"tool_use","id":"toolu_1","name":"rewrite_messages","input":"{\"sms\":\"a\"b\"}"}`)
	llm, requests := fakeClaude(t, broken, answer("tool_use", toolUse))

	calls, err := startLive(llm, func(string, string) {}).Next(t.Context(), composer.Reply{})
	if err != nil || len(calls) != 1 || calls[0].Name != "count_people" {
		t.Errorf("Next() = %v, %v, want the call from the second answer", calls, err)
	}
	if len(*requests) != 2 {
		t.Errorf("%d requests, want 2", len(*requests))
	}
}

func TestAnAnswerThatIsCutOffIsNotUsed(t *testing.T) {
	whole := asStream(t, answer("tool_use", toolUse))
	for _, end := range []string{"event: message_stop", "event: message_delta", "event: content_block_stop"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			before, _, _ := strings.Cut(whole, end)
			io.WriteString(w, before)
		}))
		calls, err := startLive(New("test-key", "claude-test", "low", option.WithBaseURL(server.URL)), func(string, string) {}).Next(t.Context(), composer.Reply{})
		server.Close()
		if err == nil {
			t.Errorf("without %q: Next() = %v, want an error", end, calls)
		}
	}
}

func TestStreamsOnlyWhenAsked(t *testing.T) {
	for _, stream := range []bool{false, true} {
		llm, requests := fakeClaude(t, answer("tool_use", toolUse))
		pieces := 0
		job := task()
		job.Stream, job.Writing = stream, func(string, string) { pieces++ }
		if _, err := llm.Start(job).Next(t.Context(), composer.Reply{}); err != nil {
			t.Fatal(err)
		}
		if got := (*requests)[0].body["stream"] == true; got != stream || (pieces > 0) != stream {
			t.Errorf("Stream %v: asked for a stream = %v, %d pieces", stream, got, pieces)
		}
	}
}
