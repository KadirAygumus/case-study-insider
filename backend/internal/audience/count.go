// Package audience counts the people a segment rule matches.
package audience

import (
	"context"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// Reach is how many people match a rule, and how many of those agreed to get SMS,
// email, or both.
type Reach struct {
	Matched int
	SMS     int
	Email   int
	Both    int
}

// Store is what this module needs from a database, whichever one it is. It must
// refuse a rule without conditions, because that would match everyone. It must
// also stop counting when ctx is cancelled, because nobody is waiting anymore.
type Store interface {
	CountReach(ctx context.Context, rule segment.Rule) (Reach, error)
}

// turkiye has been three hours ahead of UTC all year since 2016.
var turkiye = time.FixedZone("Türkiye", 3*60*60)

// PeriodStart returns when "the last N days" begin: at midnight in Türkiye, N days
// before now.
func PeriodStart(now time.Time, days int) time.Time {
	year, month, day := now.In(turkiye).Date()
	return time.Date(year, month, day-days, 0, 0, 0, 0, turkiye)
}
