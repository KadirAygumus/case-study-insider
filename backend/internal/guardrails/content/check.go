// Package content checks the texts of a campaign, whether Claude or the marketer
// wrote them.
package content

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxSMS          = 160
	maxEmailSubject = 80
	maxNote         = 500
)

// FirstNameVariable is replaced by the person's name. It has 14 characters itself,
// so an SMS at the limit still fits after a name of up to 14 characters replaces it.
const FirstNameVariable = "{{first_name}}"

var variable = regexp.MustCompile(`\{\{.*?\}\}`)

// Channels is how a campaign reaches people who agreed to more than one channel.
// Nobody gets a message on a channel they didn't agree to.
type Channels string

const (
	Both       Channels = "both"        // every channel the person agreed to
	SMSOnly    Channels = "sms_only"    // only people who agreed to SMS
	EmailOnly  Channels = "email_only"  // only people who agreed to email
	SMSFirst   Channels = "sms_first"   // SMS, or email if they didn't agree to SMS
	EmailFirst Channels = "email_first" // email, or SMS if they didn't agree to email
)

// Draft is a message that hasn't been checked.
type Draft struct {
	Channels     Channels `json:"channels"`
	SMS          string   `json:"sms"`
	EmailSubject string   `json:"email_subject"`
	EmailBody    string   `json:"email_body"`
}

// Content is a draft that passed the guardrail. Its field is private, so code
// outside this folder can only get content from New.
type Content struct {
	draft Draft
}

func (c Content) Draft() Draft { return c.draft }

// New is the guardrail. Its error lists every problem, one per line.
func New(d Draft) (Content, error) {
	if err := CheckChannels(d.Channels); err != nil {
		return Content{}, err
	}

	usesSMS, usesEmail := d.Channels != EmailOnly, d.Channels != SMSOnly
	err := errors.Join(
		checkText("sms", d.SMS, usesSMS, maxSMS),
		checkText("email_subject", d.EmailSubject, usesEmail, maxEmailSubject),
		checkText("email_body", d.EmailBody, usesEmail, 0),
	)
	// A line break in a subject could add another header to the email.
	if strings.ContainsFunc(d.EmailSubject, unicode.IsControl) {
		err = errors.Join(err, errors.New("email_subject must be one line"))
	}
	if err != nil {
		return Content{}, err
	}
	return Content{draft: d}, nil
}

func CheckChannels(c Channels) error {
	switch c {
	case Both, SMSOnly, EmailOnly, SMSFirst, EmailFirst:
		return nil
	default:
		return fmt.Errorf("unknown channels %q", c)
	}
}

// checkText allows any length when limit is 0.
func checkText(name, text string, used bool, limit int) error {
	if !used {
		if text != "" {
			return fmt.Errorf("%s must be empty, because this channel isn't used", name)
		}
		return nil
	}
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("%s is empty", name)
	}

	var err error
	if length := utf8.RuneCountInString(text); limit > 0 && length > limit {
		err = fmt.Errorf("%s has %d characters, at most %d are allowed", name, length, limit)
	}
	// PostgreSQL can't store it.
	if strings.ContainsRune(text, 0) {
		err = errors.Join(err, fmt.Errorf("%s has a zero character", name))
	}
	for _, found := range variable.FindAllString(text, -1) {
		if found != FirstNameVariable {
			err = errors.Join(err, fmt.Errorf("%s has an unknown variable %s", name, found))
		}
	}
	rest := variable.ReplaceAllString(text, "")
	if strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
		err = errors.Join(err, fmt.Errorf("%s has an unfinished variable", name))
	}
	return err
}

// CheckNote checks a question or a remark that Claude writes to the marketer.
func CheckNote(text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("text is empty")
	}
	if length := utf8.RuneCountInString(text); length > maxNote {
		return fmt.Errorf("text has %d characters, at most %d are allowed", length, maxNote)
	}
	return nil
}
