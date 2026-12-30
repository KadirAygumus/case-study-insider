package tools

import (
	"encoding/json"
	"slices"
	"strings"
)

// Texts are the messages as far as the model has written them. Nothing has checked
// them, so they are only for watching.
type Texts struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

// Preview reads the texts from an input that isn't finished yet. It returns false
// for a tool that writes no texts.
func Preview(tool, input string) (Texts, bool) {
	if !slices.ContainsFunc(All, func(t Tool) bool { return t.Name == tool && t.WritesTexts }) {
		return Texts{}, false
	}
	var texts Texts
	dec := json.NewDecoder(strings.NewReader(input))
	if start, err := dec.Token(); err != nil || start != json.Delim('{') {
		return texts, true
	}
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			break
		}
		rest := input[dec.InputOffset():]
		var value json.RawMessage
		unfinished := dec.Decode(&value) != nil
		if unfinished {
			value = json.RawMessage(strings.TrimLeft(rest, " \t\r\n:"))
		}
		switch name {
		case "sms":
			texts.SMS = readString(string(value), unfinished)
		case "email_subject":
			texts.EmailSubject = readString(string(value), unfinished)
		case "email_body":
			texts.EmailBody = readString(string(value), unfinished)
		}
		if unfinished {
			break
		}
	}
	return texts, true
}

// longestEscape is an emoji as two codes, such as \ud83d\ude00.
const longestEscape = 12

// readString also reads a string whose end is missing. It leaves out a character of
// which only a part has arrived.
func readString(value string, unfinished bool) (text string) {
	if !unfinished {
		// Another type stays empty. The real check reports it later.
		_ = json.Unmarshal([]byte(value), &text)
		return text
	}
	for end := len(value); end > 0 && end > len(value)-longestEscape; end-- {
		err := json.Unmarshal([]byte(value[:end]+`"`), &text)
		if err == nil && !strings.HasSuffix(text, "\uFFFD") {
			return text
		}
	}
	return ""
}
