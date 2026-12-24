# Decisions

## 1. Go for the backend

**Alternative:** PHP with Laravel. The case allows either.

**Why Go**

- Message streaming and live status keep connections open. This is cheap in Go, while in PHP-FPM each open connection holds a worker.
- Several workers sending at once is a core requirement. Goroutines and the race detector make this easier to build and test.
- The API and the workers can share one small Docker image, which keeps the one-command setup simple.
- The sending logic lives in our own code, not inside a framework, so it is easier to review and explain.

**What we give up**

- Laravel comes with a queue, retries, migrations and validation. In Go we add libraries or write these ourselves.
- CRUD takes more code in Go. This project has little CRUD, and a web framework and an ORM can close most of the gap.

**What the language doesn't solve:** duplicate sends, the rate limit shared across workers, and dropped provider connections need the same design work in both.
