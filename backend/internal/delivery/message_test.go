package delivery

import (
	"slices"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
)

func TestPrepareFollowsConsentAndChannels(t *testing.T) {
	tests := []struct {
		channels content.Channels
		both     string // what someone who agreed to both channels gets
		sms      string // what someone who only agreed to SMS gets
		email    string // what someone who only agreed to email gets
	}{
		{content.Both, "sms email", "sms", "email"},
		{content.SMSOnly, "sms", "sms", ""},
		{content.EmailOnly, "email", "", "email"},
		{content.SMSFirst, "sms", "sms", "email"},
		{content.EmailFirst, "email", "sms", "email"},
	}
	for _, tt := range tests {
		t.Run(string(tt.channels), func(t *testing.T) {
			draft := content.Draft{Channels: tt.channels}
			if tt.channels != content.EmailOnly {
				draft.SMS = "Merhaba"
			}
			if tt.channels != content.SMSOnly {
				draft.EmailSubject, draft.EmailBody = "Konu", "Merhaba"
			}
			m := check(t, draft)

			people := []struct {
				name       string
				sms, email bool
				want       string
			}{
				{"both", true, true, tt.both},
				{"only SMS", true, false, tt.sms},
				{"only email", false, true, tt.email},
				{"neither", false, false, ""},
			}
			for _, p := range people {
				var got []string
				for _, prepared := range Prepare(m, Person{ID: 7, FirstName: "Ayşe", SMSOptIn: p.sms, EmailOptIn: p.email}) {
					got = append(got, string(prepared.Channel))
				}
				if strings.Join(got, " ") != p.want {
					t.Errorf("agreed to %s: got %q, want %q", p.name, got, p.want)
				}
			}
		})
	}
}

func TestPrepareWritesTheName(t *testing.T) {
	m := check(t, content.Draft{
		Channels:     content.Both,
		SMS:          "{{first_name}}, sepetin bekliyor. Görüşürüz {{first_name}}!",
		EmailSubject: "Merhaba {{first_name}}",
		EmailBody:    "Selam {{first_name}},\n\nSepetin bekliyor.",
	})

	got := Prepare(m, Person{ID: 7, FirstName: "Ayşe", SMSOptIn: true, EmailOptIn: true})

	want := []NewMessage{
		{UserID: 7, Channel: SMS, Body: "Ayşe, sepetin bekliyor. Görüşürüz Ayşe!"},
		{UserID: 7, Channel: Email, Subject: "Merhaba Ayşe", Body: "Selam Ayşe,\n\nSepetin bekliyor."},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Prepare() = %+v, want %+v", got, want)
	}
}

// A name can break a rule that the text itself followed.
func TestPrepareSkipsATextThatTheNameBreaks(t *testing.T) {
	// 160 characters with the variable in it.
	sms := content.FirstNameVariable + strings.Repeat("ş", 146)
	// 80 characters with the variable in it.
	subject := content.FirstNameVariable + strings.Repeat("ş", 66)

	tests := []struct {
		name      string
		firstName string
		sms       string // part of the reason, or empty if it can be sent
		email     string
	}{
		{"14 letters fit", strings.Repeat("a", 14), "", ""},
		{"15 letters don't", strings.Repeat("a", 15), "161 characters", "81 characters"},
		// It could add another header to the email.
		{"line break", "Ayşe\nBcc: x", "", "one line"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := check(t, content.Draft{Channels: content.Both, SMS: sms, EmailSubject: subject, EmailBody: "Merhaba"})
			got := Prepare(m, Person{ID: 7, FirstName: tt.firstName, SMSOptIn: true, EmailOptIn: true})
			if len(got) != 2 {
				t.Fatalf("Prepare() = %+v, want an SMS and an email", got)
			}
			for i, want := range []string{tt.sms, tt.email} {
				reason := got[i].SkipReason
				if (want == "") != (reason == "") || !strings.Contains(reason, want) {
					t.Errorf("%s: SkipReason = %q, want %q", got[i].Channel, reason, want)
				}
			}
		})
	}
}

func check(t *testing.T, d content.Draft) content.Content {
	t.Helper()
	m, err := content.New(d)
	if err != nil {
		t.Fatalf("content.New() error = %v", err)
	}
	return m
}
