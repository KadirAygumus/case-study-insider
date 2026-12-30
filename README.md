# Smart Campaign Composer

Case study: AI Native - Software Engineer.

A tool that turns a marketer's plain-language request into an SMS and email campaign. Claude proposes the audience and the messages, a person approves them, and a queue sends them to a mock provider. See [docs/PROJECT.md](docs/PROJECT.md) for the full requirements.

**Status:** complete. On the web page you can turn a request into a campaign, watch the texts while the AI writes them, change them yourself or by asking the AI, save the campaign as a draft, approve it and see live how the sending goes. It works with Claude, or without an API key with a mock LLM.

## Run it

You need Docker with Docker Compose. Ports 3000, 8080 and 8081 must be free. No `.env` file or API key is needed.

```bash
docker compose up --build
```

The first start also creates the tables and adds 5,000 made-up people with shopping events from the last 120 days. Everyone gets the same people.

Then open http://localhost:3000 and choose an example, or write your own request. Without an API key the page shows "Demo mode", and only the two examples and "Daha kısa yap" work.

## Use the API

The page uses the same API, so everything also works from the terminal. Check that it can reach the database:

```bash
curl http://localhost:8080/health
```

It returns `{"status":"ok"}`, or status 503 with `{"status":"unavailable"}` when the database can't be reached.

To count the people in İstanbul who added something to their cart in the last 30 days but didn't buy:

```bash
curl http://localhost:8080/segments/preview -d '{"conditions": [{"field": "city", "op": "in", "values": ["İstanbul"]}, {"field": "cart_add", "op": "within_days", "days": 30}, {"field": "purchase", "op": "not_within_days", "days": 30}]}'
```

On the day of the first start it returns `{"matched":187,"sms":128,"email":144,"both":103}`: everyone who matches, and how many of them agreed to SMS, to email and to both. The numbers change on later days, because the events get older.

To turn a request into a campaign:

```bash
curl http://localhost:8080/campaigns/compose -d '{"request": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}'
```

It asks which channel to use, because the request doesn't say. Send the request again with the answer to get the proposal:

```bash
curl http://localhost:8080/campaigns/compose -d '{"request": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.", "answers": [{"question": "Hangi kanal?", "answer": "Önce e-posta, izin yoksa SMS"}]}'
```

`"llm": "mock"` in the answer means that no real model was used. The mock only knows two requests, and lists them when you send another one.

To watch the texts while they are written, ask for lines. The last line has the complete, checked answer:

```bash
curl -N http://localhost:8080/campaigns/compose -H 'Accept: application/x-ndjson' -d '{"request": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.", "answers": [{"question": "Hangi kanal?", "answer": "Önce e-posta, izin yoksa SMS"}]}'
```

To change a campaign, send it back with what should be different. Only the texts change here, and the audience stays the same:

```bash
curl http://localhost:8080/campaigns/compose -d '{"request": "Daha kısa yap", "campaign": {"rule": {"conditions": [{"field": "city", "op": "in", "values": ["İstanbul"]}, {"field": "cart_add", "op": "within_days", "days": 30}, {"field": "purchase", "op": "not_within_days", "days": 30}]}, "channels": "sms_only", "sms": "Merhaba {{first_name}}, sepetindekiler seni özledi! %30 indirimle şimdi tamamlayabilirsin."}}'
```

"Daha kısa yap" is the only change the mock knows. Claude understands others too, such as "Ankara'yı da ekle".

The mock SMS and email provider runs on port 8081. The workers use it, and you can send it a message yourself:

```bash
curl http://localhost:8081/messages -H 'Idempotency-Key: test-1' -d '{"channel": "sms", "to": "+999000000001", "body": "Merhaba Ayşe"}'
```

It returns `{"status":"accepted"}`. No real message is sent. Repeating it with the same key gives the same answer without sending again. About one in ten messages goes wrong on purpose, and `.env.example` has the settings for that.

Save the campaign on your screen as a draft. The answer has its `id` and `version`. Every save like this makes a new draft. To repeat one safely, send an `Idempotency-Key` header, as the web page does: the same key always gives the same draft.

```bash
curl http://localhost:8080/campaigns -d '{"rule": {"conditions": [{"field": "city", "op": "in", "values": ["İstanbul"]}, {"field": "cart_add", "op": "within_days", "days": 30}, {"field": "purchase", "op": "not_within_days", "days": 30}]}, "channels": "sms_only", "sms": "Merhaba {{first_name}}, sepetindekiler seni özledi!"}'
```

To edit it, send the whole campaign again with the version you edited. If someone else saved it in the meantime, the answer is an error and nothing changes. These commands use the first campaign:

```bash
curl -X PUT http://localhost:8080/campaigns/1 -d '{"version": 1, "rule": {"conditions": [{"field": "city", "op": "in", "values": ["İstanbul"]}, {"field": "cart_add", "op": "within_days", "days": 30}, {"field": "purchase", "op": "not_within_days", "days": 30}]}, "channels": "sms_only", "sms": "Merhaba {{first_name}}, %30 indirim seni bekliyor!"}'
```

```bash
curl http://localhost:8080/campaigns/1
```

List the 20 newest campaigns, and the 20 newest requests that have no campaign yet. The Campaigns page shows both together:

```bash
curl http://localhost:8080/campaigns
```

```bash
curl http://localhost:8080/chats
```

The Delivery Status page asks for the campaigns that were approved last, and for the messages of all campaigns together:

```bash
curl 'http://localhost:8080/campaigns?status=approved'
```

```bash
curl http://localhost:8080/delivery
```

Approve version 2, the one you just edited. This puts the messages in the queue, and the workers start sending them to the mock provider. Approving it again sends nothing twice:

```bash
curl http://localhost:8080/campaigns/1/approve -d '{"version": 2}'
```

See how far it is. `finished` is true when nothing is waiting anymore. `may_have_arrived` counts failed or skipped messages that the provider may have sent anyway, because at least one attempt got no clear answer:

```bash
curl http://localhost:8080/campaigns/1/delivery
```

To see the same numbers for all campaigns together, and whether a channel is paused:

```bash
curl http://localhost:8080/metrics
```

It uses the text format of Prometheus. All numbers are 0 until you approve a campaign.

## Use the real Claude

This is optional and needs an API key from the [Claude Console](https://platform.claude.com), with some credit.

```bash
cp .env.example .env
```

Write the key after `ANTHROPIC_API_KEY=` in `.env`, then run `docker compose up --build` again. The `llm` field in each answer now names the model.

To test without spending credit, set `AI_ENABLED=false` in `.env` and run `docker compose up` again. The app then uses the mock, and your key can stay in the file.

To change the model, edit the `LLM_MODEL` line and start again. `.env.example` explains the other settings.

A second, small model reads each request at the same time, and `suspicious` in the answer is `true` when the request seems to contain instructions for the AI. It never blocks anything. The web page shows a warning below the answer. `SCREEN_ENABLED=false` turns it off.

Claude gets the marketer's request, their answers and the number of people who match. It never gets names, emails or phone numbers. Anthropic keeps the requests to Claude Opus 5.6 for 30 days.

## Stop it

To stop everything and delete the local database:

```bash
docker compose down -v
```

## Test it

You need Docker and `make`.

```bash
make test
```

The tests of the backend and the web page run in Docker. The backend uses a temporary PostgreSQL, so the development database isn't touched.

## Measure how often Claude is right

This sends 12 example requests to the real Claude, so it needs a key and costs money. Our own code compares each answer with the expected rule, channels and offer, and looks for invented numbers, links and end dates.

```bash
make eval > docs/eval-results.md
```

The progress and the cost appear in the terminal, and the full report goes to the file. To run a single example, add its name from [cases.json](backend/internal/evals/cases.json):

```bash
make eval CASE=shorter
```

Claude Opus 5.6 got 12 of 12 right in all three runs so far, for about $0.21 each. See [docs/eval-results.md](docs/eval-results.md) for every answer of the last run, on 30 December 2026. It was the first one that streams the answers, as the web page does, and that checks for invented end dates. The check of the requests and two more examples came later, so this report doesn't have them.

## Architecture

| Part | What it does |
| --- | --- |
| `web` | The web page in `frontend/`, built with Vue and Tailwind. nginx serves it and passes its requests to the API |
| `api` | Go HTTP API in `backend/`, built with Echo and GORM |
| `setup` | Runs once before the API: creates the tables and adds the fake users |
| `worker` | Sends the messages in the queue. Two copies run, and share one speed limit for each channel |
| `mock-provider` | Pretends to be the SMS and email company, including its errors, delays and rate limit |
| `db` | PostgreSQL. It holds the data, the message queue and what the mock provider has sent |

The reasons behind these choices are in [DECISIONS.md](DECISIONS.md).

## Known limitations

- Every request is saved as soon as it is sent, also one that was only a try, and there is no way to delete it yet.
- When the same campaign is open in two tabs, the chat that was saved last replaces the other one.
- The Campaigns page lists only the 20 newest campaigns and requests, and the Delivery Status page the 20 campaigns that were approved last. An older one is found by its address, such as `/?campaign=12`.
- The queue is first come, first served. A small campaign that is approved after a large one waits for it.
- The fake events get older after the first start, so after a few months "the last 30 days" finds nobody. `docker compose down -v` and a new start give fresh dates, but delete everything in the database.
- The automated tests use a fake Claude API. The real Claude got the 12 example requests right in all three runs so far, but it can answer differently each time. The checks can't judge the tone, and they only find invented promises that have a number, a link or a common phrase about time.
- The API has no login, so anyone who can reach it can count people, prepare and approve campaigns, and use the credit of your Claude key. Other websites can't do that through the marketer's browser.
- If someone withdraws their consent in the milliseconds between our last check and the sending, they still get the message.
- Nobody gets the message of a campaign twice, because the mock provider recognizes a repeated key. Two campaigns with the same text are separate, so someone in both audiences gets both. With a real provider that has no such keys, a dropped connection would leave a choice between sending twice and not sending at all.
- With letters such as ş, ğ and ı, a single SMS holds only 70 characters. Our limit is 160, as the case asks, so a longer text goes out in up to 3 parts, which costs more. The app doesn't warn about that.
- The mock provider counts its limit in memory, so only one copy of it can run.
- Ports 3000, 8080 and 8081 are fixed in `docker-compose.yml`.
- The database password in `docker-compose.yml` is for local use only.
