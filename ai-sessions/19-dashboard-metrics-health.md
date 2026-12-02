# Session 19: Dashboard stream, metrics, health (work item 12)

Work item 12, not a TDD item. The campaign now carries a delivery object counted from its message rows by one statement; the events stream sends it every second and ends when the campaign completes; the list carries three totals. The api and the worker serve Prometheus metrics, and their health checks answer 503 without the database. The item left one decision open, whether a retry in flight counts as Waiting or as Retrying: it was measured on a run over all 5,000 users and decided as Retrying. The tests passed on their first run, so 26 guards were broken one at a time in a scratch copy, which found one gap. The review at the end found that a database outage of seven seconds froze the live page for good; a failed snapshot is now skipped, with a test that fails on the old loop. The human then asked for the export, the merge to main and the stack to be stopped.

Claude Code session, 02 Dec 2026 11:48 to 02 Dec 2026 12:33 UTC. Model `claude-fable-5-2`. 2 prompts, 163 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The export was made before the commit of this page, the merge to main and the closing message, so they are not in it.

---

## Prompt 1 (02 Dec 11:48 UTC)

Let's start work item 12

### Claude

**Bash**: List the plan's headings to find work item 12

````bash
grep -n -i "^#\+ .*12\b\|^### \|^## " docs/PLAN.md | head -80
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
210:### 4. Verification rails: spec-test lock, hook, CI
237:### 5. Segment rule and audience (TDD)
271:### 6. LLM layer and validation loop (TDD)
315:### 7. Content: validator, generation, editing (TDD)
363:### 8. Evals and model defaults
403:### 9. Approval and materialization (TDD)
447:### 10. Mock provider
471:### 11. Worker (TDD)
535:### 12. Dashboard stream, metrics, health
563:### 13. Design handoff review
609:### 14. Frontend: foundation, brief, audience
638:### 15. Frontend: content screen and email layout
676:### 16. Frontend: approval, dashboard, states
691:### 17. Scheduled sending (optional)
701:### 18. Submission (mandatory)
711:## Suggested pace
727:## Deferred and out of scope
````

</details>

**Plan**

- [ ] Read work item 12 and its protocol
- [ ] Read the code the item touches
- [ ] Restate scope and propose stubs

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

**Bash**: Check whether main moved and size up the files item 12 touches

````bash
LC_ALL=C git log --oneline -1 main; LC_ALL=C git rev-list --count HEAD..main; wc -l internal/httpapi/*.go cmd/api/*.go cmd/worker/*.go internal/sender/*.go internal/llm/*.go internal/campaign/*.go web/src/*.vue web/src/*.ts docs/API.md DECISIONS.md; grep -n "^## \|^### " docs/API.md
````

<details><summary>Result (83 lines)</summary>

````text
c0761c9 docs: export the worker session again, with the move to eight attempts
0
     545 internal/httpapi/approval_spec_test.go
     160 internal/httpapi/approval_test.go
     272 internal/httpapi/content.go
     744 internal/httpapi/content_test.go
     403 internal/httpapi/httpapi.go
     436 internal/httpapi/httpapi_test.go
      34 cmd/api/main.go
      43 cmd/worker/main.go
      91 internal/sender/policy.go
     267 internal/sender/policy_spec_test.go
      97 internal/sender/queue.go
     251 internal/sender/sender.go
     420 internal/sender/sender_test.go
    1037 internal/sender/worker_spec_test.go
     237 internal/llm/claude.go
     433 internal/llm/claude_test.go
      69 internal/llm/content.go
     179 internal/llm/content_test.go
     113 internal/llm/demo.go
     106 internal/llm/demo_test.go
      99 internal/llm/fields.go
     119 internal/llm/fields_test.go
      80 internal/llm/llm.go
     174 internal/llm/rule.go
     519 internal/llm/rule_spec_test.go
      42 internal/llm/rule_test.go
      52 internal/llm/scripted.go
     162 internal/campaign/audience.go
… (cut; 83 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/sender/sender.go`

**Bash**: Read both mains, the bare steps page and where metrics and health are wired

````bash
cat cmd/api/main.go cmd/worker/main.go web/src/BareSteps.vue; grep -n "prometheus\|x/time" go.mod; grep -n -i "metric\|health\|8081\|9090" compose.yaml Makefile .env.example nginx* web/nginx* 2>/dev/null
````

<details><summary>Result (159 lines)</summary>

````text
// Command api serves the HTTP API and its streams.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/httpapi"
	"github.com/bercats/smart-campaign-composer/internal/llm"
)

func main() {
	slog.Error("api stopped", "err", run())
	os.Exit(1)
}

func run() error {
	// First, so a wrong LLM_PROVIDER or a missing key stops the service before it serves.
	client, err := llm.FromEnv(os.Getenv)
	if err != nil {
		return err
	}
	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
… (cut; 159 lines in total)
````

</details>

**Bash**: Read compose, go.mod and the decisions that mention the dashboard, metrics and health

````bash
ls; echo ---; cat compose.yaml 2>/dev/null || ls *.y*ml; echo ---; cat go.mod; echo ---; grep -n -i "dashboard\|metric\|/health\|prometheus\|SSE\|snapshot\|Waiting\|Retrying\|rate_per_second\|cut 6" DECISIONS.md | head -80
````

<details><summary>Result (89 lines)</summary>

````text
<persisted-output>
Output too large (40.3KB). Full output saved to: ~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/tool-results/bphsmyd8p.txt

Preview (first 2KB):
CLAUDE.md
DECISIONS.md
Dockerfile
Makefile
README.md
ai-sessions
cmd
compose.yaml
design
docs
go.mod
go.sum
internal
migrations
spec-tests.lock
web
---
# docker compose up --build, then http://localhost:8080. No .env is needed.

x-go: &go
  build: .

x-database-url: &database-url postgres://app:app@db:5432/app

services:
  db:
… (cut; 89 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/web/src/api.ts`

**Bash**: Show the rest of compose, go.mod and the matching decision lines from the saved output

````bash
f=~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/tool-results/bphsmyd8p.txt; sed -n '/^  mockprovider:/,/^---/p' "$f"; sed -n '/^module /,/^---/p' "$f"; awk '/^---$/{n++} n>=3' "$f" | cut -c1-400
````

<details><summary>Result (197 lines)</summary>

````text
mockprovider:
    <<: *go
    command: ["mockprovider"]
    environment:
      # How often the provider fails. Empty means the default: see .env.example.
      MOCK_SEED: ${MOCK_SEED:-}
      MOCK_THROTTLE_RATE: ${MOCK_THROTTLE_RATE:-}
      MOCK_ERROR_BEFORE_RATE: ${MOCK_ERROR_BEFORE_RATE:-}
      MOCK_ERROR_AFTER_RATE: ${MOCK_ERROR_AFTER_RATE:-}
      MOCK_DROP_RATE: ${MOCK_DROP_RATE:-}
      MOCK_SLOW_RATE: ${MOCK_SLOW_RATE:-}
      MOCK_LATENCY: ${MOCK_LATENCY:-}
      MOCK_INVALID_RATE: ${MOCK_INVALID_RATE:-}

  web:
    build: web
    ports:
      # This machine only: the app has no login.
      - "127.0.0.1:8080:80"
    depends_on:
      - api

  # Test runners for `make test`. The profile keeps them out of `docker compose up`.
  # Unit and integration tests. -p 1 runs one package at a time, because they share test-db.
  go-test:
    profiles: [test]
    build:
      context: .
      target: build
    command: ["go", "test", "-tags", "integration", "-p", "1", "./..."]
… (cut; 197 lines in total)
````

</details>

**Bash**: List the decision headings and the short table rows for decisions 15 and up

````bash
grep -n "^## \|^### " DECISIONS.md; echo ---; sed -n '10,60p' DECISIONS.md | cut -c1-900 | grep -n "^| 1[5-9]\|^| 2[0-9]\|^| 3[0-9]\|^| \[1[0-9]\]\|^| \[2"
````

<details><summary>Result (47 lines)</summary>

````text
12:## Summary
33:## Smaller decisions
62:## 1. Two Claude calls
80:## 2. Structured output and streaming of structured content
114:## 3. Segment rule language and compilation
150:## 4. Validation loop and failure classes
201:## 5. Guarding against a valid but wrong audience
232:## 6. Running and testing without an API key
274:## 7. Models per call, chosen by eval
303:## 9. Limits, character counting, personalization
339:## 10. Queue: Postgres table with SKIP LOCKED
365:## 11. Delivery semantics and duplicate prevention
405:## 12. Retry policy
439:## 15. Campaign state machine, idempotent approval, content version
470:## 19. Backend language, layout and dependencies
499:## 20. Compose topology
546:## 21. Frontend: contract first, design handoff, review gate
616:## 22. Testing strategy
---
8:| [2](#2-structured-output-and-streaming-of-structured-content) | Structured output and streaming | Structured outputs on both calls. Copy fields are forwarded as they stream, then the complete JSON is parsed and validated. | The case wants validated JSON and copy that streams. This meets both without weakening either. |
15:| [10](#10-queue-postgres-table-with-skip-locked) | Queue | The `messages` table is the queue, claimed with `FOR UPDATE SKIP LOCKED`. | Enqueue commits with approval, so there is no outbox, and the queue never needs more than 200 dequeues a second. |
16:| [11](#11-delivery-semantics-and-duplicate-prevention) | Duplicate prevention | At least once, made effectively once by the message id as `Idempotency-Key`, with one guard for each path to a duplicate. | Each layer closes one concrete path, and the last line of defence sits at the receiver. |
17:| [12](#12-retry-policy) | Retry policy | By outcome: 429 honours `Retry-After`; 5xx, timeouts and network errors back off exponentially with full jitter; any other 4xx fails. Eight attempts. | It never retries what cannot succeed, jitter spreads the retries, and the delay lives in the row, so backoff survives a restart. |
18:| [15](#15-campaign-state-machine-idempotent-approval-content-version) | State machine and approval | A conditional UPDATE for every transition. Approval and message insert are one transaction. Approve, save and generate carry `content_version`. | The database decides the winner of a race, and what was approved is what was previewed. |
19:| [19](#19-backend-language-layout-and-dependencies) | Language, layout, dependencies | Go, with packages by domain under `internal/` and one `cmd/` 
… (cut; 47 lines in total)
````

</details>

**Bash**: Read the queue SQL, the LLM loop and the message table's columns and indexes

````bash
cat internal/sender/queue.go internal/llm/llm.go internal/llm/rule.go internal/llm/content.go; ls migrations; grep -n -i "index\|sent_at\|updated_at\|last_error\|completed_at\|locked_at\|next_attempt" migrations/*.sql
````

<details><summary>Result (435 lines)</summary>

````text
package sender

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Message is one claimed row of the queue.
type Message struct {
	ID         int64
	CampaignID int64
	UserID     int64
	Channel    string // sms or email
	// Attempts is the row's attempts after the claim: 1 for a first attempt. It is the name
	// of this claim. Finalize changes the row only while the row still carries it.
	Attempts int
}

// Claim takes up to limit messages of one channel, sms or email, for sending and returns them.
//
// A row can be claimed when it is pending or retry and its next_attempt_at is not after the
// database's now(). The rows due longest are taken first. One statement makes each of them
// sending, sets its locked_at to now() and raises its attempts by one.
//
// No row is returned by two calls, however many run at once: a call passes over the rows
// another is claiming and does not wait for them (SKIP LOCKED). Nothing to claim is an empty
… (cut; 435 lines in total)
````

</details>

**Bash**: Find the case's wording on metrics and health, item 16 and the deferred list, the events tests and the page's use of delivery

````bash
grep -n -i "metric\|health\|observ\|dashboard\|live\|real-time\|realtime\|log" docs/CASE.md | cut -c1-300; echo --- PLAN 676-740; sed -n '676,760p' docs/PLAN.md | cut -c1-500; echo --- tests; grep -n "func Test\|events\|/health\|Counts\|snapshot" internal/httpapi/httpapi_test.go | head -60; echo --- web; grep -n "delivery\|Snapshot\|counts\|followDelivery" web/src/*.vue web/src/*.ts | grep -v "^web/src/api.ts"
````

<details><summary>Result (126 lines)</summary>

````text
5:Build an end-to-end system that turns a marketer's natural-language campaign request into a target audience and SMS and email messages using Claude, presents them for approval, sends them, and shows delivery status live.
24:5. Monitored live: a dashboard shows delivery status.
43:- Live delivery status, metrics and health check endpoints.
57:## Technology
61:## Deliverables
88:- Beyond the happy path: correctness and safe handling of AI output, data validation and permissions, concurrent and repeated requests, errors, retries and resilience, reliable message delivery
--- PLAN 676-740
### 16. Frontend: approval, dashboard, states

**Build.**

- Approval: confirmation with per-channel counts, the button disabled while the request is in flight, a 409 handled by reloading the state.
- Dashboard: per-channel progress, retrying, failed with reasons, skipped, send rate, completed. "Finishing up" follows item 13's cut 6.
- Remaining states on every screen: loading, empty, not found, server error, refresh at every step.
- Vitest tests for the stream reducer and the helpers.

**From item 11.** A message that `gave_up` may have reached the person: the provider can deliver it and lose the answer every time. The dashboard's words for it should say that sending was given up, not that nothing arrived. "Retrying" stays high until the first attempts are through and falls at the end.

**From item 9.** Approve sends the `content_version` of the campaign the dialog shows. A repeat answers 200, so a double click needs no special case. Approve can answer 409 `audience_empty` when everyone withdrew consent after the copy was saved. `POST /campaigns/{id}/cancel` exists and has no button yet; a repeat answers 200.

**Done when.** Every failure path in the flow diagram has a visible, recoverable state, and `make test` includes the Vitest run.

### 17. Scheduled sending (optional)

**Build.** An optional `send_at` on approval sets the messages' initial `next_attempt_at`. The campaign shows as scheduled until then.

**Test.** Nothing is claimed before the time.

**Not in this item.** Cancelling a scheduled campaign, and recipient time zones.

… (cut; 126 lines in total)
````

</details>

Still reading before I restate the scope: the item, the contract and the handlers are done; the design brief's dashboard section, the Claude adapter and the test harness are left.

**Bash**: Read the design brief's dashboard wording, find tests of the events stream, and list the test helpers

````bash
grep -n -i "dashboard\|D[0-9]\b\|waiting\|retrying\|finishing\|rate\|time left" docs/DESIGN_BRIEF.md | cut -c1-330 | head -50; echo --- events in tests; grep -rn "/events\|EventSource\|text/event-stream" internal web/src --include=*.go --include=*.ts --include=*.vue | grep -v "^internal/httpapi/httpapi.go"; echo --- harness; ls internal/db; grep -n "^func " internal/db/*.go internal/httpapi/httpapi_test.go internal/httpapi/approval_test.go | cut -c1-220
````

<details><summary>Result (53 lines)</summary>

````text
19:**The promise** is that nothing is sent until a person approves. Claude proposes and the marketer decides. The audience check, the message check and the final confirmation should feel deliberate.
36:- **Only the data in this brief exists.** No avatars, open rates, click rates, maps, approver names, schedules, search or filters.
62:| `content_ready` | Awaiting approval |
67:Message status words on the delivery screen: **Sent**, **Waiting**, **Retrying**, **Failed**, and **Skipped** shown apart.
165:| A10 | Messages being written in another tab | A2 with the main button replaced by a waiting note: "The messages are being written in another tab. This page will follow when they're ready." |
214:| M5 | Retrying | The status line reads: "The SMS came out 7 characters too long. Claude is rewriting it. Attempt 2 of 3." The rejected text is wiped and the new text streams in. |
268:   - one segmented bar: sent, retrying, failed, and the empty track for waiting
269:   - a legend with numbers: Waiting 219 · Retrying 4 · Failed 1
270:   - while sending, one small line: "about 98 a second" (`rate_per_second`)
278:There is no list of failed people and no button to send again. Retrying is reassurance: "4 are being retried automatically."
282:| D1 | Just started | "Sending · 0 of 781 messages sent". Both bars empty. Everything is Waiting. No time left and no speed line yet: there is nothing to estimate from. |
283:| D2 | Sending | The layout above, with retries and one failure. |
284:| D3 | Finishing up | The headline becomes "Finishing up · 773 of 781 messages sent". Nothing is Waiting; only retries are left: "4 are being retried automatically." No time left and no speed line. |
285:| D4 | Completed, everything sent | "Completed · 781 of 781 messages sent" with a tick, then "Started 14:02 · took 9 seconds" (`approved_at`, `completed_at`). Bars full. No Waiting, no Retrying, no speed. |
286:| D5 | Completed, with failures | "Completed · 775 of 781 messages sent", "Started 14:02 · took 19 seconds", and "Couldn't be sent" with its reasons. |
287:| D6 | "What was sent" open | D5 with the section open. |
288:| D7 | Reconnecting | D2 with the numbers greyed and a small "Reconnecting…" badge. The last numbers stay on screen. |
289:| D8 | Loading | A skeleton of this layout. |
290:| D9 | Tablet width | D2 stacked. |
314:| Delivery bars | Each bar glides to its new value over the one second between updates, so progress looks continuous. The retrying segment pulses softly. | 
… (cut; 53 lines in total)
````

</details>

**Bash**: Read the brief's delivery fixtures, who uses the counts helpers, the locked files and the Claude adapter's call sites

````bash
sed -n '255,290p;385,410p' docs/DESIGN_BRIEF.md | cut -c1-420; echo --- users of Counts/Status/List; grep -rn "campaign\.Counts\|campaign\.Status\|campaign\.List\|campaign\.Summary\|\"counts\"\|\.Counts\b" --include="*.go" . | cut -c1-200; echo --- lock; cat spec-tests.lock; echo; grep -n "anthropic\|Usage\|func (c \*Claude)\|time\.\|slog" internal/llm/claude.go | head -40
````

<details><summary>Result (101 lines)</summary>

````text
| P6 | Couldn't confirm | "We couldn't confirm that sending started. Try again; nothing is sent twice." with "Try again". |

After a successful click the dialog closes and the page becomes Delivery.

### Delivery

**Purpose.** Answer four questions in this order: is it going, how far along is it, did anything go wrong, who was left out. While sending it is live, updated every second. Afterwards it is the campaign's permanent record.

**Layout,** top to bottom:

1. **Headline.** "Sending · 312 of 781 messages sent" (`delivery.sent`, `delivery.total`) with "about 3 seconds left" at the side, and one overall progress bar.
2. **Two channel cards,** SMS and Email. Each has:
   - "156 of 380 sent"
   - one segmented bar: sent, retrying, failed, and the empty track for waiting
   - a legend with numbers: Waiting 219 · Retrying 4 · Failed 1
   - while sending, one small line: "about 98 a second" (`rate_per_second`)
   - apart from the bar, in a quiet style: "92 skipped, haven't opted in"
3. **"Couldn't be sent,"** only when something failed. One line per reason and channel, with a count (`delivery.failures`):
   - `rejected`: "the provider rejected the phone number" for SMS, "the provider rejected the email address" for email
   - `gave_up`: "gave up after five tries"
   - `too_long`: "too long for this person's name"
4. **"What was sent."** Collapsed by default. Opens to both previews from the Messages screen, read-only.

There is no list of failed people and no button to send again. Retrying is reassurance: "4 are being retried automatically."

| Code | State | What it shows |
|---|---|---|
| D1 | Just started | "Sending · 0 of 781 messages sent". Both bars empty. Everything is Waiting. No time left and no speed line yet: there is nothing to estimate from. |
| D2 | Sending | The layout above, with retries and one failure. |
| D3 | Finishing up | The headline becomes "Finishing up · 773 of 781 messages sent". Nothing is Waiting; only retries are left: "4 are being retried automatically." No time left and no speed line. |
… (cut; 101 lines in total)
````

</details>

**Bash**: Read the Dockerfile, the nginx config, where docs mention metrics and health, the stack memory and the messages table

````bash
cat Dockerfile; echo --- nginx; ls web; cat web/nginx.conf 2>/dev/null || find web -maxdepth 2 -name "*.conf" -not -path "*/node_modules/*" -exec cat {} +; echo --- readme; grep -n -i "metric\|health\|8081\|8082" README.md docs/*.md Makefile .env.example | grep -v "docs/PLAN.md\|docs/API.md" | cut -c1-240; echo --- memory; cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/docker-runtime-is-orbstack.md; echo --- last_error check; sed -n '50,72p' migrations/00001_init.sql
````

<details><summary>Result (100 lines)</summary>

````text
# One image holds the four Go binaries. Each Compose service picks its own with `command`.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...

FROM alpine:3.24
COPY --from=build /out/ /usr/local/bin/
USER nobody
--- nginx
Dockerfile
index.html
nginx.conf
package-lock.json
package.json
src
tsconfig.app.json
tsconfig.json
tsconfig.node.json
vite.config.ts
server {
    listen 80;
    root /usr/share/nginx/html;

    # History fallback: a path that is not a file is a route of the single-page app.
    location / {
        try_files $uri /index.html;
        # Ask each time whether the copy is current: after a rebuild an old index.html
… (cut; 100 lines in total)
````

</details>

Reading is done; one quick look at how an earlier non-TDD session opened, then the scope.

**Bash**: See how the mock provider session handled the scope restatement before code

````bash
ls ai-sessions | head -40; f=$(ls ai-sessions/*mock* ai-sessions/10-* 2>/dev/null | head -1); echo "== $f"; grep -n -i "scope\|before I write\|unclear\|go ahead\|proceed\|questions" "$f" | head -25 | cut -c1-260
````

<details><summary>Result (34 lines)</summary>

````text
01-planning.md
02-tooling.md
03-walking-skeleton.md
04-schema-seed.md
05-api-contract-design-brief.md
06-claude-design-session.md
07-design-handoff-review.md
08-verification-rails.md
09-segment-audience.md
10-llm-layer.md
11-phantom-rule-unknown-cities.md
12-content.md
13-evals-model-defaults.md
14-approval-materialization.md
15-mock-provider.md
16-frontend-foundation-audience.md
17-frontend-content-screen.md
18-worker.md
render.py
== ai-sessions/10-llm-layer.md
9:- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
21:Restate the scope before writing code.
28:- [ ] Restate scope to the user
70:627:## Deferred and out of scope
398:Still reading: item 6, the code it touches and the Go SDK notes are in. Checking credentials for the spike and the SDK's structured-output and streaming bindings next, then the scope restatement.
518:**Bash**: Read how the item 5 session handled the scope restatement, the stub review and the human lock step
535:- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
547:Restate the scope before writing code.
554:- [ ] Restate scope and write the plan
606:Reading is done; here is the scope before any code.
… (cut; 34 lines in total)
````

</details>

**Bash**: Read the opening of the mock provider session: the scope restatement and what followed it

````bash
f=ai-sessions/15-mock-provider.md; grep -n "^## \|^### \|^#### \|^\*\*User\|Scope" "$f" | head -30 | cut -c1-200; echo ...; awk '/[Ss]cope, restated/{p=1} p{print; n++} n>45{exit}' "$f" | cut -c1-400
````

<details><summary>Result (23 lines)</summary>

````text
18:## Prompt 1 (01 Dec 17:58 UTC)
22:### Claude
249:## Summary
417:**Scope as I read it:** choose the default model and effort for the rule call and the copy call from measurements on Haiku 5.5, Sonnet 5.5 and Opus 5.5, three repeats each, and show that the promp
635:## no dedupe by key -> --- FAIL: TestAKeyIsDeliveredOnceHoweverOftenItRepeats (0.01s) --- FAIL: TestOneKeySentManyTimesAtOnceIsDeliveredOnce (0.00s) --- FAIL: TestEachFailureMode (0.09s) --- FAIL:
636:## limit off by one -> --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.01s) FAIL	mut	0.906s 
637:## limit shared by channels -> --- FAIL: TestAKeyIsDeliveredOnceHoweverOftenItRepeats (0.01s) --- FAIL: TestEachFailureMode (0.09s) --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.02s) FAIL	mut	
638:## error_before records -> --- FAIL: TestEachFailureMode (0.09s) FAIL	mut	0.921s 
639:## error_after does not record -> --- FAIL: TestEachFailureMode (0.09s) FAIL	mut	0.936s 
640:## no Retry-After -> --- FAIL: TestEachFailureMode (0.09s) --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.01s) FAIL	mut	0.965s 
641:## key not required -> --- FAIL: TestARequestThatCannotBeDeliveredIsRefused (0.00s) FAIL	mut	0.942s 
642:## recipient not validated -> --- FAIL: TestARequestThatCannotBeDeliveredIsRefused (0.00s) FAIL	mut	0.938s 
643:## invalid rate ignored -> --- FAIL: TestInvalidRecipientsAreTheSameOnesEveryTime (0.17s) FAIL	mut	0.937s 
644:## seed ignored -> --- FAIL: TestFailuresFollowTheSeedAndNotTheOrderOfArrival (0.27s) --- FAIL: TestInvalidRecipientsAreTheSameOnesEveryTime (0.17s) FAIL	mut	1.010s 
645:## fate ignores the attempt -> ok  	mut	1.178s 
646:## fate depends on arrival order -> --- FAIL: TestFailuresFollowTheSeedAndNotTheOrderOfArrival (0.28s) FAIL	mut	0.948s 
647:## reset keeps keys -> --- FAIL: TestStatsOverHTTPAndReset (0.00s) FAIL	mut	0.979s 
648:## slow does not wait -> --- FAIL: TestEachFailureMode (0.00s) FAIL	mut	0.956s 
649:## drop answers 200 -> --- FAIL: TestEachFailureMode (0.09s) --- FAIL: TestFailuresFollowTheSeedAndNotTheOrderOfArrival (0.28s) FAIL	mut	0.950s 
650:## peak counts only let-through -> --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.02s) FAIL	mut	1.020s 
651:## rate sum unchecked -> --- FAIL: TestFromEnv (0.00s) FAIL	mut	0.963s
878:### GET /health
...
````

</details>

*Progress note:* I'm scoping item 12 as a non-TDD size-S change: delivery counts on campaign endpoints, Prometheus metrics on api and worker, database-backed health checks, and the page and docs updates. I'll count in-flight retries as Retrying and keep `/metrics` off the browser.

**Plan**

- [x] Read item 12 and the code it touches
- [x] Restate scope
- [ ] Add the Prometheus client
- [ ] Delivery query, snapshot and list totals
- [ ] Events stream, health and /metrics on the api
- [ ] LLM and worker metrics, worker health
- [ ] Bare page and api.ts on the new shapes
- [ ] make test, then a 5,000-user run on the stack
- [ ] Docs: contract, plan, decisions, CLAUDE.md
- [ ] Ponytail review and fixes
- [ ] Commit and export the session

**Bash**: Check the Go toolchain, the latest Prometheus client release and which containers are running

````bash
go version && go list -m -versions github.com/prometheus/client_golang 2>&1 | tr ' ' '\n' | tail -4; docker ps --format '{{.Names}}' 2>&1 | head -20
````

<details><summary>Result (15 lines)</summary>

````text
go version go1.27.4 darwin/arm64
v1.24.0
v1.24.1
v1.25.0-rc.0
v1.25.0
work-item-11-docker-b0ce5f-web-1
work-item-11-docker-b0ce5f-worker-1
work-item-11-docker-b0ce5f-api-1
work-item-11-docker-b0ce5f-db-1
work-item-11-docker-b0ce5f-mockprovider-1
work-item-15-planning-02a0b2-web-1
work-item-15-planning-02a0b2-api-1
work-item-15-planning-02a0b2-worker-1
work-item-15-planning-02a0b2-db-1
work-item-15-planning-02a0b2-mockprovider-1
````

</details>

**Bash**: Add the Prometheus client module and read the two Problem types the metrics label by

````bash
go get github.com/prometheus/client_golang@v1.25.0 2>&1 | tail -15; grep -n "content.Problem\|type Problem" -A8 internal/content/*.go | grep -v _test | head -30; grep -n "type Problem" -A8 internal/segment/*.go | grep -v _test | head -14
````

<details><summary>Result (22 lines)</summary>

````text
go: downloading github.com/prometheus/client_golang v1.25.0
go: downloading golang.org/x/oauth2 v0.37.0
go: added github.com/prometheus/client_golang v1.25.0
internal/content/content.go:74:type Problem struct {
internal/content/content.go-75-	// Field is the text the problem is in: FieldSMS, FieldEmailSubject or FieldEmailBody.
internal/content/content.go-76-	Field string
internal/content/content.go-77-	Code  Code
internal/content/content.go-78-	// Message is one or two English sentences that say what is wrong and what is allowed. It
internal/content/content.go-79-	// is shown to the marketer and sent back to Claude as feedback. It is never empty.
internal/content/content.go-80-	Message string
internal/content/content.go-81-	// Limit and Actual are set for TooLong: the field's limit, and its length as Measure
internal/content/content.go-82-	// counts it. For every other code both are 0.
--
internal/segment/segment.go:119:type Problem struct {
internal/segment/segment.go-120-	Code Code
internal/segment/segment.go-121-	// Condition is the index into Rule.Conditions, or -1 for a problem of the whole rule.
internal/segment/segment.go-122-	Condition int
internal/segment/segment.go-123-	// Message is one English sentence that says what is wrong and what is allowed. It is
internal/segment/segment.go-124-	// shown to the marketer and sent back to Claude as feedback. It is never empty.
internal/segment/segment.go-125-	Message string
internal/segment/segment.go-126-}
internal/segment/segment.go-127-
````

</details>

**Bash**: Read the database test harness and how existing tests seed users, campaigns and messages

````bash
sed -n 1,80p internal/db/dbtest.go; echo ----; sed -n 1,70p internal/campaign/content_test.go; echo ----; grep -n "^func \|INSERT INTO" internal/httpapi/approval_test.go internal/httpapi/httpapi_test.go internal/sender/sender_test.go | cut -c1-230 | head -60
````

<details><summary>Result (193 lines)</summary>

````text
//go:build integration

package db

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// fixture is a small, hand-checkable data set. After RESTART IDENTITY the users are ids 1 to 6.
// Users 1 to 3 match the case's example brief (İstanbul, cart add in the last 30 days, no purchase
// since), with every consent combination but none; user 4 bought after adding to the cart.
const fixture = `
INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent) VALUES
    ('Ayşe',             '[email removed]',   '+900000000001', 'İstanbul', true,  true),
    ('Mehmet',           '[email removed]', '+900000000002', 'İstanbul', false, true),
    ('Gülizar Nurhayat', '[email removed]', '+900000000003', 'İstanbul', true,  false),
    ('Can',              '[email removed]',    '+900000000004', 'İstanbul', true,  true),
    ('Elif',             '[email removed]',   '+900000000005', 'Ankara',   true,  true),
    ('Zeynep',           '[email removed]', '+900000000006', 'İzmir',    false, false);
INSERT INTO events (user_id, type, occurred_at) VALUES
    (1, 'add_to_cart', now() - interval '3 days'),
    (2, 'add_to_cart', now() - interval '10 days'),
    (2, 'purchase',    now() - interval '60 days'),
… (cut; 193 lines in total)
````

</details>

**Bash**: Read the campaigns table's constraints and the HTTP tests' helpers

````bash
sed -n 24,48p migrations/00001_init.sql; grep -n "ruleBrief" internal/campaign/*_test.go | head -3; sed -n 95,130p internal/httpapi/httpapi_test.go; sed -n 1,44p internal/httpapi/httpapi_test.go
````

<details><summary>Result (108 lines)</summary>

````text
CREATE TABLE campaigns (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    brief           text NOT NULL,
    status          text NOT NULL DEFAULT 'draft'
                    CHECK (status IN ('draft', 'audience_ready', 'content_ready', 'sending', 'completed', 'cancelled')),
    rule            jsonb,
    content         jsonb, -- one variant: sms, email_subject, email_body
    lengths         jsonb, -- the limited texts' lengths with the longest first name, measured when the content was saved
    content_version integer NOT NULL DEFAULT 0, -- goes up on every save and never down
    -- The generation lease: while this is in the future, one content generation is running. Database clock.
    generating_until timestamptz,
    approved_at     timestamptz, -- when sending started; database clock
    completed_at    timestamptz, -- when the worker found no open message left; database clock
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    -- Past draft a campaign has an audience, and past audience_ready it has content. Cancelled keeps whatever it had.
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS NOT NULL),
    CHECK ((content IS NULL) = (lengths IS NULL)),
    -- A campaign that is sending or completed was approved, and no other was.
    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed'))),
    -- One direction only: the worker sets completed_at with the status, and the locked test of
    -- approval after completion sets the status alone.
    CHECK (completed_at IS NULL OR status = 'completed')
);
internal/campaign/content_test.go:49:	ok("derive", campaign.DeriveAudience(ctx, pool, id, "b", ruleBrief))
internal/campaign/content_test.go:59:	refused("deriving the audience while a generation runs", campaign.DeriveAudience(ctx, pool, id, "b", ruleBrief))
internal/campaign/content_test.go:120:	ok("derive again", campaign.DeriveAudience(ctx, pool, id, "b", ruleBrief))
func request(t *testing.T, method, url, body string, wantStatus int, out any) {
	t.Helper()
… (cut; 108 lines in total)
````

</details>

Now the delivery code.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/delivery.go` (134 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/delivery.go`

<details><summary>Change</summary>

Replaced:

````text
		       coalesce(m.last_error, ''),
		       count(m.id),
		       count(m.id) FILTER (WHERE m.sent_at > now() - interval '5 seconds')
		FROM campaigns c LEFT JOIN messages m ON m.campaign_id = c.id
		WHERE c.id = $1
		GROUP BY c.id, m.channel, shown, m.last_error`, id)
````

With:

````text
		       CASE WHEN m.status = 'failed' THEN coalesce(m.last_error, '') ELSE '' END AS reason,
		       count(m.id),
		       count(m.id) FILTER (WHERE m.sent_at > now() - interval '5 seconds')
		FROM campaigns c LEFT JOIN messages m ON m.campaign_id = c.id
		WHERE c.id = $1
		GROUP BY c.id, m.channel, shown, reason`, id)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	// null until the campaign is completed.
	CompletedAt *time.Time `json:"completed_at"`
}
````

With:

````text
	// null until the campaign is completed.
	CompletedAt *time.Time `json:"completed_at"`
	// Delivery is null until the campaign is approved. Get counts it from the messages.
	Delivery *Delivery `json:"delivery"`
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Summary is a campaign in the list.
type Summary struct {
	ID        int64     `json:"id"`
	Brief     string    `json:"brief"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
````

With:

````text
// Summary is a campaign in the list.
type Summary struct {
	ID        int64     `json:"id"`
	Brief     string    `json:"brief"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Delivery  *Totals   `json:"delivery"` // null until the campaign is approved
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, ErrNotFound
	}
	if err != nil || rule == nil {
		return c, err
	}
````

With:

````text
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, ErrNotFound
	}
	if err == nil && c.ApprovedAt != nil {
		var now Snapshot
		now, err = Progress(ctx, db, id)
		c.Delivery = now.Delivery
	}
	if err != nil || rule == nil {
		return c, err
	}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Status returns only the campaign's status. The dashboard stream reads it every second and
// needs no audience.
func Status(ctx context.Context, db *pgxpool.Pool, id int64) (string, error) {
	var status string
	err := db.QueryRow(ctx, `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return status, err
}

// List returns the newest campaigns, at most 50. A summary carries no audience, so listing
… (cut; 17 lines in total)
````

With:

````text
// List returns the newest campaigns, at most 50, each approved one with the totals of its
// messages. A summary carries no audience, so listing runs no audience query.
func List(ctx context.Context, db *pgxpool.Pool) ([]Summary, error) {
	rows, _ := db.Query(ctx, `
		SELECT c.id, c.brief, c.status, c.created_at, c.approved_at IS NOT NULL,
		       count(m.id) FILTER (WHERE m.status <> 'skipped'),
		       count(m.id) FILTER (WHERE m.status = 'sent'),
		       count(m.id) FILTER (WHERE m.status = 'failed')
		FROM (SELECT * FROM campaigns ORDER BY id DESC LIMIT 50) c
		LEFT JOIN messages m ON m.campaign_id = c.id
		GROUP BY c.id, c.brief, c.status, c.created_at, c.approved_at
		ORDER BY c.id DESC`)
… (cut; 23 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Counts returns the campaign's message totals as counts[channel][status].
func Counts(ctx context.Context, db *pgxpool.Pool, id int64) (map[string]map[string]int, error) {
	rows, _ := db.Query(ctx, `SELECT channel, status, count(*) FROM messages WHERE campaign_id = $1 GROUP BY channel, status`, id)
	counts := map[string]map[string]int{}
	var channel, status string
	var n int
	_, err := pgx.ForEachRow(rows, []any{&channel, &status, &n}, func() error {
		if counts[channel] == nil {
			counts[channel] = map[string]int{}
		}
		counts[channel][status] = n
		return nil
… (cut; 15 lines in total)
````

With:

````text

````

</details>

**Bash**: Read the retry policy's types and the provider's latency settings

````bash
sed -n 1,91p internal/sender/policy.go; grep -n "MOCK_LATENCY\|MOCK_SLOW" -B2 -A3 .env.example | head -40
````

<details><summary>Result (96 lines)</summary>

````text
package sender

import "time"

// The statuses an Action gives a row.
const (
	Sent    = "sent"
	Retry   = "retry"
	Failed  = "failed"
	Skipped = "skipped"
)

// Why a message failed: the failure reason codes of docs/API.md, stored in last_error.
const (
	Rejected = "rejected" // the provider refused it
	GaveUp   = "gave_up"  // every attempt failed
	TooLong  = "too_long" // the text is over the limit for this recipient
)

// Outcome is how one request to the provider ended.
type Outcome struct {
	// Status is the HTTP status of the answer. 0 means that no answer arrived: the request
	// timed out, or the connection failed or was closed.
	Status int
	// RetryAfter is the answer's Retry-After header when it is a whole number of seconds, and
	// 0 when there is none or it is anything else.
	RetryAfter time.Duration
}

// Action is what becomes of a message after an attempt.
… (cut; 96 lines in total)
````

</details>

The delivery query is written; now the events stream, health and the metrics on both services.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
// snapshot is one dashboard event.
type snapshot struct {
	Status string                    `json:"status"`
	Counts map[string]map[string]int `json:"counts"` // counts[channel][status]
}

func (s *server) snapshot(ctx context.Context, id int64) (snapshot, error) {
	status, err := campaign.Status(ctx, s.db, id)
	if err != nil {
		return snapshot{}, err
	}
	counts, err := campaign.Counts(ctx, s.db, id)
… (cut; 41 lines in total)
````

With:

````text
// events sends the campaign's snapshot as server-sent events: one at once, and then one a
// second while the campaign is sending. After a snapshot of any other status nothing moves
// any more, and the stream ends. Snapshots are stateless, so a reconnecting EventSource needs
// no replay.
func (s *server) events(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := pathID(r)
	snap, err := campaign.Progress(ctx, s.db, id)
	if err != nil {
		fail(w, err)
		return
	}
… (cut; 31 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
// health says that the api is up and which model layer answers. The demo fake's scenarios are
// listed only when the fake is what answers, so the page needs to know no marker.
func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	health := map[string]any{"status": "ok", "llm": "claude", "scenarios": []llm.Scenario{}}
	if _, fake := s.llm.(*llm.Demo); fake {
		health["llm"], health["scenarios"] = "fake", llm.Scenarios
	}
	writeJSON(w, http.StatusOK, health)
}
````

With:

````text
// health says whether the database answers and which model layer does: 200, or 503 with the
// status "unavailable" when a ping gets no answer in two seconds. The demo fake's scenarios
// are listed only when the fake is what answers, so the page needs to know no marker.
func (s *server) health(w http.ResponseWriter, r *http.Request) {
	health := map[string]any{"status": "ok", "llm": "claude", "scenarios": []llm.Scenario{}}
	if _, fake := s.llm.(*llm.Demo); fake {
		health["llm"], health["scenarios"] = "fake", llm.Scenarios
	}
	status := http.StatusOK
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
… (cut; 17 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /campaigns", s.create)
````

With:

````text
	mux.HandleFunc("GET /health", s.health)
	// The model layer's counters (internal/llm) and the Go runtime's. nginx does not pass it on.
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("POST /campaigns", s.create)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
````

With:

````text
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/llm/metrics.go` (60 lines)

**Bash**: Print the loop's current text so the edits match it exactly

````bash
python3 - <<'EOF'
import re,sys
# read-only check: show the exact loop text so the Edit calls match
src=open('internal/llm/rule.go').read()
i=src.index('// loop is the policy')
print(src[i:i+1400])
EOF
````

<details><summary>Result (36 lines)</summary>

````text
// loop is the policy that the comment of Rule describes, for both calls: Rule and Content.
//
// call asks the model once. check decodes and validates a complete reply: it returns why the
// reply is not accepted, nothing when it is, or an error that ends the loop at once. again,
// when it is not nil, hears that attempt n was not accepted and that another one follows.
//
// loop returns nil when check accepted a reply, and what check made of that reply is the
// caller's to keep.
func loop(ctx context.Context, call func(attempt) (string, error), check func(text string, a attempt) ([]error, error), again func(n int, reasons []error)) error {
	a := attempt{maxTokens: MaxTokens}
	failed := &Failed{}
	for a.n = 1; a.n <= MaxAttempts; a.n++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		text, err := call(a)
		var reasons []error
		cutOff := errors.Is(err, ErrTruncated)
		switch {
		case cutOff:
			reasons = []error{err}
		case err != nil:
			return err
		default:
			if reasons, err = check(text, a); err != nil || reasons == nil {
				return err
			}
		}
		failed.Attempts = append(failed.Attempts, reasons)
		switch {
… (cut; 36 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
// loop returns nil when check accepted a reply, and what check made of that reply is the
// caller's to keep.
func loop(ctx context.Context, call func(attempt) (string, error), check func(text string, a attempt) ([]error, error), again func(n int, reasons []error)) error {
	a := attempt{maxTokens: MaxTokens}
	failed := &Failed{}
	for a.n = 1; a.n <= MaxAttempts; a.n++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		text, err := call(a)
		var reasons []error
		cutOff := errors.Is(err, ErrTruncated)
… (cut; 22 lines in total)
````

With:

````text
// loop returns nil when check accepted a reply, and what check made of that reply is the
// caller's to keep.
//
// purpose, rule or content, is the label under which loop counts every call for /metrics:
// how it ended, how long it took, and why a complete reply was not accepted.
func loop(ctx context.Context, purpose string, call func(attempt) (string, error), check func(text string, a attempt) ([]error, error), again func(n int, reasons []error)) error {
	ended := func(outcome string) { callsTotal.WithLabelValues(purpose, outcome).Inc() }
	a := attempt{maxTokens: MaxTokens}
	failed := &Failed{}
	for a.n = 1; a.n <= MaxAttempts; a.n++ {
		if err := ctx.Err(); err != nil {
			return err
… (cut; 35 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
	err := loop(ctx,
		func(a attempt) (string, error) {
			return c.GenerateRule(
````

With:

````text
	err := loop(ctx, "rule",
		func(a attempt) (string, error) {
			return c.GenerateRule(
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
	"errors"
	"fmt"

	"github.com/bercats
````

With:

````text
	"errors"
	"fmt"
	"time"

	"github.com/bercats
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/llm/content.go`

<details><summary>Change</summary>

Replaced:

````text
	err := loop(ctx,
		func(a attempt) (string, error) {
			on(Event{Attempt: a.n})
````

With:

````text
	err := loop(ctx, "content",
		func(a attempt) (string, error) {
			on(Event{Attempt: a.n})
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/sender/metrics.go` (75 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/sender/metrics.go`

<details><summary>Change</summary>

Replaced:

````text
// Collect counts with the two partial indexes of the queue, so it reads the open rows only.
// When the database does not answer it reports nothing, and the scrape still succeeds.
````

With:

````text
// Collect reports nothing when the database does not answer, and the scrape still succeeds.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
	req.Header.Set("Idempotency-Key", strconv.FormatInt(m.ID, 10))
	resp, err := w.client.Do(req)
	if err != nil {
````

With:

````text
	req.Header.Set("Idempotency-Key", strconv.FormatInt(m.ID, 10))
	defer func(start time.Time) { sendSeconds.WithLabelValues(m.Channel).Observe(time.Since(start).Seconds()) }(time.Now())
	resp, err := w.client.Do(req)
	if err != nil {
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
// finalize writes the end of an attempt. A write that fails leaves the row sending, and Reap
// takes it back: the next attempt carries the same key, so nothing is delivered twice.
func (w *worker) finalize(ctx context.Context, m Message, a Action) {
	if _, err := Finalize(ctx, w.db, m, a); err != nil {
		slog.Error("finalize", "message", m.ID, "status", a.Status, "err", err)
	}
}
````

With:

````text
// finalize writes the end of an attempt, and counts it for /metrics. A write that fails leaves
// the row sending, and Reap takes it back: the next attempt carries the same key, so nothing
// is delivered twice.
func (w *worker) finalize(ctx context.Context, m Message, a Action) {
	wrote, err := Finalize(ctx, w.db, m, a)
	if err != nil {
		slog.Error("finalize", "message", m.ID, "status", a.Status, "err", err)
	}
	result := cmp.Or(a.Reason, a.Status) // a failure by its reason: rejected, gave_up, too_long
	if !wrote {
		result = lost
	}
… (cut; 17 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/cmd/worker/main.go` (62 lines)

**Bash**: Tidy the module, build and vet with and without the integration tag

````bash
go mod tidy 2>&1 | tail -5; go build ./... && go vet ./... && go vet -tags integration ./... && git diff --stat -- go.mod && grep -n "prometheus\|oauth2" go.mod
````

<details><summary>Result (11 lines)</summary>

````text
go: downloading github.com/beorn7/perks v1.0.1
go: downloading github.com/prometheus/procfs v0.23.0
go: downloading github.com/kylelemons/godebug v1.1.0
go: downloading github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822
go: downloading go.yaml.in/yaml/v2 v2.4.4
 go.mod | 8 ++++++++
 1 file changed, 8 insertions(+)
9:	github.com/prometheus/client_golang v1.25.0
27:	github.com/prometheus/client_model v0.6.3 // indirect
28:	github.com/prometheus/common v0.72.0 // indirect
29:	github.com/prometheus/procfs v0.23.0 // indirect
````

</details>

Code compiles on both services. Writing the tests next, against the throwaway test database.

**Bash**: Read the saved recipe for running integration tests from the host, and the Makefile

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/integration-tests-from-the-host.md; ls compose.override.yaml 2>&1; cat Makefile | sed -n 1,60p
````

<details><summary>Result (70 lines)</summary>

````text
---
name: integration-tests-from-the-host
description: Fast loop for integration tests - the compose test-db is reachable from the host by its container IP on OrbStack (about 1.3 s a run instead of a rebuild through compose)
metadata:
  node_type: memory
  type: reference
  originSessionId: 68aee90c-0b5b-47f0-9016-6c5c7272c919
  modified: 2026-12-01T17:45:26.897Z
---

The integration tests can run on the host against the compose test database, without publishing a port and without rebuilding the test image for every run (found 2026-12-01, work item 9; see [[docker-runtime-is-orbstack]]):

1. `docker compose --profile test up -d --wait test-db`
2. `docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' <worktree>-test-db-1` gives the IP (it was 192.168.158.2).
3. `TEST_DATABASE_URL="postgres://app:app@<ip>:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/`

`make test` stays the check that counts: it runs in the container network and removes test-db at its end, so start test-db again afterwards for the fast loop.

Keep the whole output of every run. The very first host run of work item 9 failed and I had piped it through `tail -3`, so the failure could not be explained; about fifty runs after it passed. It took half the time of a passing run, which fits the harness failing to connect once (the error of `db.Open` is sticky through its `sync.Once`), but that is my guess, not something seen.

When a guard is broken on purpose, add `-timeout 90s`: a failing approve inside `TestApprovalWinsOverARunningGeneration` leaves the held generation waiting for its two-minute deadline.
ls: compose.override.yaml: No such file or directory
.PHONY: up down reset logs test spec-lock verify-spec eval

# Build and start everything. The app is on http://localhost:8080.
up:
	docker compose up --build

# Stop.
down:
… (cut; 70 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/compose.override.yaml` (4 lines)

**Bash**: Confirm the override file is untracked, start the test database and get its address

````bash
LC_ALL=C git status --short | head; docker compose --profile test up -d --wait test-db 2>&1 | tail -3; docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$(docker compose --profile test ps -q test-db)"
````

<details><summary>Result (14 lines)</summary>

````text
M cmd/worker/main.go
 M go.mod
 M go.sum
 M internal/campaign/campaign.go
 M internal/httpapi/httpapi.go
 M internal/llm/content.go
 M internal/llm/rule.go
 M internal/sender/sender.go
?? internal/campaign/delivery.go
?? internal/llm/metrics.go
 Container work-item-12-801af1-test-db-1 Started 
 Container work-item-12-801af1-test-db-1 Waiting 
 Container work-item-12-801af1-test-db-1 Healthy 
192.168.165.2
````

</details>

**Bash**: Run the whole Go suite against the test database before adding tests, keeping the full output

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad; mkdir -p $S; TEST_DATABASE_URL="postgres://app:app@192.168.165.2:5432/app_test" go test -tags integration -p 1 -count=1 ./... > $S/run1.txt 2>&1; echo "exit $?"; grep -v "^ok\|no test files" $S/run1.txt | head -40; grep -c "^ok" $S/run1.txt
````

<details><summary>Result (17 lines)</summary>

````text
exit 1
2026/12/02 14:58:18 INFO no valid content campaign=2 attempts="[[The SMS is 223 characters with the longest first name in the audience. The limit is 160.] [The SMS is 223 characters with the longest first name in the audience. The limit is 160.] [The SMS is 223 characters with the longest first name in the audience. The limit is 160.]]"
2026/12/02 14:58:18 ERROR content generation failed campaign=1 err=boom
2026/12/02 14:58:18 INFO no valid content campaign=2 attempts="[[llm: the reply was cut off before it was complete] [llm: the reply was cut off before it was complete]]"
2026/12/02 14:58:18 INFO no valid content campaign=3 attempts="[[The reply is not the JSON of the three texts.] [The reply is not the JSON of the three texts.] [The reply is not the JSON of the three texts.]]"
2026/12/02 14:58:18 ERROR the model is unavailable campaign=5 err="llm: the model is unavailable: status 529"
--- FAIL: TestAudienceCanBeDerivedAgainUntilApproval (0.04s)
    httpapi_test.go:209: want one summary of four fields, got [map[brief:second created_at:2026-12-02T14:58:18.88175+03:00 delivery:map[failed:0 sent:0 total:4] id:1 status:sending]]
2026/12/02 14:58:18 ERROR the model is unavailable err="llm: the model is unavailable: status 529"
2026/12/02 14:58:18 INFO no valid rule attempts="[[The brief does not say who should receive the campaign.] [The brief does not say who should receive the campaign.] [No user has the city \"Atlantis\".]]"
2026/12/02 14:58:18 INFO no valid rule attempts="[[llm: the reply was cut off before it was complete] [llm: the reply was cut off before it was complete]]"
2026/12/02 14:58:18 INFO no valid rule attempts="[[The reply is not the JSON of a rule.] [The reply is not the JSON of a rule.] [The reply is not the JSON of a rule.]]"
2026/12/02 14:58:18 ERROR request failed err=boom
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.513s
FAIL
9
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi_test.go`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	// The list is summaries: no rule and no audience, so no audience query per row.
	var list []map[string]any
	request(t, "GET", api.URL+"/campaigns", ``, http.StatusOK, &list)
	if len(list) != 1 || list[0]["status"] != "sending" || len(list[0]) != 4 {
		t.Fatalf("want one summary of four fields, got %v", list)
	}
````

With:

````text
	// The list is summaries: no rule and no audience, so no audience query per row. The fifth
	// field is the delivery totals (TestTheListCarriesTheDeliveryTotals).
	var list []map[string]any
	request(t, "GET", api.URL+"/campaigns", ``, http.StatusOK, &list)
	if len(list) != 1 || list[0]["status"] != "sending" || len(list[0]) != 5 {
		t.Fatalf("want one summary of five fields, got %v", list)
	}
````

</details>

**Bash**: Read the test helpers of the llm and sender packages

````bash
head -20 internal/llm/rule_test.go; cat internal/llm/scripted.go | sed -n 1,52p; echo ---; head -40 internal/sender/sender_test.go; grep -n "^func spec\|^type spec\|^func (w \*specWorker)\|^func new\|^func start" internal/sender/worker_spec_test.go; sed -n 100,132p internal/sender/sender_test.go
````

<details><summary>Result (160 lines)</summary>

````text
package llm_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// A brief whose only audience is a city nobody lives in: the model's honest reply has no
// condition. Asked again, it made one up (purchased in the last 365 days), so Rule must not ask.
func TestRuleDoesNotAskAgainWhenNothingApplies(t *testing.T) {
	model := &llm.Scripted{Replies: []llm.Reply{
		{Text: `{"conditions":[],"unmapped":["users that live in Elazığ"]}`},
		{Text: `{"conditions":[{"field":"purchase","op":"did","value":null,"within_days":365}],"unmapped":["users that live in Elazığ"]}`},
	}}
	rule, err := llm.Rule(context.Background(), model, "a brief", segment.Values{"city": {"Ankara"}})
package llm

import (
	"context"
	"errors"
)

// Scripted is the Client for tests. Each call, to either method, is answered with the next
// queued Reply, and its request is recorded. Scripted does not look at ctx, and it is not safe
// for concurrent use.
… (cut; 160 lines in total)
````

</details>

Writing the tests now: the delivery counts, the stream, health and the counters.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/delivery_test.go` (135 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/llm/metrics_test.go` (59 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/llm/metrics_test.go` (60 lines)

**Bash**: Read the worker test helpers that set up a campaign and run the worker, and how the setup command is tested

````bash
sed -n 60,96p internal/sender/worker_spec_test.go; sed -n 136,200p internal/sender/worker_spec_test.go; ls cmd/setup; head -30 cmd/setup/setup_test.go
````

<details><summary>Result (135 lines)</summary>

````text
return specValue[string](t, pool, `SELECT m::text FROM messages m WHERE m.id = $1`, id)
}

// specCampaign inserts a campaign as approval leaves it, sending, and returns its id.
func specCampaign(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	return specValue[int64](t, pool, `
INSERT INTO campaigns (brief, status, rule, content, lengths, approved_at)
VALUES (
    'Remind the people of İstanbul of the basket they left',
    'sending',
    '{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null}],"unmapped":[]}',
    '{"sms":"Merhaba {{first_name}}, sepetin seni bekliyor.","email_subject":"{{first_name}}, sepetin seni bekliyor","email_body":"Merhaba {{first_name}},\n\nSepetin seni bekliyor."}',
    '{"sms":{"length":60,"limit":160},"email_subject":{"length":40,"limit":80}}',
    now()
)
RETURNING id`)
}

// specQueue inserts the messages approval leaves behind, for every user and both channels:
// a pending row, due at once, where the user consents to the channel, and a skipped row
// where not.
func specQueue(t *testing.T, pool *pgxpool.Pool, campaign int64) {
	t.Helper()
	specExec(t, pool, `
INSERT INTO messages (campaign_id, user_id, channel, status)
SELECT $1::bigint, u.id, c.channel,
       CASE WHEN (c.channel = 'sms' AND u.sms_consent) OR (c.channel = 'email' AND u.email_consent)
            THEN 'pending' ELSE 'skipped' END
FROM users u CROSS JOIN (VALUES ('sms'), ('email')) AS c (channel)
… (cut; 135 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/sender/metrics_test.go` (80 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/cmd/worker/main_test.go` (27 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/delivery_test.go` (193 lines)

**Bash**: Format check, vet and the whole Go suite with the new tests, keeping the full output

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad; gofmt -l cmd internal; go vet -tags integration ./... && TEST_DATABASE_URL="postgres://app:app@192.168.165.2:5432/app_test" go test -tags integration -p 1 -count=1 ./... > $S/run2.txt 2>&1; echo "exit $?"; grep -v "^ok\|no test files\|^20[0-9][0-9]/" $S/run2.txt | head -60; grep "^ok" $S/run2.txt
````

<details><summary>Result (6 lines, error)</summary>

````text
Exit code 2
go: updates to go.mod needed; to update it:
	go mod tidy
exit 1
ugrep: warning: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/run2.txt: No such file or directory
ugrep: warning: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/run2.txt: No such file or directory
````

</details>

The tests are written; the test helper package needs one more `go mod tidy`, then the suite runs.

**Bash**: Tidy the module, then format check, vet and the whole Go suite with the new tests

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad; go mod tidy 2>&1 | tail -3; LC_ALL=C git diff -- go.mod | grep "^[+-]" ; gofmt -l cmd internal; go vet -tags integration ./... && TEST_DATABASE_URL="postgres://app:app@192.168.165.2:5432/app_test" go test -tags integration -p 1 -count=1 ./... > $S/run2.txt 2>&1; echo "exit $?"; grep -v "^ok\|no test files\|^20[0-9][0-9]/" $S/run2.txt | head -60; grep "^ok" $S/run2.txt
````

<details><summary>Result (23 lines)</summary>

````text
--- a/go.mod
+++ b/go.mod
+	github.com/prometheus/client_golang v1.25.0
+	github.com/beorn7/perks v1.0.1 // indirect
+	github.com/kylelemons/godebug v1.1.0 // indirect
+	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
+	github.com/prometheus/client_model v0.6.3 // indirect
+	github.com/prometheus/common v0.72.0 // indirect
+	github.com/prometheus/procfs v0.23.0 // indirect
+	golang.org/x/sys v0.50.0 // indirect
+	google.golang.org/protobuf v1.36.12 // indirect
exit 0
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.484s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.765s
ok  	github.com/bercats/smart-campaign-composer/cmd/worker	0.524s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.823s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.276s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.403s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	2.554s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.568s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.820s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.407s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.657s
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
// Client for the API, written from docs/API.md. A shape that changes there changes here.
//
// Two fields are in the contract and not in the backend yet: completed_at (item 11) and
// delivery (item 12), on the campaign, on the list and in the events. Until then they arrive
// missing, not null, so read them with `?.` and never assume the key is there.
````

With:

````text
// Client for the API, written from docs/API.md. A shape that changes there changes here.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
// One delivery event: three fields of the campaign under the same names.
export interface Snapshot {
  status: Status
  completed_at: string | null
  delivery: Delivery | null
  counts?: Record<string, Record<string, number>> // the skeleton's shape, counts[channel][status], until item 12
}
````

With:

````text
// One delivery event: three fields of the campaign under the same names, so it merges into it.
export type Snapshot = Pick<Campaign, 'status' | 'completed_at' | 'delivery'>
````

</details>

**Bash**: See how the campaign page mounts the bare steps and whether any web test touches delivery

````bash
sed -n 285,315p web/src/CampaignPage.vue; grep -n "delivery\b\|\.delivery\|pending\b" web/src/*.test.ts | head; grep -n "sending\b" docs/API.md | sed -n 1,12p | cut -c1-160
````

<details><summary>Result (43 lines)</summary>

````text
:deriving="deriving"
        :error="deriveError"
        :editing="editing"
        @write="writing = true"
        @edit="edit"
        @retry="derive(editing ? draft : undefined)"
      />
      <ContentStep
        v-else-if="step === 2"
        v-model="campaign"
        v-model:streaming="streaming"
        :start="writing"
        @adopt="adopt"
        @stop="writing = false"
        @edit-brief="edit"
        @review="reviewing = true"
      />
      <!-- Until item 16: the skeleton's approval, under the messages, and its delivery. -->
      <BareSteps v-if="step === 3 || (step === 2 && reviewing && status === 'content_ready' && !streaming)" v-model="campaign" />
    </template>
  </main>

  <ConfirmDialog
    v-if="asking === 'cancel'"
    title="Cancel this campaign?"
    body="Nothing has been sent. It stays in your list as cancelled."
    keep="Keep campaign"
    confirm="Cancel campaign"
    danger
    :busy="cancelling"
… (cut; 43 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/web/src/BareSteps.vue` (83 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/web/nginx.conf`

<details><summary>Change</summary>

Replaced:

````text
    location /api/ {
````

With:

````text
    # The api's metrics are for an operator inside the Compose network, not for the browser.
    location = /api/metrics {
        return 404;
    }

    location /api/ {
````

</details>

**Bash**: Check whether the web package can be type-checked on the host

````bash
cd web && ls node_modules >/dev/null 2>&1 && echo "node_modules present" || echo "no node_modules"; cat package.json | sed -n 1,30p
````

<details><summary>Result (23 lines)</summary>

````text
no node_modules
{
  "name": "web",
  "private": true,
  "version": "0.0.0",
  "type": "module",
  "scripts": {
    "build": "vue-tsc -b && vite build",
    "test": "vitest run"
  },
  "dependencies": {
    "vue": "^3.5.46"
  },
  "devDependencies": {
    "@types/node": "^26.6.6",
    "@vitejs/plugin-vue": "^6.0.11",
    "@vue/tsconfig": "^0.9.1",
    "typescript": "~6.0.3",
    "vite": "^8.4.0",
    "vitest": "^5.1.2",
    "vue-tsc": "^3.3.14"
  }
}
````

</details>

The page and nginx are updated. Running `make test` now, then the stack on port 8012 for a 5,000-user run.

**Bash**: Run make test from the worktree root, keeping the full output

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1 && S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && make test > $S/maketest1.txt 2>&1; echo "exit $?"; grep -E "^ok|FAIL|^---|Test Files|Tests |error|OK$|not locked" $S/maketest1.txt | head -40
````

<details><summary>Result (23 lines)</summary>

````text
exit 0
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.014s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.455s
ok  	github.com/bercats/smart-campaign-composer/cmd/worker	0.027s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.341s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.029s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.711s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.029s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.494s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.053s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.136s
[2m Test Files [22m [1m[32m4 passed[39m[22m[90m (4)[39m
[2m      Tests [22m [1m[32m12 passed[39m[22m[90m (12)[39m
````

</details>

**Bash**: Start this worktree's stack detached on port 8012 and find how the worker session made its 5,000-user campaign

````bash
(docker compose up --build -d > /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/up.txt 2>&1; echo "up exit $?"); docker compose ps --format '{{.Service}} {{.Status}} {{.Ports}}'; grep -n "8,002\|5,000 users\|5000" ai-sessions/18-worker.md | head -12 | cut -c1-300
````

<details><summary>Result (18 lines)</summary>

````text
up exit 0
api Up Less than a second 
db Up 3 seconds (healthy) 5432/tcp
mockprovider Up 3 seconds 
web Up Less than a second 127.0.0.1:8012->80/tcp
worker Up Less than a second 
614:go doc -all ./internal/content 2>&1 | sed -n 90,140p; echo '---SETUP---'; grep -n -i -E 'users|5000|5_000|10000|seed' cmd/setup/*.go | head -30; echo '---CAMPAIGN PKG---'; ls internal/campaign internal/httpapi; grep -rn -E 'completed|last_error|rate_per_second' internal/campaign/*.go internal/ht
4270:5000|3798|4204|6|20
4278:**Bash**: Create a campaign through the API, set its rule to every city so the audience is all 5,000 users, generate the copy with the demo fake, and approve it
4284:# The demo fake's rule matches a few hundred. For this run the rule is set to every city, so the audience is all 5,000 users.
4297:audience now: matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
4300:approved: sending approved_at 2026-12-02T10:22:29.446151Z matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
4551:p -c "TRUNCATE users, events, campaigns, messages RESTART IDENTITY" -c "INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent) SELECT 'Deniz', 'u' || n || '@example.com', '+9055' || lpad(n::text, 8, '0'), 'İstanbul', true, true FROM generate_series(1, 5000) n" -c "INSER
4573:->  Seq Scan on messages (actual rows=5000.00 loops=1)
4895:- A message that gave up may have been delivered. The provider can deliver a message and lose its answer on every attempt, and it offers no way to ask afterwards. Seen once in 8,002 messages under the default failure rates.
4975:# As in the first run: the demo fake's rule is replaced by every city, so the audience is all 5,000 users.
4989:campaign 1 sending matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
5144:- Retries wait behind the first attempts that were due before them. In a run of 8,002 messages "retry" grew to about 400 on each channel and drained in the last ten seconds, so near the end the rate is the rate of
````

</details>

**Bash**: Read the worker session's recipe for a campaign over all 5,000 users

````bash
sed -n 4278,4300p ai-sessions/18-worker.md | cut -c1-900
````

<details><summary>Result (23 lines)</summary>

````text
**Bash**: Create a campaign through the API, set its rule to every city so the audience is all 5,000 users, generate the copy with the demo fake, and approve it

` ` ` `bash
B=http://localhost:8011/api; psql_() { docker compose exec -T db psql -U app -d app -At "$@"; }
ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"Herkese: sepetindeki ürünler için %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'); echo "campaign $ID"
curl -s -X POST $B/campaigns/$ID/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c.get("audience") or {}; print("derived:", c["status"], "matched", a.get("matched"), "version", c["content_version"])'
# The demo fake's rule matches a few hundred. For this run the rule is set to every city, so the audience is all 5,000 users.
psql_ -c "UPDATE campaigns SET rule = jsonb_build_object('conditions', jsonb_build_array(jsonb_build_object('field','city','op','in','value',(SELECT jsonb_agg(DISTINCT city) FROM users),'within_days',NULL)),'unmapped','[]'::jsonb) WHERE id = $ID" 
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c["audience"]; print(c["content_version"]); print("audience now: matched", a["matched"], "sms", a["sms"], "email", a["email"], file=sys.stderr)')
curl -s -N -X POST $B/campaigns/$ID/content -H 'Content-Type: application/json' -d "{\"content_version\":$V}" | tail -1 | python3 -c 'import sys,json; e=json.loads(sys.stdin.read()); print("content:", e["type"], (e.get("campaign") or {}).get("status"), "version", (e.get("campaign") or {}).get("content_version"), "
… (cut; 12 lines in total)
` ` ` `

<details><summary>Result (15 lines)</summary>

` ` ` `text
campaign 1
derived: audience_ready matched 472 version 1
UPDATE 1
audience now: matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
content: validated content_ready version 2 lengths {'sms': {'length': 95, 'limit': 160}, 'email_subject': {'length': 38, 'limit': 80}}
approve at 10:22:29
approved: sending approved_at 2026-12-02T10:22:29.446151Z matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
````

</details>

Stack is up on 8012. Starting the 5,000-user run, recording the stream, the raw rows and both `/metrics`.

**Write** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/run.sh` (58 lines)

**Bash**: Check health and that nginx hides the metrics, then run one campaign over all 5,000 users with recording

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && curl -s -o /dev/null -w "health %{http_code}\n" http://localhost:8012/api/health && curl -s -o /dev/null -w "api metrics through nginx %{http_code}\n" http://localhost:8012/api/metrics && docker compose exec -T db psql -U app -d app -At -c "SELECT count(*) FROM users" && bash $S/run.sh $S/run-a 2>&1 | tail -20
````

<details><summary>Result (9 lines)</summary>

````text
health 200
api metrics through nginx 404
5000
campaign 1
UPDATE 1
validated
approved at 15:05:29: 8002 to send
stream ended at 15:06:22
done: 2026-12-02 12:05:28.747853+00 2026-12-02 12:06:21.857067+00 00:00:53.109214
````

</details>

**Bash**: Summarize the recorded stream: how many snapshots, their spacing and the counts through the run

````bash
cd /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/run-a && python3 - <<'EOF'
import json
ev=[]
for line in open('events.txt'):
    t,_,rest=line.partition(' ')
    assert rest.startswith('data: ')
    ev.append((float(t), json.loads(rest[6:])))
print("snapshots:", len(ev), "over", round(ev[-1][0]-ev[0][0],2), "s")
gaps=[round(b[0]-a[0],3) for a,b in zip(ev,ev[1:])]
print("gap min/max:", min(gaps), max(gaps))
print("keys:", list(ev[0][1].keys()), "| last status:", ev[-1][1]['status'], ev[-1][1]['completed_at'])
print("  #  status    | sms pend send retry sent fail rate | email pend send retry sent fail rate | total sent failed")
for i,(t,s) in enumerate(ev):
    d=s['delivery']; a=d['channels']['sms']; b=d['channels']['email']
    if i<4 or i>=len(ev)-16 or i%8==0:
… (cut; 18 lines in total)
````

<details><summary>Result (30 lines)</summary>

````text
snapshots: 54 over 53.0 s
gap min/max: 0.993 1.006
keys: ['status', 'completed_at', 'delivery'] | last status: completed 2026-12-02T12:06:21.857067Z
  #  status    | sms pend send retry sent fail rate | email pend send retry sent fail rate | total sent failed
  0 sending   | 3798    0    0    0   0   0 | 4204    0    0    0   0   0 | 8002 0 0
  1 sending   | 3648   53    9   87   1  66 | 4054   53   10   86   1  65 | 8002 173 2
  2 sending   | 3548   57   24  168   1  72 | 3954   60   21  167   2  72 | 8002 335 3
  3 sending   | 3448   60   34  254   2  76 | 3854   64   27  256   3  77 | 8002 510 5
  8 sending   | 2948   57   89  697   7  89 | 3354   60   67  716   7  92 | 8002 1413 14
 16 sending   | 2148   59  168 1411  12  90 | 2554   53  162 1419  16  89 | 8002 2830 28
 24 sending   | 1348   60  237 2131  22  90 | 1804   10  233 2133  24  89 | 8002 4264 46
 32 sending   |  548   56  310 2856  28  90 |  954   61  318 2837  34  88 | 8002 5693 62
 38 sending   |    0    7  377 3385  29  88 |  404    8  385 3368  39  89 | 8002 6753 68
 39 sending   |    0    5  295 3469  29  87 |  304    9  393 3457  41  89 | 8002 6926 70
 40 sending   |    0    0  204 3565  29  90 |  204   10  401 3548  41  88 | 8002 7113 70
 41 sending   |    0    0  111 3658  29  91 |  104   10  415 3633  42  88 | 8002 7291 71
 42 sending   |    0    0   22 3747  29  90 |    4   11  427 3719  43  88 | 8002 7466 72
 43 sending   |    0    0    9 3760  29  75 |    0    6  346 3809  43  88 | 8002 7569 72
 44 sending   |    0    0    1 3768  29  60 |    0    0  260 3901  43  89 | 8002 7669 72
 45 sending   |    0    0    1 3768  29  41 |    0    0  170 3991  43  88 | 8002 7759 72
 46 sending   |    0    0    1 3768  29  22 |    0    0   78 4083  43  90 | 8002 7851 72
 47 sending   |    0    0    0 3769  29   4 |    0    0   19 4142  43  84 | 8002 7911 72
 48 sending   |    0    0    0 3769  29   2 |    0    0    9 4152  43  68 | 8002 7921 72
 49 sending   |    0    0    0 3769  29   0 |    0    0    4 4157  43  51 | 8002 7926 72
 50 sending   |    0    0    0 3769  29   0 |    0    0    3 4158  43  33 | 8002 7927 72
 51 sending   |    0    0    0 3769  29   0 |    0    0    2 4159  43  15 | 8002 7928 72
 52 sending   |    0    0    0 3769  29   0 |    0    0    2 4159  43   3 | 8002 7928 72
 53 completed |    0    0    0 3769  29   0 |    0    0    0 4161  43   0 | 8002 7930 72
failures at the end: [{'channel': 'email', 'reason': 'rejected', 'count': 43}, {'channel': 'sms', 'reason': '
… (cut; 30 lines in total)
````

</details>

**Bash**: From the raw rows, measure how many retries were with the worker during the run and during the drain

````bash
cd /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/run-a && python3 - <<'EOF'
rows=[l.split() for l in open('raw.txt')]
# time status channel pending sending1 sendingN retry sent failed
print("samples:", len(rows)//2)
for ch in ('sms','email'):
    r=[x for x in rows if x[2]==ch]
    mid=[int(x[5]) for x in r if int(x[3])>0]            # while first attempts are still waiting
    drain=[(x[0],int(x[4]),int(x[5]),int(x[6])) for x in r if int(x[3])==0 and x[1]=='sending' and (int(x[5])+int(x[6]))>0]
    print(ch, "| retries with the worker while pending>0: min/median/max", min(mid), sorted(mid)[len(mid)//2], max(mid))
    print(ch, "| drain samples (pending=0, retries left):", len(drain))
    for t,s1,sN,rt in drain: print("   ", t, "first attempts sending", s1, "| retries sending", sN, "| retry waiting", rt)
EOF
echo; echo "--- rows at the end"; cat rows.txt; echo "--- provider"; cat provider.json; echo
````

<details><summary>Result (73 lines)</summary>

````text
samples: 163
sms | retries with the worker while pending>0: min/median/max 0 0 0
sms | drain samples (pending=0, retries left): 26
    12:06:06.899 first attempts sending 23 | retries sending 2 | retry waiting 375
    12:06:07.220 first attempts sending 7 | retries sending 36 | retry waiting 329
    12:06:07.648 first attempts sending 6 | retries sending 46 | retry waiting 284
    12:06:08.010 first attempts sending 5 | retries sending 12 | retry waiting 287
    12:06:08.373 first attempts sending 2 | retries sending 27 | retry waiting 242
    12:06:08.701 first attempts sending 0 | retries sending 44 | retry waiting 194
    12:06:09.026 first attempts sending 0 | retries sending 13 | retry waiting 195
    12:06:09.350 first attempts sending 0 | retries sending 32 | retry waiting 151
    12:06:09.659 first attempts sending 0 | retries sending 49 | retry waiting 102
    12:06:09.992 first attempts sending 0 | retries sending 13 | retry waiting 105
    12:06:10.312 first attempts sending 0 | retries sending 31 | retry waiting 59
    12:06:10.644 first attempts sending 0 | retries sending 50 | retry waiting 9
    12:06:10.970 first attempts sending 0 | retries sending 19 | retry waiting 13
    12:06:11.299 first attempts sending 0 | retries sending 7 | retry waiting 9
    12:06:11.624 first attempts sending 0 | retries sending 6 | retry waiting 6
    12:06:11.951 first attempts sending 0 | retries sending 6 | retry waiting 4
    12:06:12.272 first attempts sending 0 | retries sending 6 | retry waiting 2
    12:06:12.597 first attempts sending 0 | retries sending 3 | retry waiting 1
    12:06:12.922 first attempts sending 0 | retries sending 0 | retry waiting 1
    12:06:13.246 first attempts sending 0 | retries sending 1 | retry waiting 0
    12:06:13.585 first attempts sending 0 | retries sending 1 | retry waiting 0
    12:06:13.913 first attempts sending 0 | retries sending 1 | retry waiting 0
    12:06:14.231 first attempts sending 0 | retries sending 1 | retry waiting 0
    12:06:14.559 first attempts sending 0 | retries sending 1 | retry waiting 0
    12:06:14.878 first attempts sending 0 | retries sending 1 | retry waiting 0
    12:06:15.184 first attempts sending 0 | retries sending 1 | retry waiting 0
email | retries with the worker while pending>0: min/median/max 0 0 0
… (cut; 73 lines in total)
````

</details>

**Bash**: Show both services' metrics before, during and after the run

````bash
cd /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/run-a && for f in api-before api-after; do echo "== $f"; grep -v "_bucket" $f.txt; done; for f in worker-before worker-mid worker-after; do echo "== $f"; grep -v "_bucket" $f.txt; done; echo "== send latency buckets after (sms)"; grep 'send_duration_seconds_bucket{channel="sms"' worker-after.txt
````

<details><summary>Result (71 lines)</summary>

````text
== api-before
llm_call_duration_seconds_sum{purpose="content"} 3.527294071
llm_call_duration_seconds_count{purpose="content"} 1
llm_call_duration_seconds_sum{purpose="rule"} 0.807134644
llm_call_duration_seconds_count{purpose="rule"} 1
llm_calls_total{outcome="accepted",purpose="content"} 1
llm_calls_total{outcome="accepted",purpose="rule"} 1
== api-after
llm_call_duration_seconds_sum{purpose="content"} 3.527294071
llm_call_duration_seconds_count{purpose="content"} 1
llm_call_duration_seconds_sum{purpose="rule"} 0.807134644
llm_call_duration_seconds_count{purpose="rule"} 1
llm_calls_total{outcome="accepted",purpose="content"} 1
llm_calls_total{outcome="accepted",purpose="rule"} 1
== worker-before
send_queue_depth{channel="email",status="pending"} 0
send_queue_depth{channel="email",status="retry"} 0
send_queue_depth{channel="email",status="sending"} 0
send_queue_depth{channel="sms",status="pending"} 0
send_queue_depth{channel="sms",status="retry"} 0
send_queue_depth{channel="sms",status="sending"} 0
== worker-mid
send_attempts_total{channel="email",result="rejected"} 19
send_attempts_total{channel="email",result="retry"} 201
send_attempts_total{channel="email",result="sent"} 1780
send_attempts_total{channel="sms",result="rejected"} 16
send_attempts_total{channel="sms",result="retry"} 203
send_attempts_total{channel="sms",result="sent"} 1780
send_duration_seconds_sum{channel="email"} 150.49223731599992
send_duration_seconds_count{channel="email"} 2000
… (cut; 71 lines in total)
````

</details>

**Bash**: Explain the three new queries on the finished 10,000-row campaign and time the endpoints

````bash
psql_() { docker compose exec -T db psql -U app -d app -At "$@"; } && echo "== snapshot query" && psql_ -c "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF, TIMING OFF)
SELECT c.status, c.completed_at, c.approved_at IS NOT NULL,
       coalesce(extract(epoch FROM least(now() - c.approved_at, interval '5 seconds')), 0)::float8,
       m.channel,
       CASE WHEN m.status = 'sending' AND m.attempts > 1 THEN 'retry' ELSE m.status END AS shown,
       CASE WHEN m.status = 'failed' THEN coalesce(m.last_error, '') ELSE '' END AS reason,
       count(m.id),
       count(m.id) FILTER (WHERE m.sent_at > now() - interval '5 seconds')
FROM campaigns c LEFT JOIN messages m ON m.campaign_id = c.id
WHERE c.id = 1
GROUP BY c.id, m.channel, shown, reason" && echo "== list query" && psql_ -c "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF, TIMING OFF)
SELECT c.id, c.brief, c.status, c.created_at, c.approved_at IS NOT NULL,
       count(m.id) FILTER (WHERE m.status <> 'skipped'),
       count(m.id) FILTER (WHERE m.status = 'sent'),
       count(m.id) FILTER (WHERE m.status = 'failed')
… (cut; 19 lines in total)
````

<details><summary>Result (67 lines)</summary>

````text
== snapshot query
HashAggregate (actual rows=6.00 loops=1)
  Group Key: m.channel, CASE WHEN ((m.status = 'sending'::text) AND (m.attempts > 1)) THEN 'retry'::text ELSE m.status END, CASE WHEN (m.status = 'failed'::text) THEN COALESCE(m.last_error, ''::text) ELSE ''::text END
  Batches: 1  Memory Usage: 32kB
  Buffers: shared hit=187
  ->  Nested Loop Left Join (actual rows=10000.00 loops=1)
        Buffers: shared hit=187
        ->  Index Scan using campaigns_pkey on campaigns c (actual rows=1.00 loops=1)
              Index Cond: (id = 1)
              Index Searches: 1
              Buffers: shared hit=5
        ->  Seq Scan on messages m (actual rows=10000.00 loops=1)
              Filter: (campaign_id = 1)
              Buffers: shared hit=182
Planning:
  Buffers: shared hit=307
Planning Time: 0.640 ms
Execution Time: 2.802 ms
== list query
Sort (actual rows=1.00 loops=1)
  Sort Key: c.id DESC
  Sort Method: quicksort  Memory: 25kB
  Buffers: shared hit=187
  ->  HashAggregate (actual rows=1.00 loops=1)
        Group Key: c.id, c.brief, c.status, c.created_at, c.approved_at
        Batches: 1  Memory Usage: 40kB
        Buffers: shared hit=184
        ->  Hash Right Join (actual rows=10000.00 loops=1)
              Hash Cond: (m.campaign_id = c.id)
              Buffers: shared hit=184
… (cut; 67 lines in total)
````

</details>

**Bash**: See whether the home page polls the list and how a campaign's page is addressed

````bash
grep -n "setInterval\|setTimeout\|listCampaigns\|visibility" web/src/HomePage.vue | head; grep -n "path\|pathname\|/campaigns/" web/src/App.vue | head
````

<details><summary>Result (5 lines)</summary>

````text
5:import { ApiError, type Summary, createCampaign, listCampaigns } from './api'
30:    campaigns.value = await listCampaigns()
8:// Two routes, read once per page load: / and /campaigns/:id. Links are plain anchors,
9:// and nginx serves this page for both paths.
10:const id = location.pathname.match(/^\/campaigns\/(\d+)\/?$/)?.[1]
````

</details>

**Bash**: Stop the database, read health on the api and the worker, start it again and read them once more

````bash
h() { echo "api:    $(curl -s -m 5 -w ' -> %{http_code} in %{time_total}s' http://localhost:8012/api/health | cut -c1-140)"; echo "worker: $(docker compose exec -T worker wget -qO- http://localhost:8081/health 2>&1)"; }; echo "== database up"; h; docker compose stop db 2>&1 | tail -1; echo "== database stopped"; h; sleep 3; h; docker compose start db 2>&1 | tail -1; sleep 4; echo "== database started again"; h; docker compose logs --since 30s worker api 2>&1 | grep -c "health: the database does not answer"
````

<details><summary>Result (18 lines)</summary>

````text
== database up
api:    {"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İ
 -> 200 in 0.002763s
worker: {"status":"ok"}
 Container work-item-12-801af1-db-1 Stopped 
== database stopped
api:    {"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İ
 -> 503 in 0.003939s
worker: wget: server returned error: HTTP/1.1 503 Service Unavailable
api:    {"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İ
 -> 503 in 0.013325s
worker: wget: server returned error: HTTP/1.1 503 Service Unavailable
 Container work-item-12-801af1-db-1 Started 
== database started again
api:    {"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İ
 -> 200 in 0.009262s
worker: {"status":"ok"}
4
````

</details>

Health flips to 503 and back on both services. Now the page: a second 5,000-user campaign, approved in the browser and refreshed mid-run.

**Bash**: Prepare a second campaign over all users up to content_ready, and reset the provider's ledger

````bash
B=http://localhost:8012/api && field() { python3 -c "import sys,json; print(json.load(sys.stdin)$1)"; } && ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"Herkese: sepetindeki ürünler için %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | field '["id"]') && curl -s -X POST $B/campaigns/$ID/audience > /dev/null && docker compose exec -T db psql -U app -d app -At -c "UPDATE campaigns SET rule = jsonb_build_object('conditions', jsonb_build_array(jsonb_build_object('field','city','op','in','value',(SELECT jsonb_agg(DISTINCT city) FROM users),'within_days',NULL)),'unmapped','[]'::jsonb) WHERE id = $ID" && V=$(curl -s $B/campaigns/$ID | field '["content_version"]') && curl -s -N -X POST $B/campaigns/$ID/content -H 'Content-Type: application/json' -d "{\"content_version\":$V}" | tail -1 | field '["type"]' && curl -s $B/campaigns/$ID | python3 -c 'import sys,json; c=json.load(sys.stdin); print("campaign", c["id"], c["status"], "matched", c["audience"]["matched"], "delivery", c["delivery"])' && docker compose exec -T mockprovider wget -qO- --post-data='' http://localhost:8082/reset 2>&1 | head -2
````

<details><summary>Result (3 lines)</summary>

````text
UPDATE 1
validated
campaign 2 content_ready matched 5000 delivery None
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8012/campaigns/2"}}, {"name": "find", "input": {"query": "Review and send"}}, {"name": "find", "input": {"query": "Approve"}}]}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_53", "action_summary": "Opens the review step under the messages"}}, {"name": "find", "input": {"query": "Approve and `

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_54", "action_summary": "Approves test campaign 2 on the local stack and starts sending to the mock provider"}}, {"name":`

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8012/campaigns/2"}}, {"name": "javascript_tool", "input": {"action": "javascript_exec", "text": "const out = []; const t0 = `

**javascript_tool** `{"action": "javascript_exec", "text": "const rows = () => [...document.querySelectorAll('table tbody tr')].map(tr => tr.innerText.replace(/\\s+/g, ' ')).join(' | '); const t0 = Date.now(); let last = `

The page followed the run live, kept going after a refresh, and ended on "Completed" with no reconnect. Checking Home's list totals, then the guards and the docs.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8012/"}}, {"name": "javascript_tool", "input": {"action": "javascript_exec", "text": "await new Promise(r => setTimeout(r, 800)); [`

**Write** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/mutate.py` (64 lines)

**Bash**: Save the provider's stats of the second run, then break 26 guards one at a time in a scratch copy and run the tests against each

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && docker compose exec -T mockprovider wget -qO- http://localhost:8082/stats > $S/provider-run-b.json; cat $S/provider-run-b.json | cut -c1-200; echo; docker compose --profile test up -d --wait test-db 2>&1 | tail -1 && IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$(docker compose --profile test ps -q test-db)") && echo "test-db at $IP" && python3 $S/mutate.py "$PWD" $S/mut "postgres://app:app@$IP:5432/app_test" 2>&1 | tee $S/mutations.txt
````

<details><summary>Result (31 lines)</summary>

````text
{"email":{"delivered":4161,"duplicates_suppressed":100,"peak_per_second":101,"max_per_recipient":1,"outcomes":{"dropped":52,"error_after":48,"error_before":145,"invalid_recipient":43,"ok":3931,"rate_l

 Container work-item-12-801af1-test-db-1 Healthy 
test-db at 192.168.165.7
covered        a retry in flight counts as retry -> TestProgressCountsTheMessages
covered        the rate window is the time since approval when shorter -> TestTheRateIsMeasuredSinceTheApproval
covered        the rate is 0 unless sending -> TestEventsFollowTheCampaignUntilItCompletes, TestTheRateIsMeasuredSinceTheApproval
NOT COVERED    the rate counts the last five seconds only -> ok  	github.com/bercats/smart-campaign-composer/internal/sender	0.512s
covered        total leaves out skipped -> TestEventsFollowTheCampaignUntilItCompletes, TestProgressCountsTheMessages
covered        failures are largest first -> TestProgressCountsTheMessages
covered        equal failures are sms first -> TestProgressCountsTheMessages
covered        no delivery before approval -> TestEventsFollowTheCampaignUntilItCompletes, TestProgressCountsTheMessages
DOES NOT BUILD no campaign is ErrNotFound -> internal/campaign/delivery.go:88:2: declared and not used: tag
covered        a failure is listed by its reason -> TestEventsFollowTheCampaignUntilItCompletes, TestProgressCountsTheMessages
covered        the campaign carries its delivery -> TestEventsFollowTheCampaignUntilItCompletes, TestProgressCountsTheMessages
covered        the list's total leaves out skipped -> TestEventsFollowTheCampaignUntilItCompletes, TestProgressCountsTheMessages
covered        the list's delivery is null before approval -> TestEventsFollowTheCampaignUntilItCompletes, TestProgressCountsTheMessages
covered        the stream ends after a status that is not sending -> TestEventsFollowTheCampaignUntilItCompletes
covered        health answers 503 without the database -> TestHealthFollowsTheDatabase
covered        health says unavailable -> TestHealthFollowsTheDatabase
covered        /metrics is mounted -> TestMetricsShowTheModelsCalls
covered        the worker's health answers 503 -> TestHealthFollowsTheDatabase
DOES NOT BUILD an attempt that was not written is lost -> internal/sender/sender.go:250:2: declared and not used: wrote
covered        a failure is counted by its reason -> TestTheWorkerCountsItsAttempts
covered        only later attempts are retries -> TestTheWorkerCountsItsAttempts
covered        the queue depth is counted by 
… (cut; 31 lines in total)
````

</details>

23 of 26 broken guards fail a test. One is not covered (the five-second filter of the rate) and two of my mutations did not compile; fixing the test and rerunning those three.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/delivery_test.go`

<details><summary>Change</summary>

Replaced:

````text
// The rate is what was sent in the last five seconds by the second, over the time since the
// approval when that is shorter, and 0 once the campaign is completed.
func TestTheRateIsMeasuredSinceTheApproval(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	// Five sent over 2.2 s and a little are 2 a second, until the little is 1.1 s. Over five
	// seconds they would be 1.
	id := sending(t, pool, "2.2 seconds")
	if _, err := pool.Exec(ctx, `
		INSERT INTO messages (campaign_id, user_id, channel, status, attempts, sent_at)
		SELECT $1, id, 'sms', 'sent', 1, now() FROM users WHERE id <= 5`, id); err != nil {
		t.Fatal(err)
… (cut; 31 lines in total)
````

With:

````text
// The rate is what was sent in the last five seconds by the second, over the time since the
// approval when that is shorter, and 0 once the campaign is completed.
func TestTheRateIsMeasuredOverFiveSecondsOrSinceTheApproval(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	rates := func(id int64) (sms, email int) {
… (cut; 44 lines in total)
````

</details>

**Edit** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/mutate.py`

<details><summary>Change</summary>

Replaced:

````text
    ('no campaign is ErrNotFound', D, 'if tag.RowsAffected() == 0 {', 'if false {'),
````

With:

````text
    ('no campaign is ErrNotFound', D, 'if tag.RowsAffected() == 0 {', 'if tag.RowsAffected() < 0 {'),
````

</details>

**Edit** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/mutate.py`

<details><summary>Change</summary>

Replaced:

````text
    ('an attempt that was not written is lost', S, 'if !wrote {', 'if false {'),
````

With:

````text
    ('an attempt that was not written is lost', S, 'if !wrote {', 'if !wrote && false {'),
````

</details>

**Edit** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/mutate.py`

<details><summary>Change</summary>

Replaced:

````text
covered = 0
for name, path, old, new in guards:
````

With:

````text
only = sys.argv[4:]  # optional: run only the guards whose name contains one of these
if only:
    guards = [g for g in guards if any(o in g[0] for o in only)]
covered = 0
for name, path, old, new in guards:
````

</details>

**Bash**: Run the reworked rate test, then rerun the three open guards and the two the rate test also covers

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && U="postgres://app:app@192.168.165.7:5432/app_test" && gofmt -l internal cmd; TEST_DATABASE_URL=$U go test -tags integration -count=1 -run 'Rate|Progress' ./internal/campaign/ 2>&1 | tail -3 && python3 $S/mutate.py "$PWD" $S/mut "$U" "last five seconds" "ErrNotFound" "is lost" "time since approval" "0 unless sending" 2>&1 | tee -a $S/mutations.txt
````

<details><summary>Result (7 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.562s
covered        the rate window is the time since approval when shorter -> TestTheRateIsMeasuredOverFiveSecondsOrSinceTheApproval
covered        the rate is 0 unless sending -> TestEventsFollowTheCampaignUntilItCompletes, TestTheRateIsMeasuredOverFiveSecondsOrSinceTheApproval
covered        the rate counts the last five seconds only -> TestTheRateIsMeasuredOverFiveSecondsOrSinceTheApproval
covered        no campaign is ErrNotFound -> TestEventsFollowTheCampaignUntilItCompletes, TestProgressCountsTheMessages
covered        an attempt that was not written is lost -> TestTheWorkerCountsItsAttempts
5 of 5 guards covered
````

</details>

All 26 guards now fail a test when broken. Writing the docs: contract, plan, decisions and CLAUDE.md.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- `channels.<channel>` holds the count of messages in each message status, with zeros included, plus `rate_per_second`.
- `total`, `sent` and `failed` are sums over both channels. `total` leaves out `skipped`: it is the number of messages that were to be sent.
- `rate_per_second` is the messages sent on that channel in the last five seconds, divided by the length of that window and rounded. The window is five seconds, or the time since `approved_at` when that is shorter, so a campaign that takes four seconds still shows its true rate. It is 0 once the campaign completes.
- `failures` lists only reasons with a count above zero, largest first. The reasons are a fixed set:
````

With:

````text
- `channels.<channel>` holds the count of messages in each message status, with zeros included, plus `rate_per_second`. Both channels are always there.
- **One exception to "each message status": a retry that is with the worker counts under `retry`, not under `sending`.** A message that failed once is being retried whether it waits for its time or for the provider's answer. So `sending` holds first attempts only, and `retry` does not jump each time a retry goes out. In the database such a row is `sending` with `attempts` above 1.
- `total`, `sent` and `failed` are sums over both channels. `total` leaves out `skipped`: it is the number of messages that were to be sent.
- `rate_per_second` is the messages sent on that channel in the last five seconds, divided by the length of that window 
… (cut; 5 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
A channel with a rate of 0 and open messages has no estimate, and then the page shows none: this is the first snapshot after approval, and the end, when only retries are waiting. The page says "Finishing up" while the status is `sending` and `pending` is 0 on both channels, and then it shows no time left and no speed line.
````

With:

````text
A channel with a rate of 0 and open messages has no estimate, and then the page shows none: this is the first snapshot after approval, and the end, when only retries are waiting. The page says "Finishing up" while the status is `sending` and nothing is Waiting: `pending` and `sending` are 0 on both channels. Then it shows no time left and no speed line. Only retries are left in that state, or nothing at all for the second it can take the worker to mark the campaign completed.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- **The stream is for `sending`.** After a snapshot whose status is not `sending`, the server closes, and the page closes its `EventSource` so that it does not reconnect. For a completed campaign that is one snapshot.
- A completed campaign needs no stream at all: `GET /campaigns/{id}` already carries `delivery`.
- **404** for an unknown campaign.
````

With:

````text
- **The stream is for `sending`.** After a snapshot whose status is not `sending`, the server closes, and the page closes its `EventSource` so that it does not reconnect. For a completed campaign that is one snapshot, and so it is for a campaign that was never approved, whose `delivery` is `null`.
- A completed campaign needs no stream at all: `GET /campaigns/{id}` already carries `delivery`.
- A snapshot is one statement over the campaign and its messages, so its status and its counts belong to the same moment.
- **404** for an unknown campaign.

## Health and metrics for an operator

Not part of what the page uses, and not reachable from the browser: nginx answers 404 for `/api/metrics`, and the worker publishes no port. Read them inside the Compose network:

```
docker compose exec api 
… (cut; 27 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- The worker and the mock provider have their own `/health`, and the api and worker serve `/metrics` in Prometheus format. None of them is proxied to the browser. What the worker sends to the mock provider, and what the provider answers, is in the package comment of `internal/mockprovider`.
````

With:

````text
- The worker and the mock provider have their own `/health`, and the api and worker serve `/metrics` in Prometheus format. None of them is proxied to the browser: see [Health and metrics for an operator](#health-and-metrics-for-an-operator). What the worker sends to the mock provider, and what the provider answers, is in the package comment of `internal/mockprovider`.
````

</details>

**Bash**: Find every reference to the contract's skeleton differences table and to the old attempt count

````bash
grep -n "Differences from the skeleton\|differences-from-the-skeleton\|skeleton" docs/API.md docs/DESIGN_BRIEF.md README.md CLAUDE.md | cut -c1-220; grep -n "placeholder" internal/content/*.go | head -3; grep -n "five tries\|five attempts\|5 attempts" docs/*.md | cut -c1-200
````

<details><summary>Result (19 lines)</summary>

````text
docs/API.md:7:- Where the skeleton differs today: [Differences from the skeleton](#differences-from-the-skeleton)
docs/API.md:474:## Differences from the skeleton
docs/API.md:476:The skeleton (item 1) predates this contract. Each difference is applied by the item that owns the endpoint.
docs/DESIGN_BRIEF.md:128:| H3 | Loading | The box ready to use, skeleton rows below. |
docs/DESIGN_BRIEF.md:156:| A1 | Reading the brief | "Reading your brief…" over a skeleton of this layout. This takes a few seconds. There is no attempt counter. |
docs/DESIGN_BRIEF.md:203:1. **Thinking.** Before any text: a typing indicator in the phone bubble, skeleton lines in the email, "Claude is writing…" in the status line.
docs/DESIGN_BRIEF.md:210:| M1 | Thinking | Typing indicator, skeleton email, "Claude is writing…", Stop. |
docs/DESIGN_BRIEF.md:211:| M2 | Streaming the SMS | The bubble half filled with a caret. The email still a skeleton. |
docs/DESIGN_BRIEF.md:250:| P1 | Opening | The dialog with its numbers as skeletons for a moment. It refreshes the counts when it opens. |
docs/DESIGN_BRIEF.md:289:| D8 | Loading | A skeleton of this layout. |
docs/DESIGN_BRIEF.md:301:| S4 | Campaign page loading | The shell with a skeleton step. |
README.md:5:**Status: walking skeleton.** Every component runs and talks to the next, on fake logic: the audience is every seeded user and the copy is canned. The work order is in [docs/PLAN.md](docs/PLAN.md), the reason
CLAUDE.md:12:**Frontend.** Home, the Audience step and the Messages step are the handoff's design, inside the campaign shell (items 14 and 15). The approval and the delivery are still the skeleton's bare steps, in `web/s
internal/content/email.go:10:// The layout of the design handoff, design/email/email-layout.html, with its placeholders as
docs/DESIGN_BRIEF.md:274:   - `gave_up`: "gave up after five tries"
docs/DESIGN_BRIEF.md:411:"Couldn't be sent": 1 SMS, the provider rejected the phone number. 1 SMS, gave up after five tries. 3 emails, the provider rejected the email address. 1 email, gave up after f
docs/PLAN.md:483:  - Starting values: 5 attempts, base 1 s, cap 60 s. The attempts became 8 on 2026-12-02 (decision 12).
docs/PLAN.md:553:- The provider fails by default now. The same run ended with 72 messages `rejected`, and about one message in ten took more than one attempt. With five attempts one message also `gave
docs/PLAN.md:738:- A message that gave up may have been delivered. The provider can deliver a message and lose 
… (cut; 19 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| worker | `send_queue_depth` | `channel`, `status` | Gauge: messages that are `pending`, `sending` or `retry`, over all campaigns, counted when `/metrics` is read. Here `sending` is the row's status as stored. |

## Differences from the skeleton

The skeleton (item 1) predates this contract. Each difference is applied by the item that owns the endpoint.

| Area | Skeleton today | Contract | Applied by |
|---|---|---|---|
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at`, `completed_at` | `delivery` | 12 |
| List | Summaries, newest 50, without `delivery` | The delivery totals | 12 |
| Email preview | A placeholder layout | The layout of the design handoff | 15 |
| Events | `{status, counts}`; never 
… (cut; 13 lines in total)
````

With:

````text
| worker | `send_queue_depth` | `channel`, `status` | Gauge: messages that are `pending`, `sending` or `retry`, over all campaigns, counted when `/metrics` is read. Here `sending` is the row's status as stored. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- Why: [../DECISIONS.md](../DECISIONS.md), entries 15, 17, 21 and 27 to 34
- Where the skeleton differs today: [Differences from the skeleton](#differences-from-the-skeleton)
````

With:

````text
- Why: [../DECISIONS.md](../DECISIONS.md), entries 15, 17, 21, 27 to 34 and 39
- The backend serves every shape here. The table of differences from the skeleton ended with item 12.
````

</details>

**Bash**: Check the contract's endpoint table and the layout of the decisions file around rows 17, 32, 38 and section 22

````bash
grep -n "Endpoints\b" docs/API.md | head -3; sed -n 253,270p docs/API.md | cut -c1-120; echo ...; awk 'NR>=33 && NR<=60' DECISIONS.md | grep -n "^| 38 " | cut -c1-80; grep -n "^| 38 " DECISIONS.md | cut -c1-60; sed -n '/^| 38 /p' DECISIONS.md | wc -c; sed -n '/^## 22\. Testing strategy/,$p' DECISIONS.md | grep -n "^\*\*\|^- \*\*\|^From item\|^###" | cut -c1-160 | head -40
````

<details><summary>Result (63 lines)</summary>

````text
254:## Endpoints

## Endpoints

| Method and path | Purpose |
|---|---|
| `GET /health` | Liveness, LLM mode, demo scenarios |
| `POST /campaigns` | Create a campaign from a brief |
| `GET /campaigns` | List the newest campaigns |
| `GET /campaigns/{id}` | One campaign |
| `POST /campaigns/{id}/audience` | Derive the audience from the brief |
| `POST /campaigns/{id}/content` | Generate the messages, streamed |
| `POST /campaigns/{id}/content/check` | Validate edited messages without saving |
| `PUT /campaigns/{id}/content` | Save edited messages |
| `GET /campaigns/{id}/email-preview` | The saved email in the real layout, as HTML |
| `POST /campaigns/{id}/approve` | Approve and queue the messages |
| `POST /campaigns/{id}/cancel` | Cancel before sending |
| `GET /campaigns/{id}/events` | Live delivery snapshots |

...
28:| 38 | What the worker's stubs decided | A reaped row is tried again whatever
60:| 38 | What the worker's stubs decided | A reaped row is 
    1066
3:**Options, for scope.**
9:**Options, for enforcement.**
15:**Decision.** Red-first on six parts: segment validator and compiler, LLM validation loop, content validator, idempotent approval, retry policy, duplicate pr
28:**Why.** An author who has not seen the implementation cannot write tests that mirror its bugs. Red-then-green commits show how AI output was verified.
30:**Cost, and when to revisit.** A spec test can be wrong; the fix is a separate, approved commit. The lock is tamper-evident, not tamper-proof: a lock that wa
32:**Status:** rails built in item 4; all six parts are done (items 5, 6, 7, 9 and 11). **Evidence.**
34:From item 11, the retry policy and duplicate prevention:
… (cut; 63 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| `GET /health` | Liveness, LLM mode, demo scenarios |
````

With:

````text
| `GET /health` | Liveness, LLM mode, demo scenarios |
| `GET /metrics` | Prometheus metrics, for an operator; not proxied to the browser |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 12 | Dashboard stream, metrics, health | no | S | todo |
````

With:

````text
| 12 | Dashboard stream, metrics, health | no | S | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Decide whether a retry in flight counts as Waiting, as `docs/API.md` says now, or as Retrying (item 13, cut 6).

**From item 11.**
````

With:

````text
- Decide whether a retry in flight counts as Waiting, as `docs/API.md` says now, or as Retrying (item 13, cut 6). **Decided: Retrying** (decision 39). In `delivery` such a row counts under `retry`, so the page's rule did not change.

**From item 11.**
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- The metrics move during a run.
- Health reports unhealthy when the database is stopped.
````

With:

````text
- The metrics move during a run.
- Health reports unhealthy when the database is stopped.

**Outcome.** All three hold on the running stack; the numbers are in `DECISIONS.md`, decision 39. `/metrics` and the worker's `/health` are read with `docker compose exec`, as `docs/API.md` shows under "Health and metrics for an operator": nginx answers 404 for `/api/metrics`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
6. **"Finishing up" shows while the status is `sending` and `pending` is 0 on both channels.** A retry in flight counts as Waiting, so D3's legend can read "Waiting 1" for a moment. The page shows no time left and no speed line in this state, as D3 does, even while `rate_per_second` is still above 0: the retries wait on their backoff, not on the rate. Item 12 decides whether to count it as Retrying instead.
````

With:

````text
6. **"Finishing up" shows while the status is `sending` and nothing is Waiting: `pending` and `sending` are 0 on both channels.** The page shows no time left and no speed line in this state, as D3 does, even while `rate_per_second` is still above 0: the retries wait on their backoff, not on the rate. Item 12 decided that a retry in flight counts as Retrying (decision 39), so D3's legend never reads "Waiting" over retries. Before that decision this cut said "`pending` is 0" and allowed "Waiting 1 for a moment"; measured, it was up to 56 on a channel for ten seconds.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**From item 9.** Approve sends the `content_version` of the campaign the dialog shows.
````

With:

````text
**From item 12.**

- The campaign carries `delivery`, and a snapshot is `{status, completed_at, delivery}`: the page renders from `GET /campaigns/{id}` and merges each snapshot into the campaign it holds (`BareSteps.vue` does this in one line). `followDelivery` is only for a `sending` campaign; the server ends the stream after the first snapshot of another status.
- A retry that is with the worker counts under `retry`. So Waiting is `pending + sending`, Retrying is `retry`, and "Finishing up" is `sending` with nothing Waiting on either channel.
- What a run of 8,002 messages looks like, one snapshot a second for 53 seconds: Waiting falls by about 100 a second on each channel; `sending` stays near 55 (the claimed batch) until the first attempts are through; Retrying grows to about 400 on 
… (cut; 10 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- A throughput chart on the dashboard.
- A hint on the dashboard when the worker is not running.
````

With:

````text
- A throughput chart on the dashboard.
- A hint on the dashboard when the worker is not running.
- Something that scrapes the metrics. `/metrics` is served by the api and the worker, and Compose has no Prometheus or Grafana. A counter's series appears with its first event.
- Compose healthchecks for the api and the worker. Their `/health` answers 503 without the database, and nothing restarts them on it.
- Time to the first token of the copy as a metric. The LLM latency is the whole call.
- Stored totals for the campaign list. It counts the messages of the newest 50 campaigns on every load: 3.7 ms for one campaign of 10,000 rows.
````

</details>

**Bash**: Locate the submission item's README line and CLAUDE.md's status paragraphs

````bash
grep -n "Clean-clone check\|five-minute tour" docs/PLAN.md | cut -c1-80; sed -n 8,14p CLAUDE.md
````

<details><summary>Result (9 lines)</summary>

````text
716:- **README:** the one command, a short five-minute tour for reviewers (what 
720:- **Clean-clone check** with no `.env`: `docker compose up`, the whole flow,
- Reasons: `DECISIONS.md`

**Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/evals.md` (item 8). Approval is idempotent and queues the rule's audience, with `skipped` rows where consent is missing, and a campaign can be cancelled before it (item 9). The mock provider keeps a ledger and fails in six ways, by rates from env whose defaults are a realistic mix (items 10 and 11). The worker claims batches with `SKIP LOCKED`, retries by outcome under the message id as the idempotency key, checks consent and length again at send, paces each channel at 100 a second, takes back stale claims and completes the campaign (item 11). The email layout is the handoff's (item 15). The status of every item is in `docs/PLAN.md`. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix this file in the same change.

**Frontend.** Home, the Audience step and the Messages step are the handoff's design, inside the campaign shell (items 14 and 15). The approval and the delivery are still the skeleton's bare steps, in `web/src/BareSteps.vue`, until item 16: "Review and send" shows its "Approve and send" under the messages.

## Commands
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
takes back stale claims and completes the campaign (item 11). The email layout is the handoff's (item 15).
````

With:

````text
takes back stale claims and completes the campaign (item 11). The campaign carries `delivery`, counted from its messages by one query, and the events stream sends it every second until the campaign completes; the api and the worker serve `/metrics`, and their `/health` answers 503 without the database (item 12). The email layout is the handoff's (item 15).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The approval and the delivery are still the skeleton's bare steps, in `web/src/BareSteps.vue`, until item 16: "Review and send" shows its "Approve and send" under the messages.
````

With:

````text
The approval and the delivery are still the skeleton's bare steps, in `web/src/BareSteps.vue`, until item 16: "Review and send" shows its "Approve and send" under the messages, and the delivery is a table of `delivery`'s counts that follows the stream.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
make eval         # needs ANTHROPIC_API_KEY; never part of make test
```
````

With:

````text
make eval         # needs ANTHROPIC_API_KEY; never part of make test
```

Metrics and the worker's health are not published to the host: `docker compose exec api wget -qO- http://localhost:8080/metrics`, and the same on `worker` with port 8081 for `/metrics` and `/health`.
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- **Clean-clone check** with no `.env`: `docker compose up`, the whole flow, `make test`.
````

With:

````text
- **Clean-clone check** with no `.env`: `docker compose up`, the whole flow, `make test`.

**From item 12.** The tour should show the metrics and the health checks, which the case lists: the three `docker compose exec … wget` lines of `docs/API.md`, "Health and metrics for an operator", and `curl -i localhost:8080/api/health` before and after `docker compose stop db`. The diagrams need nothing from item 12.
````

</details>

**Plan**

- [x] Read item 12 and the code it touches
- [x] Restate scope
- [x] Add the Prometheus client
- [x] Delivery query, snapshot and list totals
- [x] Events stream, health and /metrics on the api
- [x] LLM and worker metrics, worker health
- [x] Bare page and api.ts on the new shapes
- [x] make test, then a 5,000-user run on the stack
- [x] Contract, plan and CLAUDE.md
- [ ] Ponytail review and fixes
- [ ] Commit the code, then decisions with the evidence
- [ ] Final make test and session export

**Skill** `ponytail:ponytail-review`

**Bash**: Read the uncommitted code changes of the work item for the review

````bash
LC_ALL=C git status --short && LC_ALL=C git diff HEAD --stat | tail -3 && LC_ALL=C git diff HEAD -- cmd internal web go.mod | grep -v "^index " | sed -n 1,400p
````

<details><summary>Result (426 lines)</summary>

````text
M CLAUDE.md
 M cmd/worker/main.go
 M docs/API.md
 M docs/PLAN.md
 M go.mod
 M go.sum
 M internal/campaign/campaign.go
 M internal/httpapi/httpapi.go
 M internal/httpapi/httpapi_test.go
 M internal/llm/content.go
 M internal/llm/rule.go
 M internal/sender/sender.go
 M web/nginx.conf
 M web/src/BareSteps.vue
 M web/src/api.ts
?? cmd/worker/main_test.go
?? internal/campaign/delivery.go
?? internal/campaign/delivery_test.go
?? internal/httpapi/delivery_test.go
?? internal/llm/metrics.go
?? internal/llm/metrics_test.go
?? internal/sender/metrics.go
?? internal/sender/metrics_test.go
 web/src/BareSteps.vue            | 31 +++++++++++----------
 web/src/api.ts                   | 13 ++-------
 15 files changed, 219 insertions(+), 114 deletions(-)
diff --git a/cmd/worker/main.go b/cmd/worker/main.go
--- a/cmd/worker/main.go
+++ b/cmd/worker/main.go
@@ -9,8 +9,11 @@ import (
… (cut; 426 lines in total)
````

</details>

**Bash**: Check how the page uses health when it answers 503, and whether the page handles a failed event stream

````bash
grep -n "getHealth" -B2 -A8 web/src/*.vue | sed -n 1,40p; echo ---; LC_ALL=C git diff HEAD -- internal/sender/sender.go | tail -22; grep -n "onerror\|readyState" web/src/*.ts web/src/*.vue
````

<details><summary>Result (44 lines)</summary>

````text
web/src/App.vue-4-import DemoBanner from './DemoBanner.vue'
web/src/App.vue-5-import HomePage from './HomePage.vue'
web/src/App.vue:6:import { type Health, getHealth } from './api'
web/src/App.vue-7-
web/src/App.vue-8-// Two routes, read once per page load: / and /campaigns/:id. Links are plain anchors,
web/src/App.vue-9-// and nginx serves this page for both paths.
web/src/App.vue-10-const id = location.pathname.match(/^\/campaigns\/(\d+)\/?$/)?.[1]
web/src/App.vue-11-
web/src/App.vue-12-const health = ref<Health>()
web/src/App.vue-13-const brief = ref('') // Home's brief box, here because a demo scenario fills it
web/src/App.vue-14-
web/src/App.vue-15-// Without an answer the page works as it is, with no banner.
web/src/App.vue:16:getHealth().then(
web/src/App.vue-17-  (answer) => (health.value = answer),
web/src/App.vue-18-  () => {},
web/src/App.vue-19-)
web/src/App.vue-20-
web/src/App.vue-21-async function pick(scenario: string) {
web/src/App.vue-22-  brief.value = scenario
web/src/App.vue-23-  await nextTick()
web/src/App.vue-24-  document.getElementById('brief')?.focus()
---
 }
 
-// finalize writes the end of an attempt. A write that fails leaves the row sending, and Reap
-// takes it back: the next attempt carries the same key, so nothing is delivered twice.
+// finalize writes the end of an attempt, and counts it for /metrics. A write that fails leaves
+// the row sending, and Reap takes it back: the next attempt carries the same key, so nothing
+// is delivered twice.
 func (w *worker) finalize(ctx context.Context, m Message, a Action) {
… (cut; 44 lines in total)
````

</details>

Review reading is done; one finding needs a real check first: whether a short database outage freezes the live page. Testing that on the stack now.

**Write** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/prep.sh` (16 lines)

**Bash**: Approve a third 5,000-user campaign and schedule a six-second database stop ten seconds into the run

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && ID=$(bash $S/prep.sh approve) && echo "campaign $ID approved at $(date +%H:%M:%S)" && (sleep 10; echo "db stop $(date +%H:%M:%S)" > $S/blip1.txt; docker compose stop db >/dev/null 2>&1; sleep 6; docker compose start db >/dev/null 2>&1; echo "db start $(date +%H:%M:%S)" >> $S/blip1.txt) > /dev/null 2>&1 &
sleep 1; echo started
````

<details><summary>Result (2 lines)</summary>

````text
campaign 3 approved at 15:19:53
started
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8012/campaigns/3"}}, {"name": "javascript_tool", "input": {"action": "javascript_exec", "text": "const rows = () => [`

**javascript_tool** `{"action": "javascript_exec", "text": "const rows = () => [...document.querySelectorAll('table tbody tr')].map(tr => tr.innerText.replace(/\\s+/g, ' ')).join(' | '); const a = rows(); await new `

**Bash**: Read when the database was stopped and started, the campaign's state from the API and the api's log lines about the stream

````bash
cat /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/blip1.txt; date +%H:%M:%S; curl -s http://localhost:8012/api/campaigns/3 | python3 -c 'import sys,json; c=json.load(sys.stdin); d=c["delivery"]; print(c["status"], c["completed_at"], {k:d[k] for k in ("total","sent","failed")}, d["channels"])'; docker compose logs --since 3m api 2>&1 | grep -c "events snapshot"; docker compose logs --since 3m api 2>&1 | grep "events snapshot\|request failed" | head -4 | cut -c1-220
````

<details><summary>Result (7 lines)</summary>

````text
db stop 15:20:03
db start 15:20:10
15:21:00
completed 2026-12-02T12:20:49.855745Z {'total': 8002, 'sent': 7930, 'failed': 72} {'email': {'pending': 0, 'sending': 0, 'retry': 0, 'sent': 4161, 'failed': 43, 'skipped': 796, 'rate_per_second': 0}, 'sms': {'pending': 0, 'sending': 0, 'retry': 0, 'sent': 3769, 'failed': 29, 'skipped': 1202, 'rate_per_second': 0}}
1
api-1  | 2026/12/02 12:20:03 ERROR events snapshot campaign=3 err="FATAL: terminating connection due to administrator command (SQLSTATE 57P01)"
api-1  | 2026/12/02 12:20:06 ERROR request failed err="failed to connect to `user=app database=app`:\n\thostname resolving error: lookup db on 127.0.0.11:53: no such host\n\tlookup db on 127.0.0.11:53: no such host"
````

</details>

**Review (`/ponytail-review`) of the item's uncommitted changes**

What this change does: The campaign now carries a `delivery` object counted from its message rows by one query; the events stream sends it every second and ends when the campaign completes; the list shows three totals. The api and the worker serve `/metrics`, and their `/health` answers 503 when the database does not. Load assumed: one marketer, 5,000 users, about 10,000 messages a campaign.

**Should fix**

1. **A short database outage freezes the live page for good** (`internal/httpapi/httpapi.go`, `events`)
   - **What this is:** The stream reads a snapshot every second and writes it to the browser.
   - **Problem:** When one read fails, the handler ends the stream. The browser reconnects once after 3 s, gets a 500 because the database is still down, and never tries again. Seen on the stack: the database was stopped for 7 s during a run; the campaign completed with 7,930 sent, and 70 s later the page still said "Sending" with 849 sent.
   - **Fix:** Skip a failed snapshot and keep the stream open. A few lines in the loop.
   - **If we skip it:** Any database restart during a send leaves the marketer watching dead numbers until they refresh.

2. **A comment names a test that does not exist** (`internal/httpapi/httpapi_test.go:205`)
   - **What this is:** A note that says where the list's delivery totals are tested.
   - **Problem:** It points to `TestTheListCarriesTheDeliveryTotals`. The checks live in `TestEventsFollowTheCampaignUntilItCompletes`.
   - **Fix:** Name the real test.
   - **If we skip it:** The next reader searches for a test that is not there.

**Nice to have**

3. **The list query groups by the whole brief** (`internal/campaign/campaign.go`, `List`)
   - **What this is:** One query joins the newest 50 campaigns to all their messages and groups by five columns.
   - **Problem:** Every message row is hashed together with the brief text, and the rows are read from the table. With 50 campaigns of 8,000 messages that is 400,000 rows per page load.
   - **Fix:** Count per campaign in a `LATERAL` subquery. It needs no GROUP BY and can be answered from the `messages_dashboard` index alone.
   - **If we skip it:** Home gets slower as campaigns pile up. Today it is 3.7 ms.

4. **A snapshot is held in a variable called `now`** (`internal/campaign/campaign.go`, `Get`)
   - **What this is:** The delivery read inside `Get`.
   - **Problem:** `now` reads like a time.
   - **Fix:** Call it `snap`.
   - **If we skip it:** Nothing breaks.

Verdict: fix 1 and 2 first.
Not checked: the page's own reconnect after a longer outage (nginx closes a silent stream after 150 s); that is item 16's "Reconnecting" state.

Applying all four now.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	flush := http.NewResponseController(w).Flush
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		data, _ := json.Marshal(snap)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flush()
		if snap.Status != "sending" {
			return
		}
		select {
		case <-ctx.Done():
… (cut; 23 lines in total)
````

With:

````text
	flush := http.NewResponseController(w).Flush
	// write sends a snapshot and says whether another one follows.
	write := func(snap campaign.Snapshot) bool {
		data, _ := json.Marshal(snap)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flush()
		return snap.Status == "sending"
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for more := write(snap); more; {
		select {
… (cut; 28 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
// events sends the campaign's snapshot as server-sent events: one at once, and then one a
// second while the campaign is sending. After a snapshot of any other status nothing moves
// any more, and the stream ends. Snapshots are stateless, so a reconnecting EventSource needs
// no replay.
````

With:

````text
// events sends the campaign's snapshot as server-sent events: one at once, and then one a
// second while the campaign is sending. After a snapshot of any other status nothing moves
// any more, and the stream ends. Until then only the client ends it. Snapshots are stateless,
// so a reconnecting EventSource needs no replay.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	// field is the delivery totals (TestTheListCarriesTheDeliveryTotals).
````

With:

````text
	// field is the delivery totals (TestEventsFollowTheCampaignUntilItCompletes).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	if err == nil && c.ApprovedAt != nil {
		var now Snapshot
		now, err = Progress(ctx, db, id)
		c.Delivery = now.Delivery
	}
````

With:

````text
	if err == nil && c.ApprovedAt != nil {
		var snap Snapshot
		snap, err = Progress(ctx, db, id)
		c.Delivery = snap.Delivery
	}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	rows, _ := db.Query(ctx, `
		SELECT c.id, c.brief, c.status, c.created_at, c.approved_at IS NOT NULL,
		       count(m.id) FILTER (WHERE m.status <> 'skipped'),
		       count(m.id) FILTER (WHERE m.status = 'sent'),
		       count(m.id) FILTER (WHERE m.status = 'failed')
		FROM (SELECT * FROM campaigns ORDER BY id DESC LIMIT 50) c
		LEFT JOIN messages m ON m.campaign_id = c.id
		GROUP BY c.id, c.brief, c.status, c.created_at, c.approved_at
		ORDER BY c.id DESC`)
````

With:

````text
	// The totals are counted per campaign, from the index messages_dashboard alone.
	rows, _ := db.Query(ctx, `
		SELECT c.id, c.brief, c.status, c.created_at, c.approved_at IS NOT NULL, t.total, t.sent, t.failed
		FROM (SELECT id, brief, status, created_at, approved_at FROM campaigns ORDER BY id DESC LIMIT 50) c,
		     LATERAL (SELECT count(*) FILTER (WHERE status <> 'skipped') AS total,
		                     count(*) FILTER (WHERE status = 'sent') AS sent,
		                     count(*) FILTER (WHERE status = 'failed') AS failed
		              FROM messages WHERE campaign_id = c.id) t
		ORDER BY c.id DESC`)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/httpapi/delivery_test.go`

<details><summary>Change</summary>

Replaced:

````text
// Health answers 503 when the database does not, and still says which model layer runs.
````

With:

````text
// A snapshot that fails does not end the stream. If it did, the browser would reconnect, be
// answered 500 while the database is still away, and stop following for good.
func TestTheStreamOutlivesAFailedSnapshot(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "b"}`, http.StatusCreated, &c)
	request(t, "POST", fmt.Sprintf("%s/campaigns/%d/audience", api.URL, c.ID), ``, http.StatusOK, &c)
	saveCopy(t, api.URL, &c)
	approve(t, api.URL, &c)

… (cut; 41 lines in total)
````

</details>

**Bash**: Run the HTTP and campaign tests with the fixes, then confirm in a scratch copy that the new stream test fails with the old loop

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && U="postgres://app:app@192.168.165.7:5432/app_test" && gofmt -l internal cmd; go vet -tags integration ./... && TEST_DATABASE_URL=$U go test -tags integration -p 1 -count=1 ./internal/httpapi/ ./internal/campaign/ > $S/run3.txt 2>&1; echo "exit $?"; grep -v "^20[0-9][0-9]/" $S/run3.txt | tail -8; echo "== with the old loop the new test must fail:"; python3 - "$PWD" $S/mut "$U" <<'EOF'
import os, shutil, subprocess, sys
repo, copy, url = sys.argv[1:4]
shutil.rmtree(copy, ignore_errors=True)
shutil.copytree(repo, copy, ignore=shutil.ignore_patterns('.git', 'node_modules', 'ai-sessions', 'design', 'docs', 'web', '.claude'))
p = os.path.join(copy, 'internal/httpapi/httpapi.go')
s = open(p).read()
old = '\t\t\tcontinue\n\t\t}\n\t\tmore = write(snap)'
assert s.count(old) == 1
open(p, 'w').write(s.replace(old, '\t\t\treturn\n\t\t}\n\t\tmore = write(snap)'))
r = subprocess.run(['go', 'test', '-tags', 'integration', '-count=1', '-run', 'Stream|Events', './internal/httpapi/'], cwd=copy, env=dict(os.environ, TEST_DATABASE_URL=url), capture_output=True, text=True)
print('\n'.join(l for l in r.stdout.splitlines() if l.startswith(('--- FAIL', 'ok', 'FAIL', '    delivery'))))
EOF
````

<details><summary>Result (9 lines)</summary>

````text
exit 0
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.224s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.831s
== with the old loop the new test must fail:
--- FAIL: TestTheStreamOutlivesAFailedSnapshot (1.04s)
    delivery_test.go:176: the stream ended (<nil>) when a snapshot failed
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	2.703s
FAIL
````

</details>

**Bash**: Rebuild the stack with the fixes and compare the plan and time of the new list query with the old one

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && docker compose up --build -d > $S/up2.txt 2>&1; echo "up exit $?"; sleep 2; psql_() { docker compose exec -T db psql -U app -d app -At "$@"; }; echo "== list, new query (3 campaigns, $(psql_ -c 'SELECT count(*) FROM messages') messages)"; psql_ -c "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF, TIMING OFF)
SELECT c.id, c.brief, c.status, c.created_at, c.approved_at IS NOT NULL, t.total, t.sent, t.failed
FROM (SELECT id, brief, status, created_at, approved_at FROM campaigns ORDER BY id DESC LIMIT 50) c,
     LATERAL (SELECT count(*) FILTER (WHERE status <> 'skipped') AS total,
                     count(*) FILTER (WHERE status = 'sent') AS sent,
                     count(*) FILTER (WHERE status = 'failed') AS failed
              FROM messages WHERE campaign_id = c.id) t
ORDER BY c.id DESC" | grep -v "^  *Buffers\|Index Searches"; echo "== list, old query"; psql_ -c "EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF)
SELECT c.id, c.brief, c.status, c.created_at, c.approved_at IS NOT NULL,
       count(m.id) FILTER (WHERE m.status <> 'skipped'), count(m.id) FILTER (WHERE m.status = 'sent'), count(m.id) FILTER (WHERE m.status = 'failed')
FROM (SELECT * FROM campaigns ORDER BY id DESC LIMIT 50) c LEFT JOIN messages m ON m.campaign_id = c.id
GROUP BY c.id, c.brief, c.status, c.created_at, c.approved_at ORDER BY c.id DESC" | grep "
… (cut; 12 lines in total)
````

<details><summary>Result (20 lines)</summary>

````text
up exit 0
== list, new query (3 campaigns, 30000 messages)
Nested Loop (actual rows=3.00 loops=1)
  ->  Limit (actual rows=3.00 loops=1)
        ->  Index Scan Backward using campaigns_pkey on campaigns (actual rows=3.00 loops=1)
  ->  Aggregate (actual rows=1.00 loops=3)
        ->  Index Only Scan using messages_dashboard on messages (actual rows=10000.00 loops=3)
              Index Cond: (campaign_id = campaigns.id)
              Heap Fetches: 0
Planning:
Planning Time: 0.453 ms
Execution Time: 2.261 ms
== list, old query
              ->  Seq Scan on messages m (actual rows=30000.00 loops=1)
                    ->  Subquery Scan on c (actual rows=3.00 loops=1)
                                ->  Index Scan Backward using campaigns_pkey on campaigns (actual rows=3.00 loops=1)
Execution Time: 10.408 ms
3 completed {'total': 8002, 'sent': 7930, 'failed': 72}
2 completed {'total': 8002, 'sent': 7930, 'failed': 72}
1 completed {'total': 8002, 'sent': 7930, 'failed': 72}
````

</details>

*Progress note:* The stream fix is in and the list query now uses the index (2.3 ms against 10.4 ms), so I'm repeating the database-outage run in the browser.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	// The totals are counted per campaign, from the index messages_dashboard alone.
````

With:

````text
	// The totals are counted per campaign: the index messages_dashboard covers that.
````

</details>

**Bash**: Approve a fourth 5,000-user campaign on the rebuilt stack and schedule the same six-second database stop

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && docker compose exec -T mockprovider wget -qO- --post-data='' http://localhost:8082/reset >/dev/null 2>&1; ID=$(bash $S/prep.sh approve) && echo "campaign $ID approved at $(date +%H:%M:%S)" && (sleep 10; echo "db stop $(date +%H:%M:%S)" > $S/blip2.txt; docker compose stop db >/dev/null 2>&1; sleep 6; docker compose start db >/dev/null 2>&1; echo "db start $(date +%H:%M:%S)" >> $S/blip2.txt) > /dev/null 2>&1 &
sleep 1; echo started
````

<details><summary>Result (2 lines)</summary>

````text
campaign 4 approved at 15:23:28
started
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8012/campaigns/4"}}, {"name": "javascript_tool", "input": {"action": "javascript_exec", "text": "const rows = () => [`

**javascript_tool** `{"action": "javascript_exec", "text": "const rows = () => [...document.querySelectorAll('table tbody tr')].map(tr => tr.innerText.replace(/\\s+/g, ' ')).join(' | '); const t0 = Date.now(); while (`

**Bash**: Read the outage times, the stream errors logged, how campaign 4 ended, the provider's ledger and the worker's attempt counters

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && sleep 12; cat $S/blip2.txt; echo "snapshot errors logged: $(docker compose logs --since 3m api 2>&1 | grep -c 'events snapshot')"; docker compose exec -T db psql -U app -d app -At -F ' ' -c "SELECT status, completed_at - approved_at FROM campaigns WHERE id = 4" -c "SELECT channel, status, coalesce(last_error,'-'), count(*), max(attempts) FROM messages WHERE campaign_id = 4 GROUP BY 1,2,3 ORDER BY 1,2,3"; docker compose exec -T mockprovider wget -qO- http://localhost:8082/stats | python3 -c 'import sys,json; s=json.load(sys.stdin); [print(k, "delivered", v["delivered"], "max_per_recipient", v["max_per_recipient"], "duplicates_suppressed", v["duplicates_suppressed"]) for k,v in s.items()]'; docker compose exec -T worker wget -qO- http://localhost:8081/metrics | grep '^send_attempts_total'
````

<details><summary>Result (20 lines)</summary>

````text
db stop 15:23:38
db start 15:23:45
snapshot errors logged: 7
completed 00:00:56.423464
email failed rejected 43 1
email sent - 4161 4
email skipped - 796 0
sms failed rejected 29 1
sms sent - 3769 4
sms skipped - 1202 0
email delivered 4161 max_per_recipient 1 duplicates_suppressed 81
sms delivered 3769 max_per_recipient 1 duplicates_suppressed 95
send_attempts_total{channel="email",result="lost"} 35
send_attempts_total{channel="email",result="rejected"} 43
send_attempts_total{channel="email",result="retry"} 449
send_attempts_total{channel="email",result="sent"} 4161
send_attempts_total{channel="sms",result="lost"} 38
send_attempts_total{channel="sms",result="rejected"} 29
send_attempts_total{channel="sms",result="retry"} 417
send_attempts_total{channel="sms",result="sent"} 3769
````

</details>

The outage run now recovers by itself: numbers stood still for the 7 seconds, resumed, and ended on "Completed" with a single stream request. Running the full `make test` again before committing.

**Bash**: Run make test on the final code, keeping the full output

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad && gofmt -l cmd internal; make test > $S/maketest2.txt 2>&1; echo "exit $?"; grep -E "^ok|FAIL|^---|Test Files|Tests |not locked" $S/maketest2.txt | sed 's/\x1b\[[0-9;]*m//g'; grep -c ": OK$" $S/maketest2.txt
````

<details><summary>Result (15 lines)</summary>

````text
exit 0
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.012s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.450s
ok  	github.com/bercats/smart-campaign-composer/cmd/worker	0.027s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.329s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.004s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.028s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	3.252s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.039s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.558s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.063s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.143s
 Test Files  4 passed (4)
      Tests  12 passed (12)
9
````

</details>

**Bash**: Check main has not moved, then commit the code, the tests, the contract and CLAUDE.md on the work item's branch

````bash
LC_ALL=C git fetch -q origin 2>/dev/null; echo "behind main by $(LC_ALL=C git rev-list --count HEAD..main) commits; main is $(LC_ALL=C git log --oneline -1 main | cut -c1-60)" && LC_ALL=C git add cmd internal web go.mod go.sum docs/API.md CLAUDE.md && LC_ALL=C git status --short && LC_ALL=C git commit -q -F - <<'EOF'
feat(dashboard): delivery on the campaign and in the stream, metrics, health (work item 12)

The campaign carries delivery, counted from its messages by one statement
(campaign.Progress): both channels by status, the totals without skipped,
the failures by reason and the rate over the last five seconds. A retry
that is with the worker counts under retry, so sending holds first
attempts only. The same object is the event of GET /campaigns/{id}/events,
one a second, and the stream ends after the first snapshot that is not
sending. A snapshot that fails is skipped and the stream stays open: a
database that was away for seven seconds froze the page for good before.
The list carries the three totals, counted per campaign from the index.

/metrics on the api counts the model's calls by purpose and outcome, the
validation failures by problem code and the call time, in the validation
… (cut; 24 lines in total)
````

<details><summary>Result (25 lines)</summary>

````text
behind main by 0 commits; main is c0761c9 docs: export the worker session again, with the move
M  CLAUDE.md
M  cmd/worker/main.go
A  cmd/worker/main_test.go
M  docs/API.md
 M docs/PLAN.md
M  go.mod
M  go.sum
M  internal/campaign/campaign.go
A  internal/campaign/delivery.go
A  internal/campaign/delivery_test.go
A  internal/httpapi/delivery_test.go
M  internal/httpapi/httpapi.go
M  internal/httpapi/httpapi_test.go
M  internal/llm/content.go
A  internal/llm/metrics.go
A  internal/llm/metrics_test.go
M  internal/llm/rule.go
A  internal/sender/metrics.go
A  internal/sender/metrics_test.go
M  internal/sender/sender.go
M  web/nginx.conf
M  web/src/BareSteps.vue
M  web/src/api.ts
756e627 feat(dashboard): delivery on the campaign and in the stream, metrics, health (work item 12)
````

</details>

Code is committed (`756e627`). Writing the decisions with the measured evidence now.

**Bash**: Find where decision 38 ends and what the compose decision says about health and metrics

````bash
grep -n "^| 38 " DECISIONS.md | cut -c1-20; awk '/^\| 38 /{print substr($0, length($0)-260)}' DECISIONS.md; sed -n '61,63p' DECISIONS.md | cut -c1-120; grep -n "^| 20 \|^| \[20\]" DECISIONS.md | cut -c1-30; sed -n '/^## 20\. Compose topology/,/^## 21\./p' DECISIONS.md | grep -n "health\|8081\|metrics" | cut -c1-220
````

<details><summary>Result (10 lines)</summary>

````text
60:| 38 | What the w
edAndLeavesTheRest` sees no row left `sending` and as many requests as rows sent. The human approved these among eleven points before the spec tests were written (decision 22). Nothing needed the rate, the attempts or the timeouts to change without a rebuild. |

## 1. Two Claude calls

29:| [20](#20-compose-topology
14:- `setup` runs once and exits. `api` and `worker` wait for a healthy `db` and a completed `setup`.
15:- The `db` healthcheck is `pg_isready` over TCP.
24:- During first-time init the Postgres image runs a temporary server that listens on its socket only. A socket healthcheck can pass before the real server accepts connections.
33:- Stale address: after the API container moved from `192.168.97.4` to `.5`, nginx answered 502 and logged `connect() failed ... upstream: "http://192.168.97.4:8080/health"`. With `restart: true`, nginx restarted when
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The human approved these among eleven points before the spec tests were written (decision 22). Nothing needed the rate, the attempts or the timeouts to change without a rebuild. |
````

With:

````text
The human approved these among eleven points before the spec tests were written (decision 22). Nothing needed the rate, the attempts or the timeouts to change without a rebuild. |
| 39 | What the delivery counts, and the metrics | A retry that is with the worker counts as Retrying: in `delivery` such a row is under `retry`, not `sending`. "Finishing up" is `sending` with nothing Waiting. A snapshot that fails is skipped and the stream stays open. The counters live where the event happens, the validation loop and the end of an attempt, on the default Prometheus registry; the queue depth is counted in the database when `/metrics` is read. `/metrics` is not proxied to the browser. | The plan left the first to item 12, and it was decided on a measurement. The worker claims 50 rows before the 
… (cut; 2 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
A line per event needs one `JSON.parse` on the client. Snapshots are stateless, so a reconnect needs no replay. |
````

With:

````text
A line per event needs one `JSON.parse` on the client. Snapshots are stateless, so a reconnect needs no replay. The dashboard is built in item 12 (`756e627`): `campaign.Progress` is one statement over the campaign and its messages, so a snapshot's status and counts belong to one moment. On the running stack, 5,000 users under the default failure rates: 54 snapshots in 53.0 s, 0.993 to 1.006 s apart, the last one `completed`, after which the server closed the stream and the browser made no second request. 8,002 to send, 7,930 sent, 72 `rejected`; the provider's `max_per_recipient` 1 on both channels. The statement took 2.8 ms on the campaign's 10,000 rows, and the list's totals 2.3 ms for three such campaigns, from the index alone (the first version joined and grouped by the brief: 10.4 ms)
… (cut; 1 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The provider confirms only that it accepted a message, and the retry design has no manual re-drive. The worker has to store a reason code (item 11). |
````

With:

````text
The provider confirms only that it accepted a message, and the retry design has no manual re-drive. The worker has to store a reason code (item 11). The numbers are served since item 12 (`756e627`): `delivery` on the campaign and in the stream, with a retry in flight under Retrying (decision 39). The designed dashboard is item 16; until then the bare page shows the five words as a table. |
````

</details>

**Bash**: Check the anchor used in the new decision row and recount the guards from the saved mutation output

````bash
grep -n "smaller-decisions\|^## Smaller decisions\|entries 15, 17" DECISIONS.md docs/API.md | cut -c1-160; grep -c "" /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/mutations.txt; grep -c "^covered" /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-12-801af1/d6de8742-6e37-44af-a39c-4a3dcbe0d73b/scratchpad/mutations.txt
````

<details><summary>Result (5 lines)</summary>

````text
docs/API.md:6:- Why: [../DECISIONS.md](../DECISIONS.md), entries 15, 17, 21, 27 to 34 and 39
DECISIONS.md:33:## Smaller decisions
DECISIONS.md:61:| 39 | What the delivery counts, and the metrics | A retry that is with the worker counts as Retrying: in `delivery` such a row is under `retry`
33
28
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
54 snapshots in 53.0 s, 0.993 to 1.006 s apart, the last one `completed`, after which the server closed the stream and the browser made no second request.
````

With:

````text
54 snapshots in 53.0 s, 0.993 to 1.006 s apart, the last one `completed`, after which the server closed the stream. In the browser a second run ended on "Completed" with one stream request.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
They passed on their first run, so 27 guards were broken one at a time in a scratch copy: 26 failed a test at once, and the five-second window of the rate failed none until `TestTheRateIsMeasuredOverFiveSecondsOrSinceTheApproval` got twenty old messages beside twenty new ones. `/ponytail-review` found the stream that ended on a failed snapshot (decision 39). |
````

With:

````text
They passed on their first run, so 26 guards were broken one at a time in a scratch copy. 25 failed a test, and the five-second window of the rate failed none until `TestTheRateIsMeasuredOverFiveSecondsOrSinceTheApproval` got twenty old messages beside twenty new ones. `/ponytail-review` found the stream that ended on a failed snapshot (decision 39); its test, `TestTheStreamOutlivesAFailedSnapshot`, fails on the old loop. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Folded into `retry`, the stream showed `sending` 0 through the drain, and Retrying falls steadily instead of jumping each time a batch goes out.
````

With:

````text
Folded into `retry`, the stream showed `sending` 0 from the moment the first attempts were through, and Retrying falls steadily instead of jumping each time a batch goes out.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
the browser reconnected once, got a 500 and gave up, and 70 s later the page still said "Sending" with 849 sent on a completed campaign.
````

With:

````text
the browser reconnected once, got a 500 and gave up, and a minute later the page still said "Sending" with 849 sent on SMS, ten seconds after the campaign had completed.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- The home list has the three totals now; `HomePage.vue` already reads them.
````

With:

````text
- The home list has the three totals now; `HomePage.vue` already reads them.
- The server keeps the stream open when a snapshot fails, so a database that is away for some seconds only pauses the numbers. Two cases are left for D7, "Reconnecting": nginx closes a stream that was silent for 150 seconds, and an api that restarts drops it. The browser then reconnects by itself, and stops for good if the answer is not a 200. `followDelivery` has no `onerror` yet: open a new `EventSource` after a pause when `readyState` is closed.
````

</details>

**Bash**: Commit the decisions and the plan, then look at how sessions are exported

````bash
LC_ALL=C git add DECISIONS.md docs/PLAN.md internal/campaign/campaign.go && LC_ALL=C git status --short && LC_ALL=C git commit -q -F - <<'EOF'
docs: item 12 done; decision 39, the evidence under 17 and 32, notes for items 16 and 18

Decision 39 records that a retry in flight counts as Retrying, with the
measurement behind it, why a failed snapshot is skipped, and where the
counters live. The plan's cut 6 follows it, item 16 gets what a run looks
like in snapshots, and the deferred list gains what was not built.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
LC_ALL=C git log --oneline -3; ls ai-sessions | tail -4; sed -n 1,40p ai-sessions/render.py | cut -c1-160
````

<details><summary>Result (49 lines)</summary>

````text
M  DECISIONS.md
M  docs/PLAN.md
c78282a docs: item 12 done; decision 39, the evidence under 17 and 32, notes for items 16 and 18
756e627 feat(dashboard): delivery on the campaign and in the stream, metrics, health (work item 12)
c0761c9 docs: export the worker session again, with the move to eight attempts
16-frontend-foundation-audience.md
17-frontend-content-screen.md
18-worker.md
render.py
#!/usr/bin/env python3
"""Render a Claude Code session export as readable Markdown with personal data removed.

Usage:
    python3 ai-sessions/render.py EXPORT ai-sessions/NN-title.md \\
        --title "Session NN: title" --summary "What the session did." --note "What is missing." \\
        --redact WORD ...
    python3 ai-sessions/render.py --selftest

EXPORT is the zip written by the desktop app's session export, or the
transcript.jsonl inside it. Never commit the export itself: it holds the system
context, with the account's email address and connected services.

Kept: the prompts, Claude's replies and progress notes, every tool call with its
key input, the plan, answers to questions, plan reviews, the start of each tool result.

Left out: system and harness context, Claude's internal reasoning, the text of
loaded skills, images, and the content of files written to the repository.

Replaced everywhere: this machine's home directory and user name, email addresses, keys,
and every word given with --redact (words no pattern can know, such as the names of
… (cut; 49 lines in total)
````

</details>

**Bash**: Read the saved note on checking pages in the browser pane, and confirm the tree is clean and the stack is up

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/compare-frames-by-measurement.md | sed -n 1,30p; cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1 && LC_ALL=C git status --short | head -5; docker compose ps --format '{{.Service}} {{.Status}}' | head -8
````

<details><summary>Result (29 lines)</summary>

````text
---
name: compare-frames-by-measurement
description: "How to check a ported screen against a design/frames file - serve the frames on 8015, read positions with one script in both tabs; pane screenshots lag animations"
metadata:
  node_type: memory
  type: reference
  originSessionId: 381fde02-17c0-4721-8c67-6496001984fa
  modified: 2026-12-02T09:56:48.975Z
---

For the frontend items (14 done on 2026-12-02; 15 and 16 next), "matches the handoff" was checked by numbers, and it found what the eye missed: a 0.5px row drift from `border-box`, and a flaw in the handoff itself (H1's list row wraps at its own design width).

1. Frames cannot be opened as `file://` in the pane ([[browser-pane-blocks-sandboxed-iframes]]). Serve them: an untracked `.claude/launch.json` (its name is in `.git/info/exclude`) with one configuration, `frames`: `python3 -m http.server 89NN --bind 127.0.0.1 --directory design/frames` with NN the work item (8915 for item 15), then `preview_start` with `name: "frames"`. Stop it when done. Not 80NN: that range is the stacks' ([[docker-runtime-is-orbstack]]), and item 14's frames port, 8015, is item 15's stack.
2. Same viewport in both tabs (`resize_window` 1280x900, or 768x1024 for tablet). Run one script in each: walk the text nodes with a TreeWalker and print text, x, y, width, height, font size/line height/weight and colour of the parent. Compare the two lists. The page has the demo banner, so its y is 53px lower than a frame without one.
3. A frame's `.rise` elements are measured mid-animation: 4px low until they finish.
4. To read a frame without loading 20 KB of inline styles per screen: pretty-print the body one element per line, then `diff` each frame against its base frame (H1 for Home, A2 for Audience) and read only the added lines.

**Front the tab before timing anything** (item 15, 2026-12-02): `navigate` and `javascript_tool` leave the tab in the background, where `requestAnimationFrame` never fires, so a rAF-paced reveal showed nothing and looked broken. `tabs_select` or a real `computer` click fronts it. In the same way `el.focus()` from a script moved `activeElement` but ran no `@focus` handler; a real click did. And a `Response` built in the console ignores the page's `AbortSignal`, so a Stop button cannot end a hand-fed stream.

The pane's screenshots lag behind CSS animations and transitions by a second or more, and timers are throttled now and then. A grey button or a half-faded dialog in a screenshot is usually that. 
… (cut; 29 lines in total)
````

</details>

**Write** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/live-run-for-the-dashboard.md` (19 lines)

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/MEMORY.md`

<details><summary>Change</summary>

Replaced:

````text
- [Integration tests from the host](integration-tests-from-the-host.md) — test-db by container IP for a 1.3 s loop; keep the full output of every run
````

With:

````text
- [Integration tests from the host](integration-tests-from-the-host.md) — test-db by container IP for a 1.3 s loop; keep the full output of every run
- [Live run for the dashboard](live-run-for-the-dashboard.md) — a real 53 s campaign over all 5,000 users through the API plus one SQL rule; `javascript_tool` is cut off at 45 s
````

</details>

**Plan**

- [x] Read item 12 and the code it touches
- [x] Restate scope
- [x] Add the Prometheus client
- [x] Delivery query, snapshot and list totals
- [x] Events stream, health and /metrics on the api
- [x] LLM and worker metrics, worker health
- [x] Bare page and api.ts on the new shapes
- [x] make test, then a 5,000-user run on the stack
- [x] Contract, plan and CLAUDE.md
- [x] Ponytail review and fixes
- [x] Commit the code, then decisions with the evidence
- [ ] Export the session and merge to main

Work item 12 is built and committed on this branch (`756e627` code, `c78282a` docs); the session export and the merge to `main` are not done yet. `make test` is green: 11 Go packages, 12 Vitest tests, the 9 locked spec files unchanged.

**What exists now**
- **Delivery.** The campaign carries `delivery`, counted by one statement in [delivery.go](internal/campaign/delivery.go). The events stream sends `{status, completed_at, delivery}` every second and ends after the first snapshot that is not `sending`. The list carries the three totals.
- **Metrics.** The api counts model calls by purpose and outcome, validation failures by problem code, and call time. The worker counts attempts by channel and result, retries, request time and queue depth.
- **Health.** Both answer 503 when the database does not.
- **Page.** [BareSteps.vue](web/src/BareSteps.vue) shows Waiting, Retrying, Sent, Failed and Skipped per channel and follows the stream.

**Done-when, on the running stack (5,000 users, default failure rates)**
- **Live and refresh:** 54 snapshots in 53.0 s, one a second. The page followed the run, kept following after a reload mid-run, and ended on "Completed" with no reconnect.
- **Metrics move:** the worker's attempt counts matched the provider's request counts exactly (4,216 SMS, 4,682 email). The run ended with 7,930 sent and 72 rejected of 8,002.
- **Health:** 200 → 503 → 200 on both services across `docker compose stop db` and `start db`.

**The decision the item asked for: a retry in flight counts as Retrying.** I made this call and built it; it is one `CASE` in `campaign.Progress` to turn back.
- **Why:** the worker claims 50 rows before the limiter lets them out. In the last ten seconds of the run, when only retries were left, 0 to 56 retries per channel were `sending`. The contract as it stood would have shown those as "Waiting" for the whole drain, where the design says nothing is Waiting.
- **Also changed:** "Finishing up" is now `sending` with `pending` and `sending` both 0 on both channels. That is in `docs/API.md` and the plan's cut 6, for item 16 to build.

**What the review found**
- **Stream died on a database blip (fixed).** With the database stopped for 7 s mid-run, the old loop ended the stream, the browser's one reconnect got a 500, and the page stayed on "Sending" after the campaign had completed. A failed snapshot is now skipped; the same outage only pauses the numbers. My mid-turn note said "70 s later"; it was about a minute.
- **List query (fixed).** It now counts per campaign from the index: 2.3 ms against 10.4 ms on 30,000 messages.
- **Test gap (fixed).** I broke 26 guards one at a time in a scratch copy; the rate's five-second window failed no test until I extended one.

**Reading the endpoints.** `/metrics` and the worker's `/health` are not published to the host, and nginx answers 404 for `/api/metrics`:

```bash
docker compose exec worker wget -qO- http://localhost:8081/metrics
```

```bash
docker compose exec api wget -qO- http://localhost:8080/metrics
```

**Stack left running** on http://localhost:8012 with four completed campaigns (ids 1 to 4). All are my test runs over all 5,000 users, with the rule set by SQL; 3 and 4 had the database stopped mid-run.

Skipped: Compose healthchecks for api and worker, a scraper, time to first token, and pre-filled zero series (a counter appears with its first event) — all but the last are in the plan's deferred list. Not checked: metrics with a real Claude key (only the demo fake's calls were counted), and the page's own reconnect after an api restart or nginx's 150 s silence, which is noted for item 16.

Shall I export the session and merge this to `main` as it is?

## Prompt 2 (02 Dec 12:32 UTC)

export the session, merge to main, and stop the 8012 stack.

### Claude

**Bash**: Read the saved notes on exporting a session and on merging to main

````bash
M=~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory; cat $M/export-the-session-yourself.md; echo; echo =====; cat $M/parallel-sessions-land-on-main.md; echo =====; cat $M/untracked-files-live-in-main-checkout.md | sed -n 1,25p
````

<details><summary>Result (54 lines)</summary>

````text
---
name: export-the-session-yourself
description: "The end-of-session export to ai-sessions/ needs no zip from the user; export_transcript(\"self\") writes it to ~/Downloads"
metadata:
  node_type: memory
  type: reference
  originSessionId: dee38c37-0b83-4464-b588-08af416d2142
  modified: 2026-12-02T09:04:47.871Z
---

The session protocol in `docs/PLAN.md` ends with an export to `ai-sessions/NN-title.md`. The zip does not have to come from the user: the deferred tool `mcp__ccd_session_mgmt__export_transcript` with `session_id: "self"` writes `~/Downloads/session-export-<n>.zip` (load its schema with ToolSearch first). Then:

`python3 -I ai-sessions/render.py <zip> ai-sessions/NN-title.md --title … --summary … --note …`

Read the page for personal data before committing it (grep for the user's name, email, connected-service names). The export is a snapshot: whatever comes after the call, such as the closing message and the merge, is not in it, so say that in `--note`, or re-export after the merge.

**The scan for personal data must not contain personal data.** On 2026-12-02 (work item 14) I grepped the first page for the user's name and the connected services by writing them out in the command. A second export then carried those commands, so the page held exactly the words the scan was meant to keep out. I caught it before the commit and passed the exact strings to `--redact`. Do it this way instead: take the name from `git config user.name` inside the script, build each service word from two pieces (`'g' + 'mail'`), and never type them whole in a command or in a reply. If a session is exported twice, scan the second page for the first scan's own text.

Found on 2026-11-30 in the work item 5 session, whose plan had still said "I need the export zip from you". See also [[parallel-sessions-land-on-main]] for the merge step that follows.

=====
---
name: parallel-sessions-land-on-main
description: The user runs several Claude sessions on this repo at once and each merges to main; check main before building shared tooling and right before merging
metadata:
  node_type: memory
  type: project
  originSessionId: a1a21bb9-d901-413d-8304-77cb67d2833b
  modified: 2026-12-02T10:45:54.109Z
---
… (cut; 54 lines in total)
````

</details>

**Plan**

- [ ] Stop the 8012 stack
- [ ] Export and render the session
- [ ] Read the page, commit it
- [ ] Merge to main

**Bash**: Stop this worktree's stack on port 8012 and confirm no container of it is left

````bash
make down 2>&1 | tail -3; echo "--- containers of this worktree still present:"; docker ps -a --format '{{.Names}} {{.Status}}' | grep "work-item-12-801af1" || echo none; docker volume ls --format '{{.Name}}' | grep "work-item-12-801af1"
````

<details><summary>Result (6 lines)</summary>

````text
Container work-item-12-801af1-db-1 Removed 
 Network work-item-12-801af1_default Removing 
 Network work-item-12-801af1_default Removed 
--- containers of this worktree still present:
none
work-item-12-801af1_dbdata
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`
