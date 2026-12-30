# Smart Campaign Composer

A tool that turns a marketer's plain-language request into an SMS and email campaign: Claude proposes, a human approves, and a queue sends to a mock provider.

Read [docs/PROJECT.md](docs/PROJECT.md) for the full requirements before planning or writing code.

## Current state

`backend/` has a Go API with `GET /health`, `GET /metrics` for the state of the queue and the channels, and `POST /segments/preview`, which counts the people a segment rule matches, and `POST /campaigns/compose`, which turns the marketer's request into a question or a proposal, or changes the campaign that comes with it. With `Accept: application/x-ndjson` it sends lines while the texts are written. `POST /campaigns` saves a campaign as a draft, and returns the same draft when it is repeated with the same `Idempotency-Key`, and `GET` and `PUT /campaigns/:id` read and edit it. `GET /campaigns` lists the 20 newest ones, and with `?status=approved` the 20 that were approved last. `PUT /chats/:id` saves a whole chat under an id that the page chooses, `GET /chats/:id` and `GET /campaigns/:id/chat` read it, and `GET /chats` lists the 20 newest ones without a campaign. `POST /campaigns/:id/approve` puts its messages in the queue, and `GET /campaigns/:id/delivery` shows how far they are. `GET /delivery` adds up the messages of all campaigns. Composing uses Claude when `ANTHROPIC_API_KEY` is set and `AI_ENABLED` isn't `false`, and otherwise a mock LLM that knows two requests, one change and one attack. A second, small model checks each request for instructions to the AI, unless `SCREEN_ENABLED` is `false`. It only sets `suspicious` in the answer and never blocks. The web page shows a warning below that answer and saves it with the chat. A `setup` program runs before it, creates the tables and adds 5,000 fake users the first time. A separate `mockprovider` program pretends to be the SMS and email company, and a `worker` program sends it the messages in the queue. The worker has a separate provider address for SMS and for email. All workers together stay under a speed limit for each channel. `docker compose up` runs two copies of the worker. The backend uses Echo v5 for HTTP, and GORM and goose for PostgreSQL, which holds both the data and the queue, and Anthropic's Go library for Claude. Ask before adding other libraries.

`frontend/` has the web page in Vue 3 and TypeScript, built with Vite and Tailwind. So far it turns a request into a campaign and shows the texts while the AI writes them. The marketer can stop the AI, and can edit the finished campaign and approve it in a confirmation window. The chat is saved with every message, and the campaign as a draft whenever the AI has written or changed it. Only the marketer's own edits wait for "Save draft". After that the delivery page shows live how the sending goes. The address names the saved campaign, such as `/?campaign=12`, or before that the chat, such as `/?chat=<id>`. Opening one also opens its chat. `/?page=campaigns` lists the saved campaigns and the requests without one, with buttons to the composer and, once approved, to the delivery. `/?page=delivery&campaign=12` shows the totals of all campaigns, a list of the approved ones and the delivery of the chosen one. Without a campaign, it chooses the one approved last. The composer shows an approved campaign with its chat, but only to read. `pages/address.ts` decides which page an address opens, and every link loads the app again. nginx serves it and passes everything under `/api` to the API. `nginx.conf` only lets the page load its own files, so anything from another address has to be allowed there. Vitest runs its tests. Ask before adding other packages.

## Commands

- `docker compose up --build`: start PostgreSQL, run `setup`, and start the web page on http://localhost:3000, the API on http://localhost:8080, the mock provider on http://localhost:8081 and two workers. No `.env` file is needed. `.env.example` lists the optional settings.
- `make test`: check the types of the web page and run all tests in Docker, the backend's against a temporary PostgreSQL. It doesn't touch the development database.
- `make eval`: ask the real Claude the example requests and report how many answers are right. It costs money, so ask the project owner before every run.

## Architecture

The backend is a modular monolith. `backend/internal/` has these groups of folders:

| Group | Folders |
| --- | --- |
| Our business | `modules/` with `audience`, `composer`, `chat`, `campaign` and `delivery` |
| Checks | `guardrails` |
| Replaceable technology | `ai`, `db`, `provider` |
| Requests and settings | `server`, `config`, `health` |
| Only for tests and the demo | `evals`, `fakeusers`, `mockprovider` |

`composer` prepares a campaign with the LLM and saves nothing. `chat` keeps what the marketer and the AI said, only for the marketer to read and go on with. The AI never reads it from there. `campaign` saves, edits and approves campaigns, and `delivery` writes each person's messages and sends them from the queue. Modules contain only business rules. Each replaceable technology has its own folder next to `modules/`, grouped by purpose:

- `db/postgresql`: the PostgreSQL connection, with `migrations/`, `models/` (one file for each table) and `queries/` (one file for each module). `providerstore/` belongs to the mock provider only. `testdb/` creates temporary databases for the tests.
- `ai/claude` and `ai/mock`: the LLM clients. `cmd/api` picks one.
- `provider`: the HTTP client for our mock provider. `cmd/worker` picks a client for each channel, so another SMS or email company gets its own client there.

`evals/` has the example requests in `cases.json` and the code that checks the answers. `cmd/eval` runs them.

`config/` reads the settings, in a separate part for the database, the HTTP address, the providers' addresses, the speed of each channel and the LLM. A program loads only the parts it uses.

`health/` is the health check of every program that keeps running. The worker serves nothing else over HTTP.

`fakeusers/` makes up the people that `setup` adds.

`mockprovider/` is the pretend SMS and email company, started by `cmd/mockprovider`. The rest of the app may only talk to it over HTTP. It never imports `mockprovider` or `providerstore`, except in tests, and never uses the table `provider_messages`. The provider never imports the app's modules, `config`, `server` or `queries`. Tests choose which fault comes next with the function they pass to `New`.

`guardrails/` holds the checks on what Claude or the marketer writes, and nothing else. Each check has its own subfolder. `segment` checks the segment rule and `content` checks the channels and the texts.

`composer` lets the LLM choose its next step by calling a tool. Each tool has its own file in `composer/tools/`, and each task has its own prompt in `composer/prompts/`. No tool may send, approve or save anything. `composer/screen.go` gives a second model the request, with `prompts/screen.md` and only the tool `report_verdict`. `Stream` in `composer/llm.go` asks an LLM to show its answer while it writes. `tools/preview.go` reads the texts from an answer that isn't finished. Nothing has checked them, so only show them, and never save or send them.

Decisions 4, 5, 9 and 14 in [DECISIONS.md](DECISIONS.md) explain what each module is responsible for and why the folders are split this way.

- A module never imports GORM, Echo or an LLM SDK. The programs in `cmd/` pick the technology.
- The prompt belongs to `composer` and the checks on the LLM's answer to `guardrails/`. Neither goes in `ai/`.
- A module never writes to another module's tables. In `db/postgresql/queries`, keep each module's queries in their own file. Nothing outside `db/postgresql` uses its models.
- To change a table, add the next numbered file to `db/postgresql/migrations`. goose runs each file once, so editing one that has already run changes nothing.
- The module that uses an interface defines it. Write one only for the LLM, the database, the provider and calls between modules.
- The one exception: approving a campaign and queueing its messages share a transaction, in `queries/approval.go`.

### The web page

Everything under `frontend/src/` has a level, and each level only uses the ones below it (decision 28):

- `pages/`: puts the parts of the modules in place and connects them.
- `modules/`: the parts that know our app, in one folder for each topic, next to their logic, API calls and tests. A module never imports another module.
- `components/molecules/`: built from atoms. They know nothing about campaigns.
- `components/atoms/`: the smallest parts, such as `Button`. They use no other component.
- `theme/`: the only place with raw colors, fonts and sizes.

`api/` sends the requests, reads an answer that comes in lines, checks the form of every answer with Zod and has the types that several modules share.

- Name colors by their purpose, such as `primary` or `error`. Tailwind's own colors are turned off.
- Only atoms contain a `<button>`, an `<input>`, a `<select>` or a `<textarea>`, or decide how it looks. For a button, everything else picks a `variant`. All fields share `field-look` in `theme/`.
- `modules/campaign/editor.ts` holds the campaign on the screen. The chat only gets it from there, so the AI always changes what the marketer sees.

## Rules for the code

- Treat both the marketer's request and Claude's output as untrusted. Validate LLM output in the backend and never run it as SQL.
- Never message a user on a channel they haven't opted in to.
- Never send the same message to the same person twice.
- The app and its tests must work without an API key, using a mock LLM.
- Running the app and its tests must require nothing on the host except Docker.

## Rules for working in this repo

- Before changing anything, say what you are going to do: which files, what changes and why. Then wait for approval. This also applies to extra steps you think of while working.
- Do only what was asked. Don't add extra files, folders, features or changes. If something else seems useful, suggest it and wait for approval.
- Create files and folders only when work on that part starts. No empty folders or placeholders: backend files come with the backend work, frontend files with the frontend work.
- Commit in small, meaningful steps. Never squash, force push or otherwise rewrite history.
- Never commit API keys, passwords or personal information.
- Every time the project owner makes a decision, record it in [DECISIONS.md](DECISIONS.md) with why it was made and the alternatives considered. Don't record anything they haven't decided.
- Update this file in the same commit as any change that makes it outdated. List only commands that have been run and work.
