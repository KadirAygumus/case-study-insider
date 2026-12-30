package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPreviewReadsAnUnfinishedInput(t *testing.T) {
	tests := []struct{ name, input, sms, subject string }{
		{"nothing yet", ``, "", ""},
		{"no text yet", `{"rule":{"conditions":[{"field":"ci`, "", ""},
		{"half a name", `{"sm`, "", ""},
		{"before the text", `{"sms": `, "", ""},
		{"in a text", `{"sms": "Merhaba {{first`, "Merhaba {{first", ""},
		{"space before the colon", `{"sms" : "Mer`, "Mer", ""},
		{"a finished text and an unfinished one", `{"sms":"Bir","email_subject":"İk`, "Bir", "İk"},
		{"after other fields", `{"rule":{"sms":"wrong"},"channels":"both","sms":"Doğru`, "Doğru", ""},
		{"complete", `{"sms":"Bir","email_subject":"İki"}`, "Bir", "İki"},
		{"half an escape", `{"sms":"a\`, "a", ""},
		{"escaped quote", `{"sms":"a\"b`, `a"b`, ""},
		{"escaped backslash", `{"sms":"a\\`, `a\`, ""},
		{"half a code", `{"sms":"a\u01`, "a", ""},
		{"half an emoji", `{"sms":"a\ud83d\ude0`, "a", ""},
		{"emoji", `{"sms":"a\ud83d\ude00`, "a😀", ""},
		{"wrong type", `{"sms":12,"email_subject":"Konu"}`, "", "Konu"},
		{"a list", `["sms","Merhaba"]`, "", ""},
		{"not JSON", `Merhaba`, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Preview(proposeCampaignTool.Name, tt.input)
			if !ok || got.SMS != tt.sms || got.EmailSubject != tt.subject {
				t.Errorf("Preview() = %+v, %v, want %q and %q", got, ok, tt.sms, tt.subject)
			}
		})
	}
}

// Wherever the input is cut, the marketer sees the start of the real text.
func TestPreviewOnlyGrows(t *testing.T) {
	want := Texts{SMS: "Merhaba \"Ayşe\" 😀", EmailSubject: "Konu\\", EmailBody: "Bir\n\nİki"}
	input, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var last Texts
	for end := range len(input) + 1 {
		got, _ := Preview(rewriteMessagesTool.Name, string(input[:end]))
		if !strings.HasPrefix(want.SMS, got.SMS) || !strings.HasPrefix(want.EmailBody, got.EmailBody) || len(got.EmailBody) < len(last.EmailBody) {
			t.Fatalf("after %q: %+v", input[:end], got)
		}
		last = got
	}
	if last != want {
		t.Errorf("at the end: %+v, want %+v", last, want)
	}
}

func TestPreviewIsOnlyForTexts(t *testing.T) {
	for _, tool := range []string{countPeopleTool.Name, askMarketerTool.Name, "unknown"} {
		if got, ok := Preview(tool, `{"sms":"Merhaba"}`); ok {
			t.Errorf("Preview(%s) = %+v, want none", tool, got)
		}
	}
}
