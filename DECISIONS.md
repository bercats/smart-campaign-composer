# Decisions

Why the system is built the way it is. Each entry lists the options that were considered, the choice, the reason, what the choice costs, and the evidence once it exists.

Status values:

- **planned**: decided, not built yet
- **implemented**: built, evidence filled in
- **changed**: the decision moved during implementation; the entry says how and why
- **designed, not built**: thought through and left out on purpose

Requirements are in [docs/CASE.md](docs/CASE.md). The work order is in [docs/PLAN.md](docs/PLAN.md).

---

## 1. Two Claude calls

**Status:** planned

**Context.** One brief has to produce an audience rule and channel copy, and the marketer checks each.

**Options.**

- One call returning rule and copy. One round trip, but a bad rule discards good copy, and copy cannot stream while the rule is being checked.
- Two calls. Different output shapes, independent failures, a human checkpoint between them.
- An agent loop in which Claude queries counts and refines the rule. It can correct itself, but it is non-deterministic, slower and harder to test.

**Decision.** Two calls: the rule as JSON without streaming, then the copy as streamed JSON.

**Why.** The two outputs differ in shape and in how they fail. Splitting them lets each have its own schema, validator and retry loop, and lets the marketer fix the audience before any copy is written.

**Cost, and when to revisit.** Two round trips. Revisit if briefs start to need a conversation to pin down the audience.

**Evidence.** To fill.

---

## 2. Structured output and streaming of structured content

**Status:** planned

**Context.** The case asks for JSON that the backend validates, and for copy that streams onto the screen. These pull against each other.

**Options, for getting JSON.**

- Ask for JSON in the prompt. No guarantee; parse failures become their own retry class.
- Force a tool call. Not available: current models reject forced `tool_choice`.
- Structured outputs (`output_config.format`). The schema is enforced by the API and it works with streaming. It cannot express string lengths, numeric ranges or recursive schemas.

**Options, for streaming the copy.**

- Streamed JSON with per-field extraction in the backend.
- Plain text with section markers, parsed at the end. Simplest, but it is not JSON.
- Complete JSON, then animated in the UI. Not real streaming.

**Decision.** Structured outputs on both calls. The copy is streamed; the backend forwards each field's text as it arrives, then parses and validates the complete JSON. The UI treats streamed text as a draft until the `validated` event.

**Why.** It meets both requirements without weakening either. With the shape guaranteed by the API, the validators can concentrate on meaning.

**Cost, and when to revisit.** A small incremental field extractor. Text is visible before it is validated. The first request with a new schema pays a one-time compile delay.

**Evidence.** To fill: spike findings on the Go binding, text deltas and field order.

---

## 3. Segment rule language and compilation

**Status:** planned

**Context.** The case forbids running LLM output as SQL. The rule has to express the example brief: a city, an event that happened, an event that did not, a time window.

**Options.**

- Claude writes SQL. Forbidden, and unsafe.
- A nested boolean tree (all, any, not). Expressive, but recursive schemas are not supported by structured outputs, and it is harder to validate and to show to a human.
- A fixed form with one slot per known filter. Simplest, but every new filter changes the schema and the UI.
- A flat AND list drawn from a field catalog, with `in` for alternatives.

**Decision.** The flat list. Conditions are attribute checks (`eq`, `in`) and event checks (did or did not, `within_days`). The compiler takes identifiers from the catalog, passes values as placeholders, and turns event checks into `EXISTS` or `NOT EXISTS`. The audience query runs in a read-only transaction with a statement timeout.

**Why.** One catalog table drives the validator, the compiler, the JSON Schema and the prompt, so they cannot drift apart. LLM output is only ever a lookup key or a query parameter. `EXISTS` keeps each user to one row.

**Cost, and when to revisit.** No OR across different fields. Add condition groups if real briefs need them.

**Evidence.** To fill: spec tests and fuzz results.

---

## 4. Validation loop and failure classes

**Status:** planned

**Context.** Structured outputs guarantee shape, not meaning. An SMS can be valid JSON and 171 characters long.

**Options.**

- No retry; show the error.
- Retry blindly.
- Retry with the validator's message as feedback.
- Repair in code, for example truncating the SMS. This hides the problem and can cut an offer in half.

**Decision.** Up to three attempts, each retry carrying the validator's messages. Failure classes:

- Invalid content: retried.
- Truncated output (`max_tokens`): retried.
- Refusal: not retried.
- Transport errors: retried by the SDK on its own budget.

After three attempts the marketer sees a typed failure with the reasons.

**Why.** Feedback converges quickly, and the bound keeps cost and latency predictable. The system never silently rewrites copy.

**Cost, and when to revisit.** Worst case is three times the latency. The attempts are visible in the UI.

**Evidence.** To fill: loop spec tests; first-attempt valid rates from the evals.

---

## 5. Guarding against a valid but wrong audience

**Status:** planned

**Context.** A rule can pass every check and still mean the wrong thing. Sending to the wrong audience is the most expensive mistake this product can make.

**Options.**

- Trust a valid rule.
- Ask Claude to explain its rule. The explanation can disagree with the rule.
- A second model as a checker. More cost, and another output to validate.
- Deterministic guards plus the human.

**Decision.** Four guards:

- The rule carries an `unmapped` list for parts of the brief that it could not express.
- An empty condition list is rejected, since it would mean everyone.
- Enum values such as cities are checked against the database.
- The backend renders the validated rule as text and shows it with the count and sample users.

**Why.** The marketer approves what the system will do, rendered from the same data the SQL is compiled from.

**Cost, and when to revisit.** It depends on the marketer reading the summary.

**Evidence.** To fill.

---

## 6. Running and testing without an API key

**Status:** planned

**Context.** Tests must run without a key, and a reviewer should be able to run the whole system with no setup.

**Options, for the test seam.**

- A fake behind our own interface. Simple, but the Claude adapter stays untested.
- A local HTTP server replaying recorded API responses. It tests the adapter, but needs recordings.
- Both.

**Options, for choosing the mode.**

- An explicit flag only.
- Automatic by key presence, made visible.

**Decision.** Both seams, and the automatic mode:

- A scripted fake for tests, which returns exactly what the test queues.
- A demo fake for no-key mode, with scenarios selected by a marker in the brief.
- A few wire tests that replay recorded responses through the real adapter.
- `LLM_PROVIDER=auto` uses the fake when no key is set. The mode is shown in a banner and in `/health`.

**Why.** The reviewer runs one command. The scenarios make the validation loop visible without a key. A key that is set but rejected is an error, never a silent fallback.

**Cost, and when to revisit.** Demo output is canned. Recordings go stale when the API changes.

**Evidence.** To fill.

---

## 7. Models per call, chosen by eval

**Status:** planned

**Context.** Rule extraction is close to classification. The copy is short but has hard limits and is usually Turkish. The marketer feels the time to first token.

**Options.**

- One model for both calls. Simple, but it overpays or underperforms on one of them.
- A model per call, chosen by reputation.
- A model per call, chosen by measurement.

**Decision.** Model and effort are set per call from env. An eval compares Haiku 5.5, Sonnet 5.5 and Opus 5.5 on accuracy, latency and cost per campaign, and sets the defaults. Until it has run, both calls use `claude-sonnet-5-5`.

**Why.** Use the cheapest model that passes, and decide on evidence.

**Cost, and when to revisit.** The eval has to be maintained. Prices and models change; rerun it when they do.

**Evidence.** To fill: `docs/evals.md`.

---

## 8. Email: text from Claude, fixed email-safe layout

**Status:** planned

**Context.** Email needs HTML. Email clients need table layouts and inline CSS.

**Options.**

- Claude writes the HTML. Injection risk, broken markup, and nothing to validate against.
- A fixed layout authored in MJML and compiled. Worth its toolchain for many or complex layouts.
- A fixed email-safe layout delivered by the design handoff.

**Decision.** Claude returns a subject and a plain-text body. The layout comes from Claude Design: table-based, inline CSS, one column fluid up to 600px. It is embedded as an `html/template` layout with the text passed as data. The preview is the server-rendered layout in a sandboxed iframe.

**Why.** Text passed as data is escaped automatically. What is previewed is what is sent. One layout does not justify a second authoring format and a build step.

**Cost, and when to revisit.** One layout, and no rich formatting inside the body. Revisit MJML if there are several layouts or multi-column ones.

**Evidence.** To fill.

---

## 9. Limits, character counting, personalization

**Status:** planned

**Context.** SMS is limited to 160 characters and the subject to 80, and `{{first_name}}` changes the length per recipient.

**Options, for counting.**

- Bytes. Wrong for Turkish: `ş` is two bytes.
- UTF-16 units, the JavaScript default. An emoji counts as two.
- Unicode code points.
- GSM-7 and UCS-2 segments, as a real SMS provider bills. Correct, and out of scope.

**Options, for personalization.**

- Check the template's own length. Breaks for long names.
- Check with the longest first name in the audience, and assert again per recipient at send.

**Options, for substitution.**

- Go's `text/template`. It uses the same `{{ }}` delimiters, which makes marketer or LLM text a template injection.
- A plain replacer over a whitelist of variables.

**Decision.** Code points; the worst case over the audience plus a per-recipient assert; a plain replacer. The backend is the only validator, and the UI shows the server's numbers.

**Why.** One definition of length, in one place, that holds for every recipient.

**Cost, and when to revisit.** A real provider would bill a Turkish SMS over 70 UCS-2 characters as several segments. This is a stated limitation.

**Evidence.** To fill: content validator spec tests.

---

## 10. Queue: Postgres table with SKIP LOCKED

**Status:** planned

**Context.** Sending is asynchronous, at most 100 messages per second per channel.

**Options.**

| Option | Gain | Cost here |
|---|---|---|
| `messages` table with `FOR UPDATE SKIP LOCKED` | Approval and enqueue commit together; the row is both job and status; backoff is a column that survives restarts; no extra container | Polling; two updates per message; we own claim and reaper |
| River (Go library on Postgres) | Same transactional enqueue; retries, reaper and unique jobs prebuilt | A second jobs table beside `messages`; hides the retry design |
| Redis (asynq, Streams) | Push delivery, built-in retry and scheduling | Dual write: a crash between the Postgres commit and the Redis enqueue loses or orphans work, so an outbox is needed |
| A broker (RabbitMQ, NATS, Kafka) | Acks, dead-letter queues, replay; closer to what runs at very large scale | Same dual write; per-message delayed retry and per-channel rate limits are awkward; heavy for one `compose up` |

**Decision.** The `messages` table is the queue, hand-rolled.

**Why.** The spec caps throughput at 100 per second per channel, so the queue never needs more than 200 dequeues a second, and 100 per second sustained is already 8.6 million messages a day per channel. Postgres handles that. Enqueue is atomic with approval, so there is no outbox. The dashboard reads the same rows the worker writes.

**Cost, and when to revisit.** Polling, and vacuum pressure at high volume. At thousands per second, partition `messages` by day or move dispatch to a log. Move to River if owning the claim and reaper code stops being worth it.

**Evidence.** To fill.

---

## 11. Delivery semantics and duplicate prevention

**Status:** planned

**Context.** The same message must never reach the same person twice, and the provider fails in ways that hide whether it accepted a message.

**Options.**

- At most once: mark sent before sending and never retry. No duplicates, but any failure loses the message.
- At least once, with a receiver that dedupes.
- Claiming exactly once. Not possible across a network without the receiver's cooperation.

**Decision.** At least once, made effectively once by an idempotency key. The layers:

| Path to a duplicate | Guard |
|---|---|
| Double click or client retry on approve | Conditional UPDATE and insert in one transaction; UNIQUE (campaign, user, channel) |
| Two workers claim one row | `SKIP LOCKED`, with the status change in the same statement |
| Timeout or crash after the provider accepted | The message id as `Idempotency-Key` on every attempt |
| Reaper and a stalled worker both finalize | Finalize fenced by `attempts` |
| The rule matches a user twice | Event conditions compile to `EXISTS` |
| Two user rows share a phone or email | UNIQUE on `users.phone` and `users.email` |
| Approve races with an edit | `content_version` on approve; a mismatch returns 409 |

"The same message" means one (campaign, user, channel).

**Why.** Each layer closes one concrete path, and the last line of defence sits at the receiver, where the duplicate would be felt.

**Cost, and when to revisit.** The guarantee depends on the provider honouring the key. With a provider that does not, ambiguous outcomes must not be retried and are reconciled by status lookup instead. Frequency capping across campaigns is out of scope.

**Evidence.** To fill: the chaos run asserted at the provider ledger.

---

## 12. Retry policy

**Status:** planned

**Context.** The mock provider returns 429, 500 and delays. The case leaves the strategy to us.

**Options.**

- A fixed delay.
- Exponential backoff without jitter. Retries synchronize into waves.
- Exponential backoff with full jitter.

**Decision.**

- 2xx: sent.
- 429: retry, honouring `Retry-After`.
- 5xx, timeout, network error: retry with exponential backoff and full jitter.
- Any other 4xx: failed, no retry.
- Attempts exhausted: failed.

Starting values are 5 attempts, a 1 s base and a 60 s cap. The policy is a pure function that returns a delay; the delay is stored as `next_attempt_at` using the database clock.

**Why.** Classifying by outcome avoids retrying what cannot succeed. Jitter spreads retries. Storing the delay in the row makes backoff survive a restart.

**Cost, and when to revisit.** A 429 counts as an attempt, so sustained throttling can exhaust the budget. A deadline per message would be better business logic. There is no manual re-drive for failed messages.

**Evidence.** To fill: retry policy spec tests.

---

## 13. Rate limiting

**Status:** planned

**Context.** At most 100 messages per second per channel.

**Options.**

- A token bucket in the worker process.
- A bucket in Postgres or Redis. Works across replicas, at the price of a hot row or a new service.
- Lean on the provider's 429. Wasteful, and it burns attempts.

**Decision.** One `x/time/rate` limiter per channel, 100 per second, burst 1, in exactly one worker process. Every request waits on it, retries included.

**Why.** A token bucket allows rate plus burst within a window, so a strict cap needs a burst of about one. A single process keeps the limit exact without shared state.

**Cost, and when to revisit.** The worker cannot be scaled out without moving the bucket to shared storage.

**Evidence.** To fill: peak rate at the provider ledger.

---

## 14. Consent enforcement

**Status:** planned

**Context.** A user without consent for a channel never receives a message on it.

**Options.**

- Make consent part of the rule. Claude could omit it.
- Filter at materialization only. Stale if consent is revoked before the send.
- Filter at materialization and check again at send.

**Decision.** Both points, in backend SQL. Users without consent get a `skipped` row, so the audit trail shows why they received nothing.

**Why.** The rule cannot remove a filter it never contained. The second check covers a revocation between approval and send, and costs nothing because the worker loads the user anyway.

**Cost, and when to revisit.** Skipped rows take space in the queue table.

**Evidence.** To fill.

---

## 15. Campaign state machine, idempotent approval, content version

**Status:** planned

**Context.** Requests repeat and race: double clicks, client retries, two tabs.

**Options, for transitions.**

- Read the status, then write. Races.
- Lock the row, then update.
- A conditional UPDATE: `WHERE status = expected`.

**Options, for approval.**

- Two steps with an `approved` state between. A crash between them strands the campaign.
- One transaction for the status change and the message insert.

**Decision.** Conditional UPDATEs everywhere. Approval and insert are one transaction, so there is no `approved` state. Approve and save carry `content_version`; a mismatch returns 409. A repeated approve returns the same 200.

**Why.** The database decides the winner of a race. The version check guarantees that what was approved is what was previewed.

**Cost, and when to revisit.** Materialization is synchronous. That is fine for thousands of recipients. For millions it would be chunked, and an intermediate state would return.

**Evidence.** To fill: approval spec tests.

---

## 16. Rendering at send time

**Status:** planned

**Context.** Each message needs the recipient's name substituted.

**Options.**

- Render at approval and store the text per message. The exact text is auditable, but queue rows get wide and rendering happens in SQL or row by row.
- Render at send, from the immutable approved content.

**Decision.** Render at send.

**Why.** Queue rows stay narrow, materialization stays one set-based insert, and consent and length are re-checked against current user data.

**Cost, and when to revisit.** The exact text sent is not stored per message. Revisit if an audit of exact text is required.

**Evidence.** To fill.

---

## 17. Live updates and streaming transport

**Status:** planned

**Context.** Copy streams to the screen, and the dashboard is live.

**Options, for transport.**

- WebSocket. Bidirectional, which nothing here needs.
- Client polling. Simplest, but it cannot stream copy.
- Server-sent events.

**Options, for starting a generation.**

- GET with `EventSource`. It reconnects on its own, which would start a second paid Claude call.
- POST with the stream in the response body, read with `fetch`.

**Options, for the dashboard.**

- Push each change, through LISTEN/NOTIFY or events from the worker.
- A snapshot from the database every second.

**Decision.** POST with a fetch stream for generation. `EventSource` for the dashboard, fed by one aggregate query per second.

**Why.** A side effect belongs to a POST. For a read-only stream, automatic reconnect is the behaviour we want. Snapshots are stateless, so a reconnect needs no replay.

**Cost, and when to revisit.** One-second resolution, and one query per second per open dashboard.

**Evidence.** To fill.

---

## 18. Data model, migrations, seed

**Status:** planned

**Options, for migrations.**

- Init scripts in the Postgres image. They run once on an empty volume and are not migrations.
- goose, embedded in the binary and run by a one-shot service.
- golang-migrate. Equivalent, with two files per migration.

**Options, for the seed.**

- SQL with `generate_series` and `setseed`. No extra code path.
- A Go generator. More control over cohorts.

**Decision.** goose, run by `setup`. A deterministic seed of about 5,000 users, SQL first, with events dated relative to `now()` and cohorts built so the example brief returns a realistic count. Constraints (UNIQUE, CHECK) carry as many invariants as the database can express.

**Why.** Relative dates keep "the last 30 days" meaningful whenever the reviewer runs it. A constraint cannot be forgotten by a code path.

**Cost, and when to revisit.** Until submission, migrations are edited in place and the database is recreated.

**Evidence.** To fill.

---

## 19. Backend language, layout and dependencies

**Status:** planned

**Options, for the language.** The case allows Go or PHP.

- PHP. A request-per-process model; a long-lived worker and streaming responses need extra runtime pieces.
- Go. Goroutines fit a concurrent sender with a rate limiter, each service is one static binary, and streaming is plain `net/http`.

**Options, for layout.**

- One flat package.
- Packages by layer: handlers, services, repositories. A feature ends up spread across the tree.
- Packages by domain under `internal/`, with one `cmd/` directory per binary.

**Decision.** Go, with packages by domain. `cmd/api`, `cmd/worker`, `cmd/mockprovider`, `cmd/setup`; everything else under `internal/`.

Dependencies, standard library first:

- `net/http` for routing, `log/slog`, `embed`.
- `pgx` with plain SQL, no ORM.
- `goose`, `x/time/rate`, `anthropic-sdk-go`, `prometheus/client_golang`.

An interface exists only where there are two implementations.

**Why.** `internal/` is kept private by the compiler. The pure packages (segment, content, retry policy) import no I/O, so their tests need no database. The claim query and the conditional updates are the code a reviewer wants to read, and an ORM would hide them.

**Cost, and when to revisit.** Some hand-written row scanning.

**Evidence.** To fill.

---

## 20. Compose topology

**Status:** planned

**Options.**

- Migrations at API startup. Two services can race to migrate.
- A one-shot `setup` service that migrates and seeds, then exits.
- One image per binary, or one image holding all Go binaries.
- The Go API serving the built frontend, or nginx in front.
- `env_file: .env`, or `environment:` with defaults.

**Decision.** Six services: `db`, `setup`, `api`, `worker`, `mockprovider`, `web`. One Go image; services differ by command. nginx serves the SPA and proxies `/api`. The key is passed as `${ANTHROPIC_API_KEY:-}`.

**Why.**

- `depends_on` alone orders start, not readiness, so `api` and `worker` wait for `db` to be healthy and `setup` to complete.
- One origin means no CORS.
- `env_file` fails when the file is missing, which is the reviewer's situation.

**Cost, and when to revisit.** nginx needs buffering off for streams. The API serving the frontend would remove one container.

**Evidence.** To fill: the clean-clone run.

---

## 21. Frontend: contract first, design handoff, review gate

**Status:** planned

**Context.** The UI is designed in Claude Design and implemented by Claude Code.

**Options.**

- Design freely, then bend the API to fit.
- Build the UI directly, with no design.
- Write the contract and a design brief first, design against them, and review the handoff before building.

**Decision.** The third. `docs/API.md` and `docs/DESIGN_BRIEF.md` come early. The handoff is reviewed against them with three possible verdicts: accept, revise in Claude Design, or change the plan or contract. Then:

- The UI is a projection of the server-side campaign status: two routes, no client store.
- Styling follows the handoff as delivered.
- The backend is the only validator.

**Why.** A design made against real fields and real states needs no rework. The review gate catches a mismatch before any Vue code depends on it. Server-driven steps make a refresh restore the right screen.

**Cost, and when to revisit.** The frontend starts later. The skeleton's bare page is the fallback if the handoff is late.

**Evidence.** To fill: the review verdict and its reasons.

---

## 22. Testing strategy

**Status:** planned

**Options, for scope.**

- Tests after the code.
- TDD everywhere. Slow, and it puts tests on code that will be thrown away.
- Red-first on the parts where a bug is costly.

**Options, for enforcement.**

- A hook that blocks every test file. It also blocks ordinary tests, and a shell command walks past it.
- A checksum lock on spec tests, plus a hook scoped to locked files.
- Nothing.

**Decision.** Red-first on six parts: segment validator and compiler, LLM validation loop, content validator, idempotent approval, retry policy, duplicate prevention. Spec tests are written from the contract by a subagent that has seen no implementation, reviewed, seen failing, locked by checksum, and frozen during implementation.

Supporting choices:

- Database behaviour is tested against real Postgres.
- `make test` runs in containers.
- Compiler tests assert properties, not SQL strings.
- Delivery guarantees are asserted at the mock provider's ledger.

**Why.** An author who has not seen the implementation cannot write tests that mirror its bugs. Red-then-green commits show how AI output was verified.

**Cost, and when to revisit.** A spec test can be wrong; the fix is a separate, approved commit. The lock is tamper-evident, not tamper-proof.

**Evidence.** To fill: the red and green commits per part.

---

## 23. Scheduled sending

**Status:** planned, optional

**Options.**

- A scheduler service or cron.
- Delayed jobs in a broker.
- An initial `next_attempt_at` in the future.

**Decision.** The third: `send_at` on approval sets `next_attempt_at`.

**Why.** The queue already refuses to claim a row before its time, so scheduling needs no new component.

**Cost, and when to revisit.** No cancelling of a scheduled campaign, and no recipient time zones.

**Evidence.** To fill.

---

## 24. Content in the recipient's language

**Status:** designed, not built

**Design.**

- `users.language`, and the audience step reports the languages present.
- The primary variant is generated from the brief. Other languages are localized from it by the same content call with a language parameter, each with its own validation loop and stream.
- Approval requires every variant to be valid, and `content_version` covers all of them.
- The worker picks the variant for the recipient's language and falls back to the primary.

**Why not built.** It widens the schema, the content call, the validator, the preview and the worker. A solid core flow came first, and no part of the core was shaped around it.

**What it would also need.** A way for the marketer to approve text they cannot read, and decisions on right-to-left scripts and on SMS length in non-Latin scripts.

---

## 25. Out of scope and known limitations

**Status:** planned

The running list is in [docs/PLAN.md](docs/PLAN.md) under "Deferred and out of scope", and the README repeats it at submission. The main items:

- No authentication; one marketer.
- No A/B variants.
- No frequency capping across campaigns.
- SMS length in code points, not GSM-7 or UCS-2 segments.
- One worker process.
- A provider that honours idempotency keys is assumed.
