package composer

import "github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"

// Step is what the model is doing.
type Step string

const (
	Thinking     Step = "thinking"
	Counting     Step = "counting"
	WritingTexts Step = "writing"
)

// Update replaces the one before it. Texts is empty unless the step is WritingTexts,
// so a text that failed its check disappears again.
type Update struct {
	Step  Step
	Texts tools.Texts
}

// updates leaves out what the marketer already sees.
type updates struct {
	show func(Update)
	last Update
}

func (u *updates) send(update Update) {
	if update != u.last {
		u.last = update
		u.show(update)
	}
}

func (u *updates) writing(tool, input string) {
	if texts, ok := tools.Preview(tool, input); ok {
		u.send(Update{Step: WritingTexts, Texts: texts})
	}
}
