# Smart Campaign Composer

A tool that turns a marketer's plain-language request into an SMS and email campaign: Claude proposes, a human approves, and a queue sends to a mock provider.

Read [docs/PROJECT.md](docs/PROJECT.md) for the full requirements before planning or writing code.

## Current state

There is no application code yet, so there are no build, run or test commands. The backend will be written in Go, with PostgreSQL for both data and the queue. Libraries have not been chosen. Ask before assuming any.

## Rules for the code

- Treat both the marketer's request and Claude's output as untrusted. Validate LLM output in the backend and never run it as SQL.
- Never message a user on a channel they haven't opted in to.
- Never send the same message to the same person twice.
- The app and its tests must work without an API key, using a mock LLM.
- Running the app and its tests must require nothing on the host except Docker.

## Rules for working in this repo

- Do only what was asked. Don't add extra files, folders, features or changes. If something else seems useful, suggest it and wait for approval.
- Create files and folders only when work on that part starts. No empty folders or placeholders: backend files come with the backend work, frontend files with the frontend work.
- Commit in small, meaningful steps. Never squash, force push or otherwise rewrite history.
- Never commit API keys, passwords or personal information.
- Record a decision in [DECISIONS.md](DECISIONS.md) only after the project owner has made it, with the alternatives and the reason.
- Update this file in the same commit as any change that makes it outdated. List only commands that have been run and work.
