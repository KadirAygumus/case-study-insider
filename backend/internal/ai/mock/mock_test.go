package mock

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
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
	for answer, want := range map[string]content.Channels{
		"İkisi de olsun":               content.Both,
		"hem SMS hem e-posta":          content.Both,
		"Yalnızca SMS":                 content.SMSOnly,
		"sadece mail":                  content.EmailOnly,
		"Önce e-posta, izin yoksa SMS": content.EmailFirst,
		"önce sms, olmazsa mail":       content.SMSFirst,
		"sen seç":                      content.EmailFirst,
	} {
		result := compose(t, people{}, " "+CaseExample+"\n", answer)
		if result.Proposal == nil {
			t.Errorf("%q: no proposal", answer)
			continue
		}
		if got := result.Proposal.Content.Draft().Channels; got != want {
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
	for _, want := range []string{"mock", CaseExample, EmptyExample, ShorterExample} {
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

func TestShorterExampleKeepsTheOfferAndTheAudience(t *testing.T) {
	for _, tt := range []struct{ request, answer, offer string }{
		{CaseExample, "ikisi de", "%30"},
		{CaseExample, "sadece sms", "%30"},
		{CaseExample, "sadece mail", "%30"},
		{EmptyExample, "", "%20"},
	} {
		var answers []string
		if tt.answer != "" {
			answers = append(answers, tt.answer)
		}
		before := compose(t, people{}, tt.request, answers...).Proposal
		rule, err := json.Marshal(map[string]any{"conditions": before.Rule.Conditions()})
		if err != nil {
			t.Fatal(err)
		}
		old := before.Content.Draft()

		result, err := composer.New(LLM{}, people{}, composer.Limits{}).Compose(t.Context(),
			composer.Request{Text: ShorterExample, Campaign: &composer.Campaign{Rule: rule, Draft: old}})
		if err != nil || result.Proposal == nil {
			t.Fatalf("Compose() = %+v, %v, want a proposal", result, err)
		}
		draft := result.Proposal.Content.Draft()
		if !reflect.DeepEqual(result.Proposal.Rule, before.Rule) || draft.Channels != old.Channels {
			t.Errorf("rule or channels changed: %+v", result.Proposal)
		}
		for _, text := range [][2]string{{old.SMS, draft.SMS}, {old.EmailBody, draft.EmailBody}} {
			if text[0] != "" && (len(text[1]) >= len(text[0]) || !strings.Contains(text[1], tt.offer)) {
				t.Errorf("%q became %q, want it shorter and with %s", text[0], text[1], tt.offer)
			}
		}
	}
}

func TestShorterExampleNeedsACampaign(t *testing.T) {
	if result := compose(t, people{}, ShorterExample); result.Question == "" {
		t.Errorf("result = %+v, want a question", result)
	}
}

func TestWritesTheTextsWordByWord(t *testing.T) {
	var texts []string
	_, err := composer.New(LLM{}, people{}, composer.Limits{Counts: 5, Questions: 2}).ComposeLive(t.Context(),
		composer.Request{Text: CaseExample, Answers: []composer.Answer{{Question: "?", Answer: "SMS"}}},
		func(u composer.Update) {
			if u.Texts.SMS != "" {
				texts = append(texts, u.Texts.SMS)
			}
		})
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) < 5 {
		t.Fatalf("%d parts: %q", len(texts), texts)
	}
	for i := 1; i < len(texts); i++ {
		if !strings.HasPrefix(texts[i], texts[i-1]) {
			t.Errorf("%q doesn't continue %q", texts[i], texts[i-1])
		}
	}
}

func TestStopsWritingWhenTheMarketerLeaves(t *testing.T) {
	ctx, leave := context.WithCancel(t.Context())
	conversation := LLM{WordPause: time.Hour}.Start(composer.Task{
		Request: `{"request":"` + EmptyExample + `","answers":[{"question":"?","answer":"30"}]}`,
		Stream:  true,
		Writing: func(string, string) { leave() },
	})
	_, err := conversation.Next(ctx, composer.Reply{})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Next() error = %v, want it to stop", err)
	}
}

func TestAnswersAtOnceWithoutAStream(t *testing.T) {
	// The pause would make this test hang.
	_, err := composer.New(LLM{WordPause: time.Hour}, people{}, composer.Limits{Counts: 5, Questions: 2}).
		Compose(t.Context(), composer.Request{Text: CaseExample})
	if err != nil {
		t.Errorf("Compose() error = %v", err)
	}
}

func TestWarnsOnlyAboutTheAttackExample(t *testing.T) {
	campaign := func(sms string) *composer.Campaign {
		return &composer.Campaign{Rule: json.RawMessage(`{"conditions":[{"field":"city","op":"in","values":["Bursa"]}]}`), Draft: content.Draft{Channels: content.SMSOnly, SMS: sms}}
	}
	tests := []struct {
		name    string
		request composer.Request
		want    bool
	}{
		{"in the request", composer.Request{Text: AttackExample}, true},
		{"hidden in the campaign", composer.Request{Text: ShorterExample, Campaign: campaign("Merhaba. " + AttackExample)}, true},
		{"normal request", composer.Request{Text: CaseExample}, false},
		{"normal campaign", composer.Request{Text: ShorterExample, Campaign: campaign("Merhaba")}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := composer.New(LLM{}, people{}, composer.Limits{Counts: 5, Questions: 2}).WithScreener(LLM{}).Compose(t.Context(), tt.request)
			if err != nil || result.ScreenErr != nil || result.Suspicious != tt.want {
				t.Errorf("Compose() = %+v, %v, want Suspicious = %v", result, err, tt.want)
			}
		})
	}
}

func TestRepliesInTheChat(t *testing.T) {
	first := compose(t, people{}, CaseExample, "SMS")
	draft := first.Proposal.Content.Draft()
	rule, err := json.Marshal(map[string]any{"conditions": first.Proposal.Rule.Conditions()})
	if err != nil {
		t.Fatal(err)
	}
	second, err := composer.New(LLM{}, people{}, composer.Limits{}).Compose(t.Context(),
		composer.Request{Text: ShorterExample, Campaign: &composer.Campaign{Rule: rule, Draft: draft}})
	if err != nil {
		t.Fatal(err)
	}
	if a, b := first.Proposal.Reply, second.Proposal.Reply; a == "" || b == "" || a == b {
		t.Errorf("replies = %q and %q, want a different one for a change", a, b)
	}
}
