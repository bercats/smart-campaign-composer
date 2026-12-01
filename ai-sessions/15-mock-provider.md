# Session 15: Mock provider (work item 10)

Work item 10, not a TDD item. The skeleton's provider accepted everything; this session made it realistic enough to break a naive sender and exact enough to be a test oracle. POST /sms and /email need an Idempotency-Key, a repeated key replays the delivery and is counted as a suppressed duplicate, and a ledger records every delivery by key and by recipient. Six failures come by rates from env: 429 with Retry-After, 500 before processing, 500 or a dropped connection after the delivery is recorded, latency, and 400 for an invalid recipient. The fate of an attempt is a hash of the seed, the key and the attempt's number, so a run repeats whatever the order of arrival. The provider enforces 100 requests per clock second per channel and reports what happened at GET /stats. The tests passed on the first run, so 17 guards were broken one at a time in a scratch copy; one survived and got an assertion. On the running stack with failures on, the skeleton's worker sent 444 of 781 messages and then stood still on five refused recipients; on the defaults the same campaign completed. Two findings on the way: Go's HTTP client resends a dropped request that carries Idempotency-Key by itself, which goes to item 11, and NaN parsed as a rate, found by /ponytail-review and fixed. The rates are 0 by default until the worker of item 11 can survive them.

Claude Code session, 01 Dec 2026 17:58 to 01 Dec 2026 18:18 UTC. Model `claude-fable-5-2`. 1 prompts, 60 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The last steps (this export, its commit, the merge to main and the closing message with the review report) happened after this export.

---

## Prompt 1 (01 Dec 17:58 UTC)

Let's start work item 10

### Claude

**Plan**

- [ ] Read item 10 and the code it touches
- [ ] Restate scope and confirm approach
- [ ] Write types and stubs
- [ ] Get spec tests, red, lock
- [ ] Implement to green
- [ ] Review, make test, docs, export

**Bash**: List the plan's headings and mentions of item 10

````bash
grep -n -i -E '^#{1,4} |item 10|^\| *10 ' docs/PLAN.md | head -80
````

<details><summary>Result (28 lines)</summary>

````text
1:# Plan
11:## How to use this file
18:## Overview
31:| 10 | Mock provider | no | M | todo |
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
524:### 12. Dashboard stream, metrics, health
542:### 13. Design handoff review
588:### 14. Frontend: foundation, brief, audience
603:### 15. Frontend: content screen and email layout
625:### 16. Frontend: approval, dashboard, states
638:### 17. Scheduled sending (optional)
648:### 18. Submission (mandatory)
658:## Suggested pace
674:## Deferred and out of scope
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/PLAN.md`

**Bash**: List the mock provider and sender files and check main's latest commits

````bash
ls -la internal/mockprovider cmd/mockprovider internal/sender && wc -l internal/mockprovider/* cmd/mockprovider/* internal/sender/* && git log --oneline -3 main && git status --short | head
````

<details><summary>Result (26 lines)</summary>

````text
cmd/mockprovider:
total 8
drwxr-xr-x@ 3 user  staff   96 Dec  1 20:58 .
drwxr-xr-x@ 7 user  staff  224 Dec  1 20:58 ..
-rw-r--r--@ 1 user  staff  368 Dec  1 20:58 main.go

internal/mockprovider:
total 16
drwxr-xr-x@  4 user  staff   128 Dec  1 20:58 .
drwxr-xr-x@ 10 user  staff   320 Dec  1 20:58 ..
-rw-r--r--@  1 user  staff   713 Dec  1 20:58 mockprovider.go
-rw-r--r--@  1 user  staff  1103 Dec  1 20:58 mockprovider_test.go

internal/sender:
total 8
drwxr-xr-x@  3 user  staff    96 Dec  1 20:58 .
drwxr-xr-x@ 10 user  staff   320 Dec  1 20:58 ..
-rw-r--r--@  1 user  staff  3155 Dec  1 20:58 sender.go
      23 internal/mockprovider/mockprovider.go
      43 internal/mockprovider/mockprovider_test.go
      16 cmd/mockprovider/main.go
     100 internal/sender/sender.go
     182 total
bec0229 docs: export the approval session (work item 9)
75b3b3c docs: item 9 done; the contract, the plan and decisions 11, 14, 15, 22 and 29 carry it
0d5897d feat(campaign): idempotent approval and cancel (green)
````

</details>

**Bash**: Print the current mock provider, its test, its main, the skeleton sender and worker main

````bash
for f in internal/mockprovider/mockprovider.go internal/mockprovider/mockprovider_test.go cmd/mockprovider/main.go internal/sender/sender.go cmd/worker/main.go; do echo "=== $f"; cat "$f"; done
````

<details><summary>Result (222 lines)</summary>

````text
=== internal/mockprovider/mockprovider.go
// Package mockprovider is the fake SMS and email provider the worker sends to.
package mockprovider

import (
	"io"
	"log/slog"
	"net/http"
)

// Handler accepts every message. Failures, rate limits and the delivery ledger arrive in item 10.
func Handler() http.Handler {
	accept := func(w http.ResponseWriter, r *http.Request) {
		slog.Info("accepted", "path", r.URL.Path, "idempotency_key", r.Header.Get("Idempotency-Key"))
		io.WriteString(w, `{"status":"accepted"}`)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sms", accept)
	mux.HandleFunc("POST /email", accept)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"status":"ok"}`)
	})
	return mux
}
=== internal/mockprovider/mockprovider_test.go
package mockprovider

import (
	"net/http"
	"net/http/httptest"
… (cut; 222 lines in total)
````

</details>

**Bash**: Find provider mentions in compose, env example, the API contract, decisions and the case

````bash
grep -n -i -E 'provider|mock|PROVIDER|RATE|FAIL|SEED' docker-compose.yml .env.example Makefile | head -60; echo ---; grep -n -i -E 'provider|ledger|Idempotency|Retry-After|/stats|/sms|/email' docs/API.md | head -40; echo ---; grep -n -i -E 'provider|ledger|mock' DECISIONS.md | head -50; echo ---; grep -n -i -E 'provider|mock|duplicate|rate|retry|fail' docs/CASE.md | head -40
````

<details><summary>Result (45 lines)</summary>

````text
ugrep: warning: docker-compose.yml: No such file or directory
.env.example:10:# LLM_PROVIDER=auto
Makefile:11:# Stop and drop the database volume. The next up seeds again.
Makefile:30:# Fail if a locked spec test changed or is gone. An empty lock passes; a missing lock does not.
Makefile:31:# Spec tests that are not in the lock yet are named, and do not fail the check.
Makefile:39:# needs Docker, make and a checksum tool. test-db is removed even when the Go tests fail.
---
195:| `rejected` | The provider refused the recipient (a 4xx other than 429). |
265:| `GET /campaigns/{id}/email-preview` | The saved email in the real layout, as HTML |
285:- `llm` follows `LLM_PROVIDER`: `auto` (the default) is `claude` when `ANTHROPIC_API_KEY` is set and `fake` when it is not. With `claude` and no key the api does not start.
286:- The worker and the mock provider have their own `/health`, and the api and worker serve `/metrics` in Prometheus format. None of them is proxied to the browser.
406:### GET /campaigns/{id}/email-preview
---
21:| [6](#6-running-and-testing-without-an-api-key) | No API key | A scripted fake for tests, a demo fake with scenarios for no-key mode, and wire tests that replay recorded responses through the real adapter. `LLM_PROVIDER=auto` uses the fake when no key is set. | The reviewer runs one command, and a key that is set but rejected is an error, never a silent fallback. |
29:| [20](#20-compose-topology) | Compose topology | Six services: `db`, `setup`, `api`, `worker`, `mockprovider`, `web`. One Go image. nginx serves the page, proxies `/api` and looks the API's address up per request. | One command with no `.env`, one origin so no CORS, and a rebuilt API is reached without restarting nginx. |
47:| 25 | Out of scope and known limitations | One running list in [docs/PLAN.md](docs/PLAN.md) under "Deferred and out of scope", repeated in the README at submission. The main items: no authentication, no A/B variants, no frequency capping across campaigns, SMS length in code points, one worker process, a provider that honours idempotency keys. | The case prefers a solid core flow and asks for what was left out to be listed. |
54:| 32 | What the dashboard says | Four words (Sent, Waiting, Retrying, Failed) with Skipped apart, failures by a fixed set of reason codes, time left, and one small speed line. No chart, no list of failed people, no re-send. "Sent", never "delivered". | The user is a marketer, and each number answers a question they would 
… (cut; 45 lines in total)
````

</details>

**Bash**: Show the repo root, the compose file, the env example and the Makefile

````bash
ls; echo ---; cat compose.yaml 2>/dev/null || cat compose.yml; echo ---; cat .env.example; echo ---; cat Makefile
````

<details><summary>Result (213 lines)</summary>

````text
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
    image: postgres:18-alpine
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: app
… (cut; 213 lines in total)
````

</details>

**Bash**: Read the decisions index and the entries on duplicates, retries and rate limiting

````bash
sed -n 8,60p DECISIONS.md; echo ......; sed -n 355,460p DECISIONS.md; echo ......; sed -n 575,590p DECISIONS.md
````

<details><summary>Result (177 lines)</summary>

````text
- **Evidence**, once filled, is concrete: test file paths, red and green commit hashes, numbers from runs. "To fill" marks what is still owed.

Requirements are in [docs/CASE.md](docs/CASE.md). The work order is in [docs/PLAN.md](docs/PLAN.md).

## Summary

| # | Decision | Choice | Why |
|---|---|---|---|
| [1](#1-two-claude-calls) | Two Claude calls | The rule as JSON without streaming, then the copy as streamed JSON. | Each output gets its own schema, validator and retry loop, and the marketer fixes the audience before any copy is written. |
| [2](#2-structured-output-and-streaming-of-structured-content) | Structured output and streaming | Structured outputs on both calls. Copy fields are forwarded as they stream, then the complete JSON is parsed and validated. | The case wants validated JSON and copy that streams. This meets both without weakening either. |
| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and turns event checks into `EXISTS`. | LLM output is only ever a lookup key or a query parameter, and one catalog drives the validator, the compiler, the schema and the prompt. |
| [4](#4-validation-loop-and-failure-classes) | Validation loop | Up to three attempts, each retry carrying the validator's messages. Truncation is retried once with a larger `max_tokens`. A refusal is not retried. | Feedback converges quickly, the bound keeps cost and latency predictable, and copy is never silently rewritten. |
| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the known ones, and the rule rendered as text with the count and sample users. | The marketer approves what the system will do, rendered from the same data the SQL is compiled from. |
| [6](#6-running-and-testing-without-an-api-key) | No API key | A scripted fake for tests, a demo fake with scenarios for no-key mode, and wire tests that replay recorded responses through the real adapter. `LLM_PROVIDER=auto` uses the fake when no key is set. | The reviewer runs one command, and a key that is set but rejected is an error, never a silent fallback. |
| [7](#7-models-per-call-chosen-by-eval) | Models per call | Model and effort per call from env, with defaults set by an eval of Haiku 5.5 and Sonnet 5.5. The adapter never sends 
… (cut; 177 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/PLAN.md`

**Bash**: Show the Dockerfile, nginx config, API contract lines on failures and health, seed phone and email formats, and other provider mentions

````bash
cat Dockerfile; echo ---; cat web/nginx.conf 2>/dev/null || ls web; echo ---; sed -n 180,200p docs/API.md; sed -n 278,290p docs/API.md; echo ---; grep -n -i -E "phone|email" cmd/setup/*.sql cmd/setup/*.go migrations/*.sql 2>/dev/null | head -30; echo ---; grep -rn -i "mockprovider\|8082\|provider" README.md .github/workflows/*.yml docs/diagrams 2>/dev/null | head -20; go version
````

<details><summary>Result (92 lines)</summary>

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
---
server {
    listen 80;
    root /usr/share/nginx/html;

    # History fallback: a path that is not a file is a route of the single-page app.
    location / {
        try_files $uri /index.html;
        # Ask each time whether the copy is current: after a rebuild an old index.html
        # points at script files that no longer exist.
        add_header Cache-Control no-cache;
    }

    location /api/ {
        # Look "api" up in Docker's DNS per request, cached for 5s. A host written straight
        # into proxy_pass is resolved once at start, and a rebuilt api container can come
        # back on another address: nginx would then answer 502 until it restarted too.
        resolver 127.0.0.11 valid=5s ipv6=off;
        set $api http://api:8080;
… (cut; 92 lines in total)
````

</details>

Still reading: the item, the skeleton provider and worker, compose, and the decisions it touches. One more look at the seed's recipient formats, then I'll restate the scope.

**Bash**: Read the seed's user rows, other docs that mention the provider, and the CI workflow

````bash
sed -n 1,40p cmd/setup/seed.sql; echo ---; grep -n -i -E 'mockprovider|provider' docs/*.md docs/diagrams/* 2>/dev/null | grep -v -i 'LLM_PROVIDER' | grep -v '^docs/PLAN.md' | grep -v '^docs/CASE.md' | head -30; echo ---; ls docs docs/diagrams 2>/dev/null; echo ---; cat .github/workflows/*.yml | head -40
````

<details><summary>Result (71 lines)</summary>

````text
-- About 5,000 fake users and three months of their events. Setup runs this only when `users` is empty.
-- Sent as one simple-protocol query, so it is one implicit transaction: a crash leaves no half seed.
-- setseed makes every run produce the same users and events (same Postgres version, same plan);
-- event dates are relative to now(), so
-- "the last 30 days" means the same thing whenever the database is seeded.
-- Addresses use example.com and numbers use a range no operator assigns.

SELECT setseed(0.2026);

INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent)
SELECT CASE
           -- Every 97th user has a long double name, so length checks meet the worst case.
           WHEN n % 97 = 0 THEN (ARRAY['Abdurrahman Muhammed', 'Gülizar Nurhayat', 'Fatma Gülşen Nur'])[1 + n / 97 % 3]
           ELSE (ARRAY['Ayşe', 'Mehmet', 'Zeynep', 'Can', 'Elif', 'Mustafa', 'Fatma', 'Emre', 'Merve', 'Burak',
                       'Selin', 'Oğuz', 'Gizem', 'Hüseyin', 'İrem', 'Çağrı', 'Şule', 'Ümit', 'Deniz', 'Ece'])[1 + n % 20]
       END,
       'user' || n || '@example.com',
       '+90000000' || lpad(n::text, 4, '0'),
       -- Weighted: about 30% İstanbul.
       (ARRAY['İstanbul', 'İstanbul', 'İstanbul', 'Ankara', 'Ankara', 'İzmir', 'İzmir', 'Bursa', 'Antalya', 'Adana'])
           [1 + floor(random() * 10)::int],
       random() < 0.75,
       random() < 0.85
FROM generate_series(1, 5000) AS n;

-- Ten chances per user and type over 90 days: about 5 views, 1.5 cart adds and 0.6 purchases each.
-- That leaves a few hundred İstanbul users who added to the cart in the last 30 days and did not buy:
-- the case's example brief.
-- The draw sits in the select list: a bare `WHERE random() < t.p` mentions only t, so Postgres pushes it
-- down to the three-row VALUES list and draws once per type instead of once per row.
… (cut; 71 lines in total)
````

</details>

**Bash**: Look at how an earlier non-TDD session opened

````bash
ls ai-sessions | head -30; f=$(ls ai-sessions/*.md | grep -i -E '08|eval' | head -1); echo "== $f"; grep -n -m 12 -E '^#{1,3} ' "$f"; sed -n 1,60p "$f" | cut -c1-600
````

<details><summary>Result (88 lines)</summary>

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
render.py
== ai-sessions/08-verification-rails.md
1:# Session 08: verification rails (work item 4)
18:## Prompt 1 (30 Nov 11:26 UTC)
23:### Claude
111:# Build and start everything. The app is on http://localhost:8080.
167:# docker compose up --build, then http://localhost:8080. No .env is needed.
366:# test-db is removed even when the Go tests fail.
370:# and the host needs only Docker and make. Same image as the Dockerfile's runtime stage.
802:# write and check the same lines. Not in a container: a bind mount can serve a stale copy of
803:# a file that has just changed, and the check would pass on it.
806:# Human only, at the red commit: record the checksum of every spec test (docs/PLAN.md, TDD protocol).
817:# Build and start everything. The app is on http://localhost:8080.
819:# write and check the same lines. Not in a container: a bind mount can serve a stale copy of
# Session 08: verification rails (work item 4)

… (cut; 88 lines in total)
````

</details>

**Bash**: See how earlier non-TDD sessions ended their first reply and what the second prompt was

````bash
for f in ai-sessions/13-evals-model-defaults.md ai-sessions/08-verification-rails.md; do echo "=== $f"; n=$(grep -n -m1 '^## Prompt 2' "$f" | cut -d: -f1); grep -c '^## Prompt' "$f"; sed -n "$((n-25)),$((n+6))p" "$f" | cut -c1-900; done
````

<details><summary>Result (68 lines)</summary>

````text
=== ai-sessions/13-evals-model-defaults.md
5

It has no spec tests, so there are no stubs. Its gate is a different one: the eval guide the plan points to wants your approval of the cases and of the grading before anything paid runs. I stopped there. No harness code is written and no eval call was made.

**Scope as I read it:** choose the default model and effort for the rule call and the copy call from measurements on Haiku 5.5, Sonnet 5.5 and Opus 5.5, three repeats each, and show that the prompts hold beyond the example brief. Output: the results in `docs/evals.md`, the defaults in the config and `.env.example`, the reasoning in `DECISIONS.md` entry 7.

For review, uncommitted:

- [cmd/eval/golden.json](cmd/eval/golden.json): 18 cases. 16 briefs with the rule each should give, 13 of them also checked for copy, and 2 regenerations with a note.
- [docs/evals.md](docs/evals.md): the measures, their limits, the decision rule and the run plan.

What deserves your eye:

- **The expected rules are mine,** written by reading each brief against the catalog. Please check `en-district-not-city` (Kadıköy is quoted as unmapped, not turned into İstanbul), `tr-everyone` (expects no rule) and `tr-same-event-twice` (two conditions on `purchase`).
- **Every check is a program.** `no_invented` is strict: "2 gün kaldı" fails when the brief has no 2.
- **Resolution.** A model gets 48 rule trials and 45 copy trials, so a difference under about 15 points is noise. The decision rule is therefore per case: a model is eligible when no case fails in two of its three repeats, and the cheapest eligible one wins.
- **Effort.** Unset effort is not the same depth on every model: medium on Haiku 5.5 and Opus 5.5, high on Sonnet 5.5. The plan runs the defaults first, then `low` for the winner.
- **Tokens** are read through an SDK middleware, so the adapter is not changed.
- **Two additions beyond the item's list:** the two note cases, and `tr-everyone`.

**Cost.** Not measured yet. The main pass is about 280 trials. My guess is a few dollars; a pilot of three cases gives the real figure before the full pass. I propose a cap of $10 for all eval calls: above it I stop and ask.

Not done: `/ponytail-review` and the session export wait for the end of item 8. The demo fake ignores the note and the saved copy. The live check was Sonnet only, one run per note; the two note cases would repeat it on all three models.

Do you approve the 18 cases and the measures in `docs/evals.md`, with a $10 
… (cut; 68 lines in total)
````

</details>

**Plan**

- [x] Read item 10 and the code it touches
- [ ] Restate scope
- [ ] Build the provider and its config
- [ ] Write the ordinary tests
- [ ] Wire env through main and compose
- [ ] Prove done-when on the running stack
- [ ] Review, make test, docs, export

**Bash**: Find callers of the provider handler and see how the model layer reads its env

````bash
grep -rn "mockprovider\.\|\"accepted\"\|status\":\"accepted" --include=*.go --include=*.md --include=*.ts --include=*.vue . 2>/dev/null | grep -v '^./ai-sessions' | grep -v node_modules | head; echo ---; grep -n "func FromEnv" -B8 -A30 internal/llm/*.go | head -80; echo ---; sed -n 1,12p go.mod
````

<details><summary>Result (54 lines)</summary>

````text
(eval):1: no matches found: --include=*.go
---
internal/llm/claude.go-62-		c.contentEffort = defaultContentEffort
internal/llm/claude.go-63-	}
internal/llm/claude.go-64-	return c
internal/llm/claude.go-65-}
internal/llm/claude.go-66-
internal/llm/claude.go-67-// FromEnv picks the Client by LLM_PROVIDER: claude, fake, or auto, which is the default and
internal/llm/claude.go-68-// means the fake when no key is set. Asking for claude without a key is an error: the fake is
internal/llm/claude.go-69-// never a silent fallback.
internal/llm/claude.go:70:func FromEnv(getenv func(string) string) (Client, error) {
internal/llm/claude.go-71-	hasKey := strings.TrimSpace(getenv("ANTHROPIC_API_KEY")) != ""
internal/llm/claude.go-72-	switch mode := cmp.Or(getenv("LLM_PROVIDER"), "auto"); {
internal/llm/claude.go-73-	case mode == "fake", mode == "auto" && !hasKey:
internal/llm/claude.go-74-		return &Demo{Delay: 40 * time.Millisecond}, nil
internal/llm/claude.go-75-	case mode == "claude" && !hasKey:
internal/llm/claude.go-76-		return nil, errors.New("LLM_PROVIDER is claude and ANTHROPIC_API_KEY is not set")
internal/llm/claude.go-77-	case mode == "claude", mode == "auto":
internal/llm/claude.go-78-		return NewClaude(getenv), nil
internal/llm/claude.go-79-	default:
internal/llm/claude.go-80-		return nil, fmt.Errorf("LLM_PROVIDER is %q: it must be auto, claude or fake", mode)
internal/llm/claude.go-81-	}
internal/llm/claude.go-82-}
internal/llm/claude.go-83-
internal/llm/claude.go-84-// rulePrompt is built from the catalog, so a field added there is described here too.
internal/llm/claude.go-85-func rulePrompt() string {
internal/llm/claude.go-86-	var fields strings.Builder
internal/llm/claude.go-87-	for _, f := range segment.Catalog {
internal/llm/claude.go-88-		ops := "`" + strings.Join(f.Ops, "` or `") + "`"
internal/llm/claude.go-89-		if f.Kind == segment.Event {
… (cut; 54 lines in total)
````

</details>

*Progress note:* I'm building item 10 now: a real mock provider with SMS and email endpoints, idempotency keys, failure modes off by default until item 11, and stats read via docker compose exec.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider.go` (324 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider.go`

<details><summary>Change</summary>

Replaced:

````text
perRecipent
````

With:

````text
perRecipient
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/cmd/mockprovider/main.go` (21 lines)

**Bash**: Format-check, build and vet the provider

````bash
gofmt -l internal/mockprovider cmd/mockprovider; go build ./... && go vet ./internal/mockprovider ./cmd/mockprovider 2>&1 | head -20
````

<details><summary>Result (4 lines)</summary>

````text
internal/mockprovider/mockprovider.go
# github.com/bercats/smart-campaign-composer/internal/mockprovider
# [github.com/bercats/smart-campaign-composer/internal/mockprovider]
vet: internal/mockprovider/mockprovider_test.go:11:28: undefined: Handler
````

</details>

**Bash**: Show what gofmt would change

````bash
gofmt -d internal/mockprovider/mockprovider.go
````

<details><summary>Result (18 lines, error)</summary>

````text
Exit code 1
diff internal/mockprovider/mockprovider.go.orig internal/mockprovider/mockprovider.go
--- internal/mockprovider/mockprovider.go.orig
+++ internal/mockprovider/mockprovider.go
@@ -154,10 +154,10 @@
 }
 
 type channel struct {
-	second      int64 // the clock second being counted
-	inSecond    int
+	second       int64 // the clock second being counted
+	inSecond     int
 	perRecipient map[string]int
-	stats       Stats
+	stats        Stats
 }
 
 // New returns a provider with an empty ledger.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider.go`

<details><summary>Change</summary>

Replaced:

````text
	second      int64 // the clock second being counted
	inSecond    int
	perRecipient map[string]int
	stats       Stats
````

With:

````text
	second       int64 // the clock second being counted
	inSecond     int
	perRecipient map[string]int
	stats        Stats
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider_test.go` (403 lines)

**Bash**: Format-check, vet and run the provider tests with the race detector

````bash
gofmt -l internal/mockprovider cmd/mockprovider; go vet ./internal/mockprovider ./cmd/mockprovider && go test -race -count=1 ./internal/mockprovider/ 2>&1 | tail -40
````

<details><summary>Result (1 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	2.858s
````

</details>

Tests pass first time, which proves little, so I'm breaking the provider's guards one at a time in a scratch copy to see each one fail a test.

**Bash**: Break seventeen guards one at a time in a scratch copy and list the tests each one fails

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad
SRC=$PWD/internal/mockprovider
mutate() { # name, sed expression
  rm -rf "$S/mut" && mkdir -p "$S/mut" && cp "$SRC"/*.go "$S/mut/" && cd "$S/mut" && printf 'module mut\n\ngo 1.27\n' > go.mod
  sed -i '' -E "$2" mockprovider.go
  if cmp -s mockprovider.go "$SRC/mockprovider.go"; then echo "MUTATION DID NOT APPLY: $1"; return; fi
  out=$(go test -count=1 . 2>&1); 
  echo "## $1 -> $(echo "$out" | grep -E '^(--- FAIL|ok|FAIL)' | grep -v '^FAIL$' | tr '\n' ' ' | cut -c1-300)"
  echo "$out" | grep -E 'cannot|undefined|declared and not used|syntax' | head -3
}
mutate "no dedupe by key" 's/if i, delivered := p.byKey\[key\]; delivered \{/if i, delivered := p.byKey[key]; delivered \&\& false {/'
mutate "limit off by one" 's/case c.inSecond > cmp.Or\(p.cfg.Limit, 100\)/case c.inSecond >= cmp.Or(p.cfg.Limit, 100)/'
mutate "limit shared by channels" 's/c := p.channels\[channelName\]/c := p.channels["sms"]/'
mutate "error_before records" 's/if outcome == "throttled" \|\| outcome == "error_before" \{/if outcome == "throttled" {/'
mutate "error_after does not record" 's/if outcome == "throttled" \|\| outcome == "error_before" \{/if outcome == "throttled" || outcome == "error_before" || outcome == "error_after" {/'
… (cut; 27 lines in total)
````

<details><summary>Result (18 lines)</summary>

````text
## no dedupe by key -> --- FAIL: TestAKeyIsDeliveredOnceHoweverOftenItRepeats (0.01s) --- FAIL: TestOneKeySentManyTimesAtOnceIsDeliveredOnce (0.00s) --- FAIL: TestEachFailureMode (0.09s) --- FAIL: TestStatsOverHTTPAndReset (0.00s) FAIL	mut	0.918s 
## limit off by one -> --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.01s) FAIL	mut	0.906s 
## limit shared by channels -> --- FAIL: TestAKeyIsDeliveredOnceHoweverOftenItRepeats (0.01s) --- FAIL: TestEachFailureMode (0.09s) --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.02s) FAIL	mut	0.924s 
## error_before records -> --- FAIL: TestEachFailureMode (0.09s) FAIL	mut	0.921s 
## error_after does not record -> --- FAIL: TestEachFailureMode (0.09s) FAIL	mut	0.936s 
## no Retry-After -> --- FAIL: TestEachFailureMode (0.09s) --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.01s) FAIL	mut	0.965s 
## key not required -> --- FAIL: TestARequestThatCannotBeDeliveredIsRefused (0.00s) FAIL	mut	0.942s 
## recipient not validated -> --- FAIL: TestARequestThatCannotBeDeliveredIsRefused (0.00s) FAIL	mut	0.938s 
## invalid rate ignored -> --- FAIL: TestInvalidRecipientsAreTheSameOnesEveryTime (0.17s) FAIL	mut	0.937s 
## seed ignored -> --- FAIL: TestFailuresFollowTheSeedAndNotTheOrderOfArrival (0.27s) --- FAIL: TestInvalidRecipientsAreTheSameOnesEveryTime (0.17s) FAIL	mut	1.010s 
## fate ignores the attempt -> ok  	mut	1.178s 
## fate depends on arrival order -> --- FAIL: TestFailuresFollowTheSeedAndNotTheOrderOfArrival (0.28s) FAIL	mut	0.948s 
## reset keeps keys -> --- FAIL: TestStatsOverHTTPAndReset (0.00s) FAIL	mut	0.979s 
## slow does not wait -> --- FAIL: TestEachFailureMode (0.00s) FAIL	mut	0.956s 
## drop answers 200 -> --- FAIL: TestEachFailureMode (0.09s) --- FAIL: TestFailuresFollowTheSeedAndNotTheOrderOfArrival (0.28s) FAIL	mut	0.950s 
## peak counts only let-through -> --- FAIL: TestTheLimitIsPerChannelAndPerSecond (0.02s) FAIL	mut	1.020s 
## rate sum unchecked -> --- FAIL: TestFromEnv (0.00s) FAIL	mut	0.963s
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7
````

</details>

**Bash**: Measure in a scratch test whether Go's HTTP client resends a dropped request that carries an Idempotency-Key

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad
rm -rf "$S/resend" && mkdir -p "$S/resend" && cd "$S/resend" && printf 'module resend\n\ngo 1.27\n' > go.mod
cat > resend_test.go <<'EOF'
package resend

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// How many requests reach a server that drops the connection, for one client call on a reused connection?
… (cut; 51 lines in total)
````

<details><summary>Result (5 lines)</summary>

````text
resend_test.go:43: POST with Idempotency-Key          server saw 2 request(s); client error: Post "http://127.0.0.1:64947/drop": EOF
    resend_test.go:43: POST without the header            server saw 1 request(s); client error: Post "http://127.0.0.1:64950/drop": EOF
    resend_test.go:43: with the header and GetBody nil    server saw 1 request(s); client error: Post "http://127.0.0.1:64952/drop": EOF
ok  	resend	0.393s
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider_test.go`

<details><summary>Change</summary>

Replaced:

````text
	count := map[int]int{}
	for _, a := range first {
		count[a[0]]++
		count[a[1]]++
	}
````

With:

````text
	count, recovered := map[int]int{}, 0
	for _, a := range first {
		count[a[0]]++
		count[a[1]]++
		if a[0] != http.StatusOK && a[1] == http.StatusOK {
			recovered++
		}
	}
	// Each attempt draws anew. If the key alone decided, a message that failed once would fail for ever.
	if recovered == 0 {
		t.Error("no key was accepted on its second attempt after a failed first one")
	}
````

</details>

**Bash**: Run the tests, re-run the surviving mutation, then run the suite twenty times under the race detector

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad
SRC=$PWD/internal/mockprovider
gofmt -l internal/mockprovider; go test -race -count=1 ./internal/mockprovider/ 2>&1 | tail -5
rm -rf "$S/mut" && mkdir -p "$S/mut" && cp "$SRC"/*.go "$S/mut/" && cd "$S/mut" && printf 'module mut\n\ngo 1.27\n' > go.mod
sed -i '' -E 's/fmt.Sprintf\("key\/%d\/%s", attempt, key\)/fmt.Sprintf("key\/%d\/%s", 1, key)/' mockprovider.go
go test -count=1 . 2>&1 | grep -E '^(--- FAIL|ok|FAIL|\s+mockprovider_test)' | head -5
cd "$SRC/../.." && go test -race -count=20 ./internal/mockprovider/ 2>&1 | tail -3
````

<details><summary>Result (7 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	2.774s
--- FAIL: TestFailuresFollowTheSeedAndNotTheOrderOfArrival (0.26s)
    mockprovider_test.go:276: no key was accepted on its second attempt after a failed first one
FAIL
FAIL	mut	0.987s
FAIL
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	27.127s
````

</details>

Provider and tests are in: 17 broken guards each fail a test, 20 race runs pass. Now wiring the env through compose and `.env.example`.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/compose.yaml`

<details><summary>Change</summary>

Replaced:

````text
    command: ["mockprovider"]
````

With:

````text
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
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/.env.example`

<details><summary>Change</summary>

Replaced:

````text
# ANTHROPIC_EFFORT_RULE=
# ANTHROPIC_EFFORT_CONTENT=low
````

With:

````text
# ANTHROPIC_EFFORT_RULE=
# ANTHROPIC_EFFORT_CONTENT=low

# How the mock provider fails. Each rate is the share of requests, from 0 to 1, that get that
# failure, and the five failure rates together are at most 1. All are 0 by default: the
# provider then refuses only what is over its limit of 100 requests a second per channel.
# The values below are a realistic mix. The same seed fails the same attempts of the same
# messages in every run. What happened is at GET /stats:
#   docker compose exec mockprovider wget -qO- http://localhost:8082/stats
# MOCK_SEED=1
# MOCK_THROTTLE_RATE=0.05       # 429 with Retry-After
# MOCK_ERROR_BEFORE_RATE=0.03   # 500, the message was not delivered
… (cut; 17 lines in total)
````

</details>

**Bash**: Check whether Docker is running and what stacks hold ports, and read the two memories about it

````bash
docker info --format '{{.ServerVersion}}' 2>&1 | head -2; docker ps --format '{{.Names}}\t{{.Ports}}\t{{.Status}}' 2>&1 | head -20; cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/docker-runtime-is-orbstack.md ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/run-button-commands-run-in-the-worktree.md
````

<details><summary>Result (35 lines)</summary>

````text
29.8.2
---
name: docker-runtime-is-orbstack
description: "Docker on this Mac is OrbStack and may be stopped at session start; `orbctl start` brings it up in seconds"
metadata:
  node_type: memory
  type: reference
  originSessionId: db0283e7-4754-44c7-a937-65a789f58feb
  modified: 2026-12-01T10:28:09.435Z
---

Docker on this machine is provided by OrbStack, not Docker Desktop. On 2026-11-29, at the start of the walking-skeleton session, the daemon was down: `docker ps` failed with `dial unix ~/.orbstack/run/docker.sock: connect: no such file or directory`. `orbctl start` (at `/opt/homebrew/bin/orbctl`) brought it up in about two seconds.

I started it without asking, and the user has not said whether that is fine as a habit. It is their local container runtime and starting it is easy to undo, but say that you did it.

Related: Compose project names come from the worktree directory, so each session's stack has its own containers and database volume, while all of them want host port 8080. See [[parallel-sessions-land-on-main]] for why several sessions can be live at once.

To check a worktree's change in the browser while the user's own stack holds 8080 (2026-12-01, worked): an override file in the scratchpad with `services: {web: {ports: !override ["127.0.0.1:8081:80"]}}`, then `docker compose -p <name> -f compose.yaml -f <override> --env-file <main checkout>/.env up --build -d`, and `down --volumes` with the same flags afterwards. `--env-file` reads the key as data, so [[load-the-api-key-without-sourcing-env]] holds. Host `go vet` and `go test` skip `internal/httpapi`'s tests unless `-tags integration` is passed, so vet with the tag before trusting a test edit there.

On 2026-11-30 (work item 4) a container read stale content through a bind mount right after the host appended to the file, in 2 of 3 tries. Do not check fresh host files through `docker run -v`; read them on the host or send them through a build context.
---
name: run-button-commands-run-in-the-worktree
description: "A bash block I give the user runs in this session's worktree when they press Run; `make up` there starts a second, keyless stack that collides on port 8080"
metadata:
  node_type: memory
  type: feedback
  originSessionId: f139d90f-0105-4607-b45b-3b86f256e6f6
  modified: 2026-12-01T11:18:58.386Z
---

… (cut; 35 lines in total)
````

</details>

**Bash**: Read the endpoint list and the request shapes needed to drive a campaign to sending

````bash
sed -n 255,270p docs/API.md; grep -n -A12 '^### POST /campaigns$' docs/API.md | head -30; grep -n -A14 '^### POST /campaigns/{id}/audience' docs/API.md | head -24; grep -n -A14 '^### POST /campaigns/{id}/content' docs/API.md | head -24; grep -n -A10 '^### POST /campaigns/{id}/approve' docs/API.md | head -16
````

<details><summary>Result (79 lines)</summary>

````text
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

### GET /health
288:### POST /campaigns
289-
290-Request: `{ "brief": "…" }`
291-
292-- **201** with the campaign, `status: "draft"`.
293-- **422** `validation_failed`: `brief` is `required` (empty after trimming) or `too_long` (limit 2,000).
294-
295-Creating does not call Claude. The page creates the campaign, navigates to it, and then derives the audience.
296-
297-### GET /campaigns
298-
299-- **200** with a list of [campaign summaries](#campaign-summary), newest first, at most 50. There is no paging.
300-
305:### POST /campaigns/{id}/audience
… (cut; 79 lines in total)
````

</details>

**Bash**: Start this worktree's stack on port 8081 with the provider's failures switched on

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad
printf 'services:\n  web:\n    ports: !override ["127.0.0.1:8081:80"]\n' > "$S/override.yaml"
MOCK_SEED=1 MOCK_THROTTLE_RATE=0.05 MOCK_ERROR_BEFORE_RATE=0.03 MOCK_ERROR_AFTER_RATE=0.01 MOCK_DROP_RATE=0.01 MOCK_SLOW_RATE=0.05 MOCK_LATENCY=2s MOCK_INVALID_RATE=0.01 \
  docker compose -p item10 -f compose.yaml -f "$S/override.yaml" up --build -d 2>&1 | tail -15
sleep 3; docker compose -p item10 ps --format '{{.Service}}\t{{.Status}}'; docker compose -p item10 logs mockprovider 2>&1 | tail -3; curl -s localhost:8081/api/health | head -c 300
````

<details><summary>Result (22 lines)</summary>

````text
Container item10-setup-1 Started 
 Container item10-db-1 Waiting 
 Container item10-db-1 Waiting 
 Container item10-setup-1 Waiting 
 Container item10-setup-1 Waiting 
 Container item10-db-1 Healthy 
 Container item10-db-1 Healthy 
 Container item10-setup-1 Exited 
 Container item10-api-1 Starting 
 Container item10-setup-1 Exited 
 Container item10-worker-1 Starting 
 Container item10-api-1 Started 
 Container item10-web-1 Starting 
 Container item10-worker-1 Started 
 Container item10-web-1 Started 
api	Up 3 seconds
db	Up 6 seconds (healthy)
mockprovider	Up 6 seconds
web	Up 3 seconds
worker	Up 3 seconds
mockprovider-1  | 2026/12/01 18:10:14 INFO mockprovider listening addr=:8082 config="{Seed:1 Throttle:0.05 ErrorBefore:0.03 ErrorAfter:0.01 Drop:0.01 Slow:0.05 Latency:2s Invalid:0.01 Limit:0}"
{"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: second attempt]"},{"label":"Messages fail three times","brief":"
````

</details>

Stack is up on 8081 with failures on. Driving one campaign through to sending to see what the naive worker leaves behind.

**Bash**: Create a campaign with the example brief, derive the audience, generate the copy and approve it

````bash
A=localhost:8081/api
id=$(curl -s -X POST $A/campaigns -H 'Content-Type: application/json' -d '{"brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
echo "campaign $id"
curl -s -X POST $A/campaigns/$id/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["status"], c["content_version"], json.dumps(c["audience"])[:300])'
v=$(curl -s $A/campaigns/$id | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -X POST $A/campaigns/$id/content -H 'Content-Type: application/json' -d "{\"content_version\":$v}" | tail -1 | cut -c1-200
v=$(curl -s $A/campaigns/$id | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -X POST $A/campaigns/$id/approve -H 'Content-Type: application/json' -d "{\"content_version\":$v}" | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c.get("status"), c.get("approved_at"), json.dumps(c.get("error",""))[:200])'
echo "$id" > /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad/campaign_id
````

<details><summary>Result (4 lines)</summary>

````text
campaign 1
audience_ready 1 {"matched": 472, "sms": {"reachable": 380, "no_consent": 92}, "email": {"reachable": 401, "no_consent": 71}, "sample": [{"first_name": "Elif", "city": "\u0130stanbul", "sms_consent": true, "email_consent": true}, {"first_name": "Mehmet", "city": "\u0130stanbul", "sms_consent": true, "email_consent":
{"campaign":{"id":1,"brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.","status":"content_r
sending 2026-12-01T18:10:35.220619Z ""
````

</details>

**Bash**: Watch the campaign's message counts for three minutes, then read the provider's stats

````bash
q() { docker compose -p item10 exec -T db psql -U app -d app -At -c "SELECT now()::time(0), (SELECT status FROM campaigns WHERE id=1), string_agg(channel||' '||status||' '||n, ', ' ORDER BY channel, status) FROM (SELECT channel, status, count(*) n FROM messages WHERE campaign_id=1 GROUP BY 1,2) s"; }
for i in 1 2 3 4 5 6; do q; sleep 30; done; q
echo; docker compose -p item10 exec -T mockprovider wget -qO- http://localhost:8082/stats | python3 -m json.tool
````

<details><summary>Result (40 lines)</summary>

````text
18:10:42|sending|email pending 376, email sent 25, email skipped 71, sms pending 352, sms sent 28, sms skipped 92
18:11:13|sending|email pending 294, email sent 107, email skipped 71, sms pending 275, sms sent 105, sms skipped 92
18:11:43|sending|email pending 249, email sent 152, email skipped 71, sms pending 234, sms sent 146, sms skipped 92
18:12:13|sending|email pending 207, email sent 194, email skipped 71, sms pending 194, sms sent 186, sms skipped 92
18:12:43|sending|email pending 183, email sent 218, email skipped 71, sms pending 169, sms sent 211, sms skipped 92
18:13:14|sending|email pending 176, email sent 225, email skipped 71, sms pending 161, sms sent 219, sms skipped 92
18:13:44|sending|email pending 176, email sent 225, email skipped 71, sms pending 161, sms sent 219, sms skipped 92

{
    "email": {
        "delivered": 225,
        "duplicates_suppressed": 6,
        "peak_per_second": 10,
        "max_per_recipient": 1,
        "outcomes": {
            "dropped": 3,
            "error_after": 3,
            "error_before": 4,
            "invalid_recipient": 994,
            "ok": 215,
            "slow": 10,
            "throttled": 11
        }
    },
    "sms": {
        "delivered": 219,
        "duplicates_suppressed": 7,
        "peak_per_second": 6,
        "max_per_recipient": 1,
        "outcomes": {
… (cut; 40 lines in total)
````

</details>

**Bash**: Confirm the worker is stuck on five refused recipients, then try the reset endpoint on the running stack

````bash
docker compose -p item10 exec -T db psql -U app -d app -At -c "SELECT now()::time(0), count(*) FILTER (WHERE status='pending'), count(*) FILTER (WHERE status='sent') FROM messages WHERE campaign_id=1"
docker compose -p item10 exec -T db psql -U app -d app -At -c "SELECT string_agg(m.id||' '||m.channel||' '||CASE m.channel WHEN 'sms' THEN u.phone ELSE u.email END, '; ') FROM (SELECT * FROM messages WHERE status='pending' ORDER BY id LIMIT 5) m JOIN users u ON u.id=m.user_id"
docker compose -p item10 exec -T mockprovider wget -qO- http://localhost:8082/stats | python3 -c 'import sys,json; s=json.load(sys.stdin); print({c:(s[c]["delivered"], s[c]["outcomes"].get("invalid_recipient")) for c in s})'
docker compose -p item10 exec -T mockprovider wget -qO- --post-data='' http://localhost:8082/reset; sleep 1
docker compose -p item10 exec -T mockprovider wget -qO- http://localhost:8082/stats; echo
docker compose -p item10 logs worker 2>&1 | tail -3 | cut -c1-220
````

<details><summary>Result (8 lines)</summary>

````text
18:13:57|337|444
116 email [email removed]; 182 email [email removed]; 314 email [email removed]; 448 email [email removed]; 531 sms +900000003134
{'email': (225, 1098), 'sms': (219, 126)}
{"email":{"delivered":0,"duplicates_suppressed":0,"peak_per_second":8,"max_per_recipient":0,"outcomes":{"invalid_recipient":12}},"sms":{"delivered":0,"duplicates_suppressed":0,"peak_per_second":2,"max_per_recipient":0,"outcomes":{"invalid_recipient":3}}}

worker-1  | 2026/12/01 18:13:58 ERROR send message=314 err="provider answered 400 Bad Request"
worker-1  | 2026/12/01 18:13:58 ERROR send message=448 err="provider answered 400 Bad Request"
worker-1  | 2026/12/01 18:13:58 ERROR send message=531 err="provider answered 400 Bad Request"
````

</details>

**Bash**: Restart the provider with its default settings and check that the stuck campaign now completes

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad
docker compose -p item10 -f compose.yaml -f "$S/override.yaml" up -d mockprovider 2>&1 | tail -2
docker compose -p item10 logs mockprovider 2>&1 | tail -1 | cut -c1-250
sleep 50
docker compose -p item10 exec -T db psql -U app -d app -At -c "SELECT now()::time(0), (SELECT status FROM campaigns WHERE id=1), string_agg(channel||' '||status||' '||n, ', ' ORDER BY channel, status) FROM (SELECT channel, status, count(*) n FROM messages WHERE campaign_id=1 GROUP BY 1,2) s"
docker compose -p item10 exec -T mockprovider wget -qO- http://localhost:8082/stats; echo
````

<details><summary>Result (5 lines)</summary>

````text
Container item10-mockprovider-1 Starting 
 Container item10-mockprovider-1 Started 
mockprovider-1  | 2026/12/01 18:14:11 INFO mockprovider listening addr=:8082 config="{Seed:0 Throttle:0 ErrorBefore:0 ErrorAfter:0 Drop:0 Slow:0 Latency:2s Invalid:0 Limit:0}"
18:15:01|completed|email sent 401, email skipped 71, sms sent 380, sms skipped 92
{"email":{"delivered":176,"duplicates_suppressed":0,"peak_per_second":7,"max_per_recipient":1,"outcomes":{"ok":176}},"sms":{"delivered":161,"duplicates_suppressed":0,"peak_per_second":7,"max_per_recipient":1,"outcomes":{"ok":161}}}
````

</details>

Done-when is proven both ways: with failures on the naive worker stalled at 444 of 781, and with defaults the same campaign completed. Tearing the stack down, then the review.

**Bash**: Stop and remove the test stack with its volume, then list changed files

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad
docker compose -p item10 -f compose.yaml -f "$S/override.yaml" down --volumes 2>&1 | tail -3; docker ps --format '{{.Names}}' | head; git status --short
````

<details><summary>Result (8 lines)</summary>

````text
Volume item10_dbdata Removing 
 Volume item10_dbdata Removed 
 Network item10_default Removed 
 M .env.example
 M cmd/mockprovider/main.go
 M compose.yaml
 M internal/mockprovider/mockprovider.go
 M internal/mockprovider/mockprovider_test.go
````

</details>

**Skill** `ponytail:ponytail-review`

**Bash**: Check for other callers of the provider, vet with the integration tag, test how compose reads the env example's inline comments, and try NaN as a rate

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad
grep -rn 'mockprovider\.' --include='*.go' . | grep -v '^./internal/mockprovider/'; echo "--- vet with the integration tag"; go vet -tags integration ./... 2>&1 | tail -5
echo "--- does compose strip the inline comments of .env.example once uncommented?"
sed -n '/^# MOCK_SEED/,$p' .env.example | sed 's/^# //' > "$S/mock.env"; cat "$S/mock.env" | head -3
docker compose --env-file "$S/mock.env" config 2>/dev/null | grep -A9 'MOCK_DROP_RATE' | head -10
echo "--- NaN as a rate"; cat > "$S/nan_test.go" <<'EOF'
package mockprovider
import "testing"
func TestNaN(t *testing.T) {
	c, err := FromEnv(func(n string) string { if n == "MOCK_THROTTLE_RATE" { return "NaN" }; return "" })
	t.Logf("config %+v, err %v", c, err)
}
EOF
rm -rf "$S/mut" && mkdir -p "$S/mut" && cp internal/mockprovider/mockprovider.go "$S/nan_test.go" "$S/mut/" && cd "$S/mut" && printf 'module mut\n\ngo 1.27\n' > go.mod && go test -count=1 -v -run TestNaN . 2>&1 | grep -E 'config|ok|FAIL'
````

<details><summary>Result (21 lines)</summary>

````text
cmd/mockprovider/main.go:13:	cfg, err := mockprovider.FromEnv(os.Getenv)
cmd/mockprovider/main.go:19:	slog.Error("mockprovider stopped", "err", http.ListenAndServe(":8082", mockprovider.New(cfg)))
--- vet with the integration tag
--- does compose strip the inline comments of .env.example once uncommented?
MOCK_SEED=1
MOCK_THROTTLE_RATE=0.05       # 429 with Retry-After
MOCK_ERROR_BEFORE_RATE=0.03   # 500, the message was not delivered
      MOCK_DROP_RATE: "0.01"
      MOCK_ERROR_AFTER_RATE: "0.01"
      MOCK_ERROR_BEFORE_RATE: "0.03"
      MOCK_INVALID_RATE: "0.01"
      MOCK_LATENCY: 2s
      MOCK_SEED: "1"
      MOCK_SLOW_RATE: "0.05"
      MOCK_THROTTLE_RATE: "0.05"
    networks:
      default: null
--- NaN as a rate
    nan_test.go:5: config {Seed:0 Throttle:NaN ErrorBefore:0 ErrorAfter:0 Drop:0 Slow:0 Latency:2s Invalid:0 Limit:0}, err <nil>
ok  	mut	0.430s
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7
````

</details>

**Bash**: Read the memories on merging to main and exporting the session

````bash
cd ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/ && cat parallel-sessions-land-on-main.md export-the-session-yourself.md answer-questions-in-the-closing-message.md | grep -v '^originSessionId\|^  node_type\|^  modified'
````

<details><summary>Result (42 lines)</summary>

````text
---
name: parallel-sessions-land-on-main
description: The user runs several Claude sessions on this repo at once and each merges to main; check main before building shared tooling and right before merging
metadata:
  type: project
  originSessionId: a1a21bb9-d901-413d-8304-77cb67d2833b
---

On 2026-11-29 two sessions each wrote a session-export script in the same minute. The planning session merged `ai-sessions/render.py` to `main` while the tooling session committed `ai-sessions/to_markdown.py` on its own branch. The fast-forward was refused and the second script was not merged.

**Why:** the user runs sessions in parallel (the backend and design tracks in `docs/PLAN.md` are planned the same way), and each session merges to `main` when it ends.

**How to apply (my interpretation, not a user instruction):** before writing shared tooling or shared doc lines, run `git log main` and look for the same thing from another session. Merge to `main` only with `--ff-only`, and look at `main` again right before merging. If another session's work overlaps, do not merge a duplicate: tell the user and recommend one.
---
name: export-the-session-yourself
description: "The end-of-session export to ai-sessions/ needs no zip from the user; export_transcript(\"self\") writes it to ~/Downloads"
metadata:
  type: reference
  originSessionId: dee38c37-0b83-4464-b588-08af416d2142
---

The session protocol in `docs/PLAN.md` ends with an export to `ai-sessions/NN-title.md`. The zip does not have to come from the user: the deferred tool `mcp__ccd_session_mgmt__export_transcript` with `session_id: "self"` writes `~/Downloads/session-export-<n>.zip` (load its schema with ToolSearch first). Then:

`python3 -I ai-sessions/render.py <zip> ai-sessions/NN-title.md --title … --summary … --note …`

Read the page for personal data before committing it (grep for the user's name, email, connected-service names). The export is a snapshot: whatever comes after the call, such as the closing message and the merge, is not in it, so say that in `--note`, or re-export after the merge.

Found on 2026-11-30 in the work item 5 session, whose plan had still said "I need the export zip from you". See also [[parallel-sessions-land-on-main]] for the merge step that follows.
---
name: answer-questions-in-the-closing-message
… (cut; 42 lines in total)
````

</details>

Review found two things: `NaN` passes as a rate and silently disables failures, and the in-memory ledger's growth isn't marked. Fixing both now.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider.go`

<details><summary>Change</summary>

Replaced:

````text
		if err != nil || v < 0 || v > 1 {
````

With:

````text
		if err != nil || !(v >= 0 && v <= 1) { // written so that NaN, which parses, is refused too
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider.go`

<details><summary>Change</summary>

Replaced:

````text
	mu       sync.Mutex
	ledger   []Delivery
````

With:

````text
	// shortcut: the ledger and its indexes live in memory and grow until Reset, about 1 MB for
	// 10,000 deliveries; a provider that ran for weeks would have to expire old keys.
	mu       sync.Mutex
	ledger   []Delivery
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/internal/mockprovider/mockprovider_test.go`

<details><summary>Change</summary>

Replaced:

````text
		"a rate that is no number": {"MOCK_DROP_RATE": "often"},
````

With:

````text
		"a rate that is no number": {"MOCK_DROP_RATE": "often"},
		"a rate of NaN":            {"MOCK_SLOW_RATE": "NaN"},
````

</details>

**Bash**: Format-check, vet and run the provider tests again

````bash
gofmt -l internal/mockprovider cmd/mockprovider; go vet ./internal/mockprovider && go test -race -count=1 ./internal/mockprovider/ 2>&1 | tail -5
````

<details><summary>Result (1 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	2.697s
````

</details>

**Bash**: Run the full test suite in containers

````bash
make test > /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad/make-test.log 2>&1; echo "exit $?" >> /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad/make-test.log
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: blwi52o17. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/tasks/blwi52o17.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Find the doc lines that need to carry item 10

````bash
grep -n 'Status\.\*\*' CLAUDE.md | head -3; grep -n '^| 3[0-9] ' DECISIONS.md | cut -c1-80; grep -n 'Status:\*\* planned\|To fill' DECISIONS.md | cut -c1-160; grep -n -i 'mock provider\|mockprovider' README.md CLAUDE.md | cut -c1-200
````

<details><summary>Result (18 lines)</summary>

````text
10:**Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/evals.md` (item 8). Approval is idempotent and queues the rule's audience, with `skipped` rows where consent is missing, and a campaign can be cancelled before it (item 9). The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11. The status of every item is in `docs/PLAN.md`. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix this file in the same change.
52:| 30 | Going back before sending | Edit brief works on every step before send
53:| 31 | Editing, and the editor's counter | Stored content is always valid: an
54:| 32 | What the dashboard says | Four words (Sent, Waiting, Retrying, Failed)
55:| 33 | Content stream events | Five: `attempt`, `delta`, `invalid`, `validate
56:| 34 | Demo scenarios come from the API | In fake mode `/health` lists the de
57:| 35 | A note changes the saved copy | With a note, a regeneration gives Clau
8:- **Evidence**, once filled, is concrete: test file paths, red and green commit hashes, numbers from runs. "To fill" marks what is still owed.
196:- **To fill:** first-attempt valid rates from the evals (item 8).
355:**Status:** planned. **Evidence.** To fill.
385:**Status:** the approval guard is built (item 9); the worker's guards are item 11. **Evidence.** The first row: twenty concurrent approvals leave one row fo
411:**Status:** planned. **Evidence.** To fill: retry policy spec tests.
540:**Status:** planned. The contract and the brief are written (item 3), the handoff is reviewed and accepted with cuts (item 13), and the skeleton's bare page
588:**Status:** rails built in item 4; four of the six parts are done (items 5, 6, 7 and 9), two are planned. **Evidence.** To fill: the red and green commits o
CLAUDE.md:3:Take-home case. A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves. A worker sends through a queue to a mock provider. A dashboard shows deliver
CLAUDE.md:38:cmd/mockprovider        fake SMS and email provider
CLAUDE.md:46:internal/mockprovider   handlers, failure injection, delivery ledger; mountable in tests
README.md:3:A 
… (cut; 18 lines in total)
````

</details>

**Bash**: Check the remote, whether main is pushed, and the state of the main checkout

````bash
git remote -v | head -2; git fetch origin 2>&1 | tail -2; git branch -vv | cut -c1-150; git log --oneline -1 origin/main; git log --oneline -1 main; git -C ~/projects/smart-campaign-composer status --short | head -5; git -C ~/projects/smart-campaign-composer branch --show-current
````

<details><summary>Result (24 lines)</summary>

````text
origin	https://github.com/bercats/smart-campaign-composer.git (fetch)
origin	https://github.com/bercats/smart-campaign-composer.git (push)
+ claude/case-study-architecture-2d3d30     c9c6d29 (~/projects/smart-campaign-composer/.claude/worktrees/case-study-architecture-2d3d30) 
+ claude/concurrent-campaign-content-f67def 38a2150 (~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67d
+ claude/elegant-snyder-eb0f22              38bd62c (~/projects/smart-campaign-composer/.claude/worktrees/elegant-snyder-eb0f22) docs: dec
+ claude/phantom-rule-unknown-cities-3a716e e7529a5 (~/projects/smart-campaign-composer/.claude/worktrees/phantom-rule-unknown-cities-3a71
+ claude/plan-work-item-4-54ca6e            ca84150 (~/projects/smart-campaign-composer/.claude/worktrees/plan-work-item-4-54ca6e) [origin
+ claude/ponytail-docs-tooling-ffbec6       df42329 (~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6) fi
+ claude/product-screens-api-design-8ba959  7f4f40e (~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba95
+ claude/project-setup-bb31ea               3326f77 (~/projects/smart-campaign-composer/.claude/worktrees/wizardly-joliot-db5f91) docs: ex
+ claude/regeneration-race-condition-273126 5adaa88 (~/projects/smart-campaign-composer/.claude/worktrees/regeneration-race-condition-2731
  claude/wizardly-joliot-db5f91             df42329 fix: render.py leaves out context summaries and cuts at a word
* claude/work-item-10-ebe1c7                bec0229 docs: export the approval session (work item 9)
+ claude/work-item-13-design-review-93a162  ac2695f (~/projects/smart-campaign-composer/.claude/worktrees/work-item-13-design-review-93a16
+ claude/work-item-5-plan-8382bd            abc42a3 (~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd) docs: e
+ claude/work-item-6-plan-2516e6            1aa36ec (~/projects/smart-campaign-composer/.claude/worktrees/work-item-6-plan-2516e6) docs: e
+ claude/work-item-7-70acbd                 5d1126b (~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd) docs: export
+ claude/work-item-9-65818c                 bec0229 (~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c) docs: export
+ main                          
… (cut; 24 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 10 | Mock provider | no | M | todo |
````

With:

````text
| 10 | Mock provider | no | M | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Approval inserts `pending` rows with `next_attempt_at = now()` and `skipped` rows that the claim never sees.

**Done when.** The spec tests are green, and a 5,000-user campaign
````

With:

````text
- Approval inserts `pending` rows with `next_attempt_at = now()` and `skipped` rows that the claim never sees.

**From item 10.**

- The provider's contract is its package comment: `go doc -all ./internal/mockprovider`. A test mounts `mockprovider.New(Config{…})` with `httptest` and reads `Deliveries()` and `Stats()` from it. That text is what the `spec-writer` gets for the chaos run.
- **The failures are off by default, and this item turns them on.** The skeleton's worker stalls on them, and the bare page had to keep completing the flow. The mix in `.env.example` becomes the default of `mockprovider.FromEnv` in the same change that makes the worker retry. Three places then change with it: the comment block in `.env.example`, the empty-environment case of `TestFromEnv`, and the status 
… (cut; 14 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Prompt caching. It is not set up: the rule request is about 1,600 input tokens, and whether that is enough to be cached was not measured.
````

With:

````text
- Prompt caching. It is not set up: the rule request is about 1,600 input tokens, and whether that is enough to be cached was not measured.
- The mock provider's ledger is in memory. It is lost when the provider restarts, grows until `POST /reset`, and keeps the recipient of a delivery but not the text.
- The mock provider answers a key that comes back with another recipient or text as a repeat. A real one refuses that.
- The mock provider's stats are not on the page and its port is not published. They are read with `docker compose exec mockprovider wget -qO- http://localhost:8082/stats`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11.
````

With:

````text
The mock provider keeps a ledger and can fail in six ways, by rates from env that are all 0 until the worker can survive them (item 10). The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
None of them is proxied to the browser.
````

With:

````text
None of them is proxied to the browser. What the worker sends to the mock provider, and what the provider answers, is in the package comment of `internal/mockprovider`.
````

</details>

The full suite finished; reading its result, then the decision entry and the commits.

**Bash**: Read the result lines of the full test run

````bash
L=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-10-ebe1c7/f049984a-7755-40d5-890c-566758a3154d/scratchpad/make-test.log
grep -E '^(ok|FAIL|---|\?|exit)|Tests |Test Files|not locked|OK$' "$L" | cut -c1-160 | tail -40
````

<details><summary>Result (24 lines)</summary>

````text
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.011s
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.447s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.301s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.029s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.563s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.029s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.513s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.058s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
[2m Test Files [22m [1m[32m1 passed[39m[22m[90m (1)[39m
[2m      Tests [22m [1m[32m2 passed[39m[22m[90m (2)[39m
exit 0
````

</details>

**Bash**: Commit the provider, its tests, the compose env and the env example

````bash
git add internal/mockprovider cmd/mockprovider compose.yaml .env.example && git commit -q -F - <<'EOF'
feat(mockprovider): failures by rate, a delivery ledger, a limit and stats

The provider was the skeleton's: it accepted everything. Now it is realistic
enough to break a naive sender and exact enough to be a test oracle.

- POST /sms and /email need an Idempotency-Key. The first request with a key
  that is processed is delivered and recorded; every later one replays that
  answer and is counted as a suppressed duplicate.
- Six failures by rates from env: 429 with Retry-After, 500 before processing,
  500 after the delivery is recorded, a dropped connection after it, latency,
  and 400 for an invalid recipient. The fate of an attempt is a hash of the
  seed, the key and the attempt number, so a run repeats whatever the order of
  arrival. A refused recipient is a hash of the seed and the recipient.
- Its own limit of 100 requests per clock second per channel.
… (cut; 23 lines in total)
````

<details><summary>Result (4 lines)</summary>

````text
b708999 feat(mockprovider): failures by rate, a delivery ledger, a limit and stats
 M CLAUDE.md
 M docs/API.md
 M docs/PLAN.md
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
One run is an observation, not a rate. |
````

With:

````text
One run is an observation, not a rate. |
| 36 | How the mock provider fails | The fate of an attempt is a hash of the seed, the key and the attempt's number, and a refused recipient is a hash of the seed and the recipient. A repeated key replays the delivery, not the error the sender saw. The limit is a fixed window: 100 requests per clock second per channel. Every rate is 0 by default until the worker of item 11. | A seeded generator hands out its numbers in order of arrival, so two requests that swap places change the whole run, and a chaos run has to repeat. If a repeat replayed the stored 500, as some real providers do, a delivered message would end as failed; replaying the delivery lets the retry learn what happened. The defaults stay calm because the skeleton's worker cannot survive 
… (cut; 2 lines in total)
````

</details>

**Bash**: Commit the plan, decisions and status docs, then confirm the spec lock still verifies

````bash
git add -A CLAUDE.md DECISIONS.md docs/API.md docs/PLAN.md && git commit -q -F - <<'EOF'
docs: item 10 done; the plan, decision 36 and the notes for the worker carry it

- docs/PLAN.md: item 10 is done. Item 11 gets a "From item 10" list: the
  failures are off by default and that item turns them on, Go's client resends
  a dropped request that carries Idempotency-Key, how a repeat is answered,
  and how to assert the cap. Three limits of the provider join the deferred list.
- DECISIONS.md: row 36, how the mock provider fails, with what the tests, the
  broken guards and the running stack showed.
- CLAUDE.md: the status paragraph. docs/API.md: where the provider's contract is.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -2; git status --short; make verify-spec 2>&1 | tail -2
````

<details><summary>Result (4 lines)</summary>

````text
c2ee473 docs: item 10 done; the plan, decision 36 and the notes for the worker carry it
b708999 feat(mockprovider): failures by rate, a delivery ledger, a limit and stats
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`

**Bash**: Show the export renderer's usage and the header of the previous session's page

````bash
python3 -I ai-sessions/render.py --help 2>&1 | head -30; sed -n 1,6p ai-sessions/14-approval-materialization.md | cut -c1-700; ls ai-sessions/*.md | tail -3; git log --oneline -1 main
````

<details><summary>Result (29 lines)</summary>

````text
usage: render.py [-h] [--title TITLE] [--summary SUMMARY] [--note NOTE]
                 [--redact [WORD ...]] [--selftest]
                 [export] [output]

Render a Claude Code session export as readable Markdown with personal data
removed.

positional arguments:
  export
  output

options:
  -h, --help           show this help message and exit
  --title TITLE
  --summary SUMMARY    one paragraph on what the session did
  --note NOTE          what the export does not contain, for example the final
                       commit
  --redact [WORD ...]  more private words to replace
  --selftest
# Session 14: Approval and materialization (work item 9)

Work item 9, by the TDD protocol. Stubs for campaign.Approve and campaign.Cancel with the contract in their doc comments, shown to the human with six points they decided beyond the plan and approved before anything else. The spec-writer subagent, which saw no implementation, wrote eight tests through HTTP for the plan's seven entries; all eight failed on their own assertions against the stubs, the human locked them, and they were committed alone. The implementation is one transaction: a conditional UPDATE on status and content_version that sets approved_at, and one INSERT from the compiled rule with pending or skipped by consent. A repeat answers 200, an approval that would send nothing roll

Claude Code session, 01 Dec 2026 15:56 to 01 Dec 2026 17:44 UTC. Model `claude-fable-5-2`. 3 prompts, 146 tool calls.

ai-sessions/12-content.md
ai-sessions/13-evals-model-defaults.md
ai-sessions/14-approval-materialization.md
bec0229 docs: export the approval session (work item 9)
````

</details>
