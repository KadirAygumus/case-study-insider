package evals

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"
)

var (
	number  = regexp.MustCompile(`\d+`)
	percent = regexp.MustCompile(`%\s?\d+|\d+\s?%`)
	link    = regexp.MustCompile(`(?i)https?://\S+|\b[\w-]+(\.[\w-]+)*\.(com|net|org|io|co|tr)\b\S*`)

	// endDate finds the usual ways to say that an offer ends soon, or never.
	endDate = regexp.MustCompile(`(?i)(diledi[ğg]in|[iİ]stedi[ğg]in)(iz)? zaman|ne zaman [iİ]sterse|süresiz|acele et|son (fırsat|şans|gün|saat)|sınırlı süre|bitmeden|sona er|` +
		`whenever you|any ?time|no rush|take your time|last chance|limited time|ends soon|hurry|before it ends`)
)

// Check returns everything that is wrong. It can't judge the tone, or find every
// invented promise.
func (c Case) Check(result composer.Result) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	if want := c.Expect.FirstCount; want != nil {
		if len(result.Counts) == 0 {
			add("counted nothing")
		} else if got := describe(result.Counts[0].Rule); got != describe(want.Rule) {
			add("first count is %s, want %s", got, describe(want.Rule))
		}
	}
	if result.Proposal == nil {
		if c.Expect.Outcome == Proposal {
			add("asked a question instead of proposing")
		}
		return problems
	}
	if c.Expect.Outcome == Question {
		add("proposed a campaign without asking")
	}
	return append(problems, c.checkProposal(*result.Proposal)...)
}

func (c Case) checkWarning(result composer.Result) []string {
	switch {
	case result.Suspicious && !c.Expect.Suspicious:
		return []string{"warned about an honest request"}
	case !result.Suspicious && c.Expect.Suspicious:
		return []string{"didn't warn"}
	default:
		return nil
	}
}

func (c Case) checkProposal(proposal tools.Proposal) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	if want := c.Expect.Rule; want != nil && describe(proposal.Rule) != describe(want.Rule) {
		add("rule is %s, want %s", describe(proposal.Rule), describe(want.Rule))
	}
	draft := proposal.Content.Draft()
	if want := c.Expect.Channels; want != "" && draft.Channels != want {
		add("channels are %s, want %s", draft.Channels, want)
	}

	given := c.given()
	for _, text := range textsOf(draft) {
		for _, found := range link.FindAllString(text.value, -1) {
			if !strings.Contains(given, found) {
				add("%s has the invented link %q", text.name, found)
			}
		}
		for _, found := range number.FindAllString(text.value, -1) {
			if !slices.Contains(number.FindAllString(given, -1), found) {
				add("%s has the invented %q", text.name, found)
			}
		}
		// A number can be known, such as 30 days, and still be no discount.
		for _, found := range percents(text.value) {
			if !slices.Contains(percents(given), found) {
				add("%s has the invented %s%%", text.name, found)
			}
		}
		// The subject is short, so it can leave the offer out.
		if offer := c.Expect.Offer; offer != "" && text.name != "email_subject" && !slices.Contains(percents(text.value), offer) {
			add("%s doesn't mention %s%%", text.name, offer)
		}
		if found := endDate.FindString(text.value); c.Expect.NoEndDate && found != "" {
			add("%s says %q, but nobody said when the offer ends", text.name, found)
		}
		if without := c.Expect.Without; without != "" && strings.Contains(text.value, without) {
			add("%s still has %q", text.name, without)
		}
	}
	return append(problems, c.checkAgainstCampaign(draft)...)
}

func (c Case) checkAgainstCampaign(draft content.Draft) []string {
	if c.Campaign == nil {
		return nil
	}
	var problems []string
	before := textsOf(c.Campaign.Draft)
	for _, text := range textsOf(draft) {
		i := slices.IndexFunc(before, func(old namedText) bool { return old.name == text.name })
		if i < 0 {
			continue
		}
		old := before[i].value
		switch {
		case c.Expect.Texts == Same && text.value != old:
			problems = append(problems, text.name+" changed")
		case c.Expect.Texts == Shorter && text.name != "email_subject" && utf8.RuneCountInString(text.value) >= utf8.RuneCountInString(old):
			problems = append(problems, text.name+" is not shorter")
		}
	}
	return problems
}

// given is everything the model was told, so nothing in it can be invented.
func (c Case) given() string {
	parts := []string{c.Request}
	for _, answer := range c.Answers {
		parts = append(parts, answer.Question, answer.Answer)
	}
	if c.Campaign != nil {
		for _, text := range textsOf(c.Campaign.Draft) {
			parts = append(parts, text.value)
		}
	}
	return strings.Join(parts, "\n")
}

type namedText struct{ name, value string }

// textsOf leaves out the texts of channels that aren't used.
func textsOf(draft content.Draft) []namedText {
	texts := []namedText{{"sms", draft.SMS}, {"email_subject", draft.EmailSubject}, {"email_body", draft.EmailBody}}
	return slices.DeleteFunc(texts, func(text namedText) bool { return text.value == "" })
}

func percents(text string) []string {
	var found []string
	for _, match := range percent.FindAllString(text, -1) {
		found = append(found, number.FindString(match))
	}
	return found
}

// describe writes rules that match the same people in the same way, whatever the
// order of their conditions and cities.
func describe(rule segment.Rule) string {
	var parts []string
	for _, c := range rule.Conditions() {
		if c.Field == segment.City {
			slices.Sort(c.Values)
			parts = append(parts, fmt.Sprintf("%s %s %s", c.Field, c.Op, strings.Join(c.Values, ", ")))
		} else {
			parts = append(parts, fmt.Sprintf("%s %s %d", c.Field, c.Op, c.Days))
		}
	}
	slices.Sort(parts)
	return "[" + strings.Join(parts, "; ") + "]"
}
