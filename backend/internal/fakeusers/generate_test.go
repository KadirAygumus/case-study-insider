package fakeusers

import (
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
)

// 10:00 in Türkiye.
var now = time.Date(2026, 12, 25, 7, 0, 0, 0, time.UTC)

func TestGenerateGivesTheSamePeopleAllDay(t *testing.T) {
	justAfterMidnight := audience.PeriodStart(now, 0).Add(time.Second)
	justBeforeMidnight := audience.PeriodStart(now, 0).Add(24*time.Hour - time.Second)

	first := Generate(justAfterMidnight)
	if len(first) != 5000 {
		t.Fatalf("Generate() gave %d people, want 5000", len(first))
	}
	if !reflect.DeepEqual(first, Generate(justBeforeMidnight)) {
		t.Error("two installations on the same day got different people")
	}
}

func TestNobodyCanBeReal(t *testing.T) {
	email := regexp.MustCompile(`^[a-z]+\.[a-z]+[0-9]+@example\.com$`)
	phone := regexp.MustCompile(`^\+999[0-9]{9}$`)
	seen := map[string]bool{}

	for _, user := range Generate(now) {
		if !email.MatchString(user.Email) {
			t.Fatalf("email %q doesn't look like name.surname1@example.com", user.Email)
		}
		if !phone.MatchString(user.Phone) {
			t.Fatalf("phone %q isn't an unused +999 number", user.Phone)
		}
		if seen[user.Email] || seen[user.Phone] {
			t.Fatalf("%q or %q is used twice", user.Email, user.Phone)
		}
		seen[user.Email], seen[user.Phone] = true, true
	}
}

func TestEveryCityHasPeople(t *testing.T) {
	people := map[string]int{}
	for _, user := range Generate(now) {
		people[user.City]++
	}

	cities := segment.Cities()
	for _, city := range cities {
		if people[city] < 3 {
			t.Errorf("%s has %d people, want at least 3", city, people[city])
		}
	}
	// Otherwise some people live in a city that no rule can select.
	if len(people) != len(cities) {
		t.Errorf("people live in %d cities, want %d", len(people), len(cities))
	}
	for city, count := range people {
		if city != "İstanbul" && count >= people["İstanbul"] {
			t.Errorf("%s has %d people, want fewer than İstanbul's %d", city, count, people["İstanbul"])
		}
	}
}

func TestPeopleDiffer(t *testing.T) {
	groups := map[string]int{}
	for _, user := range Generate(now) {
		switch {
		case user.SMSOptIn && user.EmailOptIn:
			groups["agreed to both"]++
		case user.SMSOptIn:
			groups["agreed to SMS only"]++
		case user.EmailOptIn:
			groups["agreed to email only"]++
		default:
			groups["agreed to neither"]++
		}

		added, bought := false, false
		for _, event := range user.Events {
			added = added || event.Type == "cart_add"
			bought = bought || event.Type == "purchase"
		}
		switch {
		case bought:
			groups["bought"]++
		case added:
			groups["only added to the cart"]++
		default:
			groups["did nothing"]++
		}
	}

	for _, group := range []string{
		"agreed to both", "agreed to SMS only", "agreed to email only", "agreed to neither",
		"bought", "only added to the cart", "did nothing",
	} {
		if groups[group] < 250 {
			t.Errorf("%d people %s, want at least 250", groups[group], group)
		}
	}
}

func TestEventsAreInTheRecentPast(t *testing.T) {
	oldest, today := audience.PeriodStart(now, 121), audience.PeriodStart(now, 0)
	daysWithEvents := map[string]bool{}

	for _, user := range Generate(now) {
		for i, event := range user.Events {
			if event.OccurredAt.Before(oldest) || !event.OccurredAt.Before(today) {
				t.Fatalf("event at %v, want it from %v until %v", event.OccurredAt, oldest, today)
			}
			daysWithEvents[event.OccurredAt.Format(time.DateOnly)] = true

			if event.Type == "purchase" && (i == 0 || user.Events[i-1].Type != "cart_add" ||
				!user.Events[i-1].OccurredAt.Before(event.OccurredAt)) {
				t.Fatalf("%s bought something without adding it to the cart first", user.Email)
			}
		}
	}
	if len(daysWithEvents) < 120 {
		t.Errorf("events on %d different days, want at least 120", len(daysWithEvents))
	}
}
