# Plan

Work order for the Smart Campaign Composer case.

- Requirements: [CASE.md](CASE.md)
- Reasons for each decision: [../DECISIONS.md](../DECISIONS.md)
- Rules that hold across all items: [../CLAUDE.md](../CLAUDE.md)

Due on the night of Fri 4 Dec 2026 (case shared 27 Nov, 7 days). That is the official deadline.

## How to use this file

- One work item per session. Start a new session and name the item.
- Items are listed in the default order. "Tracks and gates" says which ones can move.
- Update the Status column when an item starts and when it ends.
- Items above the cut line are the core. Below it, item 17 is optional and item 18 is mandatory.

## Overview

| # | Item | TDD | Size | Status |
|---|---|---|---|---|
| 1 | Walking skeleton | no | L | done |
| 2 | Schema, migrations, seed | no | M | done |
| 3 | API contract and design brief | no | M | done |
| 4 | Verification rails: spec-test lock, hook, CI | no | S | done |
| 5 | Segment rule and audience | yes | M | done |
| 6 | LLM layer and validation loop | yes | L | done |
| 7 | Content: validator, generation, editing | yes | L | done |
| 8 | Evals and model defaults | no | M | done |
| 9 | Approval and materialization | yes | M | done |
| 10 | Mock provider | no | M | done |
| 11 | Worker | yes | L | done |
| 12 | Dashboard stream, metrics, health | no | S | done |
| 13 | Design handoff review | no | S | done |
| 14 | Frontend: foundation, brief, audience | no | M | done |
| 15 | Frontend: content screen and email layout | no | L | done |
| 16 | Frontend: approval, dashboard, states | no | M | done |
| | **Cut line: core complete** | | | |
| 17 | Scheduled sending (optional) | no | S | skipped |
| 18 | Submission (mandatory) | no | M | done |

## Tracks and gates

- **Backend track:** items 4 to 12. Items 10 and 11 depend only on item 2 and can be pulled ahead if the LLM items stall.
- **Design track:** item 3, then the Claude Design session, then item 13, then items 14 to 16.
- **Item 3 has no code dependency.** It can run in parallel with items 1 and 2 so the Design session starts sooner.
- **A frontend item needs two things:** item 13 passed, and the endpoints it calls serving the shapes in `docs/API.md`. The logic behind them does not have to be final, because the demo fake (item 6) can produce every state.
- **Until item 14,** every backend item keeps the skeleton's bare page able to complete the flow. From item 14 on that is `web/src/BareSteps.vue`, until items 15 and 16 replace it.
- **Fallback:** if item 13 has not passed by the evening of Wed 2 Dec, ship the bare page with minimal hand styling and say so in the README.

## Session protocol

1. **Start.** The agent reads `CLAUDE.md`, the work item, and the `DECISIONS.md` entries the item touches.
2. **Before code.** The agent restates the item's scope and asks about anything unclear.
3. **During.** Items marked TDD follow the protocol below.
4. **End.** All of these hold:
   - `/ponytail-review` has run on the session's changes. It is the single review step.
   - `make test` is green.
   - The Status column is updated.
   - `DECISIONS.md` is amended if a decision was made or changed. Evidence the item produced is filled in, and it is concrete: test file paths, red and green commit hashes, numbers from runs.
   - `docs/API.md` is updated if a request, response or event shape changed.
   - Anything postponed is added to "Deferred and out of scope".
   - The session is exported to `ai-sessions/NN-title.md` with `python3 ai-sessions/render.py`, which removes keys and personal data. Read the page before committing it.
   - The work is committed and merged to `main`, so the next session's worktree has it.

## TDD protocol

Applies to six parts: segment validator and compiler, LLM validation loop, content validator, idempotent approval, retry policy, duplicate prevention.

1. **Types and stubs.** Exported types and function signatures, with doc comments that state the contract. Stub bodies return zero values and `ErrNotImplemented`, so each test fails on its own assertion. You review them; they are the spec.
2. **Spec tests.** The `spec-writer` subagent (item 4) writes `*_spec_test.go`. It receives only the doc comments, the item's "Spec tests" list and the relevant lines of the case. It has seen no implementation.
3. **Red.** You review the tests for coverage and correctness, run them, and see each one fail on an assertion. A compile error or a panic does not count.
4. **Lock.** `make spec-lock`, then commit the tests and the lock alone, for example `test(segment): spec tests (red)`.
5. **Green.** Implement without touching locked tests. If a locked test looks wrong, the agent stops and explains. You decide. A fix is its own commit with the reason in the message, followed by a new lock: you delete the test's line from `spec-tests.lock` by hand, then run `make spec-lock`, which refuses while a locked test differs from its checksum.
6. **Verify.** `make test`, which runs `verify-spec` first. Commit, for example `feat(segment): compiler (green)`.

Ordinary tests, in `*_test.go` files without `_spec`, can be added or changed at any time.

## Work items

### 1. Walking skeleton

**Goal.** Every component exists and talks to the next under `docker compose up`, with fake logic everywhere. The point is to find integration problems (Compose ordering, nginx buffering, the build pipeline) on day one.

**Build.**

- Go module with four binaries: `cmd/api`, `cmd/worker`, `cmd/mockprovider`, `cmd/setup`.
- Compose services: `db` with a healthcheck, `setup` (runs once and exits), `api`, `worker`, `mockprovider`, `web`. `api` and `worker` wait for `db` to be healthy and `setup` to complete.
- One multi-stage Dockerfile for all Go binaries, and one for `web` (Node build, nginx runtime).
- nginx serves the SPA with history fallback and proxies `/api/` to `api`, with buffering off for streams.
- Database: goose wired into `setup`, one minimal migration with only the columns the skeleton uses, about 20 seeded users.
- API on the standard library router:
  - create a campaign
  - derive the audience (hardcoded rule, counts all users)
  - generate content (hardcoded text, streamed in chunks with a delay)
  - approve (insert message rows)
  - get a campaign, list campaigns
  - campaign events (a snapshot each second)
  - health
- Worker: select pending rows, POST to the mock provider, mark sent. No lock safety, limiter or retries yet.
- Mock provider: accepts `/sms` and `/email` and returns 200.
- Web: Vue 3 + Vite + TypeScript scaffold with two routes, `/` and `/campaigns/:id`. One unstyled page renders the step given by the campaign's status. Content is read with `fetch` and a stream reader, events with `EventSource`.
- `Makefile` (`up`, `down`, `reset`, `logs`, `test`), `.env.example`, and a README stub with the one command.
- One Go test and one Vitest test, both run in containers by `make test`.

**Done when.**

- On a fresh clone with no `.env`, `docker compose up --build` brings everything up and `http://localhost:8080` loads.
- Submitting a brief shows a count. Content arrives chunk by chunk, not in one lump. Approving drives every message to sent on the live counters.
- Refreshing the page at any step restores that step.
- `make test` passes on a host that has only Docker and make.
- `/health` answers on api, worker and mock provider.

**Not in this item.** Validation, real Claude calls, consent, retries, rate limiting, styling.

### 2. Schema, migrations, seed

**Goal.** The final data model, with the invariants enforced by constraints wherever the database can do it.

**Build.**

- `users`: `first_name` NOT NULL, `email` and `phone` UNIQUE, `city`, `sms_consent`, `email_consent`.
- `events`: user, type (CHECK against the known types), `occurred_at`. Index on (user, type, occurred_at).
- `campaigns`: `brief`, `status` (CHECK), `rule` jsonb, `content` jsonb (one variant: `sms`, `email_subject`, `email_body`), `content_version`, timestamps.
- `messages`: campaign, user, `channel` (CHECK), `status` (CHECK), `attempts`, `next_attempt_at`, `locked_at`, `last_error`, `sent_at`.
  - UNIQUE (campaign, user, channel).
  - Partial index on (channel, next_attempt_at) for rows waiting to be claimed.
  - Index on (campaign, channel, status) for the dashboard.
- Campaign statuses: `draft`, `audience_ready`, `content_ready`, `sending`, `completed`, `cancelled`.
- Message statuses: `pending`, `sending`, `retry`, `sent`, `failed`, `skipped`.
- Seed: about 5,000 users with events dated relative to `now()`, deterministic.
  - The case's example brief matches a few hundred users with mixed consent.
  - Some users lack consent on one or both channels.
  - Some users have the longest realistic first names.
  - Prefer a SQL seed (`generate_series`, `setseed`). Use Go only if the cohorts get awkward.
- `setup`: migrate, then seed only if `users` is empty.
- Integration test harness: build tag `integration`, `TEST_DATABASE_URL`, and a helper that truncates the tables and loads a small fixture. `make test` starts a throwaway Postgres. Without a database these tests fail; they do not skip.

**Tests (ordinary).**

- The database rejects a second (campaign, user, channel) row, an unknown status, and a duplicate email or phone.
- Running `setup` twice changes nothing.
- The example-brief cohort is not empty.
- The skeleton's status changes, which item 1 could only check by hand: a repeated audience or approve call answers 409 and adds no rows. Item 9 replaces this test with its spec tests.

**Done when.** `make reset && make up` yields a seeded database, and `make test` runs unit and integration tests.

**Note.** Nothing is deployed, so until submission migrations are edited in place and the database is recreated with `make reset`.

### 3. API contract and design brief

**Goal.** Give Claude Design what it needs to design against the real data and states, and fix the shapes on which frontend and backend meet.

Docs only. If this item finishes before item 1, the skeleton follows the contract. If not, this item lists the differences, and the items that own each endpoint apply them.

**Build: `docs/API.md`.**

- Conventions: base path, JSON, time format, error envelope, status codes.
- The campaign resource and a state table: status, meaning, UI step, allowed actions.
- Every endpoint with request and response examples: create, list, get, derive audience, generate content, save edited content, approve, cancel, events, email preview, health.
- Content-stream events and their order: attempt started, thinking, field delta, invalid (with the problems, retrying), validated (final content, lengths, version), failed.
- Dashboard snapshot: per-channel counts by status, send rate, failures by reason, completion.
- Shapes for:
  - a rule: conditions, `unmapped`, readable description, counts per channel, sample users
  - a validation problem: field, code, message, limit, actual
  - a 409: the current state

**Build: `docs/DESIGN_BRIEF.md`.**

- The product in a few sentences, the marketer, the five steps.
- Screens: campaign list and new brief, audience, content, approval, dashboard.
- For each screen: the data shown (by API field name), the actions, and every state.
- States that must have a frame:
  - streaming
  - thinking, before the first token
  - validation error with a retry indicator (attempt 2 of 3)
  - failure after three attempts
  - zero audience
  - `unmapped` warning
  - 409 conflict on approve or save
  - dashboard with retries, failures by reason, and skipped (no consent)
  - completed
  - loading, empty list, not found
  - mock LLM banner
- Real sample data: the case's Turkish brief, a sample SMS and email in Turkish with `{{first_name}}`, realistic counts.
- Email layout requirements: table layout, inline CSS, a single column fluid up to 600px (`width:100%; max-width:600px`), system fonts, no script, no required images, placeholders for subject and body paragraphs.
- Constraints: Vue 3 single-page app, English UI, desktop first and usable at tablet width, visible focus and sufficient contrast, nothing that needs data the API lacks.
- What we want back: one frame per screen and state, the design tokens listed, self-contained assets, and the email layout as a standalone HTML file.

**Done when.**

- You can paste the brief into Claude Design without adding explanations.
- Every state in the flow diagram appears in both documents.
- The contract and the skeleton's routes agree, or the differences are listed.

**Decided: concurrent generation uses a lease.** `POST /campaigns/{id}/content` checks the status, streams, and saves only at the end, so two tabs or a double click could each start a paid Claude call, and the slower one would fail its save or overwrite the other. A `generating` status was considered and rejected: it is a lock dressed as a business state, and a crashed or abandoned stream would leave the campaign stuck there. A lease is a lock with a timer. `docs/API.md` writes it down:

- A `generating_until` column, taken by a conditional UPDATE (`WHERE status IN ('audience_ready', 'content_ready') AND (generating_until IS NULL OR generating_until < now())`, database clock). The same claim pattern as `messages.locked_at`.
- Released on success, on failure and when the client disconnects. After a crash it expires on its own.
- The save is fenced by the lease, so a stale stream cannot overwrite a newer one.
- The campaign resource exposes `generating: true` while a lease is live. The status table does not change.
- A second POST while one runs gets 409 with the current campaign, and the UI shows "generating in another tab".

Item 7 builds it, column included, since it owns the endpoint and regeneration.

**Outcome.** The screens were agreed one at a time before either document was written; the reasons are in `DECISIONS.md` rows 28 to 34. Where that changed a later item, the item's text below was changed with it. `docs/API.md` ends with the list of differences from the skeleton and the item that applies each. Three things differ from the lists above: there is no `thinking` event, a rule that matches nobody does not cancel the campaign, and scheduled sending is in neither document.

**After this item.** You run the Claude Design session. Its share link goes into `ai-sessions/`. The handoff goes into `design/` as delivered.

### 4. Verification rails: spec-test lock, hook, CI

**Goal.** Make the red-first protocol enforceable before the first TDD item, and run the tests on every push.

**Build.**

- `spec-tests.lock`: the SHA-256 of every locked `*_spec_test.go`.
- `make spec-lock` adds entries for new spec tests. It runs `verify-spec` first, so it refuses while a locked file differs from its checksum. You run it at the red commit.
- `make verify-spec` fails if a locked file differs from its checksum, and names spec tests that are not locked yet without failing. `make test` runs it first.
- A Claude Code hook (PreToolUse on Edit and Write) that refuses to modify the lock file or any spec test listed in it. Its message tells the agent to stop and ask. Spec tests not yet in the lock stay editable.
- The `spec-writer` subagent definition, `.claude/agents/spec-writer.md`, for step 2 of the TDD protocol. It writes only `*_spec_test.go` files, from the doc comments, the item's "Spec tests" list and the relevant lines of the case. It repeats the testing override from `CLAUDE.md`, because Ponytail's rules are injected into subagents too: the "Spec tests" list is the scope, and Ponytail's one-small-test guidance does not apply.
- CI on the repository host that runs `make test` on push and on pull requests.

**Done when.**

- An Edit to a locked spec test is refused in a normal session.
- A locked spec test changed through the shell makes `make test` fail.
- A new, unlocked spec test can still be written.
- The `spec-writer` subagent loads in a new session, and its definition states the testing override.
- CI is green.

**Notes.**

- Write the hook with the `update-config` skill and check its format against the current Claude Code docs. It goes into the existing `.claude/settings.json`, next to the Ponytail plugin declaration.
- Do not assume `jq` is installed.
- The guard is tamper-evident, not tamper-proof: a rewritten lock file shows in the diff.

### 5. Segment rule and audience (TDD)

**Goal.** Turn a rule into a safe audience query, and show the marketer what the rule means.

**Build.**

- `internal/segment`, with no I/O:
  - Rule types: a flat AND list of conditions, plus `unmapped` for parts of the brief that could not be expressed.
  - Field catalog, one table: field, column, value type, allowed operators, allowed values or range. Start with `city` (`eq`, `in`) and the events `add_to_cart` and `purchase` (did or did not, `within_days`). Add a field only when a brief needs it.
  - `Validate` returns every problem as a typed error, worded so it can be sent back to Claude.
  - `Compile` returns SQL text and arguments. Identifiers come from the catalog, values are placeholders, and event conditions become `EXISTS` or `NOT EXISTS`.
  - `Describe` returns readable text for the UI.
  - `Schema` returns the JSON Schema for Claude, generated from the catalog.
- Enum values such as cities are checked against the values present in the database.
- Audience query: the count per channel after consent, and five sample users. It runs in a read-only transaction with a statement timeout. Until approval it runs on every response that carries the campaign; nothing is stored.
- `POST /campaigns/{id}/audience` stores the validated rule and moves the campaign from `draft` to `audience_ready`. It can be called again from `draft`, `audience_ready` and `content_ready`, optionally with an edited brief. From `content_ready` it discards the content. On an error nothing is saved. Until item 6 it uses a canned rule.
- The error envelope and the problem shape from `docs/API.md` replace the skeleton's `{"error": "text"}`.

**Spec tests.**

- Unit:
  - Valid rules compile.
  - Each rejection returns the right typed error: unknown field, operator not allowed for the field, wrong value type, value outside the allowed set, days out of range, empty condition list, too many conditions.
  - No value from the rule appears in the SQL text.
  - The placeholder count equals the argument count.
  - Hostile strings such as `'; DROP TABLE users; --` stay in the arguments.
- Integration, on a fixture with known users:
  - Each condition type returns exactly the expected ids, including negation and the day boundary.
  - A user with several matching events appears once.
  - The consent filter is applied per channel.
- Fuzz: for any input, the rule is either refused by `Validate` or compiled to SQL of the expected shape.

**Done when.** The example rule returns the seeded cohort's count, and the spec tests are green and unchanged since the red commit.

### 6. LLM layer and validation loop (TDD)

**Goal.** Claude's output becomes trusted input or a clear error, with or without an API key.

**Spike first** (about 30 minutes, needs a key, use the `claude-api` skill). Confirm in the Go SDK:

- the `output_config.format` binding
- that JSON arrives as text deltas when streaming
- the order in which fields arrive

Record the findings in `DECISIONS.md` entry 2.

**Build.**

- `internal/llm`:
  - `Client` interface with two methods: generate a rule, stream content.
  - Claude adapter on the official Go SDK, with structured outputs and typed errors for transport failure, refusal and truncation.
  - Model and effort per call from env: `ANTHROPIC_MODEL_RULE`, `ANTHROPIC_MODEL_CONTENT`, `ANTHROPIC_EFFORT_RULE`, `ANTHROPIC_EFFORT_CONTENT`. Provisional default until item 8: `claude-sonnet-5-5` for both calls. The adapter never sends a `thinking` field; depth is set by effort only, so a model switched through env cannot cause a 400.
  - Demo fake for no-key mode: plausible canned output with delays. A marker in the brief selects a scenario: invalid then valid, three failures, zero audience, unmapped warning. `/health` lists the scenarios as a label and a ready-made brief, for the demo banner's menu.
  - Scripted fake for tests: returns exactly what the test queues.
- Validation loop: call, parse, validate, retry with the validator's messages as feedback. After three attempts it returns a typed failure that lists the reasons. A truncated reply (`max_tokens`) counts as an attempt and is retried once with a larger `max_tokens` (start with double); a second truncation fails at once. Transport retries stay in the SDK and do not consume attempts.
- The rule prompt is built from the segment catalog. The brief is passed as delimited data.
- No recipient data is sent. The `Client` methods take only the brief, the catalog and feedback, which is what enforces it.
- Mode: `LLM_PROVIDER=auto|claude|fake`, where `auto` means the fake when no key is set. `/health` reports the mode. A key that is set but rejected is an error, never a silent fallback.
- Rule generation is wired into the audience endpoint.
- Adapter wire tests (ordinary; they need one recording run with a key): replay recorded API responses through the real adapter with `httptest`. Cases: normal, refusal, truncated, 429 then success. Each case also asserts that the request body has no `thinking` field.

**Spec tests, on the scripted fake.**

- Valid on the first attempt.
- Invalid then valid, and the second call's feedback contains the validator's message.
- Three invalid attempts return a failure that lists each reason.
- A refusal is not retried.
- Truncated output is retried once, and the retry asks for a larger `max_tokens`.
- A second truncation returns a failure, with attempts left or not.
- A transport error surfaces without consuming an attempt.
- Cancelling the context stops the loop.

**Done when.**

- With a key, the example brief yields the expected rule.
- Without a key, the flow completes and each scenario marker produces its state.
- The spec tests are green.

### 7. Content: validator, generation, editing (TDD)

**Goal.** Streamed copy that fits the channel limits for every recipient.

**Build.**

- `internal/content`, with no I/O:
  - Content: `sms`, `email_subject`, `email_body` (plain text, paragraphs separated by blank lines).
  - `Validate(content, longestFirstName)` returns every problem. Rules: lengths in Unicode code points after substitution (SMS 160, subject 80); only whitelisted variables, starting with `{{first_name}}`; no malformed braces; no empty field.
  - `Render(text, user)`: a plain replacer over the whitelist. Never a Go template.
  - Email layout: a placeholder `html/template` file with the text passed as data. Item 15 replaces it with the layout from the handoff.
- Incremental field extractor: turns the streamed JSON text into per-field deltas. The spike of item 6 saw deltas cut inside a key, inside `{{first_name}}` and down to one letter. It saw no JSON escape split in two, and nothing rules one out, so the extractor takes that as well.
- The content loop: the policy of `llm.Rule` (item 6) for the copy, with the `attempt` and `invalid` events. Take the shared part out of `Rule` so both calls run one loop; the locked tests in `internal/llm/rule_spec_test.go` keep guarding it. `ContentRequest` gains the note.
- The content endpoint calls `Client.StreamContent`. Until then it streams the skeleton's canned text, and the demo fake's two message scenarios ("Messages need a second attempt", "Messages fail three times") reach the screen here. The first version of the content prompt is in `internal/llm/claude.go`.
- `POST /campaigns/{id}/content`, with an optional note for a regeneration. It streams the events defined in `docs/API.md`, stores the validated content, and moves the campaign from `audience_ready` to `content_ready`. It can be called again in `content_ready`.
- The generation lease from item 3: one generation per campaign at a time, a second POST answers 409. While it is live, deriving the audience and saving content answer 409 too.
- `PUT /campaigns/{id}/content` saves a manual edit and increments `content_version`. An invalid edit is refused with every problem and nothing is saved. It is allowed in `audience_ready` too, so the last draft of a failed generation can be fixed by hand.
- `POST /campaigns/{id}/content/check`: the same validation with nothing saved, for the editor's counters.
- A campaign with nobody reachable answers 409 `audience_empty` on all three.
- Email preview endpoint: the layout rendered with a sample user.
- The longest first name comes from the campaign's audience.

**Spec tests.**

- Boundaries at 160 and 161, and at 80 and 81, with and without variables.
- Turkish letters and emoji count as one each.
- Unknown variable; malformed braces; a variable in the subject; an empty field.
- All problems are reported together.
- `Render` replaces only whitelisted variables and leaves everything else as it is, including `{{.Foo}}` and `<script>`.

**Done when.**

- Generation streams field by field.
- An over-length draft causes a visible retry and ends valid or as a clear error.
- A second generation started while one runs answers 409, and a lease left by a killed stream expires.
- Saving 161 characters is rejected by the server.
- The spec tests are green.

**Outcome.** Built as listed. The evidence is in `DECISIONS.md` entries 2, 4, 9 and 15 and rows 27, 31 and 33. Decided while building, each written into `docs/API.md`:

- A variable in the subject is allowed, and it counts towards the 80.
- Any brace that is part of no variable is `malformed_variable`, and `{{ first_name }}` with its spaces is an unknown variable.
- A line break in the subject is not refused (see "Deferred and out of scope").
- `content_version` also goes up when the audience is derived, so an edit checked against the old audience is stale.
- A generation gives up after 2 minutes and its lease lasts 2 minutes 15 seconds.
- A regeneration gave Claude the brief and the note, not the current messages. Changed before item 8: with a note it gives the saved messages too, so "Shorter" shortens them and a saved edit is kept (`DECISIONS.md` row 35).
- A generation carried no `content_version`, so a tab that had not shown an edit saved in another tab could generate over it. Changed before item 8: it carries the version its tab shows, required as on a save, and answers 409 `stale_version` from an old one (`DECISIONS.md` row 27).

### 8. Evals and model defaults

**Goal.** Choose the default model for each call on evidence, and show that the prompts work on more than one brief.

Needs an API key. Never part of `make test`. Use the eval guide in the `claude-api` skill.

**Build.**

- About 12 golden briefs with expected rules:
  - Turkish and English
  - negation
  - relative dates
  - several cities
  - an unsupported request, which expects `unmapped`
  - an instruction injected into the brief
  - a garbage brief
- `make eval` runs every brief against Haiku 5.5 and Sonnet 5.5, three repeats each, for both calls. Opus 5.5 was in this list and was taken out on 2026-12-01, before the first run: it is more than these two calls need, and at twice Sonnet's price it would not become a default whatever it scored.
- Measures:
  - **Rule accuracy:** the normalized rule equals the expected one; `unmapped` is raised when expected; first-attempt valid rate.
  - **Content accuracy:** first-attempt valid rate; the language matches the brief; the offer is present; no invented link or number.
  - **Latency:** time to first token and total, median and p95.
  - **Cost per campaign:** tokens times list price.
- Tone is read side by side by you. There is no LLM judge.
- If effort matters for the winner, compare two effort levels for it.

**Output.**

- A results table in `docs/evals.md` with the date and the model ids.
- The chosen defaults in the config and in `.env.example`.
- The reasoning in `DECISIONS.md` entry 7.

**Done when.** The table exists, the defaults are set from it, and any prompt change it caused is noted with before and after numbers.

**Outcome (2026-12-01).** The eval ran: 18 cases, two models, three repeats, then the rule call again with ten. $3.44 in all. The numbers are in `docs/evals.md`.

- **The copy call:** Sonnet 5.5 at low effort. Haiku 5.5 lost the marketer's edit on a regeneration in 2 of 3 repeats.
- **The rule call:** Haiku 5.5 at its own effort. With the changed prompt both models passed 160 of 160 at ten repeats, and Haiku 5.5 costs a seventeenth.
- **One prompt change:** a district is quoted and the rule has its city. Before, both models failed that case in every repeat, 0 of 3, and after it 3 of 3 and 10 of 10. The "not applied" warning now says the audience is wider than the part describes.
- **What differs from the list above:** Opus 5.5 is not run. There are 18 cases, with two regenerations with a note and one brief that addresses everyone among them. The rule call's default was set on ten repeats, not three. The harness has a spending limit, `-max-usd`.

### 9. Approval and materialization (TDD)

**Goal.** Approving once or twenty times produces exactly one set of messages, for exactly the content that was approved.

**Build.**

- `POST /campaigns/{id}/approve` carries `content_version`.
- One transaction:
  1. A conditional UPDATE from `content_ready` to `sending`, with the version check. It sets `approved_at`.
  2. `INSERT … SELECT` from the compiled rule for both channels, as `pending` or `skipped` by consent, with `ON CONFLICT DO NOTHING`.
- If no `pending` row would be inserted, the transaction rolls back and the answer is 409 `audience_empty`.
- The first call and any repeat return 200 with the campaign. `status` and `delivery` move as sending progresses, so repeats are the same campaign, not the same bytes.
- From approval on, the campaign's `audience` is read from its message rows.
- A stale version or a wrong state returns 409 with the current state.
- Rule and content are immutable from `sending` onward.
- `POST /campaigns/{id}/cancel` moves `draft`, `audience_ready` or `content_ready` to `cancelled` with the same conditional UPDATE. It is refused from `sending` onward.

**Spec tests, integration through HTTP.**

- Twenty concurrent approvals: one transition, a row count equal to audience times channels, and every response a 200 for the same campaign and `content_version`.
- Concurrent approve and cancel: exactly one wins, and the other gets 409.
- A stale version returns 409 and creates no rows.
- Approval from `draft` or `audience_ready` returns 409.
- Users without consent get `skipped` rows.
- Approval after completion is a no-op 200.
- A user matched through several events gets one row per channel.

**From item 7.** `content_version` goes up on every save and every time the audience is derived. Approve carries it, and the campaign's `lengths` are those of the saved content. A generation that is still running when approval lands saves nothing (`campaign.SaveGenerated` checks the status), so approval needs no look at the lease.

**From item 5.** Until this item, approval queues every user while `audience` shows the rule's count. `campaign.CountAudience` and `segment.Compile` are what materialization builds on. If a spec file goes into `internal/campaign`, tell the spec-writer that the locked `audience_spec_test.go` there already declares `days30`, `inIstanbul`, `cartIn30`, `noCartIn30`, `purchaseIn30`, `noPurchaseIn30`, `ruleBrief`, `ruleIstanbul`, `ruleOnlyCan`, `ruleOnlyZeynep`, `ruleNoPurchase` and `ruleNobody`.

**Done when.** The spec tests are green, and a double click on the bare page is harmless.

**Outcome.** Built as listed. The evidence is in `DECISIONS.md` entries 11, 15 and 22 and rows 14 and 29. Decided while building, each written into `docs/API.md`:

- An approved campaign answers 409 `stale_version` to an approval that carries another version than the one it was approved with.
- A draft, an `audience_ready` and a cancelled campaign answer `wrong_status` whatever version the request carries: the status decides before the version.
- `audience_empty` rolls the whole approval back. No row is kept, not even a skipped one.
- `campaign.Approve` is idempotent itself, so the handler decides nothing about a repeat. `ErrAudienceEmpty` is an `ErrConflict`.
- Cancel on a cancelled campaign is a 200, from one UPDATE whose condition includes `cancelled`.
- After approval the sample is the five recipients with the lowest ids. A person's consent flags come from their message rows, and name and city from `users` as they are now.
- `campaigns.approved_at` has a CHECK: it is set exactly when the status is `sending` or `completed`. The migration is edited in place, so a database from before this item needs `make reset`.
- The bare page sends the version it shows. It has no cancel button; the screen for that is item 16.

### 10. Mock provider

**Goal.** A provider realistic enough to break a naive sender, and exact enough to be the test oracle.

**Build.**

- `POST /sms` and `POST /email`. `Idempotency-Key` is required. A repeated key replays the original result and is counted as a suppressed duplicate.
- Failure modes, with rates from env and deterministic under a seed:
  - 429 with `Retry-After`
  - 500 before processing
  - 500 or a dropped connection after the delivery is recorded
  - added latency
  - 400 for an invalid recipient
- It enforces its own 100 per second per channel and answers 429 above that.
- A ledger of deliveries by key and by recipient.
- `GET /stats`: delivered, suppressed duplicates, peak per second per channel.
- `POST /reset` for tests.
- Exposed as an `http.Handler`, so tests mount it in process.
- From item 7: the worker posts `{to, text}` to `/sms` and `{to, subject, html}` to `/email`, both already rendered for the recipient.

**Tests (ordinary).** Each failure mode, dedupe by key, rate enforcement, stats.

**Done when.** With failures switched on, the skeleton's naive worker visibly leaves messages unsent, and the stats endpoint shows what happened.

### 11. Worker (TDD)

**Goal.** Every eligible message is delivered at most once according to the provider's ledger, within the rate cap, despite failures and crashes.

**Build.**

- Retry policy as a pure function from (outcome, attempt) to one of: sent, retry after a delay, failed.
  - 2xx is sent.
  - 429 retries and honours `Retry-After`.
  - 5xx, timeout and network error retry with exponential backoff and full jitter.
  - Any other 4xx fails.
  - Exhausted attempts fail.
  - Starting values: 5 attempts, base 1 s, cap 60 s. The attempts became 8 on 2026-12-02 (decision 12).
- Claim, per channel: one statement moves a batch to `sending` with `SKIP LOCKED`, sets `locked_at` and increments `attempts`.
- Send:
  1. Load the user.
  2. Re-check consent; without it the row becomes `skipped`.
  3. Render, and re-assert the length; if it fails the row becomes `failed`. From item 7: `content.Render` and `content.Email` are what the preview uses, and `content.Measure` with the recipient's own first name is the length to assert. The skeleton's `sender.send` already renders and does not assert.
  4. Wait on the channel limiter.
  5. POST with `Idempotency-Key` set to the message id and a client timeout (start with 5 s).
- Finalize is fenced by `attempts`. A retry writes `next_attempt_at = now() + delay`.
- Reaper: `sending` rows with a stale `locked_at` go back to `retry`. The threshold (start with 30 s) stays well above the client timeout.
- The campaign moves to `completed` when no open rows remain, and `completed_at` is set.
- A failed row stores its reason in `last_error` as one of the codes in `docs/API.md`: `rejected`, `gave_up`, `too_long`.
- Graceful shutdown on SIGTERM.
- One worker process. One limiter per channel from `x/time/rate`: 100 per second, burst 1.

**Spec tests.**

- Unit, retry policy:
  - Each outcome and attempt gives the expected action.
  - The delay stays within its bounds for each attempt, with an injected random source.
  - `Retry-After` is honoured and capped.
- Integration:
  - Concurrent claimers never receive the same row.
  - A finalize with a stale attempt number changes nothing.
  - A reaped message is sent again with the same key, and the provider suppresses it.
  - Consent revoked after approval ends as `skipped`.
- Chaos run, with every failure mode on:
  - Every row ends in a terminal status.
  - The provider ledger shows at most one delivery per (campaign, user, channel).
  - The ledger shows no delivery to a non-consenting user.
  - The ledger shows at most 100 per second per channel.

**From item 9.**

- The locked `TestApprovalAfterCompletionIsANoOp` completes a campaign with `UPDATE campaigns SET status = 'completed'` and nothing else. So `completed_at` cannot get a CHECK that needs it set whenever the status is `completed`, as `approved_at` has: that statement would then fail and the locked test with it. A CHECK in one direction is fine: `completed_at IS NULL OR status = 'completed'`.
- The audience of an approved campaign is read from the message rows. A row that turns `skipped` at send therefore moves that person from `reachable` to `no_consent` on that channel.
- The same test compares every column of every message row before and after a repeated approval, so nothing in the approval path may touch a row that exists.
- Approval inserts `pending` rows with `next_attempt_at = now()` and `skipped` rows that the claim never sees.

**From item 10.**

- The provider's contract is its package comment: `go doc -all ./internal/mockprovider`. A test mounts `mockprovider.New(Config{…})` with `httptest` and reads `Deliveries()` and `Stats()` from it. That text is what the `spec-writer` gets for the chaos run.
- **The failures are off by default, and this item turns them on.** The skeleton's worker stalls on them, and the bare page had to keep completing the flow. The mix in `.env.example` becomes the default of `mockprovider.FromEnv` in the same change that makes the worker retry. Three places then change with it: the comment block in `.env.example`, the empty-environment case of `TestFromEnv`, and the status paragraph of `CLAUDE.md`.
- **Go's HTTP client sends a request again by itself** when it carries `Idempotency-Key` and the server closes a reused connection without an answer. Measured in a scratch test: one `client.Do`, two requests at the server. That second request never waited on the limiter, which breaks invariant 9. With `req.GetBody = nil` the server saw one. The skeleton's `sender.send` has the resend today.
- A key whose delivery was recorded and then answered 500, or dropped, is answered 200 with the same delivery id on a later attempt, and counted in `duplicates_suppressed`. That later attempt draws a failure like any other.
- A refused recipient is refused on every attempt. With the mix on, five of them at the head of the queue were enough to stop the skeleton for good.
- The provider's limit is a fixed window: at most 100 requests per clock second per channel, whatever they are answered, and `peak_per_second` counts the same way. A sender paced at exactly 100 a second lands 101 in one clock second when a single request arrives late, and gets a 429 for it. So the cap is not asserted as `peak_per_second <= 100`. Set `Config.Limit` high, so the provider's limit cannot hide the worker's, and assert the pace on the `At` times of `Deliveries()` over a longer span.
- `max_per_recipient` in `/stats` is 1 when nobody received two messages on a channel since the provider started or was reset. After a single campaign that is the "zero duplicates at the provider" of the done-when, and no idempotency key can fake it. The ledger is in memory, so a restarted provider starts from zero.
- With the mix of `.env.example` about one attempt in ten fails, so five failures in a row happen to about one message in 100,000.

**Done when.** The spec tests are green, and a 5,000-user campaign under the default failure rates completes with zero duplicates at the provider.

### 12. Dashboard stream, metrics, health

**Build.**

- `GET /campaigns/{id}/events`: one snapshot per second from a single GROUP BY query, in the shape defined in `docs/API.md`. The stream ends when the campaign completes.
- The same `delivery` object on `GET /campaigns/{id}`, and its three totals on each row of the list, which becomes summaries of the newest 50.
- `/metrics` in Prometheus format on api and worker:
  - LLM calls by purpose and outcome, validation failures by reason, LLM latency
  - send attempts by channel and result, retries, queue depth, send latency
- `/health`: database ping and LLM mode on api; database ping on worker.
- Decide whether a retry in flight counts as Waiting, as `docs/API.md` says now, or as Retrying (item 13, cut 6). **Decided: Retrying** (decision 39). In `delivery` such a row counts under `retry`, so the page's rule did not change.

**From item 11.**

- A failed row has `last_error`, one of `rejected`, `gave_up` and `too_long`, so the failures of `delivery` are one GROUP BY. A row skipped at send looks like one skipped at approval, except that its `attempts` is 1.
- A retry in flight is a `sending` row with `attempts` above 1. That is what the Waiting or Retrying decision can count.
- `completed_at` is set by the worker, up to a second after the last message ended, in `campaign.Complete`.
- Retries wait behind the first attempts that were due before them. In a run of 8,002 messages "retry" grew to about 400 on each channel and drained in the last ten seconds, so near the end the rate is the rate of retries.
- The provider fails by default now. The same run ended with 72 messages `rejected`, and about one message in ten took more than one attempt. With five attempts one message also `gave_up`; with eight none did.
- The place for the worker's counters is where an attempt ends: `finalize` in `internal/sender/sender.go` has the channel, the attempt number and the status. The worker's `/health` on 8081 is still the skeleton's and always answers ok.
- An existing database volume has no `completed_at` column: `make reset` once after this item.

**Done when.**

- The bare page follows a running campaign live and survives a refresh.
- The metrics move during a run.
- Health reports unhealthy when the database is stopped.

**Outcome.** All three hold on the running stack; the numbers are in `DECISIONS.md`, decision 39. `/metrics` and the worker's `/health` are read with `docker compose exec`, as `docs/API.md` shows under "Health and metrics for an operator": nginx answers 404 for `/api/metrics`.

### 13. Design handoff review

Run this as soon as the handoff is in `design/`. It gates items 14 to 16.

**Checklist.**

- **Coverage:** every screen and state in `docs/DESIGN_BRIEF.md` has a frame.
- **Data:** every element maps to a field in `docs/API.md`. Anything that needs data the API lacks is either cut from the design or added to the contract, decided explicitly.
- **Flow:** the steps and actions match the campaign state table.
- **Feasibility:** it can be ported to Vue without a component library; fonts and assets are self-contained; streaming areas work with text that arrives in pieces.
- **Email layout:** table layout, inline CSS, fluid to 600px, placeholders present. It renders in a sandboxed iframe at 320px and 600px wide.
- **Basics:** contrast, focus states, readable at tablet width.

**Verdict, one of.**

- **Accept.** The frontend items start.
- **Revise.** Write a numbered list of changes to take back to Claude Design. Review again when it returns.
- **Change the plan or the contract.** Update this file, `docs/API.md` and `DECISIONS.md` first.

Record the verdict and the reasons in `DECISIONS.md` entry 21.

**Outcome: accept, with cuts** (Mon 30 Nov). The handoff is in `design/` and passed all six checks; the evidence is in `DECISIONS.md` entry 21. Items 14 to 16 port it as delivered, except for the list below. Where a frame or `docs/DESIGN_BRIEF.md` disagrees with this list, the list wins.

Cuts, each because the contract cannot supply what the frame shows:

1. **The first name is not tinted inside the final email** (M4, M16, D6). The preview is the worker's bytes in a sandboxed iframe. The tint stays in the SMS bubble and in the email while it streams as plain text.
2. **M6 shows the failed email draft as plain text,** in M3's form. `email-preview` serves saved content only.
3. **M6's counters come from `content/check`,** called once with the draft. The `failed` event carries problems and no lengths.
4. **Error text is the API's `message`,** not the frame's wording: under the field in M10, as the headline of M6 (`failed.message`), and in M5's status line, where the first problem's `message` is followed by "Claude is rewriting it."
5. **Campaign text carries no `lang` attribute,** in the page and in the email. The campaign has no language field. Without the attribute, never apply `text-transform` to campaign text: uppercase would turn i into I, not İ.
6. **"Finishing up" shows while the status is `sending` and nothing is Waiting: `pending` and `sending` are 0 on both channels.** The page shows no time left and no speed line in this state, as D3 does, even while `rate_per_second` is still above 0: the retries wait on their backoff, not on the rate. Item 12 decided that a retry in flight counts as Retrying (decision 39), so D3's legend never reads "Waiting" over retries. Before that decision this cut said "`pending` is 0" and allowed "Waiting 1 for a moment"; measured, it was up to 56 on a channel for ten seconds.
7. **"Edit brief" is disabled while a generation runs** (A10, M1 to M3, M5, M12, M13): while the tab's own stream is open, or while `generating` is true. The tab that owns the stream holds a campaign fetched before the lease was taken, so the flag alone misses it. The API would answer 409 `generating`.
8. **"Write the messages" is disabled while the brief is being edited** (A9). It would write for the old brief.

Port notes:

- The frames carry literal values in inline styles. Map them to `design/tokens.css`. Three banner border colours (`#E6D3A3`, `#F3C6C0`, `#C3D1F7`) and two radii (6px, 3px) have no token yet.
- The frames are fluid. The tablet versions differ only in page padding, 32px to 24px, so one breakpoint is enough.
- Dialogs are a native `<dialog>`. The frames draw them as a div over an absolute scrim.
- The email window hugs its content, and the page cannot measure a bare `sandbox` iframe. Item 15 picks a fixed height or `sandbox="allow-same-origin"`.
- Buttons have no hover style in the handoff. Item 14 adds one.
- A3 and P3 end the "not applied" warning with "so the audience ignores it". The sentence is now "so the audience is wider than it describes" (`docs/DESIGN_BRIEF.md`, 2026-12-01): since the eval of item 8 a district is quoted and the audience is its city, which the old words did not cover.
- M9, M10 and M14 have a zero-width space inside `{{first_name}}`. Do not copy sample text from those frames into fixtures or tests.
- Four motions are specified in `design/README.md` and not prototyped: the count-up, the paced reveal, the retry and the digit roll. The reveal holds back a half-arrived `{{first_name}}`, drops its buffer on `invalid` and flushes on `validated`.
- States with no frame, built from existing parts: Claude declining at the audience step (A6's card with the API's `message`), a failed re-derive over an existing audience (A9 with A6's or A7's alert), a cancelled draft (the strip and the banner), and Stop during a first generation (back to A2).

Changed after testing (Thu 3 Dec), from the human's findings on the running app. Where a frame, a cut or a port note above disagrees with these, these win. The evidence is in `DECISIONS.md` entry 21, "After testing".

1. **The reveal keeps its pace after `validated`.** The port note above flushed it there. Claude writes faster than 40 characters a second, so the stream ended while the SMS and the subject were out and the email body was not, and the body appeared at once. Now the page takes the campaign of the `validated` event at once, so the status reads "Awaiting approval", and stays in the writing state until all that arrived is on screen. In that time the status line's button reads "Show all" in place of "Stop": the messages are saved, so there is nothing to stop, and the button ends the reveal. A tab in the background does not wait.
2. **No "Phone | Desktop" switch** (M4, M16, and the 320 to 600 motion in `design/README.md`). The email window is at desktop width only. The layout itself is still fluid to 320.
3. **On Messages the stepper's Audience and Messages steps are buttons.** `design/README.md` calls the stepper "a list, not navigation". Audience shows the audience step over the campaign as it is, with "Back to messages" where "Write the messages" stands; the stepper keeps saying Messages, and the step on screen is underlined. The messages stay mounted behind it, so an open editor keeps its unsaved text. Not while this tab writes, and not from Delivery, where "What was sent" already shows the messages.

### 14. Frontend: foundation, brief, audience

**Build.**

- Design tokens and base styles ported from the handoff as delivered.
- Routes `/` and `/campaigns/:id`. The page renders the step given by the campaign's status.
- API client and TypeScript types written from `docs/API.md`, a stream reader for generation, and an `EventSource` wrapper for events.
- Mock LLM banner, driven by `/health`.
- Campaign list with status, and the new-brief form.
- Audience screen: the rule as readable conditions, counts per channel, sample users, the `unmapped` warning, zero audience, loading and failure.
  - A rule with no conditions (decision 4, 2026-12-01) is A4 with the `unmapped` parts as the reason nobody matches. The "not applied" warning's sentence, "so the audience ignores it", does not fit there.
- Item 13's cuts 5, 7 and 8, and its port notes.

**Done when.** These screens match the handoff apart from item 13's cuts, and every state can be reached with the demo-fake scenarios.

**Outcome** (Wed 2 Dec). Built as listed, in `web/src`. The evidence is in `DECISIONS.md` entry 21. What items 15 and 16 need to know:

- **The bare steps live on in `web/src/BareSteps.vue`,** inside the new shell: the messages as three plain texts, "Approve and send", and a table of waiting and sent. Item 15 replaces its messages and item 16 the rest. Until then it is what completes the flow, so an item that changes a shape it reads keeps it working. It reads a delivery event in the contract's shape and in the skeleton's, so item 12 does not break it.
- **Parts to reuse.** `AppIcon` (the handoff's icons as shapes), `StatusLabel`, `DropMenu`, `ConfirmDialog` (a native `<dialog>`). In `base.css`: the buttons, the card, the notices, the message card of S1 and S2, the skeleton and the motion classes. `steps.ts` holds the status-to-step rule, and `format.ts` the numbers, the word for people and the ages.
- **No router.** The two routes are still read from `location.pathname`, and a link is a page load. Home leaves the new campaign's id in `sessionStorage` under `derive`. The campaign page finds the audience when it sees its own id there, once. A draft opened any other way starts nothing (A8).
- **The tab's own generation.** `CampaignPage` holds `writing`, this tab asked for the messages, and `streaming`, its stream is open. The content screen sets `streaming` through `v-model:streaming`. "Edit brief" is disabled on it and on `generating` (cut 7).
- **`tokens.css` is the handoff's file, byte for byte:** `diff design/tokens.css web/src/tokens.css` prints nothing. The values the frames use without a token are in `base.css`: `--warning-line`, `--danger-line`, `--accent-line`, `--shimmer`, `--radius-item` (6px) and `--radius-bar` (3px, for item 16).
- **Three things are not the frames'.**
  - The brief in a list row has a flex basis of 200px, where H1 has 280px. With 280 the row is 46px wider than Home's own column, so the frame itself wraps the age and the arrow under the status label at 1280. With 200 the row is one line at 1280. Kept: you confirmed it on 2 Dec.
  - Hover styles, which the handoff does not draw. A secondary button, a chip and a menu item take `--bg`, the primary button `--ink-2`, a quiet one `--accent-tint`, the danger button a darker red. A press moves a button down 1px.
  - A rule with no conditions shows A4's headline, then "No one fits "…"." and the hint line of A6.
- **Wording added for one person and for several parts:** "1 person matches", "1 person matches, but has not opted in to SMS or email.", and "These parts of your brief couldn't be turned into a rule, so the audience is wider than they describe."
- **How each state was reached,** on a stack with the demo fake. With the scenarios and by hand: H1, H2, H8, A1 to A4, A8 to A12, S1, S4, and A10 with a generation started by curl. The fake cannot produce the rest, so the page's `fetch` was answered from the browser console with the contract's shapes: A5, A6, A7, a rule with no conditions, H3 to H7, the facts of a sending and a completed row, S2 and the "changed in another tab" notice.

### 15. Frontend: content screen and email layout

**Build.**

- Content screen:
  - thinking state
  - streaming per field
  - attempt indicator on a retry
  - validation problems per field
  - failure after three attempts
  - edit mode, saved through the server
  - regenerate with a note. The note is about the saved messages, so an editor with unsaved text saves first. Every generation sends the `content_version` the page shows; on 409 `stale_version` the page adopts the campaign of the answer.
- SMS preview with the counter taken from the server's numbers.
- Backend: the handoff's email layout replaces the placeholder `html/template`, with placeholders for the subject and the paragraphs. From item 7: the file is `internal/content/email.html`, and `content.Email` hands it `.Subject` and `.Paragraphs`, each paragraph as its lines. Keep the handoff's `<!--[if mso]>` wrapper: it is what holds the width in Outlook.
  - **The wrapper cannot stay in the layout file.** `html/template` removes every HTML comment in a template's text, and with this one the Outlook table inside it. Checked on Go 1.27.4 on 2026-12-01: a layout with the wrapper written in comes out without it, and nothing fails.
  - **Mechanism: the layout stays an `html/template`, and a test holds the wrapper.** The wrapper's two halves, lines 13 and 29 of `design/email/email-layout.html`, are constants in `internal/content/email.go`. `content.Email` hands them to the layout as `template.HTML`, which `html/template` writes as it is: the same check on Go 1.27.4 saw them in the output. They are text of the code and never of a campaign. A test in `internal/content/email_test.go` checks that the output of `content.Email` has `<!--[if mso]>` once before the first paragraph and the closing half once after the last, and that a subject and a body that hold `<!--[if mso]>` come out escaped.
  - **Why not a layout without `html/template`.** The template's escaping is what keeps a subject or a body from becoming markup (invariant 4, `TestEmailEscapesTheTextAndKeepsItsParagraphs`). A layout built from strings would escape by hand at every place it takes text, and one place missed is markup in every email. Two constants and one test are less code, and they keep that proof.
- Email preview: the server-rendered layout in a sandboxed iframe, with a mobile and desktop width toggle.
- Item 13's cuts 1 to 5 and 7, and its port notes on the email window and the paced reveal.

**Done when.** The screen matches the handoff apart from item 13's cuts, the preview shows exactly what the worker sends, and there is no `v-html` anywhere.

**Outcome** (Wed 2 Dec). Built as listed: the layout in `internal/content`, the screen in `web/src/ContentStep.vue`. The evidence is in `DECISIONS.md` entry 21, "Port, part two". What items 16, 11 and 12 need to know:

- **"Review and send" is a stand-in.** `ContentStep` emits `review`, and `CampaignPage` sets `reviewing`, which shows `BareSteps` with its "Approve and send" under the messages. Item 16 opens the approval dialog there instead. The editor can be open at that moment, and the bare button would approve the saved version under it: the dialog has to deal with that.
- **`BareSteps.vue` is approval and delivery only.** Its messages are gone. The lines that read a delivery event, `rows` and `follow`, are as item 14 left them, so item 12 finds them unchanged.
- **`content.Email` kept its signature,** so the worker of item 11 calls it as before. Only the bytes changed: the handoff's sample comes out at 2,226.
- **Parts to reuse.** `SampleText` (a text with the sample person's first name tinted, for D6's SMS), `CharCounter`, `duration()` in `format.ts` (a motion token in milliseconds: never read one without its unit), the banner styles in `ContentStep.vue`, and the icons `stop` and `plus`.
- **The email window is `sandbox="allow-same-origin"`,** the choice item 13 left open. The page reads the document's height on load and again whenever the frame's width changes, so the window fits the email at both widths and while the width eases. A bare `sandbox` cannot be measured, and a fixed height would cut a long email or leave a short one in a hole. No script runs in the frame either way: the sandbox has no `allow-scripts` and the answer's policy forbids them. `docs/API.md` says so.
- **The editor and the note field are never open together.** "Ask for changes" is on the row that the editor replaces, as M9 draws it. So a note never meets unsaved text, and the page has no "save first" step.
- **Three things are not the frames'.**
  - The email window is 48px taller than M4's and its white card 24px narrower. The frame draws the email's inner card alone. The real email, which is what the frame shows, has its own grey margin of 24px and 12px around that card.
  - M6 shows each problem at its field, as M10 does. With the API's `message` as the headline (cut 4) the banner no longer says what went wrong, so the fields do.
  - A failure that is not a refusal, an unreachable Claude or a lost connection shows M8's card with the API's `message` as its headline.
- **The stream's handling is inline** in `ContentStep.generate`, not a reducer. `web/src/reveal.test.ts` tests the helpers. Item 16 lists "the stream reducer": it decides whether to pull one out.
- **Two shared styles changed, for every screen.** `.tabular` now holds against a component's `font` shorthand: tabular figures had been off everywhere since item 14. The counter's "116 / 160" measured 59px wide before and 66px after, which is the frame's. A disabled secondary button stays white, as H5, M13 and P5 draw it; a disabled primary one is still sunken.
- **States with no frame,** built from existing parts: a draft that failed with a text missing shows that text empty, with the server's "is empty" at its field, and never the dots or the skeleton, which mean "being written"; a campaign approved or cancelled in another tab while this one writes or edits moves the page to what the campaign is now, with the "changed in another tab" notice.

### 16. Frontend: approval, dashboard, states

**Build.**

- Approval: confirmation with per-channel counts, the button disabled while the request is in flight, a 409 handled by reloading the state.
- Dashboard: per-channel progress, retrying, failed with reasons, skipped, send rate, completed. "Finishing up" follows item 13's cut 6.
- Remaining states on every screen: loading, empty, not found, server error, refresh at every step.
- Vitest tests for the stream reducer and the helpers.

**From item 11.** A message that `gave_up` may have reached the person: the provider can deliver it and lose the answer every time. The dashboard's words for it should say that sending was given up, not that nothing arrived. "Retrying" stays high until the first attempts are through and falls at the end.

**From item 12.**

- The campaign carries `delivery`, and a snapshot is `{status, completed_at, delivery}`: the page renders from `GET /campaigns/{id}` and merges each snapshot into the campaign it holds (`BareSteps.vue` does this in one line). `followDelivery` is only for a `sending` campaign; the server ends the stream after the first snapshot of another status.
- A retry that is with the worker counts under `retry`. So Waiting is `pending + sending`, Retrying is `retry`, and "Finishing up" is `sending` with nothing Waiting on either channel.
- What a run of 8,002 messages looks like, one snapshot a second for 53 seconds: Waiting falls by about 100 a second on each channel; `sending` stays near 55 (the claimed batch) until the first attempts are through; Retrying grows to about 400 on each channel and drains in the last ten seconds; `rate_per_second` reads 65 to 77 in the first three seconds and then 87 to 92, because it counts messages sent and one attempt in ten fails. The last few retries wait on their backoff: for five seconds the rate fell from 51 to 3 with two messages left, which is the "no estimate" case.
- The first snapshot after approval has a rate of 0 and everything Waiting (D1).
- `docs/DESIGN_BRIEF.md` still words `gave_up` as "gave up after five tries". The policy has eight attempts since item 11. Use words without a number.
- The home list has the three totals now; `HomePage.vue` already reads them.
- The server keeps the stream open when a snapshot fails, so a database that is away for some seconds only pauses the numbers. Two cases are left for D7, "Reconnecting": nginx closes a stream that was silent for 150 seconds, and an api that restarts drops it. The browser then reconnects by itself, and stops for good if the answer is not a 200. `followDelivery` has no `onerror` yet: open a new `EventSource` after a pause when `readyState` is closed.

**From item 9.** Approve sends the `content_version` of the campaign the dialog shows. A repeat answers 200, so a double click needs no special case. Approve can answer 409 `audience_empty` when everyone withdrew consent after the copy was saved. `POST /campaigns/{id}/cancel` exists and has no button yet; a repeat answers 200.

**Done when.** Every failure path in the flow diagram has a visible, recoverable state, and `make test` includes the Vitest run.

**Outcome** (Wed 2 Dec). Built as listed: the dialog in `web/src/ApproveDialog.vue`, the screen in `web/src/DeliveryStep.vue`, its rules in `web/src/delivery.ts`. `BareSteps.vue` is gone. The evidence is in `DECISIONS.md` entry 21, "Port, part three". What items 17 and 18 need to know:

- **The approval fills two slots of `ConfirmDialog`:** its body and the words of its button. Item 17's date field goes into the body in `ApproveDialog.vue`.
- **The dialog approves the version it opened on.** It keeps `content_version` from that moment. The page can swap the messages behind it, because it follows another tab's rewrite, and then the server refuses and the page says the campaign changed.
- **A busy dialog cannot be closed, and that takes two guards.** A browser lets a page refuse Escape once and closes the dialog on the second press. So a dialog that closed while busy opens again. Without that, the answer to the approval was dropped and the page stayed on "Awaiting approval" while the campaign was sending.
- **D8, the delivery's loading state, is not built.** The campaign always arrives with its `delivery`, in the page load and in the approval's answer, so there is no moment when the page knows it is on Delivery and has no numbers. S4 is the loading state.
- **The content stream stayed inline** in `ContentStep.generate`. Item 15 left the choice here. Pulling a reducer out would rewrite code that was checked frame by frame in the browser, to test what `reveal.test.ts` already holds. The logic that is new, and tested, is the delivery's: the phase, the time left, the parts of a bar, the failure lines, and the stream that opens again.
- **Time left has one more condition than the contract had.** None is shown until each channel with open messages has sent a second's worth at its rate. `docs/API.md` says so now. The first real run opened with "about 5 minutes 24 seconds left" for a campaign that took 54 seconds: 4 messages sent at 13 a second, measured over a third of a second.
- **Seven things are not the frames'.**
  - `gave_up` reads "gave up after repeated tries; it may still have arrived": no number, and no claim that nothing arrived.
  - The phone in "What was sent" fades into the card's white. D6 fades it into the page's grey, which shows as a band on the white card.
  - The Sent part of a channel's bar may shrink by a few pixels. The frames let no part shrink, so on a finished campaign the parts and their gaps are wider than the bar and Failed, the last one, was cut off: 1.6 of its 4px showed.
  - "Started 14:02" carries the date when it is not today: "Started 30 Nov, 14:02". The screen is the campaign's record.
  - "Digits roll" is a count from the number on screen to the new one, as the audience headline counts up. No digit moves by itself.
  - "N skipped, haven't opted in" is left out when N is 0, in the dialog and on a channel card.
  - One state has no frame: the counts could not be read when the dialog opened. It is P6's alert with "We couldn't check the audience." and "Try again", over P1's skeleton rows.
- **Words for one:** "Send 1 message", "1 of 1 message sent", "1 is being retried automatically."
- **A tab does not follow an approval made in another tab.** It stays on Messages until it acts, and then the answer moves it to Delivery with the "changed in another tab" notice. Opening the dialog is such an action.
- **For the tour (item 18).** The seeded "Cart reminder in İstanbul" sends about 780 messages in nine seconds, so "Sending" is short. The run that shows "Finishing up" and a few hundred retries is the one over all 5,000 users: 8,002 messages in about 50 seconds.
- **How each state was reached,** on a stack with the demo fake. For real: P2, P3, D1 to D6, D7 by stopping the api during a run, and a page load in the middle of a run. By answering the page's `fetch` from the console with the contract's shapes: P1, P4, P5, P6, the counts that could not be read, the three refusals of an approval, and the frames' own numbers for D1 to D7 and D9, fed through a stand-in `EventSource`.

### 17. Scheduled sending (optional)

**Skipped.** The item was optional and was not built. The README and `DECISIONS.md` row 23 say so.

**Build.** An optional `send_at` on approval sets the messages' initial `next_attempt_at`. The campaign shows as scheduled until then.

**Test.** Nothing is claimed before the time.

**Not in this item.** Cancelling a scheduled campaign, and recipient time zones.

**Note from item 3.** Scheduling is in neither the design nor the contract. Building this item adds one date field to the approval dialog, styled by hand, and changes `docs/API.md` then.

### 18. Submission (mandatory)

Starts no later than the last morning, whatever state item 17 is in.

- **README:** the one command, a short five-minute tour for reviewers (what to run, what to click, what to look at), an architecture summary with the diagrams, how to run tests and evals, the LLM modes and the demo-fake scenarios, and the known limitations: what was cut (from the list below) and the `/ponytail-debt` ledger of `shortcut:` comments.
- **`DECISIONS.md`:** every entry and table row complete, with concrete evidence, including what changed during implementation.
- **`ai-sessions/`:** every Claude Code session exported, the Claude Design share link, and an index in order. Keys and personal data are removed. Other AI tools are named.
- **Diagrams:** updated for four changes. There is no `approved` state. Content generation is a POST, not a GET. A rule that matches nobody keeps the campaign editable and does not cancel it. Editing the brief leads from `content_ready` back to `audience_ready`.
- **Clean-clone check** with no `.env`: `docker compose up`, the whole flow, `make test`.

**From the audit before this item.** `/ponytail-audit` ran on the whole repo. It found no bug in sending, consent or the rule, and six other things. The first is this item's README, which still describes the walking skeleton. The other five were fixed before this item started: the api refuses a request from another site, a reply with a NUL character is asked for again, a crashed worker starts again (decisions 40 to 42), an interface with one user is gone from `internal/campaign`, and three comments no longer speak of a time before submission. The tour can show the first: `curl -i -X POST -H 'Sec-Fetch-Site: cross-site' -d '{"brief":"x"}' localhost:8080/api/campaigns` answers 403. The fixes are commit `605a8a5`; `/ponytail-review` ran on them and named three sentences of evidence that said more than was measured, which were corrected before the commit.

**From item 12.** The tour should show the metrics and the health checks, which the case lists: the three `docker compose exec … wget` lines of `docs/API.md`, "Health and metrics for an operator", and `curl -i localhost:8080/api/health` before and after `docker compose stop db`. The diagrams need nothing from item 12.

**Outcome (Fri 4 Dec).** The human decided six things at the start, and where they differ from the list above, they win.

- **README:** rewritten from scratch, with no five-minute tour. It has the one command, what the system does, the architecture with the diagrams, tests and evals, the LLM modes and the demo scenarios, a "Health and metrics" section with the lines item 12 asked for, and the main limitations with a link to the list below. It says that item 17 was skipped, and it names the four `shortcut:` comments.
- **`DECISIONS.md`:** shortened from about 22,000 words to about 5,200. Each decision keeps its choice, its reason, what was rejected and one line of evidence. The long version is the file at commit `ab82057` (`git show ab82057:DECISIONS.md`). Where an item above points to evidence in `DECISIONS.md` that is no longer there, it is in that version. A script checked every test name, path, commit hash and anchor the short version cites against the repository.
- **"Where the human changed the agent's call"** is a new section of `DECISIONS.md`: thirteen moments, each with its session.
- **`ai-sessions/README.md`** is the index, with the Claude Design share link and the tools.
- **Diagrams:** `docs/architecture.drawio` has the four changes. Five labels that had also gone stale were corrected with them: three attempts in the two validation loops, eight attempts in the note on retries, "cancel" for "reject", and the demo fake in place of `LLM_PROVIDER=mock`. draw.io is not installed on the agent's machine, so the three PNGs are exported by the human.
- **`design/handoff-README.html` and the handoff zip** were untracked files in the main checkout. Both are copies: the HTML is `design/README.html` byte for byte, and the zip's 73 files are the tree under `design/` (`diff -r` reports nothing). They are not added.
- **Clean-clone check.** A fresh clone of the branch with this item's documents, no `.env` and no key, with one difference from a reviewer's: an override that publishes the page on 8018, because 8080 belongs to the main checkout. `docker compose up --build` came up and `/api/health` said `fake` with the four scenarios. The example brief went through the API and again through the page: 472 people, 781 messages, "Completed · 771 of 781 messages sent" with 10 rejected, and the provider's `max_per_recipient` 1 on both channels with 22 duplicates suppressed. The README's lines answered as it says: the four `docker compose exec … wget` lines, and `/api/health` 200, then 503 with the database stopped, then 200 again. `make test` passed in the clone: 11 Go packages, 22 Vitest tests, the 9 locked spec files unchanged.

## Suggested pace

A suggestion, not a commitment. Adjust it as the days go.

| Day | Items |
|---|---|
| Sat 28 Nov | 1, 2, with 3 in parallel |
| Sun 29 Nov | 4, 5, 6. In the evening, after item 3, you run the Claude Design session |
| Mon 30 Nov | 7, 8, and 13 if the handoff is in. Checkpoint at night |
| Tue 1 Dec | 9, 10, 11, and 13 if it did not run on Monday |
| Wed 2 Dec | 12, 14 (item 13 passed by the evening at the latest, or use the fallback) |
| Thu 3 Dec | 15, 16, and 17 if there is time |
| Fri 4 Dec | 18, submit by night |

**Checkpoint, Monday night.** If items 1 to 6 are not done by the night of Mon 30 Nov, you ask for more time on Tuesday morning.

## Deferred and out of scope

Sessions add to this list. The README carries the main ones and links here.

- Authentication and more than one marketer.
- A/B variants.
- Content in the recipient's language: designed, not built. See `DECISIONS.md` row 24.
- Frequency capping across campaigns. "The same message" means one (campaign, user, channel).
- GSM-7 and UCS-2 SMS segmenting. Limits are counted in Unicode code points.
- More than one worker process. The rate limiter lives in the process.
- Sharing the send rate between campaigns. Messages go out in the order they became due, so a campaign approved during another waits for it, and a retry waits behind the first attempts that were due before it.
- A message that gave up may have been delivered. The provider can deliver a message and lose its answer on every attempt, and it offers no way to ask afterwards. Seen once in 8,002 messages under the default failure rates when a message had five attempts, and not at all with eight.
- A provider that is down for more than a minute or two. A message waits at most 1, 2, 4, 8, 16, 32 and 60 seconds between its eight attempts, about a minute on average and two at most. An outage longer than that fails the messages the worker takes during it, and nothing sends them again.
- A provider without idempotency keys.
- Rules with OR across different fields. `in` covers alternatives within one field.
- Cancelling a campaign after sending has started.
- Unsubscribe links and legal footers.
- Delivery receipts from the provider after acceptance.
- An LLM judge for tone in the evals.
- More than one email layout, and MJML.
- Campaign names. The brief is the title.
- Search, filters and paging in the campaign list. It shows the newest 50.
- Arrow keys inside the two menus. Tab reaches their items, and Escape closes them.
- A client-side router. A link between Home and a campaign is a page load.
- Editing the audience's conditions directly. The brief is the only input.
- Regenerating one channel alone, and a history of earlier versions.
- A "preview as" switch between sample people.
- A list of the people whose message failed, and a button to send to them again.
- A throughput chart on the dashboard.
- A hint on the dashboard when the worker is not running.
- Something that scrapes the metrics. `/metrics` is served by the api and the worker, and Compose has no Prometheus or Grafana. A counter's series appears with its first event.
- Compose healthchecks for the api and the worker. Their `/health` answers 503 without the database, and nothing restarts them on it. A worker that crashes is started again (`restart: on-failure`, decision 42); the api is not.
- DNS rebinding. The api refuses a `POST` or `PUT` from another site (decision 40), but not one from a site whose name was made to point at this machine: the browser calls that same-origin. A list of allowed `Host` names would stop it.
- Four small things the audit before item 18 named and left. The database ping behind `/health` is written twice, in the api and in the worker. `SHOW_COUNT_AT` is repeated in two components. The worker's HTTP client keeps two idle connections to the provider, Go's default, and opens new ones beyond that. CI runs twice for a push to a branch with an open pull request.
- Time to the first token of the copy as a metric. The LLM latency is the whole call.
- Stored totals for the campaign list. It counts the messages of the newest 50 campaigns on every load: 3.7 ms for one campaign of 10,000 rows.
- Testing the email layout in real mail clients. The provider is a mock, and the layout was checked in a browser at 320 and 600 wide.
- A second model as a fallback when Claude declines a brief. A refusal is shown to the marketer and is not retried.
- Recordings of a real refusal and a real 429 for the wire tests. Both bodies are written by hand in the API's shape.
- A line break in the email subject is not refused. The mock provider takes the subject as a JSON field, so nothing can be injected. A sender that writes raw SMTP headers would have to encode or refuse it.
- A keep-alive in the content stream. nginx waits 150 seconds for the next byte, which covers the 2 minutes a generation may take.
- Prompt caching. It is not set up: the rule request is about 1,600 input tokens, and whether that is enough to be cached was not measured.
- The mock provider's ledger is in memory. It is lost when the provider restarts, grows until `POST /reset`, and keeps the recipient of a delivery but not the text.
- The mock provider answers a key that comes back with another recipient or text as a repeat. A real one refuses that.
- An email preview that fails to load. The window then shows the API's error as text, with no way to ask again but a reload.
- A check of the Messages screen under the system's reduced-motion setting, and in Safari and Firefox. The script's reduced-motion path was driven in Chromium; the styles follow the tokens, which are 0ms there.
- Tests of the page's components. Vitest holds the pure rules: steps, formats, the paced reveal, the delivery's numbers, the stream that opens again. What a dialog or a screen does with them was driven in a browser. A component test needs jsdom and a test library, two dependencies nobody asked for.
- A tab that follows an approval made in another tab. It stays on the Messages step until it acts.
- The campaign page at phone width. The handoff draws 1280 and 768.
- A check of the approval and the Delivery step under the system's reduced-motion setting, and in Safari and Firefox. The motion was sampled in Chromium; the styles follow the tokens, which are 0ms there.
- The mock provider's stats are not on the page and its port is not published. They are read with `docker compose exec mockprovider wget -qO- http://localhost:8082/stats`, and `docker compose logs mockprovider` has the same counters, a line every two seconds while requests arrive. It logs no line per request.
- A second variable, `{{city}}`. Asked for after testing and deferred by the human (3 Dec). It is a TDD item of its own: the locked content spec lists `{{city}}` as unknown and fixes `Render(text, firstName)`, the limits would count the longest city too, and the worker, the preview, the editor and Claude's prompt all change, so the eval runs again. In Turkish a suffix on the variable is right for one city and wrong for the next (`{{city}}'da` fits İstanbul, İzmir takes `'de`), and nothing can check that in copy edited by hand.
- Letting a lone brace through. Every brace outside a variable is still refused, `Fiyat { 100 TL` included: it is almost always a variable that went wrong, and it would be sent as written. Since 3 Dec the message is worded for that case too.
- The email at phone width on the Messages step. The switch was removed on 3 Dec; the layout was checked at 320 wide in items 13 and 15.
- Going back to an earlier step from Delivery. The stepper is navigation on Messages only.
