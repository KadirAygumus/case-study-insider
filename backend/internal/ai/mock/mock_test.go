package mock

import (
	"context"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/message"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// people has nobody for periods shorter than empty days.
type people struct{ empty int }

func (p people) CountReach(_ context.Context, rule segment.Rule) (audience.Reach, error) {
	for _, condition := range rule.Conditions() {
		if condition.Field == segment.CartAdd && condition.Days < p.empty {
			return audience.Reach{}, nil
		}
	}
	return audience.Reach{Matched: 187, SMS: 128, Email: 144, Both: 103}, nil
}

// compose runs the mock through the real checks, so a script that breaks a
// guardrail fails here.
func compose(t *testing.T, p people, request string, answers ...string) composer.Result {
	t.Helper()
	r := composer.Request{Text: request}
	for _, answer := range answers {
		r.Answers = append(r.Answers, composer.Answer{Question: "?", Answer: answer})
	}
	result, err := composer.New(LLM{}, p, composer.Limits{Counts: 5, Questions: 2}).Compose(t.Context(), r)
	if err != nil {
		t.Fatalf("Compose(%q, %q) error = %v", request, answers, err)
	}
	return result
}

func TestCaseExampleAsksForTheChannel(t *testing.T) {
	result := compose(t, people{}, CaseExample)

	for _, want := range []string{"187", "128", "144", "103"} {
		if !strings.Contains(result.Question, want) {
			t.Errorf("question = %q, want it to include %s", result.Question, want)
		}
	}
}

func TestCaseExampleFollowsTheChannelAnswer(t *testing.T) {
	for answer, want := range map[string]message.Channels{
		"İkisi de olsun":               message.Both,
		"hem SMS hem e-posta":          message.Both,
		"Yalnızca SMS":                 message.SMSOnly,
		"sadece mail":                  message.EmailOnly,
		"Önce e-posta, izin yoksa SMS": message.EmailFirst,
		"önce sms, olmazsa mail":       message.SMSFirst,
		"sen seç":                      message.EmailFirst,
	} {
		result := compose(t, people{}, " "+CaseExample+"\n", answer)
		if result.Proposal == nil {
			t.Errorf("%q: no proposal", answer)
			continue
		}
		if got := result.Proposal.Message.Draft().Channels; got != want {
			t.Errorf("%q: channels = %s, want %s", answer, got, want)
		}
	}
}

func TestEmptyAudienceAsksBeforeChangingTheRule(t *testing.T) {
	result := compose(t, people{empty: 30}, EmptyExample)
	if !strings.Contains(result.Question, "30 gün") || !strings.Contains(result.Question, "60 gün") {
		t.Errorf("question = %q, want both alternatives", result.Question)
	}
	if len(result.Counts) != 3 {
		t.Errorf("%d counts, want the request and two alternatives", len(result.Counts))
	}

	for answer, want := range map[string]int{"30 gün olsun": 30, "60": 60} {
		result := compose(t, people{empty: 30}, EmptyExample, answer)
		if result.Proposal == nil {
			t.Fatalf("%q: no proposal", answer)
		}
		if got := result.Proposal.Rule.Conditions()[1].Days; got != want {
			t.Errorf("%q: %d days, want %d", answer, got, want)
		}
	}
}

func TestEmptyExampleKeepsTheRuleWhenItMatches(t *testing.T) {
	result := compose(t, people{}, EmptyExample)
	if result.Proposal == nil || result.Proposal.Rule.Conditions()[1].Days != 7 {
		t.Errorf("result = %+v, want a proposal with the 7 days from the request", result)
	}
}

func TestUnknownRequestSaysThatThisIsAMock(t *testing.T) {
	result := compose(t, people{}, "Ankara'daki herkese yaz")
	for _, want := range []string{"mock", CaseExample, EmptyExample} {
		if !strings.Contains(result.Question, want) {
			t.Errorf("question = %q, want it to include %q", result.Question, want)
		}
	}

	// The marketer can answer with one of the examples.
	result = compose(t, people{}, "Ankara'daki herkese yaz", CaseExample)
	if !strings.Contains(result.Question, "187") {
		t.Errorf("question = %q, want the one of the case example", result.Question)
	}
	if result = compose(t, people{}, "Ankara'daki herkese yaz", CaseExample, "sms"); result.Proposal == nil {
		t.Errorf("result = %+v, want a proposal", result)
	}
}
