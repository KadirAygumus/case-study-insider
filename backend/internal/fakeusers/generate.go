// Package fakeusers makes up people and what they did in the shop, so there is an
// audience to try the app with. None of them can be a real person.
package fakeusers

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
)

const (
	userCount     = 5000
	daysOfHistory = 120
)

type User struct {
	FirstName  string
	LastName   string
	Email      string
	Phone      string
	City       string
	SMSOptIn   bool
	EmailOptIn bool
	Events     []Event
}

type Event struct {
	Type       string
	OccurredAt time.Time
}

// Generate returns the same people every time. Only the dates of their events
// depend on now: they are on the 120 days before it, and never on the same day.
// That way every count is the same at any hour of the installation day.
func Generate(now time.Time) []User {
	// A fixed seed. Another number gives other people.
	random := rand.New(rand.NewPCG(1, 0))

	users := make([]User, userCount)
	for i := range users {
		first, last := pick(random, firstNames), pick(random, lastNames)
		sms, email := randomConsent(random)
		users[i] = User{
			FirstName: first,
			LastName:  last,
			// The number makes every address different. example.com is reserved for
			// examples, and no country has the code 999.
			Email:      fmt.Sprintf("%s.%s%d@example.com", plainLetters(first), plainLetters(last), i+1),
			Phone:      fmt.Sprintf("+999%09d", i+1),
			City:       randomCity(random),
			SMSOptIn:   sms,
			EmailOptIn: email,
			Events:     randomEvents(random, now),
		}
	}
	return users
}

func randomCity(random *rand.Rand) string {
	percent := random.IntN(100)
	for _, city := range largestCities {
		if percent < city.percent {
			return city.name
		}
		percent -= city.percent
	}
	return pick(random, segment.Cities())
}

func randomConsent(random *rand.Rand) (sms, email bool) {
	switch percent := random.IntN(100); {
	case percent < 50:
		return true, true
	case percent < 65:
		return true, false
	case percent < 90:
		return false, true
	default:
		return false, false
	}
}

// randomEvents lets three in four people visit the shop one to four times. They
// add something to their cart on each visit, and buy it on two visits in five.
func randomEvents(random *rand.Rand, now time.Time) []Event {
	if random.IntN(4) == 0 {
		return nil
	}
	var events []Event
	for range 1 + random.IntN(4) {
		day := audience.PeriodStart(now, 1+random.IntN(daysOfHistory))
		// Before 23:00, so that a purchase up to an hour later is on the same day.
		addedAt := day.Add(time.Duration(random.IntN(23*60*60)) * time.Second)
		events = append(events, Event{Type: "cart_add", OccurredAt: addedAt})
		if random.IntN(5) < 2 {
			boughtAt := addedAt.Add(time.Duration(1+random.IntN(59)) * time.Minute)
			events = append(events, Event{Type: "purchase", OccurredAt: boughtAt})
		}
	}
	return events
}

func pick(random *rand.Rand, values []string) string {
	return values[random.IntN(len(values))]
}

var turkishLetters = strings.NewReplacer(
	"ç", "c", "Ç", "c", "ğ", "g", "ı", "i", "İ", "i",
	"ö", "o", "Ö", "o", "ş", "s", "Ş", "s", "ü", "u", "Ü", "u",
)

// plainLetters makes a name fit an email address: "Şükrü" becomes "sukru".
func plainLetters(name string) string {
	return strings.ToLower(turkishLetters.Replace(name))
}
