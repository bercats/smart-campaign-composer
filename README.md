# Smart Campaign Composer

A marketer writes a brief. Claude turns it into an audience and into SMS and email copy. The marketer approves, a worker sends through a queue to a mock provider, and a dashboard shows the delivery live.

## Run

```
docker compose up --build
```

Then open http://localhost:8080. It needs Docker only: no API key and no `.env`. Without a key the app runs on a demo fake and says so in a banner.

`make down` stops it. `make reset` also drops the database, so the next start seeds 5,000 users again.

## What it does

1. **Brief.** One free-text field.
2. **Audience.** Claude returns a rule as JSON. The backend validates it against a field catalog, compiles it to parameterized SQL and shows the rule as text, the count per channel after consent, and five sample people. Parts of the brief the rule cannot express are quoted back, not guessed.
3. **Messages.** Claude streams an SMS, an email subject and a body. The backend checks them against the limits (SMS 160, subject 80, counted with the longest first name in the audience) and asks again with the reason when they fail, up to three attempts. The marketer can edit them or ask for a rewrite with a note.
4. **Approval.** One transaction changes the status and queues one message per person and channel. A person without consent gets a `skipped` row. A repeated approval changes nothing.
5. **Delivery.** The worker sends at 100 a second per channel, retries by outcome, and uses the message id as the idempotency key, so nobody gets a message twice. The dashboard follows over server-sent events.

## Architecture

![Components](docs/architecture-1%20Components.drawio.png)

Six Compose services: `db` (Postgres), `setup` (migrates and seeds once), `api`, `worker`, `mockprovider` and `web` (nginx: the Vue page, and `/api` proxied to the api). Go backend, standard library first, plain SQL with `pgx`.

- The `messages` table is the queue, claimed with `FOR UPDATE SKIP LOCKED`.
- LLM output is data: identifiers come from the catalog, values go through placeholders.
- Consent is enforced in SQL, at approval and again at send. It is never part of the rule.
- Every status change is a conditional UPDATE, so the database decides a race.

More diagrams: [campaign flow](docs/architecture-2%20Campaign%20flow.drawio.png), [state machines](docs/architecture-3%20State%20machines.drawio.png); source in `docs/architecture.drawio`.

| Where | What |
|---|---|
| [DECISIONS.md](DECISIONS.md) | Every decision: choice, reason, what was rejected, evidence. |
| [docs/API.md](docs/API.md) | The HTTP contract. |
| [docs/PLAN.md](docs/PLAN.md) | The work items and what each one found. |
| [docs/evals.md](docs/evals.md) | The eval that chose the models. |
| [ai-sessions/](ai-sessions/README.md) | Every AI session, in order. |
| [design/](design/README.md) | The Claude Design handoff, as delivered. |

## Tests and evals

```
make test
```

It checks that the locked spec tests are unchanged, then runs the Go unit and integration tests (against a throwaway Postgres) and Vitest, all in containers. The host needs Docker, make and `shasum` or `sha256sum`. It makes no call to the Claude API.

```
make eval
```

It needs `ANTHROPIC_API_KEY` and costs money: both Claude calls on 18 cases, for Haiku 5.5 and Sonnet 5.5. The results that set the defaults are in [docs/evals.md](docs/evals.md).

## LLM modes and demo scenarios

Configuration is env only; [.env.example](.env.example) lists every value.

| `LLM_PROVIDER` | Model layer |
|---|---|
| `auto` (default) | Claude when `ANTHROPIC_API_KEY` is set, the demo fake when it is not. |
| `claude` | Claude. Without a key the api does not start. |
| `fake` | The demo fake, even with a key. |

A key that is set but rejected is an error on every call, never a fallback to the fake. To use Claude, put `ANTHROPIC_API_KEY=...` in `.env` and start again. The rule call defaults to Haiku 5.5 and the copy call to Sonnet 5.5 at low effort.

The demo fake answers every brief with the same canned audience and copy. A marker at the end of the brief selects a scenario, and the banner offers all four with a ready-made brief:

| Scenario | Marker | Shows |
|---|---|---|
| Messages need a second attempt | `[demo: second attempt]` | An SMS over the limit, refused and rewritten. |
| Messages fail three times | `[demo: three failures]` | The failure after three attempts, with the last draft to edit. |
| Nobody to send to | `[demo: nobody]` | A valid rule that matches nobody. |
| Part of the brief can't be applied | `[demo: not applied]` | A part of the brief quoted as not used. |

The mock provider fails about one request in ten by default (429, 500 before and after delivery, dropped connections), so every run shows retries. It also answers some requests slowly and refuses a few recipients for good. The rates are env values.

## Health and metrics

The page reaches `/api/health` only. The rest is read inside the Compose network:

```
docker compose exec api wget -qO- http://localhost:8080/metrics
docker compose exec worker wget -qO- http://localhost:8081/metrics
docker compose exec worker wget -qO- http://localhost:8081/health
docker compose exec mockprovider wget -qO- http://localhost:8082/stats
```

`/metrics` is the Prometheus text format: LLM calls, validation failures and latency on the api; send attempts, retries, latency and queue depth on the worker. `/stats` is what the provider received, with the most deliveries any one recipient got.

The health check follows the database:

```
curl -i localhost:8080/api/health     # 200
docker compose stop db
curl -i localhost:8080/api/health     # 503
docker compose start db
```

## Known limitations

The full list is in [docs/PLAN.md](docs/PLAN.md), "Deferred and out of scope". The main ones:

- **Scheduled sending is not built.** It was the optional work item 17, and it was skipped.
- No authentication and one marketer. The app listens on `127.0.0.1` only. It refuses requests from another site, but not DNS rebinding.
- SMS length is counted in Unicode code points, not in GSM-7 or UCS-2 segments.
- One variable, `{{first_name}}`. Rules have no OR across different fields.
- One worker process: the rate limiter lives in it. Campaigns share the rate in the order their messages became due.
- Duplicate prevention depends on a provider that honours idempotency keys. A message that gave up may have been delivered: the provider can deliver and lose every answer.
- A provider that is down for more than about two minutes fails the messages in flight. There is no re-send, and no cancel once sending has started.
- No A/B variants, no content in the recipient's language (designed, not built), no frequency capping across campaigns, no unsubscribe links.
- Metrics are served and nothing scrapes them. A crashed worker restarts; an unhealthy api does not.
- The page was checked in Chromium only, at 1280 and 768 wide. Its pure rules have Vitest tests; its components do not. The email was not tested in real mail clients.
- Four shortcuts are marked in the product's code with a `shortcut:` comment: the provider's ledger is in memory, the known cities are Turkey's provinces, the menus have no arrow keys, and an eval run that is killed keeps no results.
