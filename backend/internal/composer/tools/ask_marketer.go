package tools

import (
	"encoding/json"
	"errors"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
)

var askMarketerTool = Tool{
	Name:        "ask_marketer",
	Description: "Asks the marketer one question and ends your turn. You get the answer with the next request.",
	Schema: object(map[string]any{
		"question": text("The question, in the marketer's language. At most 500 characters."),
	}),
}

func (s *Session) askMarketer(input json.RawMessage) error {
	var question struct {
		Question string `json:"question"`
	}
	if err := decode(input, &question); err != nil {
		return Mistake{err}
	}
	if s.answers >= s.limits.Questions {
		return Mistake{errors.New("no questions left, so propose a campaign and explain your assumptions in the notes")}
	}
	if err := content.CheckNote(question.Question); err != nil {
		return Mistake{err}
	}
	s.Result.Question = question.Question
	return nil
}
