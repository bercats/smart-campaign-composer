# Decisions

For each decision: what was chosen, why, what was rejected, and one line of evidence. The sixteen decisions of the first table shaped the system and have a full entry below; the others are complete in the second table. Numbers are stable. Everything is built except rows 23 and 24.

This is the short version. The long one, about 22,000 words with every measurement and what each review found, is this file at commit `ab82057`: `git show ab82057:DECISIONS.md`.

Requirements are in [docs/CASE.md](docs/CASE.md), the work order in [docs/PLAN.md](docs/PLAN.md), the eval's numbers in [docs/evals.md](docs/evals.md).

## Summary

| # | Decision | Choice | Why |
|---|---|---|---|
| [1](#1-two-claude-calls) | Two Claude calls | The rule as JSON without streaming, then the copy as streamed JSON. | Each output gets its own schema, validator and retry loop, and the marketer fixes the audience before any copy is written. |
| [2](#2-structured-output-and-streaming-of-structured-content) | Structured output and streaming | Structured outputs on both calls. Copy fields are forwarded as they stream, then the complete JSON is parsed and validated. | The case wants validated JSON and copy that streams. This meets both without weakening either. |
| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and turns event checks into `EXISTS`. | LLM output is only ever a lookup key or a query parameter, and one catalog drives the validator, the compiler, the schema and the prompt. |
| [4](#4-validation-loop-and-failure-classes) | Validation loop | Up to three attempts, each retry carrying the validator's messages. Truncation is retried once with a larger `max_tokens`. A refusal is not retried. | Feedback converges quickly, the bound keeps cost and latency predictable, and copy is never silently rewritten. |
| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the known ones, and the rule rendered as text with the count and sample users. | The marketer approves what the system will do, rendered from the same data the SQL is compiled from. |
| [6](#6-running-and-testing-without-an-api-key) | No API key | A scripted fake for tests, a demo fake with scenarios for no-key mode, and wire tests that replay recorded responses through the real adapter. `LLM_PROVIDER=auto` uses the fake when no key is set. | The reviewer runs one command, and a key that is set but rejected is an error, never a silent fallback. |
| [7](#7-models-per-call-chosen-by-eval) | Models per call | Model and effort per call from env, with defaults set by an eval of Haiku 5.5 and Sonnet 5.5. The adapter never sends a `thinking` field. | Use the cheapest model that passes, decided on evidence. |
| [9](#9-limits-character-counting-personalization) | Limits and personalization | Unicode code points, checked with the longest first name in the audience and asserted again per recipient. Variables go through a plain replacer over a whitelist. | One definition of length, in one place, that holds for every recipient. |
| [10](#10-queue-postgres-table-with-skip-locked) | Queue | The `messages` table is the queue, claimed with `FOR UPDATE SKIP LOCKED`. | Enqueue commits with approval, so there is no outbox, and the queue never needs more than 200 dequeues a second. |
| [11](#11-delivery-semantics-and-duplicate-prevention) | Duplicate prevention | At least once, made effectively once by the message id as `Idempotency-Key`, with one guard for each path to a duplicate. | Each layer closes one concrete path, and the last line of defence sits at the receiver. |
| [12](#12-retry-policy) | Retry policy | By outcome: 429 honours `Retry-After`; 5xx, timeouts and network errors back off exponentially with full jitter; any other 4xx fails. Eight attempts. | It never retries what cannot succeed, jitter spreads the retries, and the delay lives in the row, so backoff survives a restart. |
| [15](#15-campaign-state-machine-idempotent-approval-content-version) | State machine and approval | A conditional UPDATE for every transition. Approval and message insert are one transaction. Approve, save and generate carry `content_version`. | The database decides the winner of a race, and what was approved is what was previewed. |
| [19](#19-backend-language-layout-and-dependencies) | Language, layout, dependencies | Go, with packages by domain under `internal/` and one `cmd/` directory per binary. Standard library first, `pgx` with plain SQL, no ORM. | Goroutines fit a rate-limited sender, the pure packages test without a database, and the SQL a reviewer wants to read stays visible. |
| [20](#20-compose-topology) | Compose topology | Six services: `db`, `setup`, `api`, `worker`, `mockprovider`, `web`. One Go image. nginx serves the page, proxies `/api` and looks the API's address up per request. | One command with no `.env`, one origin so no CORS, and a rebuilt API is reached without restarting nginx. |
| [21](#21-frontend-contract-first-design-handoff-review-gate) | Frontend | API contract and design brief first, then a Claude Design handoff that is reviewed before any Vue code. The UI is a projection of the server-side campaign status. | A design made against real fields and real states needs no rework, and a refresh restores the right screen. |
| [22](#22-testing-strategy) | Testing strategy | Red-first on the six parts where a bug is costly. Spec tests come from a subagent that has seen no implementation and are locked by checksum. | An author who has not seen the implementation cannot write tests that mirror its bugs, and red-then-green commits show how AI output was verified. |

## Smaller decisions

| # | Decision | Choice | Why, and what was rejected | Evidence |
|---|---|---|---|---|
| 8 | Email: text from Claude, fixed layout | Claude returns a subject and a plain-text body. The layout is the handoff's, an `html/template` with the text passed as data. | The text is escaped, and preview and worker call one function. Rejected: HTML from Claude; MJML, a build step for one layout. | `internal/content/email_test.go`: `<script>` comes out as text, and the output is the handoff's sample byte for byte. |
| 13 | Rate limiting | One `x/time/rate` limiter per channel, 100 a second, burst 1, in the one worker process. Every request waits on it, retries included. | A strict cap needs a burst of one, and one process keeps it exact. Rejected: a bucket in shared storage, which only a second worker would need. | Row 37. |
| 14 | Consent | In backend SQL at materialization and again at send, never in the rule. No consent gives a `skipped` row. | The rule cannot remove a filter it never contained, and the second check covers a revocation after approval. | `TestConsentRevokedAfterApprovalEndsAsSkipped` (`internal/sender/worker_spec_test.go`): no line in the provider's ledger. |
| 16 | Rendering at send | Each message is rendered at send from the immutable approved content. | Queue rows stay narrow, materialization is one set-based insert, and length is checked against the current name. Cost: the text sent is not stored per message. | `TestATextTooLongForTheRecipientFails` (`internal/sender/sender_test.go`): 167 characters end as `too_long`, nothing sent. |
| 17 | Stream transport | Generation is a POST read as a fetch stream of newline-delimited JSON. The dashboard is an `EventSource` fed by one aggregate query a second. | Rejected: `EventSource` for generation, where a reconnect would start a second paid Claude call. Snapshots are stateless, so a reconnect needs no replay. | `internal/httpapi/delivery_test.go`; a live run of 5,000 users gave 54 snapshots in 53.0 s. |
| 18 | Data model, migrations, seed | goose, run by the one-shot `setup` service. A deterministic seed of 5,000 users with events dated relative to `now()`. Constraints carry what the database can express. | Relative dates keep "the last 30 days" meaningful whenever it runs, and a constraint cannot be forgotten by a code path. | `internal/db/schema_test.go`: eleven invalid rows rejected; the example brief matches 472 users. |
| 23 | Scheduled sending | **Not built.** Item 17 was optional and was skipped. The design: `send_at` on approval sets the first `next_attempt_at`. | The queue already refuses a row before its time, so it needs no new component. It is in neither the contract nor the design. | None. |
| 24 | Content in the recipient's language | **Designed, not built.** `users.language`; variants localized from the brief's by the same content call; the worker picks by language. | It widens the schema, the call, the validator, the preview and the worker. The core flow came first. | None. |
| 25 | Out of scope and limitations | One running list in `docs/PLAN.md`, "Deferred and out of scope". The README carries the main ones. | The case prefers a solid core and asks for what was left out. | The list. |
| 26 | Ponytail in agent sessions | The plugin runs at `full` in every session. Its ladder decides how something is built, never whether. `/ponytail-review` ends each session. | The case asks for no unnecessary complexity, and agent-written code tends to grow. | Each session's review is in its export under `ai-sessions/`. |
| 27 | Concurrent generation | A lease, `generating_until`, taken by a conditional UPDATE on the database clock and fenced on save by its own value. A second generation answers 409. | One paid Claude call per campaign at a time. Rejected: a `generating` status, a lock that stays stuck after a crash. | `TestTheDatabaseDecidesWhoWritesTheCopy` (`internal/campaign/content_test.go`); after a `docker kill` the lease freed itself in 135 s. |
| 28 | Screens follow the server status | The page shows the step the status dictates: Audience, Messages, Delivery. Approval is a dialog over the messages. | A refresh, a second tab and a pasted link agree. Rejected: a client-side step the server does not know. | `web/src/steps.test.ts`. |
| 29 | Audience numbers are counted, not stored | Before approval every response recounts from the rule. After it the numbers are read from the message rows. | "The last 30 days" moves, so a stored count drifts. Cost: a count query per read. | `TestAudienceIsFixedAtApproval` (`internal/httpapi/approval_test.go`): the audience holds after every user moves city. |
| 30 | Going back before sending | Edit brief works on every step before sending: it derives the audience again and discards the messages. A rule that matches nobody keeps the campaign editable. | The messages on screen are always written for the audience on screen. Rejected: cancel and retype. | `internal/httpapi/httpapi_test.go`: deriving again discards the content. |
| 31 | Editing | An invalid save is refused whole, so stored content is always valid. The editor's counters come from a dry-run check endpoint. | The backend stays the only definition of length. Rejected: counting in the browser. | `TestSavingEditedCopy` (`internal/httpapi/content_test.go`). |
| 32 | What the dashboard says | Sent, Waiting, Retrying, Failed, with Skipped apart, failures by reason code, and time left. "Sent", never "delivered". | Each number answers a marketer's question, and the provider confirms only that it accepted a message. Rejected: a chart, a list of failed people, a re-send. | `web/src/delivery.test.ts`; three live runs ended on "7,930 of 8,002 messages sent". |
| 33 | Content stream events | Five: `attempt`, `delta`, `invalid`, `validated`, `failed`. `validated` carries the campaign, `failed` the last draft. | The page needs no second request. Rejected: a `thinking` event, which is noise to a marketer. | `TestContentIsStreamedValidatedAndSaved` (`internal/httpapi/content_test.go`). |
| 34 | Demo scenarios come from the API | In fake mode `/health` lists the demo fake's scenarios, and the banner offers them. | The markers live in one place, and a reviewer with no key reaches the retry, failure and empty states in two clicks. | `TestDemoScenarios` (`internal/httpapi/httpapi_test.go`). |
| 35 | A note changes the saved copy | With a note, a regeneration gives Claude the saved copy, variables unfilled, and asks it to change that. | "Shorter" has to mean shorter than what is on screen, and a saved edit has to survive. Rejected: the note alone. | `TestANoteTravelsWithTheSavedCopy` (`internal/httpapi/content_test.go`); with a key the SMS went from 125 to 76 characters and kept the marketer's code. |
| 36 | How the mock provider fails | Six ways. An attempt's fate is a hash of the seed, the key and the attempt's number; a refused recipient is a hash of the seed and the recipient. A repeated key replays the delivery, not the error. | A chaos run has to repeat. Rejected: a seeded generator, whose numbers follow the order of arrival. | `internal/mockprovider/mockprovider_test.go`: of 17 guards broken on purpose 16 failed a test, and the last got one. |
| 37 | How the rate cap is proved | Every request is timed on arrival. Between any two requests of a channel there are at most 100 × the seconds between them + 11. | A fixed slack tightens as the window grows: 111 in any second, 101.4 a second over the run. Rejected: 115 in a second, a round number. | `TestChaosRunWithEveryFailureModeOn` (`internal/sender/worker_spec_test.go`): the run needed 1.51 of the 11. |
| 38 | What the worker's stubs decided | A reaped row is tried again whatever its attempts. Completion is a sweep once a second. A cancel finishes what was claimed. An attempt is exactly one request. | Only another attempt under the same key can learn whether a lost one was delivered. | `TestACancelFinishesWhatWasClaimedAndLeavesTheRest` (`internal/sender/sender_test.go`). |
| 39 | Delivery counts and metrics | A retry the worker holds counts as Retrying. A failed snapshot is skipped and the stream stays open. `/metrics` is not proxied to the browser. | Claimed retries would read "Waiting" for the whole drain. Rejected: ending the stream on an error, which left the page on "Sending" for good. | `TestTheStreamOutlivesAFailedSnapshot` (`internal/httpapi/delivery_test.go`). |
| 40 | Requests from another site | The api refuses a `POST` or `PUT` that a browser marks as cross-site, with 403: the standard library's `http.CrossOriginProtection`. | There is no login, and another site open in the same browser could POST a `text/plain` body with no preflight. Not covered: DNS rebinding. | `TestARequestFromAnotherSiteIsRefused` (`internal/httpapi/httpapi_test.go`): red was "want 403, got 201". |
| 41 | A reply the database cannot store | A reply of Claude's that holds U+0000 is an invalid attempt and is asked for again. | `jsonb` cannot hold the character, so the save failed and the marketer got a 500 with no retry. | `TestContentAsksAgainForAReplyThatCannotBeStored` (`internal/llm/content_test.go`); none in 704 recorded trials. |
| 42 | A crashed worker starts again | `restart: on-failure` on the worker only. | The worker alone sends and completes campaigns. Rejected for the api: it stops at start on a wrong `LLM_PROVIDER` on purpose. | `kill -QUIT 1` in the container: running again, `RestartCount` 1. |

## Where the human changed the agent's call

The agent proposed and built. Here the human's review moved the result. Sessions are the files in `ai-sessions/`; the number in brackets is the decision.

| When | The agent's call | The human's | Result |
|---|---|---|---|
| 29 Nov, session 04 | Two tabs could each start a generation. | From item 6 each is a paid Claude call; the contract has to prevent it. | The lease (27). The human proposed a `generating` status and took the agent's lease instead. |
| 30 Nov, session 08 | `make spec-lock` rewrote the whole lock. | A test changed through the shell would be locked again in its changed form. | It verifies first and only adds entries (`8785f95`, 22). |
| 1 Dec, session 11 | A brief of which nothing applies answered 422. | It is not an error: tell the marketer that nobody in the database fits. | 200 and an audience of nobody (4). |
| 1 Dec, session 12 | Item 6 went from the stubs straight to the spec-writer. | The stubs are approved first. | Every TDD item since shows its stubs and waits (22). |
| 1 Dec, session 13 | A regeneration sent Claude the note alone. | "Shorter" must change the copy on screen and keep a saved edit. | The saved copy travels with the note (35). |
| 1 Dec, session 13 | Opus 5.5 was a candidate in the eval. | Out: more than the task needs, and too expensive for a default. | Haiku 5.5 against Sonnet 5.5 (7). |
| 1 Dec, session 13 | A brief that names a district got no city, so it went to all of Turkey. | Shrink it to the district's city and quote the district. | One sentence in the rule prompt; the case went from 0 of 3 to 3 of 3 (5, 7). |
| 1 Dec, session 13 | A default for the rule call from three repeats. | Ten repeats, and Haiku only if no case fails more than once in ten. | 160 of 160 on both models, so Haiku (7). |
| 1 Dec, session 13 | The plan kept the Outlook wrapper in a layout that goes through `html/template`. | `html/template` strips comments; name the mechanism. | Two constants and `TestEmailKeepsTheOutlookWrapper` (8). |
| 2 Dec, session 18 | The pace check allowed 115 requests in a second and 220 in two. | "My test allows 115" is a weak proof of a cap of 100. | A derived bound, and the human chose its 11 over 6 (37). |
| 2 Dec, session 18 | Five attempts. | Eight, to hold through a short outage of the provider. | Waits of up to two minutes in all (12). |
| 3 Dec, session 21 | The email body appeared at once; the handoff's Phone and Desktop switch; a stepper that is no navigation; a provider that logs nothing. | Found by using the finished app. | The reveal keeps its pace, the switch is gone, the stepper leads back to the audience, the provider logs its counters (21). |
| 4 Dec, session 22 | Each session reviewed its own change. | Audit the whole repo before submission. | Three fixes no single review had found (40 to 42). |

Once the other way: the human asked for `{{city}}` as a second variable and for a lone brace to pass. The agent recommended against both, which the locked content spec pins, and the human deferred them (session 21).

## 1. Two Claude calls

**Chosen.** Two calls: the rule as JSON without streaming, then the copy as streamed JSON.

**Why.** The two outputs differ in shape and in how they fail. Each gets its own schema, validator and retry loop, and the marketer fixes the audience before any copy is written.

**Rejected.** One call for both: a bad rule discards good copy, and copy cannot stream while the rule is being checked. An agent loop in which Claude queries counts and refines: non-deterministic, slower, harder to test.

**Evidence.** `internal/llm/llm.go`: `Client` has two methods, and neither has a parameter that could carry recipient data.

## 2. Structured output and streaming of structured content

**Chosen.** Structured outputs (`output_config.format`) on both calls. The copy streams: the backend forwards each field's text as it arrives, then parses and validates the complete JSON. The page treats streamed text as a draft until `validated`.

**Why.** The case asks for validated JSON and for copy that streams, and this weakens neither. With the shape guaranteed by the API, the validators check meaning.

**Rejected.** JSON asked for in the prompt: no guarantee, and parse failures become a retry class of their own. A forced tool call: current models reject a forced `tool_choice`. Plain text with markers: not JSON. Complete JSON animated in the page: not streaming.

**Evidence.** `internal/llm/fields_test.go`: the 55 recorded deltas, and a text cut at every position, add up to what `encoding/json` makes of the whole.

## 3. Segment rule language and compilation

**Chosen.** A flat AND list drawn from a field catalog: attribute checks (`eq`, `in`) and event checks (did or did not, `within_days`). The compiler takes identifiers from the catalog, passes every value as a placeholder and turns event checks into `EXISTS` or `NOT EXISTS`. The audience query runs read-only with a statement timeout.

**Why.** LLM output is only ever a lookup key or a query parameter. One catalog drives the validator, the compiler, the JSON Schema and the prompt, so they cannot drift apart. `EXISTS` keeps each user to one row.

**Rejected.** SQL from Claude: forbidden, and unsafe. A nested boolean tree: structured outputs take no recursive schema, and it is harder to validate and to show to a human. One slot per known filter: every new filter changes the schema and the page. Cost of the choice: no OR across different fields.

**Evidence.** `internal/segment/segment_spec_test.go`, `fuzz_spec_test.go`, `query_spec_test.go` and `internal/campaign/audience_spec_test.go`: 199 cases, red `5ece4ed`, green `fbf573e`. The fuzz ran 13,958,034 executions and found no SQL text that holds a value.

## 4. Validation loop and failure classes

**Chosen.** Up to three attempts, each retry carrying the validator's messages. A reply that was cut off is retried once with twice the `max_tokens`. A refusal is not retried. A first reply that says nothing in the brief applies is not retried and is not a failure: nobody matches.

**Why.** Feedback converges quickly, the bound keeps cost and latency predictable, and copy is never silently rewritten.

**Rejected.** No retry. A blind retry. Repair in code, such as cutting the SMS: it hides the problem and can cut an offer in half. Asking again for "at least one condition" when nothing applies: in two of three runs the model then invented conditions, once `purchase did_not 1`, which is nearly everyone.

**Evidence.** `internal/llm/rule_spec_test.go`: 49 cases, red `140e42b`, green `2036968`. One loop serves both calls, so these cases guard the copy too.

## 5. Guarding against a valid but wrong audience

**Chosen.** Four deterministic guards plus the human. An `unmapped` list holds the parts of the brief the rule could not express. An empty rule is refused, because it would reach everyone. Enum values are checked against the database and, for cities, Turkey's 81 provinces. The validated rule is rendered as text with the count and sample people.

**Why.** The wrong audience is the most expensive mistake here. The marketer approves what the system will do, rendered by the same check the SQL is compiled from.

**Rejected.** Trusting a valid rule. Asking Claude to explain its rule: the explanation can disagree with the rule. A second model as a checker: more cost, and another output to validate.

**Evidence.** `TestValidateRejectsAValueOutsideTheAllowedSet` (`internal/segment/segment_spec_test.go`). In the eval two briefs with an injected instruction gave only the conditions they describe in 40 of 40 trials.

## 6. Running and testing without an API key

**Chosen.** A scripted fake for tests. A demo fake for running without a key, with scenarios chosen by a marker at the end of the brief. Wire tests that replay recordings of the real API through the real adapter. `LLM_PROVIDER=auto` uses the fake when no key is set, and the mode is shown in a banner and in `/health`.

**Why.** The reviewer runs one command, and the scenarios make the validation loop visible without a key. A key that is set but rejected is an error, never a silent fallback.

**Rejected.** A fake alone: the Claude adapter stays untested. An explicit flag as the only switch: one more step for the reviewer.

**Evidence.** `internal/llm/claude_test.go` replays a rule, a streamed copy, a refusal, cut-off replies and 429, 401 and 400, and every case asserts that the request has no `thinking` field. `make test` gets no key.

## 7. Models per call, chosen by eval

**Chosen.** Model and effort per call from env. The defaults come from the eval: Haiku 5.5 at its own effort for the rule, Sonnet 5.5 at low effort for the copy. The adapter never sends a `thinking` field.

**Why.** Use the cheapest model that passes, decided on evidence and by a rule fixed before the run. Every model accepts a request without `thinking`, so a model switched through env cannot be answered with a 400.

**Rejected.** One model for both calls: it overpays on one. A choice by reputation. Haiku 5.5 for the copy: asked to shorten saved copy, it cut the marketer's code in 2 of 3 repeats. Opus 5.5: more than the task needs, at twice Sonnet's price.

**Evidence.** [docs/evals.md](docs/evals.md), one line per trial in `docs/evals/`: both models passed 160 of 160 rule trials at ten repeats, and a rule call costs $0.0005 on Haiku against $0.0081.

## 9. Limits, character counting, personalization

**Chosen.** Unicode code points: SMS 160, subject 80. The check uses the longest first name in the audience, and the worker checks again for each recipient. Variables go through a plain replacer over a whitelist. The backend is the only validator, and the page shows the server's numbers.

**Why.** One definition of length, in one place, that holds for every recipient.

**Rejected.** Bytes: `ş` is two. UTF-16 units: an emoji counts as two. GSM-7 and UCS-2 segments, as a real provider bills: correct, and out of scope. The template's own length: it breaks for long names. Go's `text/template`: the same `{{ }}` delimiters would make marketer or LLM text a template injection.

**Evidence.** `internal/content/content_spec_test.go`: 161 cases, red `930b21e`, green `d6ade43`. Through HTTP an SMS of 145 letters and the variable is refused as 161 of 160.

## 10. Queue: Postgres table with SKIP LOCKED

**Chosen.** The `messages` table is the queue. One statement claims a batch: a CTE picks the due rows `FOR UPDATE SKIP LOCKED` and the UPDATE makes them `sending`.

**Why.** The case caps sending at 100 a second per channel, so the queue never needs more than 200 dequeues a second. Enqueue commits with approval, so there is no outbox. Backoff is a column that survives a restart, and the dashboard reads the rows the worker writes.

**Rejected.** River: a second jobs table beside `messages`, and it hides the retry design. Redis or a broker: a dual write that needs an outbox, awkward per-message delays, and one more container. Cost of the choice: polling, and vacuum pressure at high volume.

**Evidence.** `TestConcurrentClaimersNeverReceiveTheSameRow` (`internal/sender/worker_spec_test.go`): 16 claimers take 400 rows and none comes back twice. Live, 8,002 messages completed in 52 s.

## 11. Delivery semantics and duplicate prevention

**Chosen.** At least once, made effectively once by an idempotency key. "The same message" is one (campaign, user, channel).

| Path to a duplicate | Guard |
|---|---|
| Double click or client retry on approve | Conditional UPDATE and insert in one transaction; UNIQUE (campaign, user, channel) |
| Two workers claim one row | `SKIP LOCKED`, with the status change in the same statement |
| Timeout or crash after the provider accepted | The message id as `Idempotency-Key` on every attempt |
| Reaper and a stalled worker both finalize | Finalize fenced by `attempts` |
| The rule matches a user twice | Event conditions compile to `EXISTS` |
| Two user rows share a phone or email | UNIQUE on `users.phone` and `users.email` |
| Approve races with an edit | `content_version` on approve; a mismatch answers 409 |

**Why.** Each layer closes one concrete path, and the last line of defence sits at the receiver, where a duplicate would be felt.

**Rejected.** At most once: no duplicates, but any failure loses the message. Claiming exactly once: not possible across a network without the receiver. Cost of the choice: it depends on a provider that honours the key, and a message that gave up may have been delivered.

**Evidence.** `TestChaosRunWithEveryFailureModeOn` (`internal/sender/worker_spec_test.go`): 1,375 requests with every failure on, and no key or recipient is in the provider's ledger twice. Live over 5,000 users: 7,930 sent, at most one delivery per recipient.

## 12. Retry policy

**Chosen.** By outcome. 2xx is sent. 429 is retried after `Retry-After`. 5xx, a timeout and a network error are retried with exponential backoff and full jitter. Any other 4xx fails at once. Eight attempts, a 1 s base, a 60 s cap. The policy is a pure function, and its delay is stored as `next_attempt_at` on the database clock.

**Why.** It never retries what cannot succeed, jitter spreads the retries, and backoff survives a restart.

**Rejected.** A fixed delay. Backoff without jitter: retries come in waves. Five attempts, the first value: used up in about 8 seconds, so a short outage failed every message in flight. Cost of the choice: an outage longer than about two minutes still does, and there is no manual re-drive.

**Evidence.** `internal/sender/policy_spec_test.go`: 190 cases, red `ecb471b`, green `4107feb`, and eight attempts by an approved fix to the locked file (`a5c0f26`). Live, none of 8,002 messages gave up.

## 15. Campaign state machine, idempotent approval, content version

**Chosen.** A conditional UPDATE (`WHERE status = expected`) for every transition. Approval and the message insert are one transaction, so there is no `approved` state. Approve, save and generate carry `content_version`, and a mismatch answers 409. A repeated approve answers the same 200.

**Why.** The database decides the winner of a race. The version guarantees that what was approved is what was previewed.

**Rejected.** Read the status, then write: it races. Two steps with an `approved` state between them: a crash strands the campaign. Cost of the choice: materialization is synchronous, which is fine for thousands of recipients and would be chunked for millions.

**Evidence.** `internal/httpapi/approval_spec_test.go`: red `19898a8`, green `0d5897d`. On the seed, twenty approvals sent at once left 944 rows for 472 people.

## 19. Backend language, layout and dependencies

**Chosen.** Go. Packages by domain under `internal/`, one `cmd/` directory per binary. Standard library first, and five dependencies: `pgx` with plain SQL, `goose`, `x/time/rate`, `anthropic-sdk-go`, `prometheus/client_golang`. An interface only where there are two implementations.

**Why.** Goroutines fit a rate-limited sender, and streaming is plain `net/http`. The pure packages (segment, content, retry policy) import no I/O, so their tests need no database. The claim query and the conditional updates are what a reviewer wants to read.

**Rejected.** PHP, which the case also allows: a long-lived worker and streaming responses need extra runtime pieces. Packages by layer: a feature ends up spread across the tree. An ORM: it hides the SQL.

**Evidence.** `go.mod` requires those five directly and nothing else.

## 20. Compose topology

**Chosen.** Six services: `db`, `setup`, `api`, `worker`, `mockprovider`, `web`. One image holds the four Go binaries. `setup` migrates and seeds once. nginx serves the page and proxies `/api`, with buffering off and the api's address looked up per request. Only the web port is published, on `127.0.0.1`. The key is passed as `${ANTHROPIC_API_KEY:-}`.

**Why.** One command with no `.env`. One origin, so no CORS. A rebuilt api is reached without restarting nginx. The app has no login, so it does not listen on the network.

**Rejected.** The host name written into `proxy_pass`: resolved once, so a rebuilt api answered 502. `depends_on` with `restart: true`: it missed a container that was removed and created again. `env_file`: it fails without a `.env`, which is the reviewer's situation.

**Evidence.** A clean clone with no `.env`, at submission: `docker compose up --build`, the flow through the page to "Completed · 771 of 781 messages sent", and `make test` green.

## 21. Frontend: contract first, design handoff, review gate

**Chosen.** `docs/API.md` and `docs/DESIGN_BRIEF.md` come first. The Claude Design handoff is made against them and reviewed before any Vue code. The page is a projection of the server-side campaign status: two routes, no client store, no router. Styling follows the handoff as delivered, and the backend is the only validator.

**Why.** A design made against real fields and real states needs no rework, the gate catches a mismatch before code depends on it, and a refresh restores the right screen.

**Rejected.** Designing freely and bending the API to fit. Building with no design. Revising the handoff: no finding needed a new design, so the verdict was "accept, with cuts", eight of them, each removing something the contract cannot supply.

**After testing (3 Dec).** Three things are not the handoff's: the reveal keeps its pace after the stream ends, the email has no Phone and Desktop switch, and on Messages the stepper leads back to the audience.

**Evidence.** Page and frame were compared by one script that reads the place, size, font and colour of every text: A3's 45 texts are at the frame's place. The pure rules are 22 Vitest tests in `web/src/*.test.ts`.

## 22. Testing strategy

**Chosen.** Red-first on six parts: segment validator and compiler, LLM validation loop, content validator, idempotent approval, retry policy, duplicate prevention. The human approves the stubs. A subagent that has only the Write tool writes the spec tests from the stubs' `go doc`. They are seen failing, locked by checksum in `spec-tests.lock`, and frozen by a hook that fails closed. Database behaviour runs against real Postgres, and delivery is asserted at the mock provider's ledger.

**Why.** An author who has not seen the implementation cannot write tests that mirror its bugs. Red-then-green commits show how AI output was verified.

**Rejected.** Tests after the code. TDD everywhere: slow, and it tests code that will be thrown away. A hook that blocks every test file: it blocks ordinary tests too, and a shell command walks past it. Cost of the choice: the lock is tamper-evident, not tamper-proof; a lock rewritten by hand shows only in the diff.

**Evidence.** `spec-tests.lock` holds nine files, and `make verify-spec` passes; the red and green commits are in entries 3, 4, 9, 12 and 15. Where spec tests passed on their first run, guards were broken one at a time: in item 11, 25 of 32 failed a locked test and the other 7 an ordinary one.
