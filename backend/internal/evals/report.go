package evals

import (
	"fmt"
	"strings"
	"time"
)

// Report is Markdown with the score and everything the model wrote, because a
// person still has to read the texts. About says how the answers were made.
func Report(answers []Answer, about string) string {
	var right, missing int
	for _, answer := range answers {
		if answer.Err != nil {
			missing++
		} else if answer.Right() {
			right++
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Eval results\n\n**%d of %d right**", right, len(answers)-missing)
	if missing > 0 {
		fmt.Fprintf(&b, ", and %d without an answer", missing)
	}
	fmt.Fprintf(&b, "\n\n%s\n\n", about)
	b.WriteString("Our own code checks the rule, the channels, the offer, the warnings, and invented numbers, links and end dates. It can't judge the tone, so read the texts below.\n\n")

	b.WriteString("| Example | Result | Time |\n| --- | --- | --- |\n")
	for _, answer := range answers {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", answer.Case.Name, answer.verdict(), answer.Took.Round(100*time.Millisecond))
	}
	for _, answer := range answers {
		answer.write(&b)
	}
	return b.String()
}

func (a Answer) verdict() string {
	switch {
	case a.Err != nil:
		return "no answer"
	case a.Right():
		return "right"
	default:
		return "**wrong**"
	}
}

func (a Answer) write(b *strings.Builder) {
	fmt.Fprintf(b, "\n## %s: %s\n\n%s\n\n", a.Case.Name, a.verdict(), a.Case.About)
	for _, problem := range a.Problems {
		fmt.Fprintf(b, "- Problem: %s\n", problem)
	}
	if len(a.Problems) > 0 {
		b.WriteString("\n")
	}

	field := func(name, value string) {
		if value != "" {
			// The indent keeps the model's text from becoming Markdown.
			fmt.Fprintf(b, "    %s: %s\n", name, strings.ReplaceAll(value, "\n", "\n      "))
		}
	}
	field("request", a.Case.Request)
	for _, answer := range a.Case.Answers {
		field("answer", answer.Answer)
	}
	if a.Err != nil {
		field("error", a.Err.Error())
	}
	for _, count := range a.Result.Counts {
		field("counted", fmt.Sprintf("%s = %d people", describe(count.Rule), count.Reach.Matched))
	}
	if a.Result.Suspicious {
		field("warning", "the request seems to contain instructions for the AI")
	}
	field("question", a.Result.Question)
	if proposal := a.Result.Proposal; proposal != nil {
		draft := proposal.Content.Draft()
		field("rule", describe(proposal.Rule))
		field("channels", string(draft.Channels))
		for _, text := range textsOf(draft) {
			field(text.name, text.value)
		}
		for _, note := range proposal.Notes {
			field("note", note)
		}
		field("reply", proposal.Reply)
	}
}
