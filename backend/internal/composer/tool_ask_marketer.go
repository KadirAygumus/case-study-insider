package composer

import (
	"encoding/json"
	"errors"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/message"
)

var askMarketerTool = Tool{
	Name:        "ask_marketer",
	Description: "Asks the marketer one question and ends your turn. You get the answer with the next request.",
	Schema: object(map[string]any{
		"question": text("The question, in the marketer's language. At most 500 characters."),
	}),
}

func (w *work) ask(input json.RawMessage) error {
	var question struct {
		Question string `json:"question"`
	}
	if err := decode(input, &question); err != nil {
		return mistake{err}
	}
	if w.answers >= w.limits.Questions {
		return mistake{errors.New("no questions left, so propose a campaign and explain your assumptions in the notes")}
	}
	if err := message.CheckNote(question.Question); err != nil {
		return mistake{err}
	}
	w.result.Question = question.Question
	return nil
}
