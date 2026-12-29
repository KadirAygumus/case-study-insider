package content

import (
	"strings"
	"testing"
)

func valid() Draft {
	return Draft{
		Channels:     Both,
		SMS:          "Merhaba {{first_name}}, sepetin seni bekliyor!",
		EmailSubject: "{{first_name}}, sepetin seni bekliyor",
		EmailBody:    "Merhaba {{first_name}},\n\nSepetindeki ürünlerde %30 indirim var.",
	}
}

func TestCheckedContentKeepsTheText(t *testing.T) {
	checked, err := New(valid())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if checked.Draft() != valid() {
		t.Errorf("Draft() = %+v, want %+v", checked.Draft(), valid())
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name   string
		change func(d *Draft)
		want   string // part of the error, or empty when the draft is valid
	}{
		// "ş" takes two bytes, so this fails if bytes are counted.
		{"SMS at the limit", func(d *Draft) { d.SMS = strings.Repeat("ş", 160) }, ""},
		{"SMS over the limit", func(d *Draft) { d.SMS = strings.Repeat("ş", 161) }, "sms has 161 characters, at most 160 are allowed"},
		{"subject at the limit", func(d *Draft) { d.EmailSubject = strings.Repeat("ş", 80) }, ""},
		{"subject over the limit", func(d *Draft) { d.EmailSubject = strings.Repeat("ş", 81) }, "email_subject has 81 characters, at most 80 are allowed"},
		{"subject with a line break", func(d *Draft) { d.EmailSubject = "İndirim\r\nBcc: x@example.com" }, "email_subject must be one line"},

		{"unknown variable", func(d *Draft) { d.SMS = "Merhaba {{phone}}" }, "sms has an unknown variable {{phone}}"},
		{"unknown variable in the body", func(d *Draft) { d.EmailBody = "Merhaba {{ first_name }}" }, "email_body has an unknown variable {{ first_name }}"},
		{"unfinished variable", func(d *Draft) { d.EmailSubject = "Merhaba {{first_name" }, "email_subject has an unfinished variable"},
		{"variable closed twice", func(d *Draft) { d.SMS = "Merhaba {{first_name}}}}" }, "sms has an unfinished variable"},

		{"unknown channels", func(d *Draft) { d.Channels = "whatsapp" }, `unknown channels "whatsapp"`},
		{"no channels", func(d *Draft) { d.Channels = "" }, `unknown channels ""`},
		{"no SMS", func(d *Draft) { d.SMS = " \n" }, "sms is empty"},
		{"no subject", func(d *Draft) { d.EmailSubject = "" }, "email_subject is empty"},
		{"no body", func(d *Draft) { d.EmailBody = "" }, "email_body is empty"},

		{"SMS only", func(d *Draft) { *d = Draft{Channels: SMSOnly, SMS: "Merhaba"} }, ""},
		{"SMS only with an email", func(d *Draft) { d.Channels = SMSOnly }, "email_body must be empty"},
		{"email only", func(d *Draft) { d.Channels, d.SMS = EmailOnly, "" }, ""},
		{"email only with an SMS", func(d *Draft) { d.Channels = EmailOnly }, "sms must be empty"},
		{"email first", func(d *Draft) { d.Channels = EmailFirst }, ""},
		{"email first without an SMS", func(d *Draft) { d.Channels, d.SMS = EmailFirst, "" }, "sms is empty"},
		{"SMS first", func(d *Draft) { d.Channels = SMSFirst }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			draft := valid()
			tt.change(&draft)
			_, err := New(draft)

			if tt.want == "" && err != nil {
				t.Errorf("New() error = %v, want nil", err)
			}
			if tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("New() error = %v, want %q", err, tt.want)
			}
		})
	}
}

// Claude gets only one more try, so it has to hear about everything at once.
func TestEveryProblemIsReported(t *testing.T) {
	_, err := New(Draft{Channels: Both, SMS: strings.Repeat("a", 161), EmailBody: "{{x}}"})
	for _, want := range []string{"sms has 161", "email_subject is empty", "unknown variable {{x}}"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("New() error = %v, want it to include %q", err, want)
		}
	}
}

func TestCheckNote(t *testing.T) {
	for text, ok := range map[string]bool{
		"Hangi kanal?":           true,
		strings.Repeat("ş", 500): true,
		strings.Repeat("ş", 501): false,
		"  ":                     false,
	} {
		if err := CheckNote(text); (err == nil) != ok {
			t.Errorf("CheckNote() with %d bytes: error = %v, want ok = %v", len(text), err, ok)
		}
	}
}

// PostgreSQL can't store it.
func TestZeroCharacterIsRefused(t *testing.T) {
	for _, d := range []Draft{
		{Channels: SMSOnly, SMS: "a\x00b"},
		{Channels: EmailOnly, EmailSubject: "Konu", EmailBody: "a\x00b"},
	} {
		if _, err := New(d); err == nil {
			t.Errorf("New(%+q) accepted a zero character", d)
		}
	}
}
