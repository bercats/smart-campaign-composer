# Session 04: schema, migrations, seed (work item 2)

It answered the reviewer's question on concurrent content generation with a lease, recorded as decided under item 3. It then built work item 2: the final schema with constraints, a deterministic 5,000-user seed whose example-brief cohort is 472 users, an integration harness on a throwaway Postgres, and four integration tests. It found and fixed a seed bug where Postgres pushed a random() filter down to a VALUES list, checked the flow in the browser, ran /ponytail-review and fixed both findings.

Claude Code session, 29 Nov 2026 14:52 to 29 Nov 2026 16:19 UTC. Model `claude-opus-5-5`. 2 prompts, 50 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The last steps (merging to main and pushing) happened after this export.

---

## Prompt 1 (29 Nov 14:52 UTC)

Before item 2, notes from my review of item 1:

1.  Keep the test line you added to item 2 (repeated audience or approve
  answers 409 and adds no rows). I'd rather have it now than wait for item 9.

2. A question from me, POST /campaigns/{id}/content checks the status, streams,

  and saves only at the end, so two tabs can both start generating. With
  fake content it's harmless, but from item 6 each one is a paid Claude
  call. I think item 3 should handle this in the API contract, maybe with
  a generating status. Tell me if you see a better option, and add it as
  an open question under item 3 in docs/PLAN.md.

Then do work item 2 from docs/PLAN.md, following the session protocol.
Restate the scope before writing code.

And also, I've manually tested the back button on Chrome, it's working. When I press the back button, the form is still usable.

### Claude

**Plan**

- [ ] Read PLAN.md item 2 and the code it touches
- [ ] Add concurrent-generation open question to item 3
- [ ] Restate item 2 scope
- [ ] Implement item 2
- [ ] Run make test
- [ ] Run /ponytail-review and fix findings
- [ ] Update PLAN status, DECISIONS, export session

**Bash**: Read plan, decisions, and git history

````bash
cat docs/PLAN.md; echo ----; cat DECISIONS.md; echo ----; git log --oneline -15; ls; git log main --oneline -5
````

<details><summary>Result (51 lines)</summary>

````text
<persisted-output>
Output too large (67.3KB). Full output saved to: ~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-concurrent-campaign-content-f67def/ea0c651a-4ee7-425f-93f9-2205355055e1/tool-results/bwwe7hke4.txt

Preview (first 2KB):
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
| 2 | Schema, migrations, seed | no | M | todo |
| 3 | API contract and design brief | no | M | todo |
| 4 | Verification rails: spec-test lock, hook, CI | no | S | todo |
| 5 | Segment rule and audience | yes | M | todo |
… (cut; 51 lines in total)
````

</details>

**Bash**: List PLAN.md section headings

````bash
grep -n "^##\|^### " docs/PLAN.md | head -80
````

<details><summary>Result (26 lines)</summary>

````text
11:## How to use this file
18:## Overview
42:## Tracks and gates
51:## Session protocol
66:## TDD protocol
79:## Work items
81:### 1. Walking skeleton
116:### 2. Schema, migrations, seed
150:### 3. API contract and design brief
198:### 4. Verification rails: spec-test lock, hook, CI
225:### 5. Segment rule and audience (TDD)
258:### 6. LLM layer and validation loop (TDD)
302:### 7. Content: validator, generation, editing (TDD)
334:### 8. Evals and model defaults
367:### 9. Approval and materialization (TDD)
394:### 10. Mock provider
417:### 11. Worker (TDD)
462:### 12. Dashboard stream, metrics, health
478:### 13. Design handoff review
499:### 14. Frontend: foundation, brief, audience
512:### 15. Frontend: content screen and email layout
530:### 16. Frontend: approval, dashboard, states
541:### 17. Scheduled sending (optional)
549:### 18. Submission (mandatory)
559:## Suggested pace
575:## Deferred and out of scope
````

</details>

**Bash**: Read protocol and items 1–3

````bash
sed -n 42,200p docs/PLAN.md
````

<details><summary>Result (159 lines)</summary>

````text
## Tracks and gates

- **Backend track:** items 4 to 12. Items 10 and 11 depend only on item 2 and can be pulled ahead if the LLM items stall.
- **Design track:** item 3, then the Claude Design session, then item 13, then items 14 to 16.
- **Item 3 has no code dependency.** It can run in parallel with items 1 and 2 so the Design session starts sooner.
- **A frontend item needs two things:** item 13 passed, and the endpoints it calls serving the shapes in `docs/API.md`. The logic behind them does not have to be final, because the demo fake (item 6) can produce every state.
- **Until item 14,** every backend item keeps the skeleton's bare page able to complete the flow.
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
… (cut; 159 lines in total)
````

</details>

**Bash**: Read memories and compare branch with main

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/*.md; git fetch -q 2>/dev/null; git log --oneline HEAD..main; git log --oneline main..HEAD | head; git worktree list
````

<details><summary>Result (37 lines)</summary>

````text
- [Parallel sessions land on main](parallel-sessions-land-on-main.md) — check main before building shared tooling and right before merging
- [Docker runtime is OrbStack](docker-runtime-is-orbstack.md) — may be stopped at session start; `orbctl start`; every worktree's stack wants port 8080
---
name: docker-runtime-is-orbstack
description: "Docker on this Mac is OrbStack and may be stopped at session start; `orbctl start` brings it up in seconds"
metadata:
  node_type: memory
  type: reference
  originSessionId: db0283e7-4754-44c7-a937-65a789f58feb
  modified: 2026-11-28T22:25:19.507Z
---

Docker on this machine is provided by OrbStack, not Docker Desktop. On 2026-11-29, at the start of the walking-skeleton session, the daemon was down: `docker ps` failed with `dial unix ~/.orbstack/run/docker.sock: connect: no such file or directory`. `orbctl start` (at `/opt/homebrew/bin/orbctl`) brought it up in about two seconds.

I started it without asking, and the user has not said whether that is fine as a habit. It is their local container runtime and starting it is easy to undo, but say that you did it.

Related: Compose project names come from the worktree directory, so each session's stack has its own containers and database volume, while all of them want host port 8080. See [[parallel-sessions-land-on-main]] for why several sessions can be live at once.
---
name: parallel-sessions-land-on-main
description: The user runs several Claude sessions on this repo at once and each merges to main; check main before building shared tooling and right before merging
metadata:
  node_type: memory
  type: project
  originSessionId: a1a21bb9-d901-413d-8304-77cb67d2833b
  modified: 2026-11-28T21:28:20.222Z
---

On 2026-11-29 two sessions each wrote a session-export script in the same minute. The planning session merged `ai-sessions/render.py` to `main` while the tooling session committed `ai-sessions/to_markdown.py` on its own branch. The fast-forward was refused and the second script was not merged.

**Why:** the user runs sessions in parallel (the backend and design tracks in `docs/PLAN.md` are planned the same way), and each session merges to `main` when it ends.
… (cut; 37 lines in total)
````

</details>

**Bash**: List tracked files and read Makefile, compose

````bash
git ls-files | grep -v '^design/\|^ai-sessions/\|^web/public' ; echo; cat Makefile docker-compose.yml 2>/dev/null || ls;
````

<details><summary>Result (84 lines)</summary>

````text
.claude/settings.json
.dockerignore
.env.example
.gitignore
CLAUDE.md
DECISIONS.md
Dockerfile
Makefile
README.md
cmd/api/main.go
cmd/mockprovider/main.go
cmd/setup/main.go
cmd/setup/seed.sql
cmd/worker/main.go
compose.yaml
docs/CASE.md
docs/CASE.tr.md
docs/PLAN.md
docs/architecture-1 Components.drawio.png
docs/architecture-2 Campaign flow.drawio.png
docs/architecture-3 State machines.drawio.png
docs/architecture.drawio
go.mod
go.sum
internal/campaign/campaign.go
internal/httpapi/httpapi.go
internal/mockprovider/mockprovider.go
internal/mockprovider/mockprovider_test.go
internal/sender/sender.go
migrations/00001_init.sql
… (cut; 84 lines in total)
````

</details>

Reading the skeleton's schema, seed, and API code before restating item 2's scope.

**Bash**: Read compose, Dockerfile, migration, setup, seed

````bash
cat compose.yaml Dockerfile migrations/*.sql migrations/migrations.go cmd/setup/main.go cmd/setup/seed.sql
````

<details><summary>Result (183 lines)</summary>

````text
# docker compose up --build, then http://localhost:8080. No .env is needed.

x-go: &go
  build: .

x-database-url: &database-url postgres://app:app@db:5432/app

services:
  db:
    image: postgres:18-alpine
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: app
      POSTGRES_DB: app
    volumes:
      - dbdata:/var/lib/postgresql
    healthcheck:
      # Over TCP on purpose: during first-time init Postgres listens on its socket only,
      # and a socket check would report healthy before the real server is up.
      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "app", "-d", "app"]
      interval: 2s
      timeout: 3s
      retries: 30

  # Runs once and exits: migrations, then the seed.
  setup:
    <<: *go
    command: ["setup"]
    environment:
      DATABASE_URL: *database-url
… (cut; 183 lines in total)
````

</details>

**Bash**: Read campaign, httpapi, sender, api main

````bash
cat internal/campaign/campaign.go internal/httpapi/httpapi.go internal/sender/sender.go cmd/api/main.go; cat .env.example; cat go.mod
````

<details><summary>Result (488 lines)</summary>

````text
// Package campaign owns the campaigns and messages tables and every campaign status change.
package campaign

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("campaign not found")
	// ErrConflict means the campaign is not in the status the action needs.
	ErrConflict = errors.New("campaign is in the wrong status for this action")
)

// Content is the copy for both channels. EmailBody is plain text, paragraphs separated by blank lines.
type Content struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

type Campaign struct {
	ID            int64     `json:"id"`
	Brief         string    `json:"brief"`
	Status        string    `json:"status"`
… (cut; 488 lines in total)
````

</details>

**Bash**: List decision headings and case brief lines

````bash
grep -n "^#" DECISIONS.md; echo; grep -n -i "brief\|event\|seed\|segment\|consent\|son 30\|sepet" docs/CASE.md | head -40
````

<details><summary>Result (26 lines)</summary>

````text
1:# Decisions
12:## Summary
33:## Smaller decisions
50:## 1. Two Claude calls
68:## 2. Structured output and streaming of structured content
92:## 3. Segment rule language and compilation
111:## 4. Validation loop and failure classes
137:## 5. Guarding against a valid but wrong audience
161:## 6. Running and testing without an API key
189:## 7. Models per call, chosen by eval
207:## 9. Limits, character counting, personalization
236:## 10. Queue: Postgres table with SKIP LOCKED
257:## 11. Delivery semantics and duplicate prevention
287:## 12. Retry policy
313:## 15. Campaign state machine, idempotent approval, content version
336:## 19. Backend language, layout and dependencies
365:## 20. Compose topology
412:## 21. Frontend: contract first, design handoff, review gate
434:## 22. Testing strategy

17:Example brief (Turkish, as a marketer would write it): "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
20:1. Audience is derived: Claude produces a segment rule from the brief, the UI shows how many people it will reach.
31:- The segment rule produced by Claude is validated in the backend; LLM output is never executed directly as SQL.
32:- A user without consent for a channel never receives a message on that channel.
54:- Fake user data: a seed of a few thousand users. Fields are our choice (name, email, phone, city, purchase history, channel consents, etc.).
64:- One-command setup with `docker compose up` (including seed data and mock provider)
````

</details>

**Bash**: Read relevant DECISIONS sections

````bash
sed -n 1,50p DECISIONS.md; sed -n 92,111p DECISIONS.md; sed -n 236,336p DECISIONS.md; sed -n 434,520p DECISIONS.md
````

<details><summary>Result (199 lines)</summary>

````text
# Decisions

Why the system is built the way it is. The two tables are the short version: every decision, the choice, and the reason in one line. The sixteen decisions in the first table shaped the system. Each has a full entry below with the options that were considered, what the choice costs, and the evidence. Numbers are stable, so the full entries skip the numbers that live in the second table.

A full entry ends with its status and its evidence:

- **Status** is one of **planned** (decided, not built yet), **implemented** (built, evidence filled in), **changed** (the decision moved during implementation; the entry says how and why) and **designed, not built** (thought through and left out on purpose).
- **Evidence**, once filled, is concrete: test file paths, red and green commit hashes, numbers from runs. "To fill" marks what is still owed.

Requirements are in [docs/CASE.md](docs/CASE.md). The work order is in [docs/PLAN.md](docs/PLAN.md).

## Summary

| # | Decision | Choice | Why |
|---|---|---|---|
| [1](#1-two-claude-calls) | Two Claude calls | The rule as JSON without streaming, then the copy as streamed JSON. | Each output gets its own schema, validator and retry loop, and the marketer fixes the audience before any copy is written. |
| [2](#2-structured-output-and-streaming-of-structured-content) | Structured output and streaming | Structured outputs on both calls. Copy fields are forwarded as they stream, then the complete JSON is parsed and validated. | The case wants validated JSON and copy that streams. This meets both without weakening either. |
| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and turns event checks into `EXISTS`. | LLM output is only ever a lookup key or a query parameter, and one catalog drives the validator, the compiler, the schema and the prompt. |
| [4](#4-validation-loop-and-failure-classes) | Validation loop | Up to three attempts, each retry carrying the validator's messages. Truncation is retried once with a larger `max_tokens`. A refusal is not retried. | Feedback converges quickly, the bound keeps cost and latency predictable, and copy is never silently rewritten. |
| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the database, 
… (cut; 199 lines in total)
````

</details>

**Bash**: Look for open-question format, items 7, 9, deferred list

````bash
grep -n -i "open question\|question" docs/PLAN.md | head; sed -n 302,334p docs/PLAN.md; sed -n 367,394p docs/PLAN.md; sed -n 575,640p docs/PLAN.md
````

<details><summary>Result (78 lines)</summary>

````text
### 7. Content: validator, generation, editing (TDD)

**Goal.** Streamed copy that fits the channel limits for every recipient.

**Build.**

- `internal/content`, with no I/O:
  - Content: `sms`, `email_subject`, `email_body` (plain text, paragraphs separated by blank lines).
  - `Validate(content, longestFirstName)` returns every problem. Rules: lengths in Unicode code points after substitution (SMS 160, subject 80); only whitelisted variables, starting with `{{first_name}}`; no malformed braces; no empty field.
  - `Render(text, user)`: a plain replacer over the whitelist. Never a Go template.
  - Email layout: a placeholder `html/template` file with the text passed as data. Item 15 replaces it with the layout from the handoff.
- Incremental field extractor: turns the streamed JSON text into per-field deltas.
- `POST /campaigns/{id}/content`, with an optional note for a regeneration. It streams the events defined in `docs/API.md`, stores the validated content, and moves the campaign from `audience_ready` to `content_ready`. It can be called again in `content_ready`.
- `PUT /campaigns/{id}/content` saves a manual edit, returns the validation result and increments `content_version`.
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
- Saving 161 characters is rejected by the server.
… (cut; 78 lines in total)
````

</details>

**Bash**: Check other branches and running containers

````bash
for b in claude/case-study-architecture-2d3d30 claude/ponytail-docs-tooling-ffbec6 claude/project-setup-bb31ea; do echo "== $b"; git log --oneline main..$b | head -5; done; docker ps --format '{{.Names}} {{.Ports}}' 2>&1 | head
````

<details><summary>Result (8 lines)</summary>

````text
== claude/case-study-architecture-2d3d30
== claude/ponytail-docs-tooling-ffbec6
== claude/project-setup-bb31ea
wizardly-joliot-db5f91-web-1 127.0.0.1:8080->80/tcp
wizardly-joliot-db5f91-worker-1 
wizardly-joliot-db5f91-api-1 
wizardly-joliot-db5f91-db-1 5432/tcp
wizardly-joliot-db5f91-mockprovider-1
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- The contract and the skeleton's routes agree, or the differences are listed.

**After this item.**
````

With:

````text
- The contract and the skeleton's routes agree, or the differences are listed.

**Open question: concurrent generation.** `POST /campaigns/{id}/content` checks the status, streams, and saves only at the end, so two tabs (or a double click) can both start generating. With the fake this is harmless; from item 6 each one is a paid Claude call, and the slower one fails its save or, once regeneration exists in `content_ready`, overwrites the other. The contract has to say what a second POST gets while one is running. Options:

- A `generating` status. Visible to every tab and to a refresh, but it is a business state for what is really a lock: it adds transitions to the state table, and a crashed or abandoned stream strands the campaign unless something reaps it.
- A generation lease, the same 
… (cut; 11 lines in total)
````

</details>

**Item 2 scope, restated** (I'm going ahead with it; the assumptions are listed so you can correct them):

- **Schema** (`migrations/00001_init.sql`, edited in place):
  - `users` gets `city` and both consent flags. `email` and `phone` are UNIQUE.
  - New `events` table. `type` is CHECKed against `product_view`, `add_to_cart` and `purchase`, with an index on (user, type, occurred_at).
  - `campaigns` gets `rule`, `content_version` and `updated_at`, plus a status CHECK. There are two more CHECKs: from `audience_ready` on a rule must be present, and from `content_ready` on content must be present.
  - `messages` gets the queue columns, CHECKs on channel and status, UNIQUE (campaign, user, channel), the partial claim index and the dashboard index. `sent_at` must be set exactly when the status is `sent`.
- **Seed:** about 5,000 deterministic users and their events, in SQL with `setseed` and dates relative to `now()`. The example brief ("İstanbul, added to cart in the last 30 days, no purchase in the last 30 days") should match a few hundred users with mixed consent. A sprinkling of long Turkish double first names is included.
- **Setup:** migrate, then seed only when `users` is empty. Migration moves into `internal/db` so the test harness can reuse it.
- **Test harness** (`internal/db`, tag `integration`): it requires `TEST_DATABASE_URL`, rebuilds the schema once per test process, then truncates the tables and loads a small fixture. `make test` starts a throwaway Postgres on tmpfs and runs `go test -tags integration -p 1 ./...`. `-p 1` stops packages from truncating each other's data.
- **Tests:** constraint rejections, setup run twice, cohort not empty, and a repeated audience or approve answering 409 with no new rows.
- **Skeleton touch-ups the new constraints force:** derive-audience stores a placeholder rule (item 5 replaces it), and the worker sets `sent_at`.
- **Not in scope:** consent in queries, the real rule and the concurrent-generation fix. That fix is now an open question under item 3.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def/migrations/00001_init.sql` (58 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def/cmd/setup/seed.sql` (34 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def/cmd/setup/seed.sql`

<details><summary>Change</summary>

Replaced:

````text
WHERE random() < t.p
ORDER BY u.id, t.type; -- a fixed row order, so the seeded random() calls land on the same rows each run
````

With:

````text
WHERE random() < t.p;
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def/cmd/setup/seed.sql`

<details><summary>Change</summary>

Replaced:

````text
-- setseed makes every run produce the same users; event dates are relative to now(), so
````

With:

````text
-- setseed makes every run produce the same users and events (same Postgres version, same plan);
-- event dates are relative to now(), so
````

</details>

**Bash**: Check pgx simple protocol use for no-arg Exec

````bash
cd $(go env GOMODCACHE)/github.com/jackc/pgx/v5@v5.13.0 && grep -n "len(arguments) == 0" -A4 conn.go | head -20; grep -n "func OpenDBFromPool" stdlib/sql.go
````

<details><summary>Result (7 lines)</summary>

````text
525:	if len(arguments) == 0 {
526-		mode = QueryExecModeSimpleProtocol
527-	}
528-
529-	defer func() {
250:func OpenDBFromPool(pool *pgxpool.Pool, opts ...OptionOpenDB) *sql.DB {
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def
````

</details>

**Bash**: Create internal/db with Migrate and test harness

````bash
mkdir -p internal/db && cat > internal/db/db.go <<'EOF'
// Package db holds what every database user shares: the migrations runner and, under the
// integration build tag, the test harness.
package db

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"

	"github.com/bercats/smart-campaign-composer/migrations"
)

// Migrate applies every pending migration.
… (cut; 96 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
(Bash completed with no output)
````

</details>

**Bash**: Rewrite setup main to use db.Migrate and guard seed

````bash
cat > cmd/setup/main.go <<'EOF'
// Command setup runs once before the other services: it applies the migrations and seeds an empty database.
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/bercats/smart-campaign-composer/internal/db"
)
… (cut; 52 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
(Bash completed with no output)
````

</details>

The schema, seed, migration runner and test harness are written. Next: the small skeleton fixes the new constraints require, then the tests.

**Bash**: Patch skeleton for rule, sent_at, updated_at

````bash
python3 - <<'EOF'
import re
p='internal/campaign/campaign.go'
s=open(p).read()
s=s.replace('''// DeriveAudience moves a draft to audience_ready. The skeleton has no rule to store yet.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return transition(ctx, db, `UPDATE campaigns SET status = 'audience_ready' WHERE id = $1 AND status = 'draft'`, id)
}''','''// DeriveAudience moves a draft to audience_ready.
// shortcut: stores an empty placeholder rule that matches everyone; item 5 stores the derived rule.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return transition(ctx, db,
		`UPDATE campaigns SET rule = '{"conditions": []}', status = 'audience_ready', updated_at = now()
		 WHERE id = $1 AND status = 'draft'`, id)
}''')
s=s.replace("`UPDATE campaigns SET content = $2, status = 'content_ready' WHERE","`UPDATE campaigns SET content = $2, status = 'content_ready', updated_at = now() WHERE")
… (cut; 24 lines in total)
````

<details><summary>Result (3 lines)</summary>

````text
internal/campaign/campaign.go | 11 +++++++----
 internal/sender/sender.go     |  4 ++--
 2 files changed, 9 insertions(+), 6 deletions(-)
````

</details>

**Bash**: Write schema and setup integration tests

````bash
cat > internal/db/schema_test.go <<'EOF'
//go:build integration

package db_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bercats/smart-campaign-composer/internal/db"
)
… (cut; 119 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
(Bash completed with no output)
````

</details>

**Bash**: Add long-name check and HTTP 409 test

````bash
python3 - <<'EOF'
p='cmd/setup/setup_test.go'
s=open(p).read()
s=s.replace('''	// The case's brief:''','''	var longest int
	if err := pool.QueryRow(ctx, `SELECT max(char_length(first_name)) FROM users`).Scan(&longest); err != nil {
		t.Fatal(err)
	}
	if longest < 16 {
		t.Errorf("want some long first names for the length checks, the longest has %d letters", longest)
	}

	// The case's brief:''')
open(p,'w').write(s)
EOF
cat > internal/httpapi/httpapi_test.go <<'EOF'
… (cut; 80 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
(Bash completed with no output)
````

</details>

**Bash**: Wire test-db into compose and Makefile, vet

````bash
python3 - <<'EOF'
p='internal/httpapi/httpapi_test.go'
s=open(p).read()
s=s.replace("// shortcut: item 9's approval spec tests replace this (concurrency, version check, repeat answers 200).","// Item 9's approval spec tests replace this: there a repeated approve answers the same 200.")
open(p,'w').write(s)
p='compose.yaml'
s=open(p).read()
old='''  go-test:
    profiles: [test]
    build:
      context: .
      target: build
    command: ["go", "test", "./..."]
'''
new='''  # Unit and integration tests. -p 1 runs one package at a time, because they share test-db.
… (cut; 63 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
(Bash completed with no output)
````

</details>

**Bash**: Run make test

````bash
time make test 2>&1 | grep -v "^#\|^ => \|^\[+\]\|Building\|Built\|resolve\|transferring\|DONE\|CACHED" | tail -40
````

<details><summary>Result (32 lines)</summary>

````text
Container concurrent-campaign-content-f67def-test-db-1 Waiting 
 Container concurrent-campaign-content-f67def-test-db-1 Healthy 
 Container concurrent-campaign-content-f67def-go-test-run-58d488b3d87e Creating 
 Container concurrent-campaign-content-f67def-go-test-run-58d488b3d87e Created 
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
2026/11/29 14:58:04 INFO setup done, users seeded
2026/11/29 14:58:04 INFO setup done, users already seeded
--- FAIL: TestSetupSeedsOnceAndCoversTheExampleBrief (0.43s)
    setup_test.go:66: example-brief cohort: 0 users, 0 with SMS consent, 0 with email consent, 0 with neither
    setup_test.go:68: want a few hundred users in the example-brief cohort, got 0
    setup_test.go:71: want mixed consent in the cohort, got sms 0, email 0, neither 0 of 0
FAIL
FAIL	github.com/bercats/smart-campaign-composer/cmd/setup	0.435s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
?   	github.com/bercats/smart-campaign-composer/internal/campaign	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.026s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.032s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.003s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
FAIL

 Container concurrent-campaign-content-f67def-test-db-1 Stopping 
 Container concurrent-campaign-content-f67def-test-db-1 Stopped 
Going to remove concurrent-campaign-content-f67def-test-db-1
 Container concurrent-campaign-content-f67def-test-db-1 Removing 
 Container concurrent-campaign-content-f67def-test-db-1 Removed 
make: *** [test] Error 1
make test 2>&1  0.25s user 0.21s system 2% cpu 17.848 total
… (cut; 32 lines in total)
````

</details>

**Bash**: Seed a scratch test-db and inspect distributions

````bash
docker compose up -d test-db >/dev/null 2>&1; sleep 3; docker compose exec -T test-db psql -U app -q <<'EOF'
\i /dev/stdin
EOF
docker compose exec -T test-db psql -U app -q -c "CREATE TABLE users (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, first_name text, email text, phone text, city text, sms_consent bool, email_consent bool); CREATE TABLE events (id bigint GENERATED ALWAYS AS IDENTITY, user_id bigint, type text, occurred_at timestamptz);"
docker compose exec -T test-db psql -U app -q < cmd/setup/seed.sql
docker compose exec -T test-db psql -U app -c "SELECT city, count(*) FROM users GROUP BY 1" -c "SELECT type, count(*), min(occurred_at), max(occurred_at) FROM events GROUP BY 1"
````

<details><summary>Result (19 lines)</summary>

````text
setseed 
---------
 
(1 row)

   city   | count 
----------+-------
 Antalya  |   491
 Ankara   |   996
 Adana    |   470
 İzmir    |  1038
 Bursa    |   488
 İstanbul |  1517
(6 rows)

     type     | count |              min              |              max              
--------------+-------+-------------------------------+-------------------------------
 product_view | 50000 | 2026-08-31 15:00:32.187315+00 | 2026-11-29 14:57:04.814378+00
(1 row)
````

</details>

*Progress note:* Postgres ran the random() draw once per type instead of once per row, so no cart or purchase events got created. I'm moving the draw into the select list.

**Bash**: Fix per-row random draw and re-check cohort

````bash
python3 - <<'EOF'
p='cmd/setup/seed.sql'
s=open(p).read()
old='''INSERT INTO events (user_id, type, occurred_at)
SELECT u.id, t.type, now() - random() * interval '90 days'
FROM users u
CROSS JOIN (VALUES ('product_view', 0.5), ('add_to_cart', 0.15), ('purchase', 0.06)) AS t (type, p)
CROSS JOIN generate_series(1, 10)
WHERE random() < t.p;'''
new='''-- The draw sits in the select list: a bare `WHERE random() < t.p` mentions only t, so Postgres pushes it
-- down to the three-row VALUES list and draws once per type instead of once per row.
INSERT INTO events (user_id, type, occurred_at)
SELECT user_id, type, now() - random() * interval '90 days'
FROM (
    SELECT u.id AS user_id, t.type, t.p, random() AS draw
… (cut; 27 lines in total)
````

<details><summary>Result (11 lines)</summary>

````text
type     | count 
--------------+-------
 product_view | 24993
 purchase     |  3005
 add_to_cart  |  7388
(3 rows)

 count | sms | email | neither 
-------+-----+-------+---------
   472 | 380 |   401 |      18
(1 row)
````

</details>

Cohort is 472 users with mixed consent (380 SMS, 401 email, 18 with neither). Checking that a reseed gives the same data, then rerunning the suite.

**Bash**: Check seed determinism, rerun make test

````bash
for i in 1 2; do docker compose exec -T test-db psql -U app -q -c "TRUNCATE users, events RESTART IDENTITY" ; docker compose exec -T test-db psql -U app -q < cmd/setup/seed.sql >/dev/null; docker compose exec -T test-db psql -U app -tA -c "SELECT md5(string_agg(u::text, ',' ORDER BY id)) FROM users u" -c "SELECT md5(string_agg(user_id||type||extract(epoch from now()-occurred_at)::int/60, ',' ORDER BY id)) FROM events"; done; docker compose rm --stop --force test-db >/dev/null 2>&1
make test 2>&1 | grep -E "^(ok|FAIL|---|\?|    )|Error|passed|failed|Test" | head -30
````

<details><summary>Result (16 lines)</summary>

````text
53800d47174e6066bc79e8e2214d515a
4da28d2012b2dfc14e932496564391ea
53800d47174e6066bc79e8e2214d515a
d9ca66fcb0ec9207b5cb5977722f014f
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.434s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
?   	github.com/bercats/smart-campaign-composer/internal/campaign	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.030s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.040s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.004s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
[2m Test Files [22m [1m[32m1 passed[39m[22m[90m (1)[39m
[2m      Tests [22m [1m[32m1 passed[39m[22m[90m (1)[39m
````

</details>

Users are identical across reseeds. The events hash differs, but that may be my rounding to minutes rather than real drift. Checking again with exact offsets:

**Bash**: Compare event offsets exactly across two reseeds

````bash
docker compose up -d test-db >/dev/null 2>&1; sleep 3; docker compose exec -T test-db psql -U app -q -c "CREATE TABLE users (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, first_name text, email text, phone text, city text, sms_consent bool, email_consent bool); CREATE TABLE events (id bigint GENERATED ALWAYS AS IDENTITY, user_id bigint, type text, occurred_at timestamptz);"
for i in 1 2; do docker compose exec -T test-db psql -U app -q -c "TRUNCATE users, events RESTART IDENTITY" ; (echo "BEGIN;"; cat cmd/setup/seed.sql; echo "CREATE TEMP TABLE IF NOT EXISTS x AS SELECT 1; SELECT md5(string_agg(user_id||type||(now()-occurred_at)::text, ',' ORDER BY id)) FROM events; COMMIT;") | docker compose exec -T test-db psql -U app -tA | tail -2 | head -1; done; docker compose rm --stop --force test-db >/dev/null 2>&1
````

<details><summary>Result (2 lines)</summary>

````text
75600d97b2e66f4d22cecad2e158a1b7
75600d97b2e66f4d22cecad2e158a1b7
````

</details>

*Progress note:* Seeding is deterministic and `make test` is green across Go and Vitest. I'm now bringing up a fresh stack for the end-to-end flow, without `web` since another worktree holds port 8080.

**Bash**: Fresh stack: seed, then drive the API flow

````bash
docker compose down -v >/dev/null 2>&1; docker compose up -d --build db setup api worker mockprovider 2>&1 | tail -3; sleep 4; docker compose logs setup | tail -3
A="docker compose exec -T api wget -qO-"
$A --post-data='{"brief":"x"}' http://localhost:8080/campaigns; echo
$A --post-data='' http://localhost:8080/campaigns/1/audience; echo
$A --post-data='' http://localhost:8080/campaigns/1/content | tail -2
$A --post-data='' http://localhost:8080/campaigns/1/approve | head -c 200; echo
sleep 3; $A --post-data='' http://localhost:8080/campaigns/1/approve 2>&1 | head -c 200; echo
docker compose exec -T db psql -U app -tA -c "SELECT status, count(*), count(sent_at) FROM messages GROUP BY 1" -c "SELECT status, rule FROM campaigns"
````

<details><summary>Result (12 lines)</summary>

````text
Container concurrent-campaign-content-f67def-api-1 Starting 
 Container concurrent-campaign-content-f67def-worker-1 Started 
 Container concurrent-campaign-content-f67def-api-1 Started 
setup-1  | 2026/11/29 14:59:36 INFO setup done, users seeded
(eval):3: command not found: docker compose exec -T api wget -qO-

(eval):4: command not found: docker compose exec -T api wget -qO-

(eval):5: command not found: docker compose exec -T api wget -qO-
(eval):6: command not found: docker compose exec -T api wget -qO-

(eval):7: command not found: docker compose exec -T api wget -qO-
````

</details>

**Bash**: Drive the API flow inside the api container

````bash
p() { docker compose exec -T api wget -qO- --post-data="$2" "http://localhost:8080$1"; echo; }
p /campaigns '{"brief":"x"}'
p /campaigns/1/audience ''
p /campaigns/1/content '' | tail -2
p /campaigns/1/approve '' | head -c 150; echo
docker compose exec -T api wget -S -qO- --post-data='' http://localhost:8080/campaigns/1/approve 2>&1 | grep HTTP
sleep 1; docker compose exec -T db psql -U app -tA -c "SELECT status, count(*), count(sent_at) FROM messages GROUP BY 1" -c "SELECT status, rule FROM campaigns"
````

<details><summary>Result (12 lines)</summary>

````text
{"id":1,"brief":"x","status":"draft","audience_count":null,"content":null,"created_at":"2026-11-29T14:59:48.519671Z"}

{"id":1,"brief":"x","status":"audience_ready","audience_count":5000,"content":null,"created_at":"2026-11-29T14:59:48.519671Z"}

{"type":"delta","field":"email_body","text":"ere!"}

{"id":1,"brief":"x","status":"sending","audience_count":5000,"content":{"sms":"Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indiri
  HTTP/1.1 409 Conflict
wget: server returned error: HTTP/1.1 409 Conflict
sent|15|15
pending|9985|0
sending|{"conditions": []}
````

</details>

*Progress note:* The flow passes on a fresh seed, with the second approve returning 409 as expected, and the worker is sending. Shutting the stack down next, then running the review.

**Bash**: Stop stack, show changed files

````bash
docker compose down -v >/dev/null 2>&1; git status --short
````

<details><summary>Result (11 lines)</summary>

````text
M Makefile
 M cmd/setup/main.go
 M cmd/setup/seed.sql
 M compose.yaml
 M docs/PLAN.md
 M internal/campaign/campaign.go
 M internal/sender/sender.go
 M migrations/00001_init.sql
?? cmd/setup/setup_test.go
?? internal/db/
?? internal/httpapi/httpapi_test.go
````

</details>

**Skill** `ponytail:ponytail-review`

**Bash**: Check README and CLAUDE.md lines the change affects

````bash
cat README.md; grep -n "internal/db\|Fast loop\|integration" CLAUDE.md
````

<details><summary>Result (27 lines)</summary>

````text
# Smart Campaign Composer

A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves, a worker sends through a queue to a mock provider, and a dashboard shows delivery live.

**Status: walking skeleton.** Every component runs and talks to the next, on fake logic: the audience is every seeded user and the copy is canned. The work order is in [docs/PLAN.md](docs/PLAN.md), the reasons are in [DECISIONS.md](DECISIONS.md).

## Run

```
docker compose up --build
```

Then open http://localhost:8080. It needs Docker only: no API key and no `.env`.

`make down` stops it. `make reset` also drops the database, so the next start seeds again.

## Test

```
make test
```

The tests run in containers, so the host needs only Docker and make.
19:make test         # everything, in containers: verify-spec, Go unit + integration, Vitest
25:Fast loop for a pure package on the host: `go test ./internal/segment/...`
43:internal/db             pool, test harness
73:- Database behaviour is tested against real Postgres (build tag `integration`), not mocks.
````

</details>

What this change does: It replaces the skeleton schema with the final data model, and constraints now block bad rows. It seeds 5,000 deterministic users with three months of events, and `setup` seeds only an empty database. It adds an integration-test harness on a throwaway Postgres that `make test` starts, plus four tests. Load assumed: one marketer on one machine, one `setup` run per start, and integration tests run one package at a time.

**Should fix**

1. **The directory map promises a pool helper that does not exist** (`CLAUDE.md:43`)
   - **What this is:** `CLAUDE.md` lists what each package holds, and agents in later sessions read it first.
   - **Problem:** The line says `internal/db` holds "pool, test harness". It actually holds the migration runner (`Migrate`) and the harness (`Open`); there is no pool helper. The file also has no line on running integration tests by hand.
   - **Fix:** Change the line to `migrations runner; test harness (build tag integration)`.
   - **If we skip it:** The item 5 session goes looking for a pool helper, or writes one that duplicates `pgxpool.New`.

**Nice to have**

2. **The harness wipes whatever database it is pointed at** (`internal/db/dbtest.go`, the `DROP SCHEMA public CASCADE` line)
   - **What this is:** The first test in each package drops the whole `public` schema and migrates it again. "Schema" here means every table at once.
   - **Problem:** Say someone sets `TEST_DATABASE_URL` to the dev database to debug, for example `postgres://app:app@localhost/app`. The test then deletes their seeded campaigns. Only fake data is lost, and `make reset` rebuilds it.
   - **Fix:** In `Open`, refuse to run unless the database name ends in `test`, and rename `test-db`'s database to `app_test`. That is about 3 lines.
   - **If we skip it:** At worst a developer loses local demo campaigns once.

What I checked and found sound:
- **Seed:** it runs as one implicit transaction. I reseeded twice and the users and events hashes matched.
- **`setup` guard:** the empty-table check is fine because exactly one `setup` service runs.
- **Constraints:** each one has a test case.
- **409 test:** it runs through real HTTP and the real transaction.
- **Makefile:** keeps the Go exit code even when the Go tests fail. A failed run still exited 1.
- **Skeleton touch-ups:** the placeholder rule carries a `shortcut:` comment.
- **Stale test-db:** a container left from an earlier run is harmless, because the harness rebuilds the schema.

Verdict: fix 1 first; 2 is optional.
Not checked: the bare page in a browser, because port 8080 is held by another worktree's stack. I drove the same API calls from inside the `api` container instead.

## Prompt 2 (29 Nov 16:16 UTC)

Fix 1 and 2. Also I stopped item 1's stack, the port is free, so you can check the page in a browser now.

On the open question: your lease argument convinced me. A generating
status would act as a lock which would stay in that position if a campaign have crashed , lease is a better alternative because it now is a lock with a timer. Let's write it into the API contract in item 3.
 
Then finish the session protocol, merge to main and push.

### Claude

**Plan**

- [ ] Fix CLAUDE.md map and harness database guard
- [ ] Rerun make test
- [ ] Check the bare page in the browser
- [ ] Write lease decision into item 3 and DECISIONS
- [ ] Update item 2 status and evidence, commit
- [ ] Export session to ai-sessions and review it
- [ ] Merge to main and push

**Bash**: Apply fixes 1 and 2, check the guard refuses a non-test name

````bash
python3 - <<'EOF'
def sub(p, old, new):
    s=open(p).read(); assert old in s, (p, old); open(p,'w').write(s.replace(old,new))
sub('CLAUDE.md','internal/db             pool, test harness','internal/db             migrations runner; test harness (build tag integration)')
sub('CLAUDE.md','Fast loop for a pure package on the host: `go test ./internal/segment/...`',
 'Fast loop for a pure package on the host: `go test ./internal/segment/...`\n\nIntegration tests need `-tags integration` and `TEST_DATABASE_URL` pointing at a database whose name ends in `test`; the harness drops its schema. `make test` starts one.')
sub('compose.yaml','TEST_DATABASE_URL: postgres://app:app@test-db:5432/app','TEST_DATABASE_URL: postgres://app:app@test-db:5432/app_test')
sub('compose.yaml','''      POSTGRES_DB: app
    tmpfs:''','''      POSTGRES_DB: app_test
    tmpfs:''')
sub('compose.yaml','''      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "app", "-d", "app"]
      interval: 1s''','''      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "app", "-d", "app_test"]
      interval: 1s''')
sub('internal/db/dbtest.go','''	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
… (cut; 37 lines in total)
````

<details><summary>Result (4 lines)</summary>

````text
schema_test.go:18: TEST_DATABASE_URL names database "app": its name must end in "test", because the harness drops its schema
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/db	0.496s
FAIL
````

</details>

The guard refuses a database named `app`. Running the full suite, then bringing the stack up for the browser check.

**Bash**: Run make test

````bash
make test 2>&1 | grep -E "^(ok|FAIL|---)|    |Tests |Error" | head -20; echo "exit: ${pipestatus[1]}"
````

<details><summary>Result (6 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.450s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.030s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.034s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.003s
[2m      Tests [22m [1m[32m1 passed[39m[22m[90m (1)[39m
exit: 0
````

</details>

**Bash**: Reset and start the full stack on 8080

````bash
docker ps --format '{{.Names}} {{.Ports}}' | grep 8080; make reset >/dev/null 2>&1; docker compose up -d --build 2>&1 | tail -2; sleep 5; curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/; docker compose logs setup | tail -1
````

<details><summary>Result (4 lines)</summary>

````text
Container concurrent-campaign-content-f67def-web-1 Starting 
 Container concurrent-campaign-content-f67def-web-1 Started 
200
setup-1  | 2026/11/29 16:18:00 INFO setup done, users seeded
````

</details>

**preview_start** `{"url": "http://localhost:8080"}`

**read_page** `{"filter": "interactive"}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_1", "action_summary": "Focuses the brief field"}}, {"name": "computer", "input": {"action": "type", "text": "Son 30 `

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_2", "action_summary": "Starts content generation"}}, {"name": "computer", "input": {"action": "wait", "duration": 1}}, {`

Content streamed in chunk by chunk on the page. Now approving and watching the counters.

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_3", "action_summary": "Approves the campaign and starts sending"}}, {"name": "computer", "input": {"action": "wait", "`

*Progress note:* The full flow works on the bare page with the new schema and seed, so I'm stopping the stack, since 10,000 sends at the skeleton's pace would take about 8 minutes, and moving on to the docs.

**Bash**: Stop stack; inspect DECISIONS rows and render.py usage

````bash
docker compose down >/dev/null 2>&1; grep -n "17 \|18 \|^| 2[0-9]" DECISIONS.md | head; grep -n "Status:\*\*" DECISIONS.md | sed -n 1,3p; ls ai-sessions; head -40 ai-sessions/render.py
````

<details><summary>Result (53 lines)</summary>

````text
43:| 17 | Live updates and streaming transport | Generation is a POST read as a fetch stream of newline-delimited JSON, one event per line. The dashboard is an `EventSource` fed by one aggregate query per second. | A side effect belongs to a POST: an `EventSource` reconnect would start a second paid Claude call. A line per event needs one `JSON.parse` on the client. Snapshots are stateless, so a reconnect needs no replay. |
44:| 18 | Data model, migrations, seed | goose, run by the one-shot `setup` service. A deterministic SQL seed of about 5,000 users with events dated relative to `now()`. Constraints carry as many invariants as the database can express. | Relative dates keep "the last 30 days" meaningful whenever the reviewer runs it, and a constraint cannot be forgotten by a code path. |
45:| 23 | Scheduled sending | Optional (item 17). `send_at` on approval sets the initial `next_attempt_at`. | The queue already refuses to claim a row before its time, so scheduling needs no new component. It leaves out cancelling a scheduled campaign and recipient time zones. |
46:| 24 | Content in the recipient's language | Designed, not built. `users.language`; the primary variant comes from the brief and the others are localized from it by the same content call, each with its own validation loop; approval needs every variant valid; the worker picks by language and falls back to the primary. | It widens the schema, the content call, the validator, the preview and the worker, and a solid core flow came first. Still open: approving text the marketer cannot read, right-to-left scripts, SMS length in non-Latin scripts. |
47:| 25 | Out of scope and known limitations | One running list in [docs/PLAN.md](docs/PLAN.md) under "Deferred and out of scope", repeated in the README at submission. The main items: no authentication, no A/B variants, no frequency capping across campaigns, SMS length in code points, one worker process, a provider that honours idempotency keys. | The case prefers a solid core flow and asks for what was left out to be listed. |
48:| 26 | Ponytail in agent sessions | The Ponytail plugin is declared in `.claude/settings.json` and runs at `full` in every session. Its ladder decides how something is built, never whether. The TDD protocol overrides its one-small-test rule. `/ponytail-review` is the single review step at the end of a session, and `/ponytail-debt` lists the marked shortcuts for the README. | The case asks for no unnecessary complexity, and 
… (cut; 53 lines in total)
````

</details>

**Bash**: Write lease decision into PLAN items 3, 7 and DECISIONS

````bash
python3 - <<'EOF'
def sub(p, old, new):
    s=open(p).read(); assert old in s, (p, old[:60]); open(p,'w').write(s.replace(old,new))
p='docs/PLAN.md'
s=open(p).read()
start=s.index('**Open question: concurrent generation.**'); end=s.index('**After this item.**')
s=s[:start]+'''**Decided: concurrent generation uses a lease.** `POST /campaigns/{id}/content` checks the status, streams, and saves only at the end, so two tabs or a double click could each start a paid Claude call, and the slower one would fail its save or overwrite the other. A `generating` status was considered and rejected: it is a lock dressed as a business state, and a crashed or abandoned stream would leave the campaign stuck there. A lease is a lock with a timer. `docs/API.md` writes it down:

- A `generating_until` column, taken by a conditional UPDATE (`WHERE status IN ('audience_ready', 'content_ready') AND (generating_until IS NULL OR generating_until < now())`, database clock). The same claim pattern as `messages.locked_at`.
- Released on success, on failure and when the client disconnects. After a crash it expires on its own.
- The save is fenced by the lease, so a stale stream cannot overwrite a newer one.
- The campaign resource exposes `generating: true` while a lease is live. The status table does not change.
- A second POST while one runs gets 409 with the current campaign, and the UI shows "generating in another tab".

Item 7 builds it, column included, since it owns the endpoint and regeneration.
… (cut; 27 lines in total)
````

<details><summary>Result (10 lines)</summary>

````text
40:| 13 | Rate limiting | One `x/time/ra
41:| 14 | Consent enforcement | In backe
42:| 16 | Rendering at send time | Each 
43:| 17 | Live updates and streaming tra
44:| 18 | Data model, migrations, seed |
45:| 27 | Concurrent generation | A leas
46:| 23 | Scheduled sending | Optional (
47:| 24 | Content in the recipient's lan
48:| 25 | Out of scope and known limitat
49:| 26 | Ponytail in agent sessions | T
````

</details>

Row 27 landed between 18 and 23. Moving it to the end of the table to keep the numbers in order.

**Bash**: Move row 27 after row 26

````bash
python3 - <<'EOF'
p='DECISIONS.md'
lines=open(p).read().split('\n')
i=next(k for k,l in enumerate(lines) if l.startswith('| 27 |')); row=lines.pop(i)
j=next(k for k,l in enumerate(lines) if l.startswith('| 26 |')); lines.insert(j+1,row)
open(p,'w').write('\n'.join(lines))
EOF
grep -n "^| 2[0-9] " DECISIONS.md | cut -c1-30; git diff --stat
````

<details><summary>Result (16 lines)</summary>

````text
45:| 23 | Scheduled sending | 
46:| 24 | Content in the recip
47:| 25 | Out of scope and kno
48:| 26 | Ponytail in agent se
49:| 27 | Concurrent generatio
 CLAUDE.md                     |  4 ++-
 DECISIONS.md                  |  1 +
 Makefile                      |  5 ++--
 cmd/setup/main.go             | 31 +++++++++++----------
 cmd/setup/seed.sql            | 45 +++++++++++++++++++++++++-----
 compose.yaml                  | 25 ++++++++++++++++-
 docs/PLAN.md                  | 12 ++++++++
 internal/campaign/campaign.go | 11 +++++---
 internal/sender/sender.go     |  4 +--
 migrations/00001_init.sql     | 65 ++++++++++++++++++++++++++++++++-----------
 10 files changed, 155 insertions(+), 48 deletions(-)
````

</details>

**Bash**: Commit item 2 code

````bash
git add Makefile compose.yaml cmd internal migrations CLAUDE.md && git commit -q -F - <<'EOF'
feat: schema, migrations, seed and integration harness (work item 2)

- Final data model with CHECK, UNIQUE and partial indexes for the queue
  and the dashboard; rule and content required by status.
- Deterministic SQL seed: 5,000 users, 90 days of events relative to now();
  setup seeds only an empty users table.
- internal/db: Migrate, and an integration harness that rebuilds the
  schema, truncates and loads a fixture. It refuses a database whose name
  does not end in "test".
- make test starts a tmpfs Postgres and runs go test -tags integration -p 1.
- Tests: schema rejections, setup twice, example-brief cohort, repeated
  audience and approve answer 409 and add no rows.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
… (cut; 17 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
87a7e75 feat: schema, migrations, seed and integration harness (work item 2)
````

</details>

Code is committed as `87a7e75`. Next: item 2's status, evidence in DECISIONS, and the deferred list.

**Bash**: Mark item 2 done and fill DECISIONS evidence

````bash
python3 - <<'EOF'
def sub(p, old, new):
    s=open(p).read(); assert old in s, (p, old[:60]); open(p,'w').write(s.replace(old,new))
sub('docs/PLAN.md','| 2 | Schema, migrations, seed | no | M | todo |','| 2 | Schema, migrations, seed | no | M | done |')
sub('DECISIONS.md','''Relative dates keep "the last 30 days" meaningful whenever the reviewer runs it, and a constraint cannot be forgotten by a code path. |''','''Relative dates keep "the last 30 days" meaningful whenever the reviewer runs it, and a constraint cannot be forgotten by a code path. Implemented in `87a7e75`: `internal/db/schema_test.go` sees eleven invalid rows rejected; `cmd/setup/setup_test.go` sees a second setup change nothing and an example-brief cohort of 472 users (380 SMS consent, 401 email, 18 neither); two reseeds hash identically. |''')
sub('DECISIONS.md','''and it passed again once the bug was removed.''','''and it passed again once the bug was removed. From item 2 (`87a7e75`): `make test` starts a throwaway Postgres on tmpfs and runs the integration tests against it (`-tags integration -p 1`); without `TEST_DATABASE_URL` they fail rather than skip.''')
EOF
grep -n "Deferred and out of scope" -A3 docs/PLAN.md | head -4
````

<details><summary>Result (4 lines)</summary>

````text
62:   - Anything postponed is added to "Deferred and out of scope".
63-   - The session is exported to `ai-sessions/NN-title.md` with `python3 ai-sessions/render.py`, which removes keys and personal data. Read the page before committing it.
64-   - The work is committed and merged to `main`, so the next session's worktree has it.
65-
````

</details>

**Bash**: Commit docs, look at the previous session export

````bash
git add docs/PLAN.md DECISIONS.md && git commit -q -F - <<'EOF'
docs: item 2 done; generation lease decided for items 3 and 7

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
git log --oneline -1; head -12 ai-sessions/03-walking-skeleton.md; git log --format='%s' -3 -- ai-sessions/03-walking-skeleton.md
````

<details><summary>Result (14 lines)</summary>

````text
8c50332 docs: item 2 done; generation lease decided for items 3 and 7
# Session 03: walking skeleton (work item 1)

It built work item 1: four Go binaries, six Compose services, one minimal migration with 20 seeded users, and a bare Vue page that takes a brief from audience to sent messages on fake logic. It then checked the item's done-when list through nginx and in the browser, measured the nginx buffering and stale-address behaviour, ran /ponytail-review and fixed its findings.

Claude Code session, 28 Nov 2026 21:48 to 28 Nov 2026 22:23 UTC. Model `claude-fable-5-2`. 1 prompts, 114 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.
docs: export the walking skeleton session to ai-sessions
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`
