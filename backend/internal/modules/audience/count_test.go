package audience

import (
	"testing"
	"time"
)

func TestPeriodStartsAtMidnightInTurkiye(t *testing.T) {
	tests := []struct {
		name string
		now  string
		days int
		want string
	}{
		{"30 days", "2026-12-25T15:00:00+03:00", 30, "2026-11-25T00:00:00+03:00"},
		{"a week", "2026-12-25T15:00:00+03:00", 7, "2026-12-18T00:00:00+03:00"},
		{"one day", "2026-12-25T15:00:00+03:00", 1, "2026-12-24T00:00:00+03:00"},
		{"exactly at midnight", "2026-12-25T00:00:00+03:00", 1, "2026-12-24T00:00:00+03:00"},
		// 22:00 UTC is already the next day in Türkiye.
		{"server clock in UTC", "2026-12-24T22:00:00Z", 1, "2026-12-24T00:00:00+03:00"},
		{"across a year", "2027-01-05T09:00:00+03:00", 30, "2026-12-06T00:00:00+03:00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PeriodStart(parseTime(t, tt.now), tt.days)
			if want := parseTime(t, tt.want); !got.Equal(want) {
				t.Errorf("PeriodStart() = %v, want %v", got, want)
			}
		})
	}
}

func parseTime(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
