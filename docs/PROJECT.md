# Smart Campaign Composer: project intent

This document explains what the project is, why it is being built and what counts as done. It is based on two sources from Insider One: the AI Developer case brief (2026) and the case email, which adds detail and stricter delivery rules. Where they differ, this document says so.

## What it is

An end-to-end tool that turns a marketer's plain-language request into a campaign. Claude proposes the target audience and writes the SMS and email messages. The marketer reviews and approves them. The system then sends the messages and shows delivery status live.

Example request, paraphrased from the brief: remind Istanbul users who added something to their cart in the last 30 days but didn't buy, offer 30% off, and keep it friendly and short.

## Why it is being built

**The business problem.** Insider One's customers send SMS and email to millions of people every day. For each campaign, someone has to define the audience, write copy for every channel and stay within character limits. This tool reduces that work to describing the goal. Claude suggests the rest, and a human makes the final decision.

**The case study.** This is a hiring case for an AI developer role. The brief calls the AI requirements its most important part: calling Claude is not enough, its output has to be made reliable. It also prefers a solid core flow over a complete feature list. The email adds that they want to see how the problem was approached, how AI was directed and checked, and whether the candidate can explain and own the result.

## How it works

1. **Audience:** Claude turns the request into a segment rule, and the UI shows how many people it reaches.
2. **Content:** SMS and email copy streams onto the screen.
3. **Approval:** the marketer previews, edits if needed, and approves.
4. **Sending:** messages go through a queue to a mock provider.
5. **Tracking:** a dashboard shows delivery status live.

No real person is ever messaged. Recipients are generated users, and the provider is a mock we write ourselves.

## Requirements

### Audience and consent

- The backend validates Claude's segment rule. LLM output is never run directly as SQL.
- Users who haven't opted in to a channel are not messaged on it.
- The design must cover a user withdrawing consent after the campaign is approved.

### Content

- SMS is at most 160 characters and email subjects at most 80.
- Variables such as `{{first_name}}` are supported.

### AI

- Claude's output is structured JSON, checked in the backend.
- The marketer's request is untrusted input. We must handle prompt injection and explain how.
- We must show how the accuracy of the rules and content is measured, for example with a small eval set of sample requests and expected results.
- Without an API key, the app uses a mock LLM and still works end to end.

### Sending

- Messages go through an asynchronous queue.
- The limit is 100 messages per second per channel, in total across all workers.
- The same message never reaches the same person twice, even if an approval arrives twice or several workers are running.
- The retry strategy is ours to design. It must respect `Retry-After` on a 429, given either in seconds or as an HTTP date.
- The design must cover the provider accepting a message but the connection dropping before it replies.

### Tracking

- Live delivery status, plus metrics and health check endpoints.

## Technology

- **Backend:** Go or PHP.
- **Frontend:** the brief says Vue.js, while the email leaves the framework to us. Vue.js satisfies both.
- **LLM:** Claude API. The key is read from `ANTHROPIC_API_KEY` in an optional `.env`, and the repo includes a `.env.example`.
- **Our choice:** database, queue and libraries.

We also have to build:

- **Seed data:** a few thousand fake users. We choose the fields, such as name, email, phone, city, purchase history and channel consent.
- **Mock SMS/email provider:** it sometimes returns errors, delays and 429s. Each 429 carries a `Retry-After` header.

## Deliverables

The brief allows 7 days. The email gives no date.

- [ ] GitHub or GitLab repository, public until the evaluation is finished
- [ ] `docker compose up` starts everything with one command, including seed data and the mock provider, without a `.env` file
- [ ] `make test` passes with only Docker installed and no API key, and covers both successful and failing scenarios
- [ ] `README.md`: setup, a short architecture summary, and a known limitations section that stays up to date
- [ ] `DECISIONS.md`: important decisions, the alternatives considered and the reasons
- [ ] `CLAUDE.md` or `AGENTS.md`: commands, architecture and project rules, committed and matching the code
- [ ] `ai-sessions/`: raw records of every AI session

The finished repository link is sent by replying to all on the case email.

Trying the app with the real Claude API is optional. If we do, the README must say so and include evidence such as logs or output.

**Optional extras:** scheduled sending, A/B variants, content in the user's language, CI pipeline. Skipping them costs nothing, and they earn nothing while core requirements are missing.

## Working rules

**Commits**

- Commit in small, meaningful steps.
- Never rewrite history: no squashing, no rebasing that removes history, no force push.

**AI sessions**

- AI tools are allowed and encouraged, as long as we understand and own the code.
- Add the raw `.jsonl` file of every Claude Code session. `/export` output alone is not enough.
- Add share links for claude.ai chats. For any other AI tool, state which one, what it was used for, and include its record. Say so if another AI tool wrote the prompts.
- Mask API keys, passwords and personal information. Don't otherwise edit, shorten or summarize the records.
- If a session can't be shared, explain why in `ai-sessions/README.md`.
- Changes made after the last recorded session need a session record too.

**Verification and documentation**

- Our own review has to be visible in the sessions: rejected suggestions, bugs found in diffs, changes of direction. Having AI run the tests and reviews doesn't replace it.
- Keep documentation short and correct. Outdated commands, file names or rules count against us.
- State known gaps openly. Hiding one counts against us.

## How it is evaluated

The brief gives these weights:

| Criterion | Weight |
| --- | --- |
| LLM integration | 25% |
| Architecture and decisions | 20% |
| Backend reliability | 20% |
| Frontend | 20% |
| Tests and code quality | 15% |

The email describes six areas they look at: AI use and problem solving, architecture and decisions, reliability beyond the happy path, testing and a working product, a project structure and documentation suited to AI development, and prioritization.

They reply within a week of submission. If the review is positive, a 30-minute call follows to discuss the solution, its decisions and how AI was used.

## Decisions

Nothing has been decided yet. Decisions and their reasons will be recorded in [DECISIONS.md](../DECISIONS.md) as they are made.
