// Command eval asks the real Claude our example requests and reports how many
// answers are right. It costs money, so it never runs as part of the tests.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/ai/claude"
	"github.com/KadirAygumus/case-study-insider/backend/internal/config"
	"github.com/KadirAygumus/case-study-insider/backend/internal/evals"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
)

// prices are in dollars for a million tokens, from
// https://platform.claude.com/docs/en/about-claude/pricing on 28 December 2026.
var prices = map[string]struct{ input, cacheWrite, cacheRead, output float64 }{
	"claude-opus-5-6":   {4, 5, 0.20, 20},
	"claude-sonnet-5-6": {2, 2.50, 0.10, 10},
	"claude-haiku-5-5":  {0.10, 0.125, 0.01, 0.50},
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "eval:", err)
		os.Exit(1)
	}
}

// run writes its progress to stderr and only the report to stdout, so the report
// can be saved in a file.
func run() error {
	settings, err := config.LoadLLM()
	if err != nil {
		return err
	}
	cases, err := evals.Load(strings.Join(os.Args[1:], " "))
	if err != nil {
		return err
	}
	if !settings.Enabled {
		return errors.New("AI_ENABLED is false, so nothing was sent to Claude")
	}
	if settings.APIKey == "" {
		return errors.New("ANTHROPIC_API_KEY is not set, and the mock can't show how good Claude is")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Fprintf(os.Stderr, "Asking %s %d example(s). This costs money.\n", settings.Model, len(cases))
	llm := claude.New(settings.APIKey, settings.Model, settings.Effort)
	var small *claude.LLM
	var screener composer.LLM // stays nil when the check is off
	if settings.ScreenEnabled {
		small = claude.New(settings.APIKey, settings.ScreenModel, config.ScreenEffort)
		screener = small
	}
	limits := composer.Limits{Counts: settings.MaxCounts, Questions: settings.MaxQuestions}
	missing := 0
	answers := evals.Run(ctx, llm, screener, limits, cases, func(answer evals.Answer) {
		switch {
		case answer.Err != nil:
			missing++
			fmt.Fprintf(os.Stderr, "no answer  %s: %v\n", answer.Case.Name, answer.Err)
		case answer.Right():
			fmt.Fprintf(os.Stderr, "right      %s\n", answer.Case.Name)
		default:
			fmt.Fprintf(os.Stderr, "wrong      %s: %s\n", answer.Case.Name, strings.Join(answer.Problems, "; "))
		}
	})

	about := fmt.Sprintf("Model `%s` with effort `%s`, on %s. %s",
		settings.Model, settings.Effort, time.Now().Format(time.DateOnly), cost(settings.Model, llm.Usage()))
	if small != nil {
		about += fmt.Sprintf("\n\nThe check of the requests: model `%s`. %s", settings.ScreenModel, cost(settings.ScreenModel, small.Usage()))
	}
	fmt.Fprintln(os.Stderr, about)
	fmt.Print(evals.Report(answers, about))
	if missing > 0 || len(answers) < len(cases) {
		return errors.New("not every example got an answer")
	}
	return nil
}

func cost(model string, used claude.Usage) string {
	tokens := fmt.Sprintf("Tokens: %d input, %d written to the cache, %d read from the cache, %d output.",
		used.Input, used.CacheWrite, used.CacheRead, used.Output)
	price, known := prices[model]
	if !known {
		return tokens + " We don't know the price of this model."
	}
	dollars := (float64(used.Input)*price.input + float64(used.CacheWrite)*price.cacheWrite +
		float64(used.CacheRead)*price.cacheRead + float64(used.Output)*price.output) / 1e6
	return fmt.Sprintf("Cost: about $%.4f. %s", dollars, tokens)
}
