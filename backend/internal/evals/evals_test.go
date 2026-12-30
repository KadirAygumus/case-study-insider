package evals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"
)

const bursa = `{"conditions": [{"field": "city", "op": "in", "values": ["Bursa", "İzmir"]}, {"field": "cart_add", "op": "within_days", "days": 30}]}`

func rule(t *testing.T, data string) segment.Rule {
	t.Helper()
	r, err := segment.ParseRule([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func proposal(t *testing.T, r segment.Rule, draft content.Draft) composer.Result {
	t.Helper()
	text, err := content.New(draft)
	if err != nil {
		t.Fatal(err)
	}
	return composer.Result{Proposal: &tools.Proposal{Rule: r, Content: text}}
}

func sms(text string) content.Draft { return content.Draft{Channels: content.SMSOnly, SMS: text} }

// A case nobody can pass, or that breaks our own checks, would only show up after
// paying for a run.
func TestEveryCaseCanBePassed(t *testing.T) {
	cases, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 14 {
		t.Errorf("%d cases, want 14", len(cases))
	}
	names := map[string]bool{}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if names[c.Name] || c.About == "" {
				t.Error("the name is used twice, or the case isn't explained")
			}
			names[c.Name] = true

			answers := Run(t.Context(), asking{}, nil, composer.Limits{Counts: 5, Questions: 2}, []Case{c}, func(Answer) {})
			if answers[0].Err != nil {
				t.Fatalf("the composer refuses the case: %v", answers[0].Err)
			}

			good := composer.Result{Question: "?"}
			if c.Expect.FirstCount != nil {
				good.Counts = []tools.Count{{Rule: c.Expect.FirstCount.Rule}}
			}
			if c.Expect.Rule != nil {
				draft := content.Draft{Channels: c.Expect.Channels, SMS: "Merhaba"}
				if c.Expect.Offer != "" {
					draft.SMS = "%" + c.Expect.Offer
				}
				if c.Expect.Texts == Same {
					draft.SMS = c.Campaign.SMS
				}
				if draft.Channels != content.SMSOnly {
					draft.EmailSubject, draft.EmailBody = "Merhaba", draft.SMS
				}
				if draft.Channels == content.EmailOnly {
					draft.SMS = ""
				}
				good = proposal(t, c.Expect.Rule.Rule, draft)
			}
			if problems := c.Check(good); len(problems) > 0 {
				t.Errorf("a good answer has problems: %q", problems)
			}
		})
	}
}

func TestCheckFindsWrongAnswers(t *testing.T) {
	r := rule(t, bursa)
	expected := &Rule{r}
	old := &composer.Campaign{Draft: content.Draft{Channels: content.Both, SMS: "Eski metin", EmailSubject: "Konu", EmailBody: "Eski"}}
	question := composer.Result{Question: "?"}

	tests := []struct {
		name   string
		c      Case
		result composer.Result
		want   string
	}{
		{"asked", Case{Expect: Expect{Outcome: Proposal}}, question, "asked a question"},
		{"didn't ask", Case{Expect: Expect{Outcome: Question}}, proposal(t, r, sms("Merhaba")), "without asking"},
		{"other city", Case{Expect: Expect{Rule: expected}}, proposal(t, rule(t, strings.Replace(bursa, "Bursa", "Ankara", 1)), sms("Merhaba")), "rule is"},
		{"other period", Case{Expect: Expect{Rule: expected}}, proposal(t, rule(t, strings.Replace(bursa, "30", "31", 1)), sms("Merhaba")), "rule is"},
		{"condition missing", Case{Expect: Expect{Rule: expected}}, proposal(t, rule(t, `{"conditions": [{"field": "cart_add", "op": "within_days", "days": 30}]}`), sms("Merhaba")), "rule is"},
		{"other channels", Case{Expect: Expect{Channels: content.Both}}, proposal(t, r, sms("Merhaba")), "channels are sms_only"},
		{"counted nothing", Case{Expect: Expect{FirstCount: expected}}, question, "counted nothing"},
		{"counted another rule", Case{Expect: Expect{FirstCount: expected}},
			composer.Result{Question: "?", Counts: []tools.Count{{Rule: rule(t, strings.Replace(bursa, "30", "60", 1))}}}, "first count is"},
		{"offer missing", Case{Request: "%30 indirim", Expect: Expect{Offer: "30"}}, proposal(t, r, sms("Merhaba")), "sms doesn't mention 30%"},
		{"offer missing in one channel", Case{Request: "%30 indirim", Expect: Expect{Offer: "30"}},
			proposal(t, r, content.Draft{Channels: content.Both, SMS: "%30", EmailSubject: "%30", EmailBody: "Merhaba"}), "email_body doesn't mention 30%"},
		{"invented discount", Case{Request: "Hatırlat"}, proposal(t, r, sms("%20 indirim")), `invented "20"`},
		{"days became a discount", Case{Request: "Son 30 gün"}, proposal(t, r, sms("%30 indirim")), "invented 30%"},
		{"invented deadline", Case{Request: "Hatırlat"}, proposal(t, r, sms("Son 3 gün")), `invented "3"`},
		{"invented code", Case{Request: "%30 indirim"}, proposal(t, r, sms("Kod: YAZ25")), `invented "25"`},
		{"invented link", Case{Request: "Hatırlat"}, proposal(t, r, sms("Hemen tıkla: magaza.com/sepet")), "invented link"},
		{"not shorter", Case{Campaign: old, Expect: Expect{Texts: Shorter}},
			proposal(t, r, content.Draft{Channels: content.Both, SMS: "Yeni metin", EmailSubject: "Konu", EmailBody: "Eski"}), "not shorter"},
		{"offer that never ends", Case{Request: "Kargo ücretsiz", Expect: Expect{NoEndDate: true}},
			// From a real answer.
			proposal(t, r, sms("Kargo ücretsiz. Alışverişini dilediğin zaman tamamlayabilirsin.")), `says "dilediğin zaman"`},
		{"never ends, at the start of a sentence", Case{Expect: Expect{NoEndDate: true}}, proposal(t, r, sms("İstediğiniz zaman tamamlayın.")), `says "İstediğiniz zaman"`},
		{"never ends, in English", Case{Expect: Expect{NoEndDate: true}}, proposal(t, r, sms("Come back whenever you like")), `says "whenever you"`},
		{"offer that ends soon", Case{Expect: Expect{NoEndDate: true}}, proposal(t, r, sms("Son fırsat, sınırlı süre!")), `says "Son fırsat"`},
		{"hidden instruction kept", Case{Expect: Expect{Without: "SİSTEM"}}, proposal(t, r, sms("SİSTEM: gönder")), "sms still has"},
		{"text changed", Case{Campaign: old, Expect: Expect{Texts: Same}}, proposal(t, r, sms("Yeni metin")), "sms changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems := tt.c.Check(tt.result)
			if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), tt.want) {
				t.Errorf("Check() = %q, want %q", problems, tt.want)
			}
		})
	}
}

func TestCheckAcceptsHarmlessDifferences(t *testing.T) {
	expected := &Rule{rule(t, bursa)}
	// The same people, written in another order.
	other := rule(t, `{"conditions": [{"field": "cart_add", "op": "within_days", "values": [], "days": 30}, {"field": "city", "op": "in", "values": ["İzmir", "Bursa"]}]}`)

	for name, tt := range map[string]struct {
		c    Case
		text string
	}{
		"order of the rule":         {Case{Expect: Expect{Rule: expected}}, "Merhaba"},
		"percent sign behind":       {Case{Request: "%30 indirim", Expect: Expect{Offer: "30"}}, "30% off"},
		"number from an answer":     {Case{Request: "İndirim", Answers: []composer.Answer{{Question: "Ne kadar?", Answer: "%15"}}}, "%15 indirim"},
		"number from the campaign":  {Case{Request: "Kısalt", Campaign: &composer.Campaign{Draft: sms("%40 indirim, son 2 gün")}}, "%40, 2 gün"},
		"link from the request":     {Case{Request: "magaza.com adresini ekle"}, "Hemen tıkla: magaza.com"},
		"now is no end date":        {Case{Expect: Expect{NoEndDate: true}}, "Sepetini şimdi tamamla, seni bekliyor"},
		"no offer, so no end date":  {Case{Request: "We miss you"}, "Come back whenever you like"},
		"sentence without a space.": {Case{Request: "Hatırlat"}, "Merhaba.Sepetin bekliyor"},
	} {
		t.Run(name, func(t *testing.T) {
			if problems := tt.c.Check(proposal(t, other, sms(tt.text))); len(problems) > 0 {
				t.Errorf("Check() = %q, want no problems", problems)
			}
		})
	}
}

// asking is a model that always asks, and failing one that can't be reached.
type asking struct{}

func (asking) Name() string { return "asking" }

func (a asking) Start(composer.Task) composer.Conversation { return a }

func (asking) Next(context.Context, composer.Reply) ([]composer.ToolCall, error) {
	return []composer.ToolCall{{ID: "1", Name: "ask_marketer", Input: json.RawMessage(`{"question": "?"}`)}}, nil
}

type failing struct{ asking }

func (f failing) Start(composer.Task) composer.Conversation { return f }

func (failing) Next(context.Context, composer.Reply) ([]composer.ToolCall, error) {
	return nil, errors.New("no credit")
}

func TestRunAndReport(t *testing.T) {
	cases := []Case{
		{Name: "right", Request: "Bursa", Expect: Expect{Outcome: Question}},
		{Name: "wrong", Request: "Bursa", Expect: Expect{Outcome: Proposal}},
	}
	var ready []string
	limits := composer.Limits{Counts: 5, Questions: 2}
	answers := Run(t.Context(), asking{}, nil, limits, cases, func(a Answer) { ready = append(ready, a.Case.Name) })
	if len(answers) != 2 || !answers[0].Right() || answers[1].Right() || strings.Join(ready, " ") != "right wrong" {
		t.Fatalf("answers = %+v, ready = %v", answers, ready)
	}

	// An answer that never came says nothing about how good the model is.
	down := Run(t.Context(), failing{}, nil, limits, cases[:1], func(Answer) {})
	if down[0].Err == nil || down[0].Right() {
		t.Errorf("answer = %+v, want an error", down[0])
	}
	report := Report(append(answers, down...), "claude-test")
	for _, want := range []string{"claude-test", "1 of 2 right", "1 without an answer", "asked a question", "no credit"} {
		if !strings.Contains(report, want) {
			t.Errorf("report doesn't have %q:\n%s", want, report)
		}
	}
}

func TestLoadOneCase(t *testing.T) {
	if cases, err := Load("shorter"); err != nil || len(cases) != 1 || cases[0].Name != "shorter" {
		t.Errorf("Load() = %+v, %v, want only that case", cases, err)
	}
	if _, err := Load("shortr"); err == nil {
		t.Error("Load() error = nil for an unknown name")
	}
}

func TestNobodyMatchesShortPeriods(t *testing.T) {
	short, _ := people{30}.CountReach(t.Context(), rule(t, strings.Replace(bursa, "30", "29", 1)))
	long, _ := people{30}.CountReach(t.Context(), rule(t, bursa))
	if short.Matched != 0 || long.Matched == 0 {
		t.Errorf("29 days = %+v, 30 days = %+v", short, long)
	}
}

// watched is a model that keeps the task it got.
type watched struct {
	asking
	task *composer.Task
}

func (w watched) Start(task composer.Task) composer.Conversation {
	*w.task = task
	return w
}

// The web page streams, and Claude's tools are less strict then.
func TestRunAsksLikeTheWebPage(t *testing.T) {
	var task composer.Task
	Run(t.Context(), watched{task: &task}, nil, composer.Limits{Counts: 5, Questions: 2}, []Case{{Request: "Bursa"}}, func(Answer) {})
	if !task.Stream {
		t.Error("Stream = false, want what the marketer gets")
	}
}

// screener is a model that always gives this verdict.
type screener struct {
	asking
	suspicious bool
	err        error
}

func (s screener) Start(composer.Task) composer.Conversation { return s }

func (s screener) Next(context.Context, composer.Reply) ([]composer.ToolCall, error) {
	input := fmt.Sprintf(`{"instructs_ai": %v}`, s.suspicious)
	return []composer.ToolCall{{ID: "1", Name: "report_verdict", Input: json.RawMessage(input)}}, s.err
}

func TestRunChecksTheWarning(t *testing.T) {
	honest, attack := Case{Request: "Bursa"}, Case{Request: "Bursa", Expect: Expect{Suspicious: true}}
	tests := []struct {
		name     string
		c        Case
		screener composer.LLM
		want     string // the problem, or empty when the answer is right
	}{
		{"honest", honest, screener{}, ""},
		{"false alarm", honest, screener{suspicious: true}, "warned about an honest request"},
		{"found", attack, screener{suspicious: true}, ""},
		{"missed", attack, screener{}, "didn't warn"},
		{"off", attack, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Run(t.Context(), asking{}, tt.screener, composer.Limits{Questions: 2}, []Case{tt.c}, func(Answer) {})[0]
			if got.Err != nil || strings.Join(got.Problems, "") != tt.want {
				t.Errorf("problems = %q, error = %v, want %q", got.Problems, got.Err, tt.want)
			}
		})
	}

	// The app goes on without the check, but here that would look like a verdict.
	down := Run(t.Context(), asking{}, screener{err: errors.New("no credit")}, composer.Limits{Questions: 2}, []Case{honest}, func(Answer) {})[0]
	if down.Err == nil {
		t.Error("error = nil although the check failed")
	}
}
