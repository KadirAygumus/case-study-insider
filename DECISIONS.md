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

## 2. PostgreSQL for both data and the queue

**Alternatives:** PostgreSQL for data with Redis or RabbitMQ as the queue, or PostgreSQL for data and queue with Redis only for the rate limit.

**Why PostgreSQL alone**

- Approving a campaign and queueing its messages happen in one transaction. With a separate queue, a crash between the two could leave an approved campaign that never sends, unless we add an outbox table and a process to move messages.
- A message's status, attempt count and next retry time stay in one row, so two systems can't disagree about it.
- The volume is low: 100 messages per second on each of two channels.
- There is one less service to run, test and handle failures for.

**What we give up**

- Redis and RabbitMQ queue tools already recover work from crashed workers, and some also schedule retries. We write and test row locking, retries, crash recovery and the shared rate limit ourselves.

**Dropped provider connections:** if the provider accepts a message but the connection drops, no queue can tell us whether it was sent. We retry with the same idempotency key, and the mock provider recognizes a repeated key and doesn't send again. A real provider without idempotency keys could not give this guarantee.

**When to revisit:** if the rate limit grows to thousands per second, or many workers end up waiting on the same counter. The rate limit would be the first part to move to Redis.
