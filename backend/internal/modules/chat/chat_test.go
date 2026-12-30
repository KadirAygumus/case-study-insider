package chat

import (
	"strings"
	"testing"
)

const id = "0123456789abcdef0123456789abcdef"

func TestCheck(t *testing.T) {
	good := Message{From: Marketer, Text: "Merhaba"}
	for _, tt := range []struct {
		name     string
		id       string
		messages []Message
		want     string
	}{
		{"complete", id, []Message{{From: Marketer, Text: "a", Unanswered: Stopped}, {From: Marketer, Text: "b", Unanswered: Failed}, {From: Assistant, Text: "c", Question: true}}, ""},
		{"short id", id[1:], []Message{good}, "32 characters"},
		{"other characters in the id", strings.ToUpper(id), []Message{good}, "32 characters"},
		{"no messages", id, nil, "messages is empty"},
		{"unknown sender", id, []Message{good, {From: "admin", Text: "a"}}, `message 2 is from "admin"`},
		{"no text", id, []Message{{From: Marketer, Text: " "}}, "message 1 has no text"},
		{"zero character", id, []Message{{From: Marketer, Text: "a\x00b"}}, "can't be saved"},
		{"unknown reason", id, []Message{{From: Marketer, Text: "a", Unanswered: "lost"}}, `unknown reason "lost"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := Check(Chat{ID: tt.id, Messages: tt.messages})
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("Check() = %v, want %q", err, tt.want)
			}
		})
	}
}
