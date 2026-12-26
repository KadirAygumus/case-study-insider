# Smart Campaign Composer

Case study: AI Native - Software Engineer.

A tool that turns a marketer's plain-language request into an SMS and email campaign. Claude proposes the audience and the messages, a person approves them, and a queue sends them to a mock provider. See [docs/PROJECT.md](docs/PROJECT.md) for the full requirements.

**Status:** in progress. Only the foundation exists so far: a Go API with a health check, PostgreSQL with 5,000 fake users, and the test setup.

## Run it

You need Docker with Docker Compose. Port 8080 must be free. No `.env` file or API key is needed.

```bash
docker compose up --build
```

The first start also creates the tables and adds 5,000 made-up people with shopping events from the last 120 days. Everyone gets the same people.

Then check that the API can reach the database:

```bash
curl http://localhost:8080/health
```

It returns `{"status":"ok"}`, or status 503 with `{"status":"unavailable"}` when the database can't be reached.

To stop everything and delete the local database:

```bash
docker compose down -v
```

## Test it

You need Docker and `make`.

```bash
make test
```

The tests run in Docker against a temporary PostgreSQL and don't touch the development database.

## Architecture

| Part | What it does |
| --- | --- |
| `api` | Go HTTP API in `backend/`, built with Echo and GORM |
| `setup` | Runs once before the API: creates the tables and adds the fake users |
| `db` | PostgreSQL. It will hold both the data and the message queue |

The reasons behind these choices are in [DECISIONS.md](DECISIONS.md).

## Known limitations

- The campaign flow isn't built yet: audience rules, the LLM layer, approval, sending, the mock provider and the web UI are all missing.
- The fake events get older after the first start, so after a few months "the last 30 days" finds nobody. `docker compose down -v` and a new start give fresh dates, but delete everything in the database.
- Port 8080 is fixed in `docker-compose.yml`.
- The database password in `docker-compose.yml` is for local use only.
