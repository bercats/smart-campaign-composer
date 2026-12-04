# Smart Campaign Composer

Take-home case. A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves. A worker sends through a queue to a mock provider. A dashboard shows delivery live.

- Requirements: `docs/CASE.md`
- Work order and protocols: `docs/PLAN.md`
- API shapes: `docs/API.md` (written in work item 3)
- Reasons: `DECISIONS.md`

**Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/evals.md` (item 8). Approval is idempotent and queues the rule's audience, with `skipped` rows where consent is missing, and a campaign can be cancelled before it (item 9). The mock provider keeps a ledger and fails in six ways, by rates from env whose defaults are a realistic mix (items 10 and 11). The worker claims batches with `SKIP LOCKED`, retries by outcome under the message id as the idempotency key, checks consent and length again at send, paces each channel at 100 a second, takes back stale claims and completes the campaign (item 11). The campaign carries `delivery`, counted from its messages by one query, and the events stream sends it every second until the campaign completes; the api and the worker serve `/metrics`, and their `/health` answers 503 without the database (item 12). The api refuses a `POST` or `PUT` that a browser marks as coming from another site with 403, and Compose starts a crashed worker again (the audit before item 18). The email layout is the handoff's (item 15). Scheduled sending (item 17) was skipped. The submission documents are item 18: the README, the index in `ai-sessions/README.md`, and a `DECISIONS.md` cut to about 5,200 words, whose long version is the file at commit `ab82057`. The status of every item is in `docs/PLAN.md`. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix this file in the same change.

**Frontend.** Every screen is the handoff's design, inside the campaign shell (items 14 to 16): Home, the Audience step, the Messages step, the approval dialog over it (`web/src/ApproveDialog.vue`) and the Delivery step (`web/src/DeliveryStep.vue`), which follows the stream and opens it again after an outage. Three things changed after testing and are not the handoff's (`docs/PLAN.md` item 13, "Changed after testing"): the reveal keeps its pace after the stream ends, the email has no Phone | Desktop switch, and on Messages the stepper leads back to the audience. The rules the page applies to the server's numbers are pure functions with Vitest tests (`steps.ts`, `format.ts`, `reveal.ts`, `delivery.ts`); what a screen does with them is checked in a browser, against the frames.

## Commands

```
make up           # docker compose up --build; app on http://localhost:8080
make down         # stop
make reset        # stop and drop the database volume; the next up re-seeds
make logs         # follow all services
make test         # everything: verify-spec on the host, then Go unit + integration and Vitest in containers
make spec-lock    # human only, at the red commit: lock new spec tests; refuses if a locked one changed
make verify-spec  # fail if a locked spec test changed; name the ones not locked yet
make eval         # needs ANTHROPIC_API_KEY; never part of make test
```

Metrics and the worker's health are not published to the host: `docker compose exec api wget -qO- http://localhost:8080/metrics`, and the same on `worker` with port 8081 for `/metrics` and `/health`. What the mock provider received is at `/stats` on `mockprovider`, port 8082, and in its log as the same counters, a line every two seconds while requests arrive.

Fast loop for a pure package on the host: `go test ./internal/segment/...`

Integration tests need `-tags integration` and `TEST_DATABASE_URL` pointing at a database whose name ends in `test`; the harness drops its schema. `make test` starts one.

Configuration is env only; see `.env.example`. Nothing requires a `.env` file.

The spec guard is a Claude Code hook on Edit and Write, `.claude/hooks/spec_guard.py`. It needs `python3` on the host and fails closed: if it cannot run, every Edit and Write is refused. Its tests, which also cover `make spec-lock` and `make verify-spec`: `python3 .claude/hooks/spec_guard_test.py`. `make verify-spec` needs `shasum` or `sha256sum`, which macOS and Linux ship.

## Directory map

```
cmd/api                 HTTP API and streams
cmd/worker              sender: claim, rate limit, retry, reaper
cmd/mockprovider        fake SMS and email provider
cmd/setup               runs once: migrate, seed
cmd/eval                make eval: the two Claude calls on the golden briefs; results in docs/evals/
internal/segment        rule types, field catalog, validator, compiler (no I/O)
internal/content        content validator, variable rendering, email layout (no I/O)
internal/llm            Client interface, Claude adapter, fakes, validation loop
internal/campaign       state machine, audience query, approval, materialization
internal/sender         retry policy (no I/O), claim and finalize SQL, limiter, provider client
internal/mockprovider   handlers, failure injection, delivery ledger; mountable in tests
internal/httpapi        routes, handlers, streams, health, metrics
internal/db             migrations runner; test harness (build tag integration)
migrations/             goose SQL files, embedded
web/                    Vue 3 + Vite + TypeScript
design/                 Claude Design handoff, as delivered
docs/                   case, plan, API contract, design brief, diagrams, evals
ai-sessions/            exported sessions, in order in its README.md
.claude/                settings with the spec guard hook, hooks/, agents/spec-writer.md
.github/workflows/      CI: make test on push and on pull requests
```

## Invariants

Breaking one of these is a bug even when the tests pass. The item in brackets is where it is proven.

1. LLM output is data. It never becomes SQL text: identifiers come from the catalog in `internal/segment`, values go through placeholders. [5]
2. Consent is enforced by the backend in SQL, at materialization and again at send. It is never a field of the rule. [9, 11]
3. Limits are counted in Unicode code points after variable substitution with the longest first name in the audience: SMS 160, email subject 80. The backend is the only validator. [7]
4. Only whitelisted `{{variables}}` are substituted, with a plain replacer. LLM or marketer text is never parsed as a Go template and never rendered with `v-html`. [7, 15]
5. Claude never receives recipient data. It sees the brief, the field catalog and validation feedback, and for the copy the marketer's note and the saved copy with its variables unfilled. [6, 7]
6. A campaign's status changes only through a conditional UPDATE (`WHERE status = expected`). Approval and message insertion are one transaction. Rule and content are immutable after approval. [9]
7. There is one `messages` row per (campaign, user, channel). The message id is the `Idempotency-Key` on every attempt. [2, 11]
8. The worker never holds a database lock across an HTTP call. Every finalize is fenced by `attempts`. [11]
9. Every provider request, retries included, waits on the channel limiter. Exactly one worker process runs. [11]
10. Queue timestamps (`next_attempt_at`, `locked_at`) come from the database clock. [11]
11. `docker compose up` and `make test` work with no API key and no `.env`. `make test` makes no external network call. [1, 6]
12. Spec tests listed in `spec-tests.lock`, and the lock file, are frozen. If one looks wrong, stop and tell the human. [4]

## Conventions

- Standard library first. Ask before adding a dependency. Agreed set: `pgx`, `goose`, `x/time/rate`, `anthropic-sdk-go`, `prometheus/client_golang`.
- No ORM. SQL lives in the package that owns the access.
- An interface only where there are two implementations.
- Database behaviour is tested against real Postgres (build tag `integration`), not mocks.
- Generation is started by POST. `EventSource` is only for read-only streams.
- `docs/API.md` is the contract. A change to a request, response or event shape updates it in the same change.
- `design/` is the source for look and layout. Port it; do not restyle it. The cuts and port notes in `docs/PLAN.md` item 13 are the only exceptions.
- Docs, code and UI are in English. Copy generated by Claude follows the brief's language.
- The Claude adapter never sends a `thinking` field. Depth is set by effort only (`ANTHROPIC_EFFORT_RULE`, `ANTHROPIC_EFFORT_CONTENT`), so switching models through env cannot cause a 400.

## Ponytail

The Ponytail plugin is declared in `.claude/settings.json`. Its rules are active on every prompt and are injected into subagents.

- Everything in `docs/CASE.md` and every invariant above is required. Ponytail's ladder decides how something is built, never whether it is built.
- Its one-small-test guidance does not apply to spec tests or to items with a "Spec tests" list. There the TDD protocol in `docs/PLAN.md` wins.
- Mode stays at `full`. Do not switch to `lite`, `ultra` or `off`.
- `/ponytail-review` is the single review step at the end of a session.

## Working here

- One work item from `docs/PLAN.md` per session. Read the item and restate its scope before writing code.
- Items marked TDD follow the protocol in `docs/PLAN.md`: stubs, spec tests from the `spec-writer` subagent, which has seen no implementation, red, lock, green.
- End of session: `/ponytail-review` has run, `make test` is green, the item's status is updated, `DECISIONS.md` reflects any decision made or changed with concrete evidence (test file paths, red and green commit hashes, numbers from runs), and the session is exported to `ai-sessions/`.
