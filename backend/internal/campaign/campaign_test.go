package campaign

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
)

const bursa = `{"conditions":[{"field":"city","op":"in","values":["Bursa"]}]}`

func TestCheckKeepsAValidCampaign(t *testing.T) {
	draft := content.Draft{Channels: content.SMSOnly, SMS: "Merhaba {{first_name}}"}
	got, err := Check(json.RawMessage(bursa), draft)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	conditions := got.Rule.Conditions()
	if len(conditions) != 1 || conditions[0].Values[0] != "Bursa" || got.Content.Draft() != draft {
		t.Errorf("Check() = %+v and %+v", conditions, got.Content.Draft())
	}
}

func TestCheckFindsEveryProblem(t *testing.T) {
	long := content.Draft{Channels: content.SMSOnly, SMS: strings.Repeat("a", 161)}
	valid := content.Draft{Channels: content.SMSOnly, SMS: "Merhaba"}
	tests := []struct {
		name  string
		rule  string
		draft content.Draft
		want  []string
	}{
		{"text too long", bursa, long, []string{"sms has 161 characters"}},
		{"unknown city", strings.Replace(bursa, "Bursa", "Atlantis", 1), valid, []string{"unknown city"}},
		{"both", `{"conditions":[]}`, long, []string{"rule has no conditions", "sms has 161 characters"}},
		{"no rule", "", valid, []string{"rule is missing"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Check(json.RawMessage(tt.rule), tt.draft)
			if err == nil {
				t.Fatalf("Check() = %+v, want an error", got)
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to mention %q", err, want)
				}
			}
		})
	}
}
