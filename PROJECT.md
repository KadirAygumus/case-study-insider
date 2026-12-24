# Smart Campaign Composer: project intent

This document explains what the project is, why it is being built and what counts as done. It is based on the [Insider One AI Developer case brief (2026)](https://claude.ai/artifact/Vdtq1yNTx4buTo9A1jTvmj).

## What it is

An end-to-end tool that turns a marketer's plain-language request into a campaign. Claude proposes the target audience and writes the SMS and email messages. The marketer reviews and approves them. The system then sends the messages and shows delivery status live.

Example request, paraphrased from the brief: remind Istanbul users who added something to their cart in the last 30 days but didn't buy, offer 30% off, and keep it friendly and short.

## Why it is being built

**The business problem.** Insider One's customers send SMS and email to millions of people every day. For each campaign, someone has to define the audience, write copy for every channel and stay within character limits. This tool reduces that work to describing the goal. Claude suggests the rest, and a human makes the final decision.

**The case study.** This is a hiring case for an AI developer role. The brief calls the AI requirements its most important part: calling Claude is not enough, its output has to be made reliable. It also prefers a solid core flow over a complete feature list.

## How it works

1. **Audience:** Claude turns the request into a segment rule, and the UI shows how many people it reaches.
2. **Content:** SMS and email copy streams onto the screen.
3. **Approval:** the marketer previews, edits if needed, and approves.
4. **Sending:** messages go through a queue to a mock provider.
5. **Tracking:** a dashboard shows delivery status live.

No real person is ever messaged. Recipients are generated users, and the provider is a mock we write ourselves.

## Requirements

| Area | Requirement |
| --- | --- |
| Audience | The backend validates Claude's segment rule. LLM output is never run directly as SQL. |
| Consent | Users who haven't opted in to a channel are not messaged on it. |
| Content | SMS is at most 160 characters and email subjects at most 80. |
| Personalization | Variables such as `{{first_name}}` are supported. |
| Sending | Asynchronous queue, at most 100 messages per second per channel. |
| Reliability | The same message never reaches the same person twice. The retry strategy is ours to design. |
| Tracking | Live delivery status, plus metrics and health check endpoints. |
| AI output | Structured JSON, checked in the backend. |
| AI testing | Tests run against a mock LLM, with no real API key. |

## Technology

- **Fixed by the brief:** Vue.js frontend, Go or PHP backend, Claude API.
- **Our choice:** database, queue and libraries.
- **API key:** read from `ANTHROPIC_API_KEY` in `.env`. The repo includes a `.env.example`.

We also have to build:

- **Seed data:** a few thousand fake users. We choose the fields, such as name, email, phone, city, purchase history and channel consent.
- **Mock SMS/email provider:** it sometimes returns errors, delays and 429s, so retries and rate limiting are genuinely tested.

## Deliverables

Due within 7 days.

- [ ] GitHub or GitLab repository
- [ ] One-command setup with `docker compose up`, including seed data and the mock provider
- [ ] Tests that run with `make test`
- [ ] `README.md`: setup, a short architecture summary and anything left unfinished
- [ ] `DECISIONS.md`: important decisions and the reasons for them
- [ ] `ai-sessions/`: exports of all Claude working sessions, with API keys and personal information removed

AI tools are allowed and expected, as long as we understand and own the code. The session exports are not scored on how much AI was used. They show how the problem was approached and how AI output was verified.

**Optional extras:** scheduled sending, A/B variants, content in the user's language, CI pipeline.

## How it is evaluated

| Criterion | Weight |
| --- | --- |
| LLM integration | 25% |
| Architecture and decisions | 20% |
| Backend reliability | 20% |
| Frontend | 20% |
| Tests and code quality | 15% |

If the review is positive, a 30-minute call follows to discuss the solution and its decisions.

## Open decisions

- Go or PHP for the backend
- Database and queue
- Segment rule format, and which fields and operators it allows
- Retry strategy and how duplicate sends are prevented
- How the 160-character SMS limit applies once variables are filled in
- How live updates reach the frontend

Record each one in `DECISIONS.md` once it is made.
