# Session 09: segment rule and audience (work item 5)

It built work item 5, the first TDD item. The contract was written as stubs, and the spec-writer subagent, which saw no implementation, wrote 19 spec tests with 199 cases from it. All of them failed on their own assertion (red, 5ece4ed), the human reviewed and locked them, and the implementation made them pass without touching them (green, fbf573e). The rule validator, the compiler, the text for the UI and the JSON Schema for Claude share one check of a condition. The audience query applies consent per channel in SQL, in a read-only transaction. A one-minute fuzz run of 13,958,034 executions found nothing, and on the seeded database the example rule matched 472 people, the same number as the cohort query. /ponytail-review found a brief with a NUL character answering 500, which was fixed with a test.

Claude Code session, 30 Nov 2026 14:26 to 30 Nov 2026 17:45 UTC. Model `claude-fable-5-2`. 2 prompts, 134 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The export was taken before the session's last message, so the closing report, this file's own commit and the merge to main are not in it. The spec-writer subagents' own transcripts are not rendered; their output is the four spec files in commit 5ece4ed. Earlier parts of the session were summarized by the app when the context filled up; the transcript holds the original turns.

---

## Prompt 1 (30 Nov 14:26 UTC)

Let's do work item 5 from docs/PLAN.md, following the session protocol.
Restate the scope before writing code.

### Claude

**Plan**

- [ ] Read item 5, protocol and existing code
- [ ] Restate scope and write the plan
- [ ] Stubs: segment types, catalog, signatures
- [ ] Spec tests from spec-writer; red; lock
- [ ] Implement validator and compiler to green
- [ ] Review, make test, docs, session export

**Bash**: Outline the plan document headings

````bash
grep -n "^#\|^Status\|^\*\*" docs/PLAN.md | head -150; wc -l docs/PLAN.md docs/CASE.md DECISIONS.md
````

<details><summary>Result (96 lines)</summary>

````text
1:# Plan
11:## How to use this file
18:## Overview
42:## Tracks and gates
51:## Session protocol
66:## TDD protocol
79:## Work items
81:### 1. Walking skeleton
83:**Goal.** Every component exists and talks to the next under `docker compose up`, with fake logic everywhere. The point is to find integration problems (Compose ordering, nginx buffering, the build pipeline) on day one.
85:**Build.**
106:**Done when.**
114:**Not in this item.** Validation, real Claude calls, consent, retries, rate limiting, styling.
116:### 2. Schema, migrations, seed
118:**Goal.** The final data model, with the invariants enforced by constraints wherever the database can do it.
120:**Build.**
139:**Tests (ordinary).**
146:**Done when.** `make reset && make up` yields a seeded database, and `make test` runs unit and integration tests.
148:**Note.** Nothing is deployed, so until submission migrations are edited in place and the database is recreated with `make reset`.
150:### 3. API contract and design brief
152:**Goal.** Give Claude Design what it needs to design against the real data and states, and fix the shapes on which frontend and backend meet.
156:**Build: `docs/API.md`.**
168:**Build: `docs/DESIGN_BRIEF.md`.**
190:**Done when.**
196:**Decided: concurrent generation uses a lease.** `POST /campaigns/{id}/content` checks the status, streams, and saves only at the end, so two tabs or a double click could each start a paid Claude call, and the slower one would fail its save or overwrite the other. A `generating` status was considered and rejected: it is a lock dressed as a business state, and a crashed or abandoned stream would leave the campaign stuck there. A lease is a lock with a timer. `docs/API.md` writes it down:
206:**Outcome.** The screens were agreed one at a time before either document was written; the reasons are in `DECISIONS.md` rows 28 to 34. Where that changed a later item, the item's text below was changed with it. `docs/API.md` ends with the list of differences from the skeleton and the item that applies each. Three things differ from the lists above: there is no `thinking` event, a rule that matches nobody does not cancel the campaign, and scheduled sending is in neither document.
208:**After this item.** You run the Claude Design session. Its share link goes into `ai-sessions/`. The handoff goes into `design/` as delivered.
210:### 4. Verification rails: spec-test lock, hook, CI
212:**Goal.** Make the red-first protocol enforceable before the first TDD 
… (cut; 96 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/CASE.md`

**Bash**: Show recent history, check main for newer commits, list package layout

````bash
git log --oneline | head -30; echo ---; git fetch origin --quiet 2>&1 | tail -2; git log --oneline HEAD..origin/main 2>/dev/null | head -20; echo "--- main local vs HEAD"; git log --oneline HEAD..main | head -20; echo ---; ls; echo ---; ls internal/* migrations .claude .claude/agents .claude/hooks; echo ---; cat spec-tests.lock 2>/dev/null | head -20
````

<details><summary>Result (82 lines)</summary>

````text
ca84150 docs: re-export the verification rails session with the re-lock follow-up
85c0ca2 docs: decision 22 records the re-lock gap, its fix and the evidence
8785f95 fix: spec-lock no longer locks a changed spec test; verify-spec names unlocked ones
ff12c95 docs: export the verification rails session to ai-sessions
fd7428a docs: item 4 done; rails proven, checksum moved to the host
ba2109a chore: verification rails: spec-test lock, guard hook, spec-writer, CI (work item 4)
ac2695f docs: export the design handoff review session to ai-sessions
e0e6f7a docs: item 13 done; handoff accepted with cuts
34c2ceb docs: Claude Design handoff in design/ (work item 13)
7f4f40e docs: export the contract and design brief session to ai-sessions
291ee01 docs: item 3 done; screen decisions recorded
3eb89a6 docs: API contract and design brief (work item 3)
38a2150 docs: export the schema and seed session to ai-sessions
8c50332 docs: item 2 done; generation lease decided for items 3 and 7
87a7e75 feat: schema, migrations, seed and integration harness (work item 2)
3326f77 docs: export the walking skeleton session to ai-sessions
5c640ff docs: item 1 done, Compose decision with measured evidence
92408e8 fix: review findings on the skeleton
6d1914c feat: walking skeleton (work item 1)
df42329 fix: render.py leaves out context summaries and cuts at a word
c9c6d29 docs: export the planning session and add the export converter
0d90a5c docs: export the tooling session to ai-sessions
2e74bc5 docs: add Ponytail rules, shorten decision log, update plan
5d09df5 Merge pull request #1 from bercats/claude/case-study-architecture-2d3d30
64c6ab6 docs: add case brief and architecture diagrams
7fe0151 docs: add work plan, agent guide and decision log
07082ef Initial commit
---
--- main local vs HEAD
---
… (cut; 82 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/campaign.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/db/dbtest.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/migrations/00001_init.sql`

**Bash**: Outline the API contract headings

````bash
grep -n "^#" docs/API.md; wc -l docs/API.md
````

<details><summary>Result (27 lines)</summary>

````text
1:# API contract
9:## Conventions
19:### Status codes
32:### Error envelope
63:### Problem
90:## The campaign
145:### Rule
153:### Audience
164:### Delivery
196:### Campaign summary
205:## State table
233:### Generation lease
244:## Endpoints
261:### GET /health
278:### POST /campaigns
287:### GET /campaigns
291:### GET /campaigns/{id}
295:### POST /campaigns/{id}/audience
313:### POST /campaigns/{id}/content
364:### POST /campaigns/{id}/content/check
373:### PUT /campaigns/{id}/content
387:### GET /campaigns/{id}/email-preview
394:### POST /campaigns/{id}/approve
407:### POST /campaigns/{id}/cancel
412:### GET /campaigns/{id}/events
427:## Differences from the skeleton
     451 docs/API.md
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/.claude/agents/spec-writer.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/Makefile`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/API.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/API.md`

**Bash**: Outline the decision log

````bash
grep -n "^## \|^### \|^| *[0-9]* *|" DECISIONS.md | cut -c1-220 | head -90
````

<details><summary>Result (36 lines)</summary>

````text
12:## Summary
33:## Smaller decisions
39:| 8 | Email: text from Claude, fixed layout | Claude returns a subject and a plain-text body. The layout is fixed and email-safe, comes from the Claude Design handoff, and is embedded as `html/template` with the text 
40:| 13 | Rate limiting | One `x/time/rate` limiter per channel, 100 per second, burst 1, in exactly one worker process. Every request waits on it, retries included. | A strict cap needs a burst of about one, and a singl
41:| 14 | Consent enforcement | In backend SQL at materialization and again at send, never in the rule. Users without consent get a `skipped` row. | The rule cannot remove a filter it never contained, and the second chec
42:| 16 | Rendering at send time | Each message is rendered at send, from the immutable approved content. | Queue rows stay narrow, materialization stays one set-based insert, and consent and length are re-checked agains
43:| 17 | Live updates and streaming transport | Generation is a POST read as a fetch stream of newline-delimited JSON, one event per line. The dashboard is an `EventSource` fed by one aggregate query per second. | A sid
44:| 18 | Data model, migrations, seed | goose, run by the one-shot `setup` service. A deterministic SQL seed of about 5,000 users with events dated relative to `now()`. Constraints carry as many invariants as the databa
45:| 23 | Scheduled sending | Optional (item 17). `send_at` on approval sets the initial `next_attempt_at`. It is in neither the design nor the contract. | The queue already refuses to claim a row before its time, so sch
46:| 24 | Content in the recipient's language | Designed, not built. `users.language`; the primary variant comes from the brief and the others are localized from it by the same content call, each with its own validation 
47:| 25 | Out of scope and known limitations | One running list in [docs/PLAN.md](docs/PLAN.md) under "Deferred and out of scope", repeated in the README at submission. The main items: no authentication, no A/B variants,
48:| 26 | Ponytail in agent sessions | The Ponytail plugin is declared in `.claude/settings.json` and runs at `full` in every session. Its ladder decides how something is built, never whether. The TDD protocol overrides 
49:| 27 | Concurrent generation | A lease: `generating_until`, claimed by a conditional UPDATE on the database clock, released at the end of the stream and fenced on save. A second generation answers 409, and so do deriv
50:| 28 | Screens follow the 
… (cut; 36 lines in total)
````

</details>

**Bash**: Find decision entries about the segment rule

````bash
grep -n -i "segment\|catalog\|item 5\|rule\b\|within_days\|read-only\|statement timeout\|fuzz\|seed" DECISIONS.md | cut -c1-260 | head -80
````

<details><summary>Result (33 lines)</summary>

````text
16:| [1](#1-two-claude-calls) | Two Claude calls | The rule as JSON without streaming, then the copy as streamed JSON. | Each output gets its own schema, validator and retry loop, and the marketer fixes the audience before any copy is written. |
18:| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and turns event checks into `EXISTS`. | LLM output is only e
20:| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the database, and the rule rendered as text with the count and sample us
41:| 14 | Consent enforcement | In backend SQL at materialization and again at send, never in the rule. Users without consent get a `skipped` row. | The rule cannot remove a filter it never contained, and the second check covers a revocation between approval a
44:| 18 | Data model, migrations, seed | goose, run by the one-shot `setup` service. A deterministic SQL seed of about 5,000 users with events dated relative to `now()`. Constraints carry as many invariants as the database can express. | Relative dates keep "t
48:| 26 | Ponytail in agent sessions | The Ponytail plugin is declared in `.claude/settings.json` and runs at `full` in every session. Its ladder decides how something is built, never whether. The TDD protocol overrides its one-small-test rule. `/ponytail-revi
50:| 28 | Screens follow the server status | The campaign page shows the step its status dictates: Audience, Messages, Delivery. There is no client-side step. Approval is a dialog over the messages, not a page, and its button carries the number of messages. | 
51:| 29 | Audience numbers are counted, not stored | Until approval every response recounts the audience from the rule. After approval it is read from the message rows. The campaign list shows no audience size. | "The last 30 days" moves, so a stored count dri
52:| 30 | Going back before sending | Edit brief works on every step before sending: it derives the audience again and discards the messages. A rule that matches nobody keeps the campaign editable and does not cancel it. | A marketer sees the copy and then wan
60:**Context.** One brief has to produce an audience rule and channel copy, and the marketer checks each.
64:- One call returning rule and copy. One round trip, but 
… (cut; 33 lines in total)
````

</details>

**Bash**: List commands, web sources and show the db and setup code

````bash
ls cmd/* web/src web internal/db docs; echo ---; cat internal/db/db.go; echo ---; sed -n 1,200p cmd/setup/*.go | head -150; echo; ls cmd/setup
````

<details><summary>Result (200 lines)</summary>

````text
cmd/api:
main.go

cmd/mockprovider:
main.go

cmd/setup:
main.go
seed.sql
setup_test.go

cmd/worker:
main.go

docs:
API.md
CASE.md
CASE.tr.md
DESIGN_BRIEF.md
PLAN.md
architecture-1 Components.drawio.png
architecture-2 Campaign flow.drawio.png
architecture-3 State machines.drawio.png
architecture.drawio

internal/db:
db.go
dbtest.go
schema_test.go

… (cut; 200 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/DECISIONS.md`

**Bash**: Show the bare page and its API client

````bash
cat web/src/api.ts; echo ----; cat web/src/CampaignPage.vue; echo ----; cat web/src/HomePage.vue | head -80; echo ----; cat web/src/api.test.ts
````

<details><summary>Result (260 lines)</summary>

````text
// Client for the skeleton API. The shapes follow the Go structs until docs/API.md fixes them.

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Campaign {
  id: number
  brief: string
  status: 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed'
  audience_count: number | null
  content: Content | null
  created_at: string
}

export interface Snapshot {
  status: Campaign['status']
  counts: Record<string, Record<string, number>> // counts[channel][status]
}

export type ContentEvent =
  | { type: 'delta'; field: keyof Content; text: string }
  | { type: 'failed'; error: string }

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api' + path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
… (cut; 260 lines in total)
````

</details>

**Bash**: Show the seed, compose file, api entry point, schema tests and CI

````bash
cat cmd/setup/seed.sql; echo ----; cat compose.yaml; echo ----; cat cmd/api/main.go; echo ---; cat internal/db/schema_test.go | head -60; echo ---; cat go.mod; echo ---; go version; cat .github/workflows/*.yml
````

<details><summary>Result (258 lines)</summary>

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
… (cut; 258 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/PLAN.md`

**Bash**: Show lock, settings, guard hook head, session exports, Dockerfile and usages to change

````bash
cat spec-tests.lock | wc -c; cat .claude/settings.json; echo ---; sed -n 1,60p .claude/hooks/spec_guard.py; echo ---; ls ai-sessions; echo ---; cat Dockerfile; echo ---; grep -rn "audience_count\|DeriveAudience\|\"error\"" --include=*.go --include=*.ts --include=*.vue . | grep -v node_modules | grep -v "^./design\|^./ai-sessions"
````

<details><summary>Result (93 lines)</summary>

````text
0
{
  "extraKnownMarketplaces": {
    "ponytail": {
      "source": {
        "source": "git",
        "url": "https://github.com/DietrichGebert/ponytail.git"
      }
    }
  },
  "enabledPlugins": {
    "ponytail@ponytail": true
  },
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": "python3 \"$CLAUDE_PROJECT_DIR/.claude/hooks/spec_guard.py\"",
            "onFailure": "block"
          }
        ]
      }
    ]
  }
}
---
"""PreToolUse hook for Edit and Write: refuse spec-tests.lock and the spec tests it lists.
… (cut; 93 lines in total)
````

</details>

**Bash**: Find the design's wording for rule text; check the export script and running containers

````bash
grep -n -i "people who\|live in\|in the last\|not applied\|unmapped\|or \(ankara\|izmir\|İzmir\)" docs/DESIGN_BRIEF.md | cut -c1-240 | head -30; echo ---; ls design | head; grep -rl -i "people who" design 2>/dev/null | head -5; echo ---; sed -n 1,30p ai-sessions/render.py; echo ---; docker ps --format '{{.Names}} {{.Ports}}' 2>&1 | head -20
````

<details><summary>Result (57 lines)</summary>

````text
52:| Part of the brief Claude could not use | not applied | unmapped |
103:- A large text area. Placeholder: "Example: Send a 30% discount reminder to people in İstanbul who added to cart in the last 30 days but didn't buy. Friendly and short."
142:2. **Who they are.** The conditions as a short list under "People who …", one line each, from `rule.conditions[].text`: "Live in İstanbul", "Added to cart in the last 30 days", "Did not purchase in the last 30 days".
144:4. **"Not applied" warning,** only when `rule.unmapped` is not empty: "Not applied: "premium kullanıcılar". This part of your brief couldn't be turned into a rule, so the audience ignores it." It warns and does not block. It sits righ
158:| A3 | Ready, with "not applied" | A2 plus the warning. |
241:3. "Going to people who", then the conditions (`rule.conditions[].text`).
242:4. The "not applied" warning again, when there is one.
252:| P3 | Ready, with "not applied" | P2 plus the warning. |
346:It means: send a 30% discount reminder to people in İstanbul who added to cart in the last 30 days and did not buy; friendly but short.
351:- Conditions: "Live in İstanbul", "Added to cart in the last 30 days", "Did not purchase in the last 30 days".
355:- "Not applied" example: "premium kullanıcılar".
418:| Awaiting approval | Thank people in Ankara and İzmir who purchased in the last 14 days, and offer 10% off their next order. | | 1 hour ago |
421:| Draft | Remind people in Antalya who haven't purchased in the last 60 days that we miss them. | | yesterday |
---
README.html
README.md
email
frames
motion.css
tokens.css
design/frames/P2.html
design/frames/P3.html
design/frames/A11.html
design/frames/A10.html
design/frames/P5.html
---
#!/usr/bin/env python3
"""Render a Claude Code session export as readable Markdown with personal data removed.

Usage:
… (cut; 57 lines in total)
````

</details>

I've read item 5, the protocol, the contract and the code it touches; now writing the plan with the scope restatement and the package contract for your review.

**Write** `~/.claude/plans/let-s-do-work-item-vast-koala-of-dee38c37-0b83-4464-b588-08af416d2142.md` (129 lines)

<details><summary>Plan file content</summary>

````markdown
# Work item 5: segment rule and audience (TDD)

## Context

Items 1 to 4 are done. The skeleton's audience is fake: `DeriveAudience` stores `{"conditions": []}`, the count is every user, and errors are `{"error": "text"}`. Item 5 makes the audience real: a rule becomes a safe query, the marketer sees what it means and whom it reaches, and the API moves to the contract's shapes. It is the first TDD item, so it also produces the first red and green commits (DECISIONS 3, 5, 22).

Today is the Monday checkpoint: items 5 and 6 are what is left of it.

## Scope, restated

**In.**

1. `internal/segment`, no I/O: rule types, the field catalog (`city` with `eq`/`in`; events `add_to_cart` and `purchase` with `did`/`did_not` and `within_days`), `Validate`, `Compile`, `Describe`, `Schema`.
2. City values are checked against the cities present in the database. The package stays pure: the caller loads them and passes them in.
3. The audience query: matched, reachable and no-consent per channel, five sample people. Read-only transaction, statement timeout, recounted on every response that carries the campaign, nothing stored.
4. `POST /campaigns/{id}/audience`: optional `{brief}`, allowed from `draft`, `audience_ready` and `content_ready` (discarding content), validated rule stored, nothing saved on error. The rule is canned (the case's example) until item 6.
5. The error envelope and problem shape everywhere; an empty or over-long brief is 422; `audience_count` goes, `rule` and `audience` arrive.
6. The bare page keeps completing the flow and shows the rule's text and the counts.

**Not in this item** (each stays as the skeleton has it, by the plan):

- Approve still queues every user. Item 9 materializes from the compiled rule with consent, red-first. Until then the audience number and the queued messages disagree.
- After approval the audience is still recounted from the rule. Item 9 reads it from the message rows.
- No Claude call, no `rule_invalid` from a real model, no `llm_*` errors (item 6). No lease, `content_version` or `lengths` (item 7). No `delivery` in the list (item 12).

## Contract (step 1: the stubs you review)

Stub bodies return zero values and an unexported `errNotImplemented`, so the spec-writer cannot reference it.

```go
package segment

const (
    MaxConditions = 10  // a rule holds 1 to MaxConditions conditions
    MinDays       = 1   // within_days, inclusive
    MaxDays       = 365
)
const ( OpEq = "eq"; OpIn = "in"; OpDid = "did"; OpDidNot = "did_not" )

// Rule is decoded from JSON with encoding/json: Claude's output, and the campaign's stored rule.
type Rule struct {
    Conditions []Condition `json:"conditions"` // all must hold
    Unmapped   []string    `json:"unmapped"`   // quotes from the brief the rule could not express
}
type Condition struct {
    Field      string `json:"field"`
    Op         string `json:"op"`
    Value      any    `json:"value"`       // string for eq; list of strings for in ([]any as decoded, or []string); nil for an event
    WithinDays *int   `json:"within_days"` // set for an event, nil for an attribute
}

// Catalog is the one table behind Validate, Compile, Describe and Schema.
var Catalog []Field // Name, Kind (Attribute|Event), Column or event type, Ops, wording

// Values holds, per attribute field, the values present in the database.
type Values map[string][]string

type Code string // unknown_field, operator_not_allowed, wrong_value_type, value_not_allowed,
                 // days_out_of_range, no_conditions, too_many_conditions (docs/API.md)
type Problem struct {
    Code      Code
    Condition int    // index into Rule.Conditions; -1 for a problem of the whole rule
    Message   string // one sentence, shown to the marketer and sent back to Claude
}
func (p Problem) Error() string

func Validate(r Rule, allowed Values) []Problem
func Compile(r Rule) (sql string, args []any, err error)
var ErrInvalid error
func Describe(c Condition) string
func Schema(allowed Values) map[string]any
```

**Validate.** Empty result means valid. Rule-level problems come first (`Condition: -1`): no conditions, or more than `MaxConditions` (conditions are still checked). Then at most one problem per condition, in condition order: the first check that fails, in this order.

1. Field not in the catalog: `unknown_field`.
2. Operator not allowed for the field: `operator_not_allowed`.
3. Wrong type: `wrong_value_type`. `eq` needs a string and nil `WithinDays`. `in` needs a non-empty list of strings and nil `WithinDays`. An event needs nil `Value` and a set `WithinDays`.
4. Attribute value not in `allowed[field]`: `value_not_allowed`. Event days outside `MinDays..MaxDays`: `days_out_of_range`.

**Compile.** Never needs database values.

- Returns `ErrInvalid` (`errors.Is`), empty text and nil args when `Validate` would report anything other than `value_not_allowed`. A value that is not in the database matches nobody.
- Otherwise the text is one SELECT returning one column, the id of every matching user, each user once.
- **The text depends only on the conditions' fields and operators.** Rules that differ only in `value` or `within_days` compile to the same text. So no value can appear in it.
- The text holds no quote, no semicolon and no comment marker. Placeholders are exactly `$1..$n` with `n == len(args)`.
- Every value is in `args`: a `string` for `eq`, one `[]string` for `in`, an `int` for `within_days`. The event type travels as an argument too.
- Meaning: `did` is at least one such event later than the database's `now()` minus N days; an event exactly N days old is outside. `did_not` is no such event. Event checks are `EXISTS` and `NOT EXISTS`. Consent is not in this query.

**Describe** returns a fragment that completes "People who …": "Live in İstanbul", "Live in Ankara or İzmir", "Added to cart in the last 30 days", "Did not purchase in the last 30 days".

**Schema** returns the JSON Schema for Claude from the catalog, with the allowed cities as an enum. Before writing it I check the structured-output schema limits with the `claude-api` skill.

```go
package campaign

type Audience struct { Matched int64; SMS, Email Reach; Sample []Person } // JSON as docs/API.md
type Reach    struct { Reachable, NoConsent int64 }
type Person   struct { FirstName, City string; SMSConsent, EmailConsent bool }

// CountAudience runs the compiled rule in a read-only transaction with a statement timeout.
// Per channel, Reachable + NoConsent = Matched. Sample: up to five matches, lowest id first, never nil.
func CountAudience(ctx context.Context, db *pgxpool.Pool, rule segment.Rule) (Audience, error)
```

## Steps

1. **Stubs.** `internal/segment/segment.go` and `internal/campaign/audience.go` as above. Nothing is wired into HTTP yet, so existing tests stay green. Commit: `feat(segment): types, catalog and stubs`.
2. **Spec tests.** Two `spec-writer` runs in parallel, each given only `go doc -all`, the item's "Spec tests" list, the case lines, the `db.Open` harness API with its fixture, and the `users`/`events` DDL.
   - `internal/segment`: unit and fuzz (no build tag), and the id-level integration tests (tag `integration`), which run `Compile`'s output against Postgres.
   - `internal/campaign`: "the consent filter is applied per channel", through `CountAudience`.
   - I run `gofmt`, `go vet` and the tests, and check each fails on an assertion: no compile error, no panic.
3. **Red: I stop here.** You review the tests, run `make spec-lock`, and the tests and the lock are committed alone: `test(segment): spec tests (red)`.
4. **Green.** Locked tests are not touched; if one looks wrong I stop and explain.
   - `segment`: catalog rows, `Validate`, `Compile`, `Describe`, `Schema`. Ordinary tests for `Describe` and `Schema`.
   - `campaign` (`campaign.go`, `audience.go`): `CountAudience` (two queries in one read-only transaction, consent counted in SQL with `FILTER`); `AllowedValues` (`SELECT DISTINCT` per catalog attribute column); `DeriveAudience(ctx, db, id, brief *string, rule)` as one conditional UPDATE over the three statuses that also clears content; `Get` scans the stored rule, attaches each condition's `text` and the audience; `List` returns summaries (`id`, `brief`, `status`, `created_at`) so it runs no audience query per row.
   - `httpapi` (`httpapi.go`): the envelope in `fail` and on 409; a JSON `problem` type; brief validation (required, 2,000 code points) on create and on audience; the audience handler with the canned example rule, validated against `AllowedValues`.
   - `web/src/api.ts`, `CampaignPage.vue`, `HomePage.vue`: new shapes, `error.message`, the rule's text and counts on the bare page.
   - `httpapi_test.go` (ordinary): a repeated audience call is now 200; from `content_ready` it discards content; 422 on an empty brief; the envelope on 404 and 409; an error saves nothing.
   - Commit: `feat(segment): validator, compiler and audience (green)`.
5. **Fuzz.** `go test -fuzz` on the host for about a minute; any crasher is committed under `testdata/fuzz`. The numbers go into DECISIONS 3.
6. **End of session.** `/ponytail-review`; `make test`; PLAN status; DECISIONS 3, 5 and 22 with test paths, red and green hashes and fuzz numbers, plus the contract choices above; `docs/API.md` (the rule's limits and day boundary, and the differences table rows item 5 applied); export to `ai-sessions/09-segment-audience.md` (I need the export zip from you); merge to `main` after checking it for parallel work, once you say so.

## Verification

- `go test ./internal/segment/...` on the host for the fast loop.
- `make test`: `verify-spec` passes with the lock unchanged since the red commit; Go unit, integration and fuzz seeds; Vitest.
- `make reset && make up`, then on the bare page: create a campaign with the case's brief, derive the audience, and compare `audience.matched` with the cohort SQL in `cmd/setup/setup_test.go` run against the dev database ("Done when"). Then finish the flow: content, approve, dashboard.
- `curl` the error paths: 404, 409 from `sending`, 422 on an empty brief, and check the envelope.
````

</details>

**ToolSearch** `select:ExitPlanMode`

**Scope of item 5, restated.** A rule becomes a safe audience query, the marketer sees what it means and whom it reaches, and the API moves to the contract's shapes.

- **In:**
  - `internal/segment` with no I/O: rule types, catalog, `Validate`, `Compile`, `Describe`, `Schema`.
  - City values checked against the database, loaded by the caller and passed in.
  - The audience query: matched, reachable and no-consent per channel, five sample people, in a read-only transaction with a statement timeout.
  - `POST /campaigns/{id}/audience` from `draft`, `audience_ready` and `content_ready`, with an optional brief and a canned rule until item 6.
  - The error envelope and problem shape; 422 on an empty or over-long brief.
  - The bare page still completes the flow.
- **Not in:**
  - Approve still queues every user until item 9, so the audience number and the queued messages will disagree until then.
  - After approval the audience is still recounted from the rule (item 9).
  - No Claude call (item 6), no lease or `content_version` (item 7).

The plan holds the package contract. The spec tests will freeze these choices, so they are the ones to check:

- **`Validate` reports at most one problem per condition**, the first failing check in a fixed order, plus rule-level problems. Every broken condition is still reported together.
- **`Compile` returns a whole SELECT of matching user ids whose text depends only on fields and operators.** Every value, including the event type and the day count, is an argument, so the text has no literal at all.
- **Limits:** 1 to 10 conditions, `within_days` 1 to 365.
- **Day boundary:** a rolling window on the database clock; an event exactly N days old is outside.
- **`Compile` does not check city membership.** A city that is not in the database matches nobody; only `Validate` refuses it.

The session stops once at red: you review the spec tests and run `make spec-lock`, which is human only. At the end I need the session export zip from you, and I merge to `main` only once you say so.

Skipped: I did not use a Plan subagent, since the item is specified closely enough to design inline. Not checked yet: the structured-output schema limits for `Schema`, which I look up before writing it.

**Plan submitted for approval**

**The user approved the plan.**

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/segment.go` (180 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/audience.go` (47 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 5 | Segment rule and audience | yes | M | todo |
````

With:

````text
| 5 | Segment rule and audience | yes | M | in progress |
````

</details>

Stubs are written; checking they build and that `go doc` shows the contract the spec-writer will get.

**Bash**: Format check, build, vet, and print the exported contract of both packages

````bash
gofmt -l internal/ ; go build ./... && go vet ./internal/segment/ ./internal/campaign/ && go doc -all ./internal/segment > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/segment.doc.txt" && go doc -all ./internal/campaign > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/campaign.doc.txt" && cat "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/segment.doc.txt" && echo ======= && grep -n -A14 "CountAudience\|^type Audience\|^type Reach\|^type Person" "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/campaign.doc.txt" | head -90
````

<details><summary>Result (236 lines)</summary>

````text
package segment // import "github.com/bercats/smart-campaign-composer/internal/segment"

Package segment turns a segment rule into an audience query. It does no I/O.

A rule is data that came from Claude. Nothing in it ever becomes SQL text:
a field name is only a key into the catalog, and every value travels as a query
argument.

CONSTANTS

const (
	// MaxConditions is the most conditions a rule may hold. The least is one.
	MaxConditions = 10
	// MinDays and MaxDays bound an event condition's WithinDays, both inclusive.
	MinDays = 1
	MaxDays = 365
)
const (
	OpEq     = "eq"      // the user's value equals Value
	OpIn     = "in"      // the user's value is one of the list in Value
	OpDid    = "did"     // the user has at least one such event in the last WithinDays days
	OpDidNot = "did_not" // the user has no such event in the last WithinDays days
)
    The operators. Attribute fields take OpEq and OpIn, event fields take OpDid
    and OpDidNot.


VARIABLES

var Catalog = []Field{
… (cut; 236 lines in total)
````

</details>

**Bash**: Commit the stubs and confirm the packages still test clean

````bash
git add internal/segment/segment.go internal/campaign/audience.go docs/PLAN.md && git commit -q -m "feat(segment): types, catalog and stubs

Step 1 of the TDD protocol for work item 5. The doc comments in
internal/segment and on campaign.CountAudience are the contract the spec
tests are written from. Bodies return zero values and an unexported
not-implemented error; nothing is wired into HTTP yet.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>" && git log --oneline | head -1 && go test ./internal/segment/ ./internal/campaign/ 2>&1 | tail -3
````

<details><summary>Result (3 lines)</summary>

````text
e48449a feat(segment): types, catalog and stubs
?   	github.com/bercats/smart-campaign-composer/internal/segment	[no test files]
?   	github.com/bercats/smart-campaign-composer/internal/campaign	[no test files]
````

</details>

**Agent** (spec-writer): Spec tests for internal/segment

<details><summary>Prompt</summary>

````text
Write the spec tests for the Go package `segment` of the Smart Campaign Composer (work item 5, "Segment rule and audience").

## Where to write

Directory (absolute): `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/`

Write exactly these three files there, all `package segment_test`:

1. `segment_spec_test.go` — the unit entries. No build tag.
2. `fuzz_spec_test.go` — the fuzz entry. No build tag.
3. `query_spec_test.go` — the integration entries. First line `//go:build integration`.

Module path: `github.com/bercats/smart-campaign-composer`. The package's import path is `github.com/bercats/smart-campaign-composer/internal/segment`. Go 1.27. Standard library `testing` only, plus `github.com/jackc/pgx/v5` and the harness below in the integration file.

## The "Spec tests" list of the work item (verbatim)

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

**Your scope is every entry except "The consent filter is applied per channel".** That one belongs to another package (`campaign`) and another run writes it. Consent is not part of a rule and not part of this package's query, so do not test consent here.

## Relevant lines of the case (docs/CASE.md)

- Example brief: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun." (Send a 30% discount reminder to users in Istanbul who added items to their cart in the last 30 days but did not purchase. Friendly but short.) As a rule: city eq "İstanbul", add_to_cart did within 30 days, purchase did_not within 30 days.
- "The segment rule produced by Claude is validated in the backend; LLM output is never executed directly as SQL."
- "Claude's output must be structured (JSON) and checked in the backend."

## The contract: `go doc -all ./internal/segment`

```
package segment // import "github.com/bercats/smart-campaign-composer/internal/segment"

Package segment turns a segment rule into an audience query. It does no I/O.

A rule is data that came from Claude. Nothing in it ever becomes SQL text:
a field name is only a key into the catalog, and every value travels as a query
argument.

CONSTANTS

const (
	// MaxConditions is the most conditions a rule may hold. The least is one.
	MaxConditions = 10
	// MinDays and MaxDays bound an event condition's WithinDays, both inclusive.
	MinDays = 1
	MaxDays = 365
)
const (
	OpEq     = "eq"      // the user's value equals Value
	OpIn     = "in"      // the user's value is one of the list in Value
	OpDid    = "did"     // the user has at least one such event in the last WithinDays days
	OpDidNot = "did_not" // the user has no such event in the last WithinDays days
)
    The operators. Attribute fields take OpEq and OpIn, event fields take OpDid
    and OpDidNot.


VARIABLES

var Catalog = []Field{
	{Name: "city", Kind: Attribute, Column: "city", Ops: []string{OpEq, OpIn}, says: "Live in"},
	{Name: "add_to_cart", Kind: Event, Ops: []string{OpDid, OpDidNot}, says: "Added to cart", saysNot: "Did not add to cart"},
	{Name: "purchase", Kind: Event, Ops: []string{OpDid, OpDidNot}, says: "Purchased", saysNot: "Did not purchase"},
}
    Catalog is the one table behind Validate, Compile, Describe and Schema:
    every field a rule may name. A field is added only when a brief needs it.

var ErrInvalid = errors.New("segment: the rule is not valid")
    ErrInvalid is returned by Compile for a rule it refuses.


FUNCTIONS

func Compile(r Rule) (sql string, args []any, err error)
    Compile turns a rule into a query for the ids of the users it matches.
    It needs no database values.

    It refuses a rule for which Validate would report any problem other than
    ValueNotAllowed: it returns an empty text, nil args and an error for which
    errors.Is(err, ErrInvalid) holds. A value that is not in the database is not
    refused here. It matches nobody.

    Otherwise the error is nil, and:

      - The text is a single SELECT statement that returns one bigint column:
        the id of every user for whom all conditions hold. A user is returned
        once, however many of their events match. The order of the rows is not
        defined.
      - The text depends only on the Field and Op of each condition, in order.
        Two rules that differ only in Value or WithinDays compile to the same
        text, so no value of a rule can be part of it.
      - The text holds no quote character (' or "), no semicolon and no comment
        marker (-- or /*). It refers to arguments as $1 to $n without a gap,
        where n is len(args).
      - Every value of the rule is in args: a string for the Value of OpEq,
        one []string holding the whole list for OpIn, an int for WithinDays.
        args holds more than the rule's values: the events.type of an event
        condition is an argument too.

    What a condition means:

      - OpEq: the user's column equals Value.
      - OpIn: the user's column equals one element of the list.
      - OpDid: the user has at least one event of the field's type that occurred
        later than the database's now() minus WithinDays days. An event that is
        exactly that old, or older, is outside.
      - OpDidNot: the user has no such event. A user with no events at all
        matches.

    Consent is not part of a rule and not part of this query. The caller applies
    it.

func Describe(c Condition) string
    Describe returns the condition as a sentence fragment that completes "People
    who …": "Live in İstanbul", "Live in Ankara or İzmir", "Added to cart in
    the last 30 days", "Did not purchase in the last 30 days". For a condition
    Compile would refuse it returns "".

func Schema(allowed Values) map[string]any
    Schema returns the JSON Schema of a Rule for Claude's structured output,
    generated from the catalog, with allowed as the values each Attribute field
    can take.


TYPES

type Code string
    Code names the check a Problem failed. The values are the problem codes of
    docs/API.md.

const (
	UnknownField       Code = "unknown_field"
	OperatorNotAllowed Code = "operator_not_allowed"
	WrongValueType     Code = "wrong_value_type"
	ValueNotAllowed    Code = "value_not_allowed"
	DaysOutOfRange     Code = "days_out_of_range"
	NoConditions       Code = "no_conditions"
	TooManyConditions  Code = "too_many_conditions"
)
type Condition struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	// Value is a string for OpEq, a list of strings for OpIn, and nil for an event field.
	// A list is a []any whose elements are all strings, which is what encoding/json decodes,
	// or a []string.
	Value any `json:"value"`
	// WithinDays is set for an event field and nil for an attribute field.
	WithinDays *int `json:"within_days"`
}
    Condition is one check on one catalog field.

type Field struct {
	Name string // the name a rule uses; for an Event it is also the events.type value
	Kind Kind
	// Column is the users column of an Attribute. It is empty for an Event.
	Column string
	Ops    []string // the operators a rule may use with this field

	// Has unexported fields.
}
    Field is one row of the catalog.

type Kind int
    Kind says what a catalog field is about.

const (
	// Attribute is a column of users, compared with OpEq or OpIn.
	Attribute Kind = iota
	// Event is a type of event, checked with OpDid or OpDidNot over a number of days.
	Event
)
type Problem struct {
	Code Code
	// Condition is the index into Rule.Conditions, or -1 for a problem of the whole rule.
	Condition int
	// Message is one English sentence that says what is wrong and what is allowed. It is
	// shown to the marketer and sent back to Claude as feedback. It is never empty.
	Message string
}
    Problem is one reason a rule is refused.

func Validate(r Rule, allowed Values) []Problem
    Validate returns every problem of the rule. An empty result means the rule
    is valid.

    Problems of the whole rule come first, with Condition -1:

      - NoConditions: the rule has no condition. It would mean everyone.
      - TooManyConditions: the rule has more than MaxConditions conditions.
        The conditions are still checked.

    Then at most one problem per condition, in the order of the conditions.
    A condition's problem is the first of these checks that fails:

     1. UnknownField: Field is not the Name of a Catalog field.
     2. OperatorNotAllowed: Op is not among the field's Ops.
     3. WrongValueType: Value or WithinDays has the wrong type for the operator.
        OpEq needs a string Value and a nil WithinDays.
        OpIn needs a Value that is a list of one or more strings, and a nil WithinDays.
        OpDid and OpDidNot need a nil Value and a WithinDays that is set.
     4. ValueNotAllowed, for an Attribute field: the Value of OpEq, or any
        element of the list of OpIn, is not in allowed[Field]. Values are
        compared exactly. A field with no entry in allowed allows no value.
        DaysOutOfRange, for an Event field: WithinDays is below MinDays or above
        MaxDays.

func (p Problem) Error() string

type Rule struct {
	Conditions []Condition `json:"conditions"`
	// Unmapped quotes the parts of the brief the rule could not express. It is shown to the
	// marketer as a warning and has no effect on Validate or Compile.
	Unmapped []string `json:"unmapped"`
}
    Rule is a segment: the users for whom every condition holds. It is decoded
    from JSON with encoding/json, both as Claude's output and as a campaign's
    stored rule.

type Values map[string][]string
    Values holds, for each Attribute field name, the values present in the
    database. The package does no I/O, so the caller loads them.
```

## What the stubs return today

The tests must fail on their own assertion against these stubs, with no compile error and no panic:

- `Validate` returns `nil` (no problems) for every rule.
- `Compile` returns `"", nil, <an unexported error>` for every rule. That error is not `ErrInvalid`.
- `Describe` returns `""`, `Schema` returns `nil`.

So a test that only asserts "Validate reports no problem" would pass against the stub. A valid-rule test must also assert that `Compile` succeeds. The unexported stub error does not exist after the implementation; never refer to it.

`Describe` and `Schema` are not in the "Spec tests" list. Do not test them.

## Test harness for the integration file

`github.com/bercats/smart-campaign-composer/internal/db` (only under the build tag `integration`):

```go
// Open returns a pool on TEST_DATABASE_URL with empty tables and the fixture loaded.
// Every call truncates the tables, restarts the ids and loads the fixture again.
// Every caller shares one database: tests must not use t.Parallel.
func Open(t *testing.T) *pgxpool.Pool
```

It fails the test itself when the database is missing, and closes the pool at cleanup. The pool is a `*pgxpool.Pool` from `github.com/jackc/pgx/v5/pgxpool`: `pool.Query(ctx, sql, args...)`, `pool.Exec(ctx, sql, args...)`. `pgx.CollectRows(rows, pgx.RowTo[int64])` collects a one-column result.

The two tables a rule reads:

```sql
CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name    text NOT NULL,
    email         text NOT NULL UNIQUE,
    phone         text NOT NULL UNIQUE,
    city          text NOT NULL,
    sms_consent   boolean NOT NULL,
    email_consent boolean NOT NULL
);
CREATE TABLE events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users (id),
    type        text NOT NULL CHECK (type IN ('product_view', 'add_to_cart', 'purchase')),
    occurred_at timestamptz NOT NULL
);
```

The fixture `Open` loads, exactly. The users get ids 1 to 6 in this order:

```sql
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
    (3, 'add_to_cart', now() - interval '29 days'),
    (4, 'add_to_cart', now() - interval '5 days'),
    (4, 'purchase',    now() - interval '4 days'),
    (5, 'add_to_cart', now() - interval '2 days'),
    (6, 'product_view', now() - interval '1 day');
```

The fixture's `now()` is the moment `Open` ran. The compiled query's `now()` is the moment the query runs, which is later. A test may add its own users and events with `pool.Exec` after `Open`; for the day boundary, prefer events placed clearly on each side of it (for example an hour inside and an hour outside) over an event at the exact instant. Run the text and args that `Compile` returns directly: `pool.Query(ctx, sql, args...)`. Compare ids as sets, since the row order is not defined, and also check that no id is returned twice.
````

</details>

<details><summary>Result (6 lines)</summary>

````text
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a920fd1baacd5ac22 (internal ID - do not mention to user. Use SendMessage with to: 'a920fd1baacd5ac22', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/tasks/a920fd1baacd5ac22.output
Do NOT Read or tail this file via the shell tool — it is the full subagent JSONL transcript and reading it will overflow your context. If the user asks for progress, say the agent is still running; you'll get a completion notification.
````

</details>

**Agent** (spec-writer): Spec test for campaign.CountAudience

<details><summary>Prompt</summary>

````text
Write one spec test file for the Go package `campaign` of the Smart Campaign Composer (work item 5, "Segment rule and audience").

## Where to write

Directory (absolute): `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/`

Write exactly one file there: `audience_spec_test.go`, `package campaign_test`, first line `//go:build integration`.

Module path: `github.com/bercats/smart-campaign-composer`. Import paths: `github.com/bercats/smart-campaign-composer/internal/campaign`, `github.com/bercats/smart-campaign-composer/internal/segment`, `github.com/bercats/smart-campaign-composer/internal/db`. Go 1.27. Standard library `testing` only, plus those.

## The "Spec tests" list of the work item (verbatim)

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

**Your scope is one entry: "The consent filter is applied per channel."** It is tested through `campaign.CountAudience`. Every other entry belongs to package `segment` and another run writes it; do not cover them here.

## Relevant lines of the case (docs/CASE.md)

- "A user without consent for a channel never receives a message on that channel."
- Step 1 of the flow: "Audience is derived: Claude produces a segment rule from the brief, the UI shows how many people it will reach."
- Example brief: send a 30% discount reminder to users in İstanbul who added items to their cart in the last 30 days but did not purchase. As a rule: city eq "İstanbul", add_to_cart did within 30 days, purchase did_not within 30 days.

## The contract: the part of `go doc -all ./internal/campaign` this entry needs

```
type Audience struct {
	Matched int64 `json:"matched"` // users the rule matches, with or without consent
	SMS     Reach `json:"sms"`
	Email   Reach `json:"email"`
	// Sample holds up to five matched users, lowest id first. It is empty, never nil, when
	// nobody matches.
	Sample []Person `json:"sample"`
}
    Audience is who a rule matches and whom each channel can reach after
    consent.

func CountAudience(ctx context.Context, db *pgxpool.Pool, rule segment.Rule) (Audience, error)
    CountAudience counts the users the rule matches, as they are in the database
    now. Nothing is stored. Consent is applied here, per channel, and never by
    the rule: a matched user without SMS consent counts in SMS.NoConsent and can
    still count in Email.Reachable.

    The rule is compiled with segment.Compile and run in a read-only transaction
    with a statement timeout. A rule that segment.Compile refuses returns its
    error, for which errors.Is(err, segment.ErrInvalid) holds.

type Person struct {
	FirstName    string `json:"first_name"`
	City         string `json:"city"`
	SMSConsent   bool   `json:"sms_consent"`
	EmailConsent bool   `json:"email_consent"`
}
    Person is one sample user. It carries no email address and no phone number.

type Reach struct {
	Reachable int64 `json:"reachable"`  // matched users who consented to this channel
	NoConsent int64 `json:"no_consent"` // matched users who did not
}
    Reach splits the matched users by their consent for one channel: Reachable +
    NoConsent = Matched.
```

## The part of `go doc -all ./internal/segment` you need to build a rule

```
const (
	OpEq     = "eq"      // the user's value equals Value
	OpIn     = "in"      // the user's value is one of the list in Value
	OpDid    = "did"     // the user has at least one such event in the last WithinDays days
	OpDidNot = "did_not" // the user has no such event in the last WithinDays days
)
    The operators. Attribute fields take OpEq and OpIn, event fields take OpDid
    and OpDidNot.

var Catalog = []Field{
	{Name: "city", Kind: Attribute, Column: "city", Ops: []string{OpEq, OpIn}, ...},
	{Name: "add_to_cart", Kind: Event, Ops: []string{OpDid, OpDidNot}, ...},
	{Name: "purchase", Kind: Event, Ops: []string{OpDid, OpDidNot}, ...},
}

var ErrInvalid = errors.New("segment: the rule is not valid")
    ErrInvalid is returned by Compile for a rule it refuses.

type Rule struct {
	Conditions []Condition `json:"conditions"`
	// Unmapped quotes the parts of the brief the rule could not express. It has no effect
	// on Validate or Compile.
	Unmapped []string `json:"unmapped"`
}
    Rule is a segment: the users for whom every condition holds.

type Condition struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	// Value is a string for OpEq, a list of strings for OpIn, and nil for an event field.
	// A list is a []any whose elements are all strings, which is what encoding/json decodes,
	// or a []string.
	Value any `json:"value"`
	// WithinDays is set for an event field and nil for an attribute field.
	WithinDays *int `json:"within_days"`
}
    Condition is one check on one catalog field.

What a condition means (from Compile's contract):
  - OpEq: the user's column equals Value.
  - OpIn: the user's column equals one element of the list.
  - OpDid: the user has at least one event of the field's type that occurred later than the
    database's now() minus WithinDays days. An event that is exactly that old, or older, is outside.
  - OpDidNot: the user has no such event. A user with no events at all matches.
  Consent is not part of a rule and not part of the compiled query. The caller applies it.
```

## What the stub returns today

`CountAudience` returns `Audience{}` (all zeros, nil `Sample`) and an unexported error for every rule. Every test must fail on its own assertion against that, with no compile error and no panic: check the error first with `t.Fatalf`. Never refer to the unexported error; it does not exist after the implementation.

## Test harness

`github.com/bercats/smart-campaign-composer/internal/db` (only under the build tag `integration`):

```go
// Open returns a pool on TEST_DATABASE_URL with empty tables and the fixture loaded.
// Every call truncates the tables, restarts the ids and loads the fixture again.
// Every caller shares one database: tests must not use t.Parallel.
func Open(t *testing.T) *pgxpool.Pool
```

It fails the test itself when the database is missing, and closes the pool at cleanup. The pool is a `*pgxpool.Pool` from `github.com/jackc/pgx/v5/pgxpool`; `pool.Exec(ctx, sql, args...)` lets a test add its own rows after `Open`.

The two tables a rule reads:

```sql
CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name    text NOT NULL,
    email         text NOT NULL UNIQUE,
    phone         text NOT NULL UNIQUE,
    city          text NOT NULL,
    sms_consent   boolean NOT NULL,
    email_consent boolean NOT NULL
);
CREATE TABLE events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users (id),
    type        text NOT NULL CHECK (type IN ('product_view', 'add_to_cart', 'purchase')),
    occurred_at timestamptz NOT NULL
);
```

The fixture `Open` loads, exactly. The users get ids 1 to 6 in this order:

```sql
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
    (3, 'add_to_cart', now() - interval '29 days'),
    (4, 'add_to_cart', now() - interval '5 days'),
    (4, 'purchase',    now() - interval '4 days'),
    (5, 'add_to_cart', now() - interval '2 days'),
    (6, 'product_view', now() - interval '1 day');
```
````

</details>

<details><summary>Result (6 lines)</summary>

````text
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a799ebd4f0cc64624 (internal ID - do not mention to user. Use SendMessage with to: 'a799ebd4f0cc64624', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/tasks/a799ebd4f0cc64624.output
Do NOT Read or tail this file via the shell tool — it is the full subagent JSONL transcript and reading it will overflow your context. If the user asks for progress, say the agent is still running; you'll get a completion notification.
````

</details>

Both spec-writer runs are going in the background. While they write, I'm checking Docker for the red run and starting the error envelope, which is ordinary code outside the TDD part.

**Bash**: Check whether Docker is running and what holds port 8080

````bash
docker info --format '{{.ServerVersion}}' 2>&1 | head -2; docker ps --format '{{.Names}}\t{{.Ports}}' 2>&1 | head
````

<details><summary>Result (1 lines)</summary>

````text
29.8.2
````

</details>

**Bash**: Apply the error envelope and brief validation to the HTTP layer and the page's client

````bash
python3 - <<'EOF'
import re, pathlib
p = pathlib.Path("internal/httpapi/httpapi.go")
s = p.read_text()

s = s.replace('''import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
… (cut; 160 lines in total)
````

<details><summary>Result (3 lines)</summary>

````text
internal/httpapi/httpapi.go | 94 ++++++++++++++++++++++++++++++++++++---------
 web/src/api.ts              |  2 +-
 2 files changed, 76 insertions(+), 20 deletions(-)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
// The skeleton's status changes: a repeat answers 409 and writes nothing.
````

With:

````text
// envelope is the error body of docs/API.md.
type envelope struct {
	Error struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Problems []struct {
			Field  *string `json:"field"`
			Code   string  `json:"code"`
			Limit  *int    `json:"limit"`
			Actual *int    `json:"actual"`
		} `json:"problems"`
	} `json:"error"`
… (cut; 79 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
import (
	"context"
	"net/http"
````

With:

````text
import (
	"context"
	"encoding/json"
	"net/http"
````

</details>

**Bash**: Vet the new test and see whether the spec files have arrived

````bash
gofmt -l internal/ ; go vet -tags integration ./internal/httpapi/ && ls internal/segment internal/campaign
````

<details><summary>Result (6 lines)</summary>

````text
internal/campaign:
audience.go
campaign.go

internal/segment:
segment.go
````

</details>

Still waiting on the two spec-writer runs. Meanwhile I'm running the HTTP tests for the new error envelope against the throwaway Postgres.

**Bash**: Run the HTTP integration tests in the test container

````bash
docker compose run --rm --build go-test go test -tags integration -p 1 ./internal/httpapi/... 2>&1 | tail -25; status=$?; docker compose rm --stop --force test-db >/dev/null 2>&1; exit $status
````

<details><summary>Result (27 lines, error)</summary>

````text
Exit code 1

#11 [build 6/6] RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...
#11 DONE 5.5s

#12 exporting to image
#12 exporting layers
#12 exporting layers 3.8s done
#12 exporting manifest sha256:0a61b25c17593693f61d1721552dee4d26a82b18abedfd39bc896d2b711bf064
#12 exporting manifest sha256:0a61b25c17593693f61d1721552dee4d26a82b18abedfd39bc896d2b711bf064 0.0s done
#12 exporting config sha256:bcee79d851aca3368965d595e91727807c6ccc83642e4bebb9539042b098a784 0.0s done
#12 exporting attestation manifest sha256:52e147988a345a762bbc0a0320d27d993c19e7205ee2453214280de29c739466 0.0s done
#12 exporting manifest list sha256:74c1a10e06a861ba3aa151fd795cbb9c94616ca4f765a9370e682291c77884c8 0.0s done
#12 naming to docker.io/library/work-item-5-plan-8382bd-go-test:latest done
#12 unpacking to docker.io/library/work-item-5-plan-8382bd-go-test:latest
#12 unpacking to docker.io/library/work-item-5-plan-8382bd-go-test:latest 0.6s done
#12 DONE 4.5s

#13 resolving provenance for metadata file
#13 DONE 0.0s
 Image work-item-5-plan-8382bd-go-test Built 
 Container work-item-5-plan-8382bd-test-db-1 Waiting 
 Container work-item-5-plan-8382bd-test-db-1 Healthy 
 Container work-item-5-plan-8382bd-go-test-run-ae20ad1d6cf6 Creating 
 Container work-item-5-plan-8382bd-go-test-run-ae20ad1d6cf6 Created 
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.038s
(eval):1: read-only variable: status
````

</details>

**Bash**: Remove the test database container, commit the envelope, and look for the spec files

````bash
docker compose rm --stop --force test-db 2>&1 | tail -1; docker ps --format '{{.Names}}'; git add internal/httpapi web/src/api.ts && git commit -q -m "feat(httpapi): error envelope and brief validation

Errors answer with the envelope of docs/API.md: error.code, error.message,
error.problems and the current campaign on a 409. An empty brief is 422
validation_failed instead of 400, and a brief is limited to 2,000 code
points. The bare page reads error.message.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>" && git log --oneline | head -2; ls internal/segment internal/campaign
````

<details><summary>Result (9 lines)</summary>

````text
Container work-item-5-plan-8382bd-test-db-1 Removed 
9f38c99 feat(httpapi): error envelope and brief validation
e48449a feat(segment): types, catalog and stubs
internal/campaign:
audience.go
campaign.go

internal/segment:
segment.go
````

</details>

**Skill** `claude-api`

**Bash**: Find the structured-output schema limits in the API skill; check for spec files

````bash
cd /private/tmp/claude-501/bundled-skills/2.1.330/7b0006c5077920c98189e1ef01411ea0/claude-api && grep -n -i "structured output\|json_schema\|additionalProperties\|anyOf\|minimum\|minItems\|not supported\|limitation" shared/tool-use-concepts.md | cut -c1-220 | head -50; echo ----; grep -n -i "structured\|json_schema\|OutputConfig\|Format" go/claude-api/tool-use.md | cut -c1-200 | head -40; ls internal 2>/dev/null; cd - >/dev/null; ls internal/segment internal/campaign
````

<details><summary>Result (17 lines)</summary>

````text
106:**Claude Fable 5.2, Claude Mythos 5.2, Claude Fable 5.1, Claude Mythos 5.1, Claude Opus 5.5, and Claude Sonnet 5.5 reject forced tool use:** `{"type": "any"}` and `{"type": "tool", "name": ...}` return a 400 there (`
531:## Structured Outputs
533:Structured outputs constrain Claude's responses to follow a specific JSON schema, guaranteeing valid, parseable output. This is not a separate tool - it enhances the Messages API response format and/or tool parameter
540:**Supported models:** Claude Fable 5, Claude Mythos 5, Claude Fable 5.1, Claude Mythos 5.1, Claude Fable 5.2, Claude Mythos 5.2, Claude Opus 5.5, Claude Opus 5, Claude Opus 4.8, Claude Sonnet 5.5, Claude Sonnet 5, Cl
544:### JSON Schema Limitations
549:- `enum`, `const`, `anyOf`, `allOf`, `$ref`/`$def`
551:- `additionalProperties: false` (required for all objects)
553:**Not supported:**
556:- Numerical constraints (`minimum`, `maximum`, `multipleOf`)
559:- `additionalProperties` set to anything other than `false`
----
internal/campaign:
audience.go
campaign.go

internal/segment:
segment.go
````

</details>

**Read** `/private/tmp/claude-501/bundled-skills/2.1.330/7b0006c5077920c98189e1ef01411ea0/claude-api/shared/tool-use-concepts.md`

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/segment_test.go` (114 lines)

**Bash**: Vet the ordinary tests and look for the spec files

````bash
gofmt -l internal/; go vet ./internal/segment/ && ls internal/segment internal/campaign
````

<details><summary>Result (7 lines)</summary>

````text
internal/campaign:
audience.go
campaign.go

internal/segment:
segment.go
segment_test.go
````

</details>

Waiting on the two spec-writer runs; nothing else can move until their tests exist and have been seen failing. I've used the wait to write the ordinary tests for `Describe` and `Schema`.

**ToolSearch** `select:Monitor`

Both spec-writer runs are still working. Stubs (`e48449a`) and the error envelope (`9f38c99`) are committed; I'll run the spec tests against the stubs as soon as they land, then stop for your review and `make spec-lock`.

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/audience_spec_test.go`

**Bash**: Format-check and vet the campaign spec test; look for the segment spec files

````bash
gofmt -l internal/campaign; go vet -tags integration ./internal/campaign/ && echo VET_OK; ls internal/segment
````

<details><summary>Result (3 lines)</summary>

````text
VET_OK
segment.go
segment_test.go
````

</details>

**Bash**: Check that the fixture and the spec test spell the Turkish names with the same bytes

````bash
python3 - <<'EOF'
import unicodedata, pathlib
for f in ["internal/db/dbtest.go", "internal/campaign/audience_spec_test.go", "cmd/setup/seed.sql"]:
    s = pathlib.Path(f).read_text()
    print(f, "NFC" if unicodedata.normalize("NFC", s) == s else "NOT NFC", "İstanbul" in s, "İstanbul" in s)
EOF
ls internal/segment
````

<details><summary>Result (5 lines)</summary>

````text
internal/db/dbtest.go NFC True False
internal/campaign/audience_spec_test.go NFC True False
cmd/setup/seed.sql NFC True False
segment.go
segment_test.go
````

</details>

**Bash**: Run the campaign spec test against the stub in the test container

````bash
docker compose run --rm --build go-test go test -tags integration -p 1 ./internal/campaign/... 2>&1 | grep -v "^#\| Container \| Image " | tail -60; docker compose rm --stop --force test-db >/dev/null 2>&1; ls internal/segment
````

<details><summary>Result (51 lines)</summary>

````text
--- FAIL: TestCountAudienceAppliesConsentPerChannel (0.10s)
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/the_brief's_rule:_SMS_and_email_each_reach_two_of_the_three_matched_users,_and_not_the_same_two (0.02s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/only_matched_users_are_split:_Elif_and_Zeynep_are_outside_the_rule_and_in_no_count (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/a_matched_user_with_both_consents_is_reachable_on_both_channels (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/a_matched_user_with_no_consent_is_still_matched,_and_reachable_on_neither_channel (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/a_user_without_consent_for_both_channels_counts_once_in_Matched (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/nobody_matches:_every_count_is_zero (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/SMS_consent_only:_reachable_by_SMS,_no_consent_for_email (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/email_consent_only:_reachable_by_email,_no_consent_for_SMS (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/withdrawing_SMS_consent_moves_the_user_to_SMS.NoConsent_and_leaves_email_alone (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/withdrawing_email_consent_moves_the_user_to_Email.NoConsent_and_leaves_SMS_alone (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/nobody_consents_to_SMS:_SMS_reaches_no_one,_Matched_and_email_are_unchanged (0.01s)
        audience_spec_test.go:189: CountAudience: campaign: not implemented
    --- FAIL: TestCountAudienceAppliesConsentPerChannel/nobody_consents_to_email:_email_reaches_no_one,
… (cut; 51 lines in total)
````

</details>

The `campaign` spec test is in: 3 tests, 21 cases, formatted and vet-clean, and every case fails on its own assertion against the stub with no panic. I checked each expected count against the fixture by hand and they are right.

The `segment` spec-writer run is still going. When it lands I'll do the same red run and then hand both over for your review and `make spec-lock`.

**Bash**: Format-check and vet the three segment spec files

````bash
wc -l internal/segment/*_spec_test.go; gofmt -l internal/segment; go vet ./internal/segment/ && echo VET_UNIT_OK; go vet -tags integration ./internal/segment/ && echo VET_INT_OK
````

<details><summary>Result (6 lines)</summary>

````text
116 internal/segment/fuzz_spec_test.go
     321 internal/segment/query_spec_test.go
     598 internal/segment/segment_spec_test.go
    1035 total
VET_UNIT_OK
VET_INT_OK
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/segment_spec_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/fuzz_spec_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/query_spec_test.go`

**Bash**: Run the unit and fuzz spec tests against the stubs and count which fail

````bash
go test -json ./internal/segment/ 2>/dev/null > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/red-unit.json"; python3 - <<'EOF'
import json, collections
p = "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/red-unit.json"
res = {}; out = collections.defaultdict(list)
for line in open(p):
    try: e = json.loads(line)
    except Exception: print("NONJSON", line[:200]); continue
    t = e.get("Test")
    if e["Action"] == "output" and t: out[t].append(e["Output"])
    if e["Action"] == "output" and not t and ("panic" in e["Output"] or "build failed" in e["Output"]): print("PKG:", e["Output"].strip())
    if t and e["Action"] in ("pass", "fail", "skip"): res[t] = e["Action"]
top = {t: a for t, a in res.items() if "/" not in t}
leaf = {t: a for t, a in res.items() if not any(o.startswith(t + "/") for o in res)}
print("top-level:", collections.Counter(top.values()))
for t, a in sorted(top.items()): print("  ", a, t)
… (cut; 19 lines in total)
````

<details><summary>Result (18 lines)</summary>

````text
top-level: Counter({'fail': 14})
   fail FuzzRuleIsRefusedOrCompiles
   fail TestCompileHostileStringsStayInArgs
   fail TestCompileNoValueAppearsInTheText
   fail TestCompilePlaceholderCountEqualsArgumentCount
   fail TestCompileTextDependsOnlyOnFieldAndOp
   fail TestDescribe
   fail TestHostileFieldAndOperatorAreRefused
   fail TestRuleDecodedFromJSONCompiles
   fail TestSchemaFitsStructuredOutputs
   fail TestValidRulesCompile
   fail TestValidateFieldWithoutAllowedValuesAllowsNoValue
   fail TestValidateRejectsACondition
   fail TestValidateRejectsARule
   fail TestValidateRejectsAValueOutsideTheAllowedSet
leaf cases: Counter({'fail': 134})
passing leaves: []
any panic text: False
````

</details>

Unit and fuzz spec tests are red as they should be: every case fails on an assertion, no panic. Now the same check for the integration tests against Postgres.

**Bash**: Run the integration spec tests of both packages against the stubs and count failures

````bash
docker compose run --rm --build go-test go test -json -tags integration -p 1 ./internal/segment/... ./internal/campaign/... 2>/dev/null > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/red-int.json"; docker compose rm --stop --force test-db >/dev/null 2>&1; python3 - <<'EOF'
import json, collections
p = "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/red-int.json"
res = {}; out = collections.defaultdict(list); n = 0
for line in open(p):
    try: e = json.loads(line)
    except Exception: continue
    n += 1
    t = e.get("Test"); k = (e.get("Package", "").split("/")[-1], t)
    if e["Action"] == "output" and t: out[k].append(e["Output"])
    if e["Action"] == "output" and not t and ("panic" in e["Output"] or "build failed" in e["Output"] or "setup failed" in e["Output"]): print("PKG:", e["Output"].strip())
    if t and e["Action"] in ("pass", "fail", "skip"): res[k] = e["Action"]
print("events:", n)
for pkg in ("segment", "campaign"):
    r = {t: a for (p_, t), a in res.items() if p_ == pkg}
… (cut; 24 lines in total)
````

<details><summary>Result (10 lines)</summary>

````text
events: 1349
segment top-level: {'fail': 18} leaf: {'fail': 180}
   not failing: []
   integration tests: ['TestQueryDayBoundary', 'TestQueryDidNotMatchesAUserWithNoEvents', 'TestQueryReturnsAUserOnceHoweverManyEventsMatch', 'TestQueryReturnsExactlyTheMatchingUsers'] leaves: 46
campaign top-level: {'fail': 3} leaf: {'fail': 21}
   not failing: []
   integration tests: [] leaves: 0
any panic text: False
sample: === RUN   TestQueryDayBoundary
--- FAIL: TestQueryDayBoundary (0.01s)
````

</details>

**Bash**: Show which spec tests are not locked yet and what is uncommitted

````bash
make verify-spec 2>&1 | tail -8; git status --short
````

<details><summary>Result (10 lines)</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
not locked yet: internal/campaign/audience_spec_test.go
not locked yet: internal/segment/fuzz_spec_test.go
not locked yet: internal/segment/query_spec_test.go
not locked yet: internal/segment/segment_spec_test.go
?? internal/campaign/audience_spec_test.go
?? internal/segment/fuzz_spec_test.go
?? internal/segment/query_spec_test.go
?? internal/segment/segment_spec_test.go
?? internal/segment/segment_test.go
````

</details>

**Next-step box**: The spec tests for item 5 are written and red: all 19 tests (199 cases) fail on their own assertion against the stubs, with no panic or build error. Nothing is locked or implemented yet; the four spec files are uncommitted, waiting for your review and make spec-lock.

Question: Have you reviewed the spec tests and run make spec-lock? Buttons: Locked, go green, Change a test first.

We're at red, the one stop in the protocol: the spec tests exist, fail as they should, and now need your review and `make spec-lock`.

#### What ran

| File | Tests | Cases | Against the stubs |
|---|---|---|---|
| [segment_spec_test.go](internal/segment/segment_spec_test.go) and [fuzz_spec_test.go](internal/segment/fuzz_spec_test.go) | 12 | 132 | all fail on an assertion |
| [query_spec_test.go](internal/segment/query_spec_test.go) (integration) | 4 | 46 | all fail on an assertion |
| [audience_spec_test.go](internal/campaign/audience_spec_test.go) (integration) | 3 | 21 | all fail on an assertion |

No panic, no compile error, and no case passes. `gofmt` and `go vet` are clean. `make verify-spec` names all four files as not locked yet.

I checked every expected id set and count in the two integration files against the fixture by hand; they are right. The unit and fuzz assertions match the contract in the stubs.

#### Things to look at in your review

- **The campaign file goes a little past its entry.** Besides consent per channel it tests the sample (five at most, lowest id first, empty but not nil) and that a refused rule returns `segment.ErrInvalid`. Both are in the `CountAudience` contract, so I'd keep them.
- **The exact-instant day boundary is not pinned.** Events sit one hour on each side of the boundary, so `>` and `>=` both pass. I can pin it later in an ordinary test.
- **The `in` list in the arguments is compared without regard to order.** The contract does not fix the order.
- **The three segment files share helpers** (`compile`, `checkText`, `checkValues`, `hostile`), so they only build together.
- **The campaign file declares package-level names** such as `ruleBrief` and `days30`. Item 9's spec file in the same directory must avoid them.

#### Your step

```bash
make spec-lock
```

Then I commit the four spec files and the lock alone as `test(segment): spec tests (red)` and start on green.

#### Also done while the spec-writers ran

- `e48449a`: the stubs.
- `9f38c99`: the error envelope and brief validation (422 on an empty or over-2,000 brief), with an ordinary HTTP test that passes.
- Uncommitted: [segment_test.go](internal/segment/segment_test.go), my ordinary tests for `Describe` and `Schema`. They fail until green and stay out of the red commit.

`make test` is red right now, as expected at this step.

Skipped: nothing in the spec files was edited by me. Not checked: the fuzz target beyond its 28 seeds; the real fuzz run comes after green.

Have you reviewed the spec tests and run `make spec-lock` — locked and go green, or change a test first?

## Prompt 2 (30 Nov 17:29 UTC)

*Ran in the terminal:*

````bash
make spec-lock
````

<details><summary>Result</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
not locked yet: internal/campaign/audience_spec_test.go
not locked yet: internal/segment/fuzz_spec_test.go
not locked yet: internal/segment/query_spec_test.go
not locked yet: internal/segment/segment_spec_test.go
find cmd internal -name '*_spec_test.go' | sort | xargs -r shasum -a 256 > spec-tests.lock
````

</details>

### Claude

**Plan**

- [ ] Commit spec tests and lock (red)
- [ ] Implement segment: Validate, Compile, Describe, Schema
- [ ] Implement audience query and campaign changes
- [ ] Wire audience handler and bare page
- [ ] Run fuzz and make test
- [ ] Verify the flow on the running stack
- [ ] Review, docs, status and decisions

**Bash**: Check the lock file and the working tree after the lock

````bash
git status --short && echo '--- lock' && cat spec-tests.lock && echo '--- verify' && make verify-spec
````

<details><summary>Result (17 lines)</summary>

````text
M spec-tests.lock
?? internal/campaign/audience_spec_test.go
?? internal/segment/fuzz_spec_test.go
?? internal/segment/query_spec_test.go
?? internal/segment/segment_spec_test.go
?? internal/segment/segment_test.go
--- lock
68945f695bb81287434762ad685b1ebe17848cca2ee7e28e532ef2ac3acc0fb2  internal/campaign/audience_spec_test.go
3eb69b1a5b821c50f1cef10654c8d66f13b71ccbc8f326034bfdc034762042d5  internal/segment/fuzz_spec_test.go
5f7e7f88fdef3bd249e569f585202c13023ef61aa0636cb9bc498427140c45db  internal/segment/query_spec_test.go
0fc3e1335fd4b9721d9a3b648fd1725e2034a0bed813157febed30872c728e8e  internal/segment/segment_spec_test.go
--- verify
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
````

</details>

**Bash**: Commit the spec tests and the lock alone as the red commit

````bash
git add spec-tests.lock internal/campaign/audience_spec_test.go internal/segment/fuzz_spec_test.go internal/segment/query_spec_test.go internal/segment/segment_spec_test.go && git commit -q -m "$(cat <<'EOF'
test(segment): spec tests (red)

Written by the spec-writer subagent from the contract in the stubs, before
any implementation. 19 tests, 199 cases; every one fails on its own
assertion against the stubs, with no panic and no build error.

Locked with make spec-lock.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
)" && git log --oneline -3 && git status --short
````

<details><summary>Result (4 lines)</summary>

````text
5ece4ed test(segment): spec tests (red)
9f38c99 feat(httpapi): error envelope and brief validation
e48449a feat(segment): types, catalog and stubs
?? internal/segment/segment_test.go
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/segment.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/segment_spec_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/segment/query_spec_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/audience_spec_test.go`

Red commit is in (`5ece4ed`). Now writing the `segment` implementation against the locked tests.

**Bash**: Find the rule and audience parts of the API contract and the schema

````bash
grep -n "" docs/API.md | sed -n '1,400p' | grep -n -i -E "rule|unmapped|problem|audience|within_days|text|sample|summar|differen" | head -120; echo '--- migration'; cat migrations/00001_init.sql
````

<details><summary>Result (138 lines)</summary>

````text
7:7:- Where the skeleton differs today: [Differences from the skeleton](#differences-from-the-skeleton)
28:28:| 422 | The request was read and its data breaks a rule. | `error` with `problems` |
39:39:    "problems": []
46:46:- `problems` is empty unless the status is 422.
56:56:| `audience_empty` | 409 | Nobody is reachable on any channel. |
57:57:| `validation_failed` | 422 | A field of the request breaks a rule. `problems` says which. |
58:58:| `rule_invalid` | 422 | Claude could not turn the brief into a valid rule in three attempts. `problems` lists the reasons. |
63:63:### Problem
65:65:One broken rule. Every problem is reported together, never only the first.
71:71:  "message": "The SMS is 167 characters with the longest first name in the audience. The limit is 160.",
77:77:- `field` is `brief`, `note`, `sms`, `email_subject`, `email_body` or `content_version`. It is `null` when the problem belongs to no single input, as with rule problems and a truncated reply.
84:84:| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience. |
88:88:| `unknown_field`, `operator_not_allowed`, `wrong_value_type`, `value_not_allowed`, `days_out_of_range`, `no_conditions`, `too_many_conditions` | `null` | The rule Claude produced was rejected. Item 5 owns these codes. The UI shows only `message`. |
101:101:  "rule": {
103:103:      { "field": "city", "op": "eq", "value": "İstanbul", "within_days": null, "text": "Live in İstanbul" },
104:104:      { "field": "add_to_cart", "op": "did", "value": null, "within_days": 30, "text": "Added to cart in the last 30 days" },
105:105:      { "field": "purchase", "op": "did_not", "value": null, "within_days": 30, "text": "Did not purchase in the last 30 days" }
107:107:    "unmapped": []
109:109:  "audience": {
113:113:    "sample": [
138:138:| `rule` | no audience derived yet | See [rule](#rule). |
139:139:| `audience` | `rule` is null | See [audience](#audience). |
140:140:| `content` | no content saved | Three plain-text fields. `email_body` separates paragraphs with a blank line. |
142:142:| `lengths` | `content` is null | The worst-case length of each limited field, measured when the content was saved, with the limit. `email_body` has no limit and is not listed. It is not measured again on read: if a person with a longer name joins the audience later, the worker's check at send 
… (cut; 138 lines in total)
````

</details>

**Bash**: Implement Validate, Compile, Describe and Schema, then run the unit tests

````bash
python3 - <<'EOF'
import re, pathlib
p = pathlib.Path("internal/segment/segment.go")
s = p.read_text()

s = s.replace('import "errors"\n', '''import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)
''')

s = s.replace('''var errNotImplemented = errors.New("segment: not implemented")
… (cut; 243 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.470s
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/campaign.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/audience.go`

**Bash**: Count passing segment cases and read the campaign shape in the API contract

````bash
go test -v ./internal/segment/ 2>&1 | grep -c -E "^\s*--- PASS" ; go test -v ./internal/segment/ 2>&1 | grep -c -E "^\s*--- (FAIL|SKIP)"; ls internal/campaign internal/httpapi web/src; sed -n 90,200p docs/API.md
````

<details><summary>Result (129 lines)</summary>

````text
154
0
internal/campaign:
audience.go
audience_spec_test.go
campaign.go

internal/httpapi:
httpapi.go
httpapi_test.go

web/src:
App.vue
CampaignPage.vue
HomePage.vue
api.test.ts
api.ts
main.ts
## The campaign

```json
{
  "id": 12,
  "brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  "status": "content_ready",
  "created_at": "2026-11-29T13:58:40Z",
  "approved_at": null,
  "completed_at": null,
  "generating": false,
  "rule": {
… (cut; 129 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

**Bash**: Find callers of the campaign functions and the differences table

````bash
grep -n "pgx/v5 " go.mod; grep -rn "campaign\.\(Get\|List\|DeriveAudience\|Campaign\b\)" --include='*.go' . | grep -v "^./internal/campaign/"; grep -n -A22 "## Differences from the skeleton" docs/API.md
````

<details><summary>Result (32 lines)</summary>

````text
6:	github.com/jackc/pgx/v5 v5.13.0
internal/httpapi/httpapi.go:34:	mux.HandleFunc("POST /campaigns/{id}/audience", s.change(campaign.DeriveAudience))
internal/httpapi/httpapi.go:61:	campaigns, err := campaign.List(r.Context(), s.db)
internal/httpapi/httpapi.go:70:	c, err := campaign.Get(r.Context(), s.db, pathID(r))
internal/httpapi/httpapi.go:88:		c, err := campaign.Get(r.Context(), s.db, id)
internal/httpapi/httpapi.go:123:	c, err := campaign.Get(ctx, s.db, id)
internal/httpapi/httpapi.go:165:	c, err := campaign.Get(ctx, s.db, id)
internal/httpapi/httpapi.go:259:func writeError(w http.ResponseWriter, status int, code, message string, problems []problem, c *campaign.Campaign) {
internal/httpapi/httpapi.go:270:func conflict(w http.ResponseWriter, c campaign.Campaign) {
427:## Differences from the skeleton
428-
429-The skeleton (item 1) predates this contract. Each difference is applied by the item that owns the endpoint.
430-
431-| Area | Skeleton today | Contract | Applied by |
432-|---|---|---|---|
433-| Error body | `{"error": "text"}` | The envelope: `error.code`, `error.message`, `error.problems`, `campaign` | 5 |
434-| Empty brief | 400 | 422 `validation_failed`; a 2,000 limit | 5 |
435-| Campaign | `id`, `brief`, `status`, `audience_count`, `content`, `created_at` | `audience_count` goes. `rule` and `audience` arrive | 5 |
436-| | | `content_version`, `lengths`, `generating` | 7 |
437-| | | `approved_at`; `audience` read from messages after approval | 9 |
438-| | | `completed_at` | 11 |
439-| | | `delivery` | 12 |
440-| List | Every campaign in full | Summaries, newest 50, with delivery totals | 12 |
441-| Derive audience | From `draft` only, no body, no Claude | Optional `brief`; from `draft`, `audience_ready` and `content_ready`; the Claude errors | 5, 6 |
442-| Generate content | `delta` and `failed` events; `audience_ready` only; no lease | The five events; `note`; the lease; `content_ready` too; `audience_empty` | 7 |
443-| Check, save, email preview | Missing | As above. The real layout replaces the placeholder in item 15 | 7 |
444-| Approve | No body | `content_version`; `audience_empty`; `skipped` rows by consent | 9 |
445-| Cancel | Missing | As above | 9 |
446-| Events | `{status, counts}`; never closes | `{status, completed_at, delivery}`; closes after sending | 12 |
447-| Health | `{status}` | `llm`, `scenarios`, 503 without the database | 6, 12 |
… (cut; 32 lines in total)
````

</details>

Segment is green on the host (154 cases pass). Moving on to the audience query and the campaign package.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/audience.go` (93 lines)

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi_test.go`

**Bash**: Read the bare page sources

````bash
cat web/src/api.ts && echo '=== CampaignPage' && cat web/src/CampaignPage.vue && echo '=== HomePage' && cat web/src/HomePage.vue && echo '=== api.test' && cat web/src/api.test.ts
````

<details><summary>Result (260 lines)</summary>

````text
// Client for the skeleton API. The shapes follow the Go structs until docs/API.md fixes them.

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Campaign {
  id: number
  brief: string
  status: 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed'
  audience_count: number | null
  content: Content | null
  created_at: string
}

export interface Snapshot {
  status: Campaign['status']
  counts: Record<string, Record<string, number>> // counts[channel][status]
}

export type ContentEvent =
  | { type: 'delta'; field: keyof Content; text: string }
  | { type: 'failed'; error: string }

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api' + path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
… (cut; 260 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
type Campaign struct {
	ID            int64     `json:"id"`
	Brief         string    `json:"brief"`
	Status        string    `json:"status"`
	AudienceCount *int64    `json:"audience_count"` // null while the campaign is a draft
	Content       *Content  `json:"content"`        // null until content is generated
	CreatedAt     time.Time `json:"created_at"`
}

// The skeleton's hardcoded rule matches every user, so the audience is a plain count.
const selectCampaigns = `
	SELECT id, brief, status,
… (cut; 45 lines in total)
````

With:

````text
type Campaign struct {
	ID     int64  `json:"id"`
	Brief  string `json:"brief"`
	Status string `json:"status"`
	Rule   *Rule  `json:"rule"` // null until an audience is derived
	// Audience is null when Rule is. It is never stored: Get recounts it from the rule.
	Audience  *Audience `json:"audience"`
	Content   *Content  `json:"content"` // null until content is generated
	CreatedAt time.Time `json:"created_at"`
}

// Rule is a stored rule as the API shows it.
… (cut; 92 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	"github.com/jackc/pgx/v5/pgxpool"
)
````

With:

````text
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Approve moves content_ready to sending and queues one message per user and channel.
// Both happen in one transaction, so a campaign is never sending without its messages.
````

With:

````text
// Approve moves content_ready to sending and queues one message per user and channel.
// Both happen in one transaction, so a campaign is never sending without its messages.
// shortcut: queues every user, not the rule's audience, and ignores consent; item 9 materializes from the compiled rule.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
// change runs a status change and answers with the campaign as it is afterwards:
// 200 when the change happened, 409 with the current campaign when its status did not allow it.
func (s *server) change(apply func(context.Context, *pgxpool.Pool, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := pathID(r)
		applyErr := apply(r.Context(), s.db, id)
		if applyErr != nil && !errors.Is(applyErr, campaign.ErrConflict) {
			fail(w, applyErr)
			return
		}
		c, err := campaign.Get(r.Context(), s.db, id)
		if err != nil {
… (cut; 22 lines in total)
````

With:

````text
// exampleRule stands in for Claude until item 6: the rule of the case's example brief.
var exampleRule = segment.Rule{Conditions: []segment.Condition{
	{Field: "city", Op: segment.OpEq, Value: "İstanbul"},
	{Field: "add_to_cart", Op: segment.OpDid, WithinDays: new(30)},
	{Field: "purchase", Op: segment.OpDidNot, WithinDays: new(30)},
}}

// audience derives the rule, validates it against the values in the database and stores it.
// Nothing is saved unless the brief and the rule are both valid.
func (s *server) audience(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Brief *string `json:"brief"` // optional: an edited brief, saved together with its rule
… (cut; 63 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	mux.HandleFunc("POST /campaigns/{id}/audience", s.change(campaign.DeriveAudience))
	mux.HandleFunc("POST /campaigns/{id}/content", s.content)
	mux.HandleFunc("POST /campaigns/{id}/approve", s.change(campaign.Approve))
````

With:

````text
	mux.HandleFunc("POST /campaigns/{id}/audience", s.audience)
	mux.HandleFunc("POST /campaigns/{id}/content", s.content)
	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	c, err := campaign.Get(ctx, s.db, id)
	if err != nil {
		return snapshot{}, err
	}
	counts, err := campaign.Counts(ctx, s.db, id)
	return snapshot{Status: c.Status, Counts: counts}, err
````

With:

````text
	status, err := campaign.Status(ctx, s.db, id)
	if err != nil {
		return snapshot{}, err
	}
	counts, err := campaign.Counts(ctx, s.db, id)
	return snapshot{Status: status, Counts: counts}, err
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	"github.com/bercats/smart-campaign-composer/internal/campaign"
)
````

With:

````text
	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
// The skeleton's status changes: a repeat answers 409 and writes nothing.
// Item 9's approval spec tests replace this: there a repeated approve answers the same 200.
func TestRepeatedAudienceAndApproveAnswer409AndAddNoRows(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	api := httptest.NewServer(httpapi.New(pool))
	defer api.Close()

	post := func(path string, want int) {
		t.Helper()
		resp, err := http.Post(api.URL+path, "application/json", strings.NewReader(`{"brief": "Son 30 günde sepetine ürün ekleyenler"}`))
		if err != nil {
… (cut; 48 lines in total)
````

With:

````text
// request sends one call and decodes the answer into out, when out is not nil.
func request(t *testing.T, method, url, body string, wantStatus int, out any) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: want %d, got %d", method, url, wantStatus, resp.StatusCode)
	}
… (cut; 134 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	"net/http/httptest"
	"strings"
````

With:

````text
	"net/http/httptest"
	"slices"
	"strings"
````

</details>

Backend is wired; compiling and running the integration tests in Docker now, then the bare page.

**Bash**: Format check, vet with and without the integration tag

````bash
gofmt -l cmd internal; go vet ./... && go vet -tags integration ./... && echo VET-OK && grep -n "go-test\|test-db\|^test:\|verify-spec\|web-test" -n Makefile compose.yaml | head -40
````

<details><summary>Result (16 lines)</summary>

````text
VET-OK
compose.yaml:68:  # Unit and integration tests. -p 1 runs one package at a time, because they share test-db.
compose.yaml:69:  go-test:
compose.yaml:76:      TEST_DATABASE_URL: postgres://app:app@test-db:5432/app_test
compose.yaml:78:      test-db:
compose.yaml:82:  test-db:
compose.yaml:98:  web-test:
Makefile:1:.PHONY: up down reset logs test spec-lock verify-spec
Makefile:24:# Human only, at the red commit: lock the new spec tests (docs/PLAN.md, TDD protocol). verify-spec
Makefile:27:spec-lock: verify-spec
Makefile:32:verify-spec:
Makefile:38:# verify-spec on the host, then Go unit and integration tests and Vitest in containers: the host
Makefile:39:# needs Docker, make and a checksum tool. test-db is removed even when the Go tests fail.
Makefile:40:test: verify-spec
Makefile:41:	docker compose run --rm --build go-test; status=$$?; docker compose rm --stop --force test-db; exit $$status
Makefile:42:	docker compose run --rm --build web-test
````

</details>

**Bash**: Run segment, campaign and HTTP integration tests in Docker

````bash
docker compose run --rm --build go-test go test -tags integration -p 1 ./internal/segment/... ./internal/campaign/... ./internal/httpapi/... 2>&1 | tail -40; docker compose rm --stop --force test-db >/dev/null 2>&1; echo done
````

<details><summary>Result (41 lines)</summary>

````text
#6 transferring context: 46.45kB done
#6 DONE 0.0s

#7 [build 2/6] WORKDIR /src
#7 CACHED

#8 [build 3/6] COPY go.mod go.sum ./
#8 CACHED

#9 [build 4/6] RUN go mod download
#9 CACHED

#10 [build 5/6] COPY . .
#10 DONE 0.1s

#11 [build 6/6] RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...
#11 DONE 5.5s

#12 exporting to image
#12 exporting layers
#12 exporting layers 3.7s done
#12 exporting manifest sha256:6af96becb47c05f873a4ce3f135ae5991791cb217ff9032a20aa95dc1262abf3 0.0s done
#12 exporting config sha256:45b0f097568cc1b58b7257db94d34558f8c86a5f9893a0d23bf92eaff7a7d541 done
#12 exporting attestation manifest sha256:b6c43007d40a7c1206702b2f4243836b9021ef603ce4d9b859ba0f89f056716e 0.0s done
#12 exporting manifest list sha256:13f273ca491e253148c75256e0aaf2239b29893b4f73287b0f99862e74854ecb done
#12 naming to docker.io/library/work-item-5-plan-8382bd-go-test:latest done
#12 unpacking to docker.io/library/work-item-5-plan-8382bd-go-test:latest
#12 unpacking to docker.io/library/work-item-5-plan-8382bd-go-test:latest 0.6s done
#12 DONE 4.4s

… (cut; 41 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
// Client for the skeleton API. The shapes follow the Go structs until docs/API.md fixes them.

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Campaign {
  id: number
  brief: string
  status: 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed'
… (cut; 16 lines in total)
````

With:

````text
// Client for the API. The shapes are those of docs/API.md, as far as the backend has them.

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Rule {
  conditions: { text: string }[] // the page renders only the text
  unmapped: string[]
}
… (cut; 36 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
export const listCampaigns = () => call<Campaign[]>('GET', '/campaigns')
````

With:

````text
export const listCampaigns = () => call<Summary[]>('GET', '/campaigns')
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/web/src/HomePage.vue`

<details><summary>Change</summary>

Replaced:

````text
import { type Campaign, createCampaign, deriveAudience, listCampaigns } from './api'

const campaigns = ref<Campaign[]>([])
````

With:

````text
import { type Summary, createCampaign, deriveAudience, listCampaigns } from './api'

const campaigns = ref<Summary[]>([])
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
    <p v-if="campaign.audience_count !== null">Audience: {{ campaign.audience_count }} users</p>
````

With:

````text
    <template v-if="campaign.rule && campaign.audience">
      <p>People who:</p>
      <ul>
        <li v-for="(condition, i) in campaign.rule.conditions" :key="i">{{ condition.text }}</li>
      </ul>
      <p v-if="campaign.rule.unmapped.length">Not used for the audience: {{ campaign.rule.unmapped.join('; ') }}</p>
      <p>
        Audience: {{ campaign.audience.matched }} matched. SMS reaches {{ campaign.audience.sms.reachable }} ({{
          campaign.audience.sms.no_consent
        }}
        without consent), email reaches {{ campaign.audience.email.reachable }} ({{ campaign.audience.email.no_consent }}
        without consent).
… (cut; 17 lines in total)
````

</details>

**Bash**: Fuzz the rule validator and compiler for one minute

````bash
go test -run '^$' -fuzz FuzzRuleIsRefusedOrCompiles -fuzztime 60s ./internal/segment/ 2>&1 | tail -12; ls internal/segment/testdata 2>/dev/null; git status --short
````

<details><summary>Result (21 lines)</summary>

````text
fuzz: elapsed: 36s, execs: 8219218 (177209/sec), new interesting: 454 (total: 482)
fuzz: elapsed: 39s, execs: 9076391 (285719/sec), new interesting: 455 (total: 483)
fuzz: elapsed: 42s, execs: 9728578 (217396/sec), new interesting: 463 (total: 491)
fuzz: elapsed: 45s, execs: 10466517 (245954/sec), new interesting: 466 (total: 494)
fuzz: elapsed: 48s, execs: 11154430 (229331/sec), new interesting: 472 (total: 500)
fuzz: elapsed: 51s, execs: 11868945 (238157/sec), new interesting: 475 (total: 503)
fuzz: elapsed: 54s, execs: 12574144 (235081/sec), new interesting: 480 (total: 508)
fuzz: elapsed: 57s, execs: 13166951 (197537/sec), new interesting: 480 (total: 508)
fuzz: elapsed: 1m0s, execs: 13958034 (263779/sec), new interesting: 485 (total: 513)
fuzz: elapsed: 1m1s, execs: 13958034 (0/sec), new interesting: 485 (total: 513)
PASS
ok  	github.com/bercats/smart-campaign-composer/internal/segment	61.468s
 M internal/campaign/audience.go
 M internal/campaign/campaign.go
 M internal/httpapi/httpapi.go
 M internal/httpapi/httpapi_test.go
 M internal/segment/segment.go
 M web/src/CampaignPage.vue
 M web/src/HomePage.vue
 M web/src/api.ts
?? internal/segment/segment_test.go
````

</details>

Fuzz ran clean: 13,958,034 executions in 60 s, no crasher. Running the full `make test` now.

**Bash**: Run the whole test suite: spec check, Go and Vitest

````bash
make test 2>&1 | grep -v -E "^#[0-9]+ |^$" | tail -45; echo "make-exit=${pipestatus[1]}"
````

<details><summary>Result (46 lines)</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
docker compose run --rm --build go-test; status=$?; docker compose rm --stop --force test-db; exit $status
 Container work-item-5-plan-8382bd-test-db-1 Creating 
 Container work-item-5-plan-8382bd-test-db-1 Created 
 Container work-item-5-plan-8382bd-test-db-1 Starting 
 Container work-item-5-plan-8382bd-test-db-1 Started 
 Image work-item-5-plan-8382bd-go-test Building 
 Image work-item-5-plan-8382bd-go-test Built 
 Container work-item-5-plan-8382bd-test-db-1 Waiting 
 Container work-item-5-plan-8382bd-test-db-1 Healthy 
 Container work-item-5-plan-8382bd-go-test-run-b69c26d54e2b Creating 
 Container work-item-5-plan-8382bd-go-test-run-b69c26d54e2b Created 
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.418s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.173s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.025s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.054s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.004s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.054s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
 Container work-item-5-plan-8382bd-test-db-1 Stopping 
 Container work-item-5-plan-8382bd-test-db-1 Stopped 
Going to remove work-item-5-plan-8382bd-test-db-1
… (cut; 46 lines in total)
````

</details>

**Bash**: See which containers hold port 8080 and find the cohort query in the seed test

````bash
docker ps --format '{{.Names}}\t{{.Ports}}' | head -20; echo '--- cohort sql'; grep -n -B3 -A25 -i "cohort" cmd/setup/setup_test.go | head -80
````

<details><summary>Result (12 lines)</summary>

````text
--- cohort sql
63-	if err != nil {
64-		t.Fatal(err)
65-	}
66:	t.Logf("example-brief cohort: %d users, %d with SMS consent, %d with email consent, %d with neither", total, sms, email, neither)
67-	if total < 100 || total > 1000 {
68:		t.Errorf("want a few hundred users in the example-brief cohort, got %d", total)
69-	}
70-	if sms == total || email == total || neither == 0 {
71:		t.Errorf("want mixed consent in the cohort, got sms %d, email %d, neither %d of %d", sms, email, neither, total)
72-	}
73-}
````

</details>

**Bash**: Read the cohort query, then reset the database and start the stack

````bash
sed -n 35,66p cmd/setup/setup_test.go; (make reset >/dev/null 2>&1; docker compose up --build -d 2>&1 | grep -v -E "^#[0-9]+ |^$" | tail -15)
````

<details><summary>Result (47 lines)</summary>

````text
t.Fatal(err)
	}
	first := fingerprint()
	if err := run(ctx, url); err != nil {
		t.Fatal(err)
	}
	if again := fingerprint(); again != first {
		t.Fatalf("second setup changed the data: %s, then %s", first, again)
	}

	var longest int
	if err := pool.QueryRow(ctx, `SELECT max(char_length(first_name)) FROM users`).Scan(&longest); err != nil {
		t.Fatal(err)
	}
	if longest < 16 {
		t.Errorf("want some long first names for the length checks, the longest has %d letters", longest)
	}

	// The case's brief: İstanbul, added to the cart in the last 30 days, no purchase in the last 30 days.
	var total, sms, email, neither int
	err := pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE sms_consent), count(*) FILTER (WHERE email_consent),
		       count(*) FILTER (WHERE NOT sms_consent AND NOT email_consent)
		FROM users u
		WHERE city = 'İstanbul'
		  AND EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'add_to_cart' AND e.occurred_at > now() - interval '30 days')
		  AND NOT EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'purchase' AND e.occurred_at > now() - interval '30 days')`,
	).Scan(&total, &sms, &email, &neither)
	if err != nil {
		t.Fatal(err)
… (cut; 47 lines in total)
````

</details>

**Bash**: Compare the audience count with the cohort query and call the error paths

````bash
sleep 2; echo '--- cohort SQL on the dev database'; docker compose exec -T db psql -U app -d app -At -F' | ' -c "
SELECT count(*), count(*) FILTER (WHERE sms_consent), count(*) FILTER (WHERE email_consent)
FROM users u
WHERE city = 'İstanbul'
  AND EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'add_to_cart' AND e.occurred_at > now() - interval '30 days')
  AND NOT EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'purchase' AND e.occurred_at > now() - interval '30 days')" 2>&1
B=http://localhost:8080/api
echo '--- create'; curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | python3 -m json.tool --no-ensure-ascii | head -12
echo '--- audience'; curl -s -X POST $B/campaigns/1/audience | python3 -m json.tool --no-ensure-ascii
echo '--- errors'
curl -s -o /dev/null -w '404 unknown: %{http_code}\n' $B/campaigns/999
curl -s -X POST $B/campaigns/1/audience -H 'Content-Type: application/json' -d '{"brief":"  "}' -w '\n422 blank brief: %{http_code}\n'
curl -s $B/campaigns | python3 -m json.tool --no-ensure-ascii
````

<details><summary>Result (102 lines)</summary>

````text
--- cohort SQL on the dev database
472 | 380 | 401
--- create
{
    "id": 1,
    "brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
    "status": "draft",
    "rule": null,
    "audience": null,
    "content": null,
    "created_at": "2026-11-30T17:37:48.540648Z"
}
--- audience
{
    "id": 1,
    "brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
    "status": "audience_ready",
    "rule": {
        "conditions": [
            {
                "field": "city",
                "op": "eq",
                "value": "İstanbul",
                "within_days": null,
                "text": "Live in İstanbul"
            },
            {
                "field": "add_to_cart",
                "op": "did",
                "value": null,
… (cut; 102 lines in total)
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8080/campaigns/1"}}, {"name": "get_page_text", "input": {}}, {"name": "find", "input": {"query": "Generate content"}}]}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_12", "action_summary": "Starts content generation for campaign 1"}}, {"name": "computer", "input": {"action": "wait", "`

Audience on the live stack matches the cohort query (472 matched, 380 SMS, 401 email). Finishing the flow on the bare page: approve and dashboard.

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_19", "action_summary": "Approves campaign 1 and queues its messages to the mock provider"}}, {"name": "computer", "`

**Bash**: Check the 409 envelope from a sending campaign and scan the API log

````bash
B=http://localhost:8080/api; curl -s -X POST $B/campaigns/1/audience -w '\nstatus %{http_code}\n' | python3 -c "
import sys, json
raw = sys.stdin.read(); body, _, tail = raw.rpartition('\nstatus ')
d = json.loads(body); print('http', tail.strip(), '| error', d['error'], '| campaign.status', d['campaign']['status'], '| campaign.audience.matched', d['campaign']['audience']['matched'])"
curl -s -X POST $B/campaigns/1/audience -H 'Content-Type: application/json' -d '{"brief": ' -w '  <- malformed: %{http_code}\n'
docker compose logs api 2>&1 | grep -i -E "error|panic" | tail -5; echo "(api log scan done)"
````

<details><summary>Result (4 lines)</summary>

````text
http 409 | error {'code': 'wrong_status', 'message': 'The campaign changed, and this action is no longer possible.', 'problems': []} | campaign.status sending | campaign.audience.matched 472
{"campaign":null,"error":{"code":"bad_request","message":"The request could not be read.","problems":[]}}
  <- malformed: 400
(api log scan done)
````

</details>

**Bash**: Commit the implementation as the green commit

````bash
make verify-spec >/dev/null && git diff --stat 5ece4ed -- '*_spec_test.go' spec-tests.lock && git add -A internal web && git commit -q -m "$(cat <<'EOF'
feat(segment): validator, compiler and audience (green)

segment: Validate, Compile, Describe and Schema, all through one check of
a condition, so they cannot disagree. Compile writes only its own
constants and catalog columns; every value of the rule is an argument.

campaign: CountAudience runs the compiled rule in a read-only, repeatable
read transaction with a statement timeout and applies consent per channel
in SQL. Get describes the stored rule and recounts the audience. Deriving
is allowed from draft, audience_ready and content_ready, takes an optional
brief and discards content. The list is summaries, newest 50.

httpapi: the audience handler validates the rule against the values in the
database before storing it and answers 422 rule_invalid with the
… (cut; 25 lines in total)
````

<details><summary>Result (4 lines)</summary>

````text
fbf573e feat(segment): validator, compiler and audience (green)
5ece4ed test(segment): spec tests (red)
9f38c99 feat(httpapi): error envelope and brief validation
e48449a feat(segment): types, catalog and stubs
````

</details>

**Skill** `ponytail:ponytail-review`

**Bash**: List the changed files and read the segment implementation

````bash
git fetch -q origin 2>/dev/null; git log --oneline -3 main; git diff --stat main...HEAD; echo '=== segment.go (impl part)'; sed -n 105,330p internal/segment/segment.go
````

<details><summary>Result (246 lines)</summary>

````text
ca84150 docs: re-export the verification rails session with the re-lock follow-up
85c0ca2 docs: decision 22 records the re-lock gap, its fix and the evidence
8785f95 fix: spec-lock no longer locks a changed spec test; verify-spec names unlocked ones
 docs/PLAN.md                            |   2 +-
 internal/campaign/audience.go           |  93 +++++
 internal/campaign/audience_spec_test.go | 310 +++++++++++++++++
 internal/campaign/campaign.go           |  98 ++++--
 internal/httpapi/httpapi.go             | 176 +++++++---
 internal/httpapi/httpapi_test.go        | 216 ++++++++++--
 internal/segment/fuzz_spec_test.go      | 116 +++++++
 internal/segment/query_spec_test.go     | 321 +++++++++++++++++
 internal/segment/segment.go             | 375 ++++++++++++++++++++
 internal/segment/segment_spec_test.go   | 598 ++++++++++++++++++++++++++++++++
 internal/segment/segment_test.go        | 114 ++++++
 spec-tests.lock                         |   4 +
 web/src/CampaignPage.vue                |  18 +-
 web/src/HomePage.vue                    |   4 +-
 web/src/api.ts                          |  28 +-
 15 files changed, 2377 insertions(+), 96 deletions(-)
=== segment.go (impl part)
	// shown to the marketer and sent back to Claude as feedback. It is never empty.
	Message string
}

func (p Problem) Error() string { return p.Message }

// ErrInvalid is returned by Compile for a rule it refuses.
var ErrInvalid = errors.New("segment: the rule is not valid")

// Validate returns every problem of the rule. An empty result means the rule is valid.
… (cut; 246 lines in total)
````

</details>

**Bash**: Read the problem codes, check the web build script, and try a NUL character in a brief

````bash
sed -n 60,90p docs/API.md; echo '--- web build'; grep -n '"build"\|"test"\|vue-tsc' web/package.json; grep -n "RUN\|CMD" web/Dockerfile 2>/dev/null | head; echo '--- NUL in a brief'; curl -s -X POST http://localhost:8080/api/campaigns -H 'Content-Type: application/json' -d '{"brief":"a\u0000b"}' -w '\nhttp %{http_code}\n'; docker compose logs api 2>&1 | tail -2; echo '--- distinct cities'; docker compose exec -T db psql -U app -d app -At -c "SELECT count(DISTINCT city), count(*) FROM users"
````

<details><summary>Result (45 lines)</summary>

````text
| `llm_unavailable` | 502 | Claude could not be reached, timed out, or rejected the key. |
| `internal` | 500 | Anything else. The detail is logged, not returned. |

### Problem

One broken rule. Every problem is reported together, never only the first.

```json
{
  "field": "sms",
  "code": "too_long",
  "message": "The SMS is 167 characters with the longest first name in the audience. The limit is 160.",
  "limit": 160,
  "actual": 167
}
```

- `field` is `brief`, `note`, `sms`, `email_subject`, `email_body` or `content_version`. It is `null` when the problem belongs to no single input, as with rule problems and a truncated reply.
- `limit` and `actual` are `null` unless the code is `too_long`.
- `message` is written once and used twice: it is shown to the marketer and sent back to Claude as feedback.

| `code` | Fields | Meaning |
|---|---|---|
| `required` | any | Missing or empty. |
| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience. |
| `unknown_variable` | content fields | A `{{variable}}` that is not on the whitelist. The whitelist is `{{first_name}}`; a new variable is a change to this contract. |
| `malformed_variable` | content fields | Unbalanced or broken braces. |
| `truncated` | `null` | Claude's reply was cut off before it was complete. |
| `unknown_field`, `operator_not_allowed`, `wrong_value_type`, `value_not_allowed`, `days_out_of_range`, `no_conditions`, `too_many_conditions` | `null` | The rule Claude produced was rejected. Item 5 owns these codes. The UI shows only `message`. |

… (cut; 45 lines in total)
````

</details>

**Bash**: Check how the plan covers the generation lease, and find the item headings

````bash
grep -n -i "lease\|generating" docs/PLAN.md | head -20; echo '--- item 5 and 9 rows / headings'; grep -n -E "^#+ |^\| *[0-9]+ *\|" docs/PLAN.md | head -60
````

<details><summary>Result (56 lines)</summary>

````text
196:**Decided: concurrent generation uses a lease.** `POST /campaigns/{id}/content` checks the status, streams, and saves only at the end, so two tabs or a double click could each start a paid Claude call, and the slower one would fail its save or overwrite the other. A `generating` status was considered and rejected: it is a lock dressed as a business state, and a crashed or abandoned stream would leave the campaign stuck there. A lease is a lock with a timer. `docs/API.md` writes it down:
198:- A `generating_until` column, taken by a conditional UPDATE (`WHERE status IN ('audience_ready', 'content_ready') AND (generating_until IS NULL OR generating_until < now())`, database clock). The same claim pattern as `messages.locked_at`.
199:- Released on success, on failure and when the client disconnects. After a crash it expires on its own.
200:- The save is fenced by the lease, so a stale stream cannot overwrite a newer one.
201:- The campaign resource exposes `generating: true` while a lease is live. The status table does not change.
202:- A second POST while one runs gets 409 with the current campaign, and the UI shows "generating in another tab".
328:- The generation lease from item 3: one generation per campaign at a time, a second POST answers 409. While it is live, deriving the audience and saving content answer 409 too.
347:- A second generation started while one runs answers 409, and a lease left by a killed stream expires.
531:7. **"Edit brief" is disabled while a generation runs** (A10, M1 to M3, M5, M12, M13): while the tab's own stream is open, or while `generating` is true. The tab that owns the stream holds a campaign fetched before the lease was taken, so the flag alone misses it. The API would answer 409 `generating`.
645:- Regenerating one channel alone, and a history of earlier versions.
--- item 5 and 9 rows / headings
1:# Plan
11:## How to use this file
18:## Overview
22:| 1 | Walking skeleton | no | L | done |
23:| 2 | Schema, migrations, seed | no | M | done |
24:| 3 | API contract and design brief | no | M | done |
25:| 4 | Verification rails: spec-test lock, hook, CI | no | S | done |
26:| 5 | Segment rule and audience | yes | M | in progress |
27:| 6 | LLM layer and validation loop | yes | L | todo |
28:| 7 | Content: validator, generation, editing | yes | L | todo |
29:| 8 | Evals and model defaults | no | M | todo |
30:| 9 | Approval and materialization | yes | M | todo |
31:| 10 | Mock provider | no | M | todo |
32:| 11 | Worker | 
… (cut; 56 lines in total)
````

</details>

**Bash**: Locate the brief checks and read plan items 5, 9 and the deferred list

````bash
grep -n "briefProblems\|validation_failed" internal/httpapi/httpapi.go && sed -n 237,271p docs/PLAN.md && sed -n 384,412p docs/PLAN.md && sed -n 625,660p docs/PLAN.md
````

<details><summary>Result (96 lines)</summary>

````text
49:	if problems := briefProblems(in.Brief); problems != nil {
50:		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The brief needs a change.", problems, nil)
96:		if problems := briefProblems(*in.Brief); problems != nil {
97:			writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The brief needs a change.", problems, nil)
284:// briefProblems checks a brief: not empty after trimming, and within the limit.
285:func briefProblems(brief string) []problem {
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
… (cut; 96 lines in total)
````

</details>

Now applying the review's fixes (a brief with a NUL character answered 500; the bare page hid 422 reasons; a duplicated test helper).

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	if problems := briefProblems(in.Brief); problems != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The brief needs a change.", problems, nil)
		return
	}
	c, err := campaign.Create(r.Context(), s.db, in.Brief)
````

With:

````text
	if !briefOK(w, in.Brief) {
		return
	}
	c, err := campaign.Create(r.Context(), s.db, in.Brief)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	if in.Brief != nil {
		if problems := briefProblems(*in.Brief); problems != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The brief needs a change.", problems, nil)
			return
		}
	}
````

With:

````text
	if in.Brief != nil && !briefOK(w, *in.Brief) {
		return
	}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
// briefProblems checks a brief: not empty after trimming, and within the limit.
````

With:

````text
// briefOK answers for a brief that cannot be saved, and returns false: 400 when it holds a NUL
// character, which a Postgres text cannot store, and 422 when it is empty or too long.
func briefOK(w http.ResponseWriter, brief string) bool {
	if strings.ContainsRune(brief, 0) {
		writeError(w, http.StatusBadRequest, "bad_request", "The request could not be read.", nil, nil)
		return false
	}
	if problems := briefProblems(brief); problems != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The brief needs a change.", problems, nil)
		return false
	}
	return true
… (cut; 15 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
		"malformed JSON":     {"POST", "/campaigns", `{"brief": `, http.StatusBadRequest, "bad_request", ""},
		"unknown campaign":   {"GET", "/campaigns/999", ``, http.StatusNotFound, "not_found", ""},
	} {
		t.Run(name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, api.URL+tc.path, strings.NewReader(tc.body))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Fatalf("want status %d, got %d", tc.status, resp.StatusCode)
… (cut; 21 lines in total)
````

With:

````text
		"malformed JSON":     {"POST", "/campaigns", `{"brief": `, http.StatusBadRequest, "bad_request", ""},
		"NUL in the brief":   {"POST", "/campaigns", `{"brief": "a\u0000b"}`, http.StatusBadRequest, "bad_request", ""},
		"unknown campaign":   {"GET", "/campaigns/999", ``, http.StatusNotFound, "not_found", ""},
	} {
		t.Run(name, func(t *testing.T) {
			var env envelope
			request(t, tc.method, api.URL+tc.path, tc.body, tc.status, &env)
			if tc.code == "" {
				return
			}
			if env.Error.Code != tc.code
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
  const body = await res.json().catch(() => null)
  return body?.error?.message ?? `${res.status} ${res.statusText}`
````

With:

````text
  const error = (await res.json().catch(() => null))?.error
  if (!error) return `${res.status} ${res.statusText}`
  // A 422 says why in its problems.
  return [error.message, ...error.problems.map((p: { message: string }) => p.message)].join(' ')
````

</details>

**Bash**: Read the error codes and the create, list and audience endpoints in the contract

````bash
sed -n 44,60p docs/API.md; sed -n 262,312p docs/API.md
````

<details><summary>Result (66 lines)</summary>

````text
- `code` is for programs. `message` is plain English and can be shown to the marketer as it is.
- `problems` is empty unless the status is 422.
- `campaign` is the current campaign on a 409, and `null` otherwise. The page adopts it and shows "this campaign changed in another tab".

| `code` | Status | When |
|---|---|---|
| `bad_request` | 400 | Malformed JSON, body too large. |
| `not_found` | 404 | No such campaign, or no content to preview. |
| `wrong_status` | 409 | The action is not allowed in the campaign's status. See the [state table](#state-table). |
| `stale_version` | 409 | `content_version` is not the current one. |
| `generating` | 409 | A generation is running for this campaign. |
| `audience_empty` | 409 | Nobody is reachable on any channel. |
| `validation_failed` | 422 | A field of the request breaks a rule. `problems` says which. |
| `rule_invalid` | 422 | Claude could not turn the brief into a valid rule in three attempts. `problems` lists the reasons. |
| `llm_refused` | 422 | Claude declined the brief. |
| `llm_unavailable` | 502 | Claude could not be reached, timed out, or rejected the key. |

```json
{
  "status": "ok",
  "llm": "fake",
  "scenarios": [
    { "label": "Messages need a second attempt", "brief": "…" }
  ]
}
```

- 200 when the database answers, 503 with `"status": "unavailable"` when it does not.
- `llm` is `claude` or `fake`. The page shows the demo banner when it is `fake`.
- `scenarios` is the demo fake's list: a label and a ready-made brief that triggers one state (a retry, three failures, nobody to send to, a "not applied" warning, and so on). It is empty when `llm` is `claude`. The page offers them in the banner and never needs to know the markers. Item 6 owns the list.
… (cut; 66 lines in total)
````

</details>

**Bash**: Update the API contract for what item 5 applied, then find decisions 3, 5 and 22

````bash
python3 - <<'EOF'
import pathlib
p = pathlib.Path("docs/API.md")
s = p.read_text()
def sub(old, new):
    global s
    assert s.count(old) == 1, (s.count(old), old[:60])
    s = s.replace(old, new)

sub("| `bad_request` | 400 | Malformed JSON, body too large. |",
    "| `bad_request` | 400 | Malformed JSON, body too large, or a brief that holds a NUL character. |")

sub("""- `unmapped` is a list of quotes from the brief, such as `"premium customers"`. A non-empty list is a warning, never an error: the audience ignores those parts.
""", """- `unmapped` is a list of quotes from the brief, such as `"premium customers"`. A non-empty list is a warning, never an error: the audience ignores those parts.
- A rule holds 1 to 10 conditions. The fields are `city`, `add_to_cart` and `purchase`.
… (cut; 34 lines in total)
````

<details><summary>Result (39 lines)</summary>

````text
430:## Differences from the skeleton
431-
432-The skeleton (item 1) predates this contract. Each difference is applied by the item that owns the endpoint.
433-
434-| Area | Skeleton today | Contract | Applied by |
435-|---|---|---|---|
436-| Campaign | `id`, `brief`, `status`, `rule`, `audience`, `content`, `created_at` | `content_version`, `lengths`, `generating` | 7 |
437-| | | `approved_at`; `audience` read from messages after approval | 9 |
438-| | | `completed_at` | 11 |
439-| | | `delivery` | 12 |
440-| List | Summaries, newest 50, without `delivery` | The delivery totals | 12 |
441-| Derive audience | The rule of the case's example brief, whatever the brief says. `rule_invalid` only when no user lives in İstanbul | Claude's rule in up to three attempts; the Claude errors | 6 |
442-| | | 409 `generating` | 7 |
443-| Generate content | `delta` and `failed` events; `audience_ready` only; no lease | The five events; `note`; the lease; `content_ready` too; `audience_empty` | 7 |
444-| Check, save, email preview | Missing | As above. The real layout replaces the placeholder in item 15 | 7 |
445-| Approve | No body. Queues every user on both channels, whatever the rule and the consent | `content_version`; `audience_empty`; the rule's audience, with `skipped` rows by consent | 9 |
446-| Cancel | Missing | As above | 9 |
447-| Events | `{status, counts}`; never closes | `{status, completed_at, delivery}`; closes after sending | 12 |
448-| Health | `{status}` | `llm`, `scenarios`, 503 without the database | 6, 12 |
449-| Schema | | `generating_until` | 7 |
450-| | | `approved_at` | 9 |
12:## Summary
33:## Smaller decisions
58:## 1. Two Claude calls
76:## 2. Structured output and streaming of structured content
100:## 3. Segment rule language and compilation
119:## 4. Validation loop and failure classes
145:## 5. Guarding against a valid but wrong audience
169:## 6. Running and testing without an API key
197:## 7. Models per call, chosen by eval
… (cut; 39 lines in total)
````

</details>

**Bash**: Read the decision summary and entries 3, 5 and 22

````bash
sed -n 1,57p DECISIONS.md; sed -n 100,118p DECISIONS.md; sed -n 145,168p DECISIONS.md; sed -n 457,520p DECISIONS.md
````

<details><summary>Result (140 lines)</summary>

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
… (cut; 140 lines in total)
````

</details>

**Bash**: Run the three packages verbosely in Docker and count passing tests

````bash
gofmt -l cmd internal; go vet -tags integration ./... && docker compose run --rm --build go-test go test -tags integration -p 1 -count=1 -v ./internal/segment/... ./internal/campaign/... ./internal/httpapi/... > /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/green-v.txt 2>&1; rc=$?; docker compose rm --stop --force test-db >/dev/null 2>&1; F=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-5-plan-8382bd/dee38c37-0b83-4464-b588-08af416d2142/scratchpad/green-v.txt; echo "exit $rc"; grep -E "^(ok|FAIL|---)" $F | grep -E "^(ok|FAIL)"; echo "top-level PASS: $(grep -c -E '^--- PASS' $F)  subtest PASS: $(grep -c -E '^\s+--- PASS' $F)  FAIL: $(grep -c -E -- '--- FAIL' $F)  SKIP: $(grep -c -E -- '--- SKIP' $F)"; grep -E '^--- PASS' $F | sed 's/ (.*//' | sort | uniq -c | awk '{print $4}' | tr '\n' ' '
````

<details><summary>Result (6 lines)</summary>

````text
exit 0
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.055s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.172s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.057s
top-level PASS: 24  subtest PASS: 214  FAIL: 0  SKIP: 0
FuzzRuleIsRefusedOrCompiles TestAudienceCanBeDerivedAgainUntilApproval TestAudienceRefusesARuleWithAValueTheDatabaseDoesNotHave TestCompileHostileStringsStayInArgs TestCompileNoValueAppearsInTheText TestCompilePlaceholderCountEqualsArgumentCount TestCompileTextDependsOnlyOnFieldAndOp TestCountAudienceAppliesConsentPerChannel TestCountAudienceRefusesARuleSegmentCompileRefuses TestCountAudienceSampleListsMatchedUsersWithTheirConsent TestDescribe TestErrorsUseTheEnvelope TestHostileFieldAndOperatorAreRefused TestQueryDayBoundary TestQueryDidNotMatchesAUserWithNoEvents TestQueryReturnsAUserOnceHoweverManyEventsMatch TestQueryReturnsExactlyTheMatchingUsers TestRuleDecodedFromJSONCompiles TestSchemaFitsStructuredOutputs TestValidRulesCompile TestValidateFieldWithoutAllowedValuesAllowsNoValue TestValidateRejectsACondition TestValidateRejectsARule TestValidateRejectsAValueOutsideTheAllowedSet
````

</details>

**Bash**: Confirm the locked files match the red commit and commit the review fixes

````bash
git diff --quiet 5ece4ed HEAD -- spec-tests.lock internal/campaign/audience_spec_test.go internal/segment/fuzz_spec_test.go internal/segment/query_spec_test.go internal/segment/segment_spec_test.go && echo "spec files and lock: identical to the red commit" && git add internal/httpapi web/src/api.ts && git commit -q -m "$(cat <<'EOF'
fix(httpapi): a brief with a NUL character answers 400, not 500

Found by /ponytail-review. Postgres text cannot store NUL, so the insert
failed and the client got 500 internal. The brief is now refused before
the database, with a test.

Also from the review: the bare page shows the problems of a 422 next to
its message, and the envelope test uses the shared request helper.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
)" && git log --oneline -5 && git status --short
````

<details><summary>Result (7 lines)</summary>

````text
spec files and lock: identical to the red commit
d10e2c8 fix(httpapi): a brief with a NUL character answers 400, not 500
fbf573e feat(segment): validator, compiler and audience (green)
5ece4ed test(segment): spec tests (red)
9f38c99 feat(httpapi): error envelope and brief validation
e48449a feat(segment): types, catalog and stubs
 M docs/API.md
````

</details>

Review fixes are committed (`d10e2c8`). Writing the evidence into `DECISIONS.md` and closing the item in the plan.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Cost, and when to revisit.** No OR across different fields. Add condition groups if real briefs need them.

**Status:** planned. **Evidence.** To fill: spec tests and fuzz results.
````

With:

````text
**Cost, and when to revisit.** No OR across different fields. Add condition groups if real briefs need them.

**Decided while building (item 5).** The stubs in `e48449a` fixed these before any test existed:

- `Validate` returns every problem, never only the first: problems of the whole rule, then at most one per condition, the first check that fails in the order field, operator, value type, then allowed value or days range.
- `Compile` needs no database values, so the package does no I/O. It refuses everything `Validate` refuses except a value that is not in the database, which is an argument that matches nobody. The caller loads the allowed values and passes them to `Validate`.
- The SQL text depends only on the field and operator of each condition. Two rules that differ only in values 
… (cut; 19 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Cost, and when to revisit.** It depends on the marketer reading the summary.

**Status:** planned. **Evidence.** To fill.
````

With:

````text
**Cost, and when to revisit.** It depends on the marketer reading the summary.

**Status:** implemented, except that `unmapped` is always empty until Claude writes the rule in item 6. **Evidence** (item 5, green `fbf573e`).

- **No empty rule.** `TestValidateRejectsARule` in `internal/segment/segment_spec_test.go`: a rule without conditions is `no_conditions`, and `Compile` returns no text for it. `TestCountAudienceRefusesARuleSegmentCompileRefuses` in `internal/campaign/audience_spec_test.go`: the audience query refuses it too, and it refuses `sms_consent` and `email_consent` as fields.
- **Values checked against the database.** `TestValidateRejectsAValueOutsideTheAllowedSet`: another city, another letter case and a padded value are all `value_not_allowed`. Through HTTP, `
… (cut; 8 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** rails built in item 4; the six parts are planned. **Evidence.** To fill: the red and green commits per part. From item 1
````

With:

````text
**Status:** rails built in item 4; the first of the six parts is done (item 5), five are planned. **Evidence.** To fill: the red and green commits of the other five parts. From item 5, the segment validator and compiler:

- **Stubs `e48449a`, red `5ece4ed`, green `fbf573e`.** The red commit holds the four spec files and four new lines in `spec-tests.lock`, and nothing else. The green commit touches none of them.
- **Two `spec-writer` runs**, one per package. Each got the `go doc -all` of the stubs, the item's spec list, the case's lines, the harness API with its fixture, and the DDL of `users` and `events`. Neither got a function body. Each made Write calls only.
- **Red was observed, not assumed.** Against the stubs all 19 tests and 199 cases failed on an assertion. The stubs were 
… (cut; 10 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
in this session two ordinary source files and `docs/API.md` were changed through a shell script, which the hook does not see.
````

With:

````text
in this session three ordinary source files (`internal/segment/segment.go`, `internal/httpapi/httpapi.go`, `web/src/api.ts`) and `docs/API.md` were changed through a shell script, which the hook does not see.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 5 | Segment rule and audience | yes | M | in progress |
````

With:

````text
| 5 | Segment rule and audience | yes | M | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- A user matched through several events gets one row per channel.

**Done when.** The spec tests are green, and a double click on the bare page is harmless.
````

With:

````text
- A user matched through several events gets one row per channel.

**From item 5.** Until this item, approval queues every user while `audience` shows the rule's count. `campaign.CountAudience` and `segment.Compile` are what materialization builds on. If a spec file goes into `internal/campaign`, tell the spec-writer that the locked `audience_spec_test.go` there already declares `days30`, `inIstanbul`, `cartIn30`, `noCartIn30`, `purchaseIn30`, `noPurchaseIn30`, `ruleBrief`, `ruleIstanbul`, `ruleOnlyCan`, `ruleOnlyZeynep`, `ruleNoPurchase` and `ruleNobody`.

**Done when.** The spec tests are green, and a double click on the bare page is harmless.
````

</details>

**Bash**: Check CLAUDE.md lines that may be outdated and how sessions are exported

````bash
grep -n "Status\.\|internal/campaign \|internal/segment " CLAUDE.md; sed -n 315,350p docs/PLAN.md | grep -n -i "derive\|lease" ; ls ai-sessions | tail -8; sed -n 1,40p ai-sessions/render.py
````

<details><summary>Result (53 lines)</summary>

````text
10:**Status.** The walking skeleton (work item 1) runs end to end on fake logic. The status of every item is in `docs/PLAN.md`. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix this file in the same change.
40:internal/segment        rule types, field catalog, validator, compiler (no I/O)
43:internal/campaign       state machine, approval, materialization
14:- The generation lease from item 3: one generation per campaign at a time, a second POST answers 409. While it is live, deriving the audience and saving content answer 409 too.
33:- A second generation started while one runs answers 409, and a lease left by a killed stream expires.
02-tooling.md
03-walking-skeleton.md
04-schema-seed.md
05-api-contract-design-brief.md
06-claude-design-session.md
07-design-handoff-review.md
08-verification-rails.md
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
… (cut; 53 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
**Status.** The walking skeleton (work item 1) runs end to end on fake logic. The status of every item is in `docs/PLAN.md`.
````

With:

````text
**Status.** The flow runs end to end. The audience is real (item 5); the rule and the copy are still canned, and approval still queues every user. The status of every item is in `docs/PLAN.md`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
internal/campaign       state machine, approval, materialization
````

With:

````text
internal/campaign       state machine, audience query, approval, materialization
````

</details>

**Bash**: Rebuild the running stack and check the NUL fix live

````bash
docker compose up --build -d api web 2>&1 | tail -3 && sleep 3 && curl -s -X POST http://localhost:8080/api/campaigns -H 'Content-Type: application/json' -d '{"brief":"a\u0000b"}' -w '  <- NUL brief: %{http_code}\n' && curl -s http://localhost:8080/api/campaigns/1 | python3 -c "import sys,json; d=json.load(sys.stdin); print('campaign 1:', d['status'], '| matched', d['audience']['matched'])"
````

<details><summary>Result (6 lines)</summary>

````text
Container work-item-5-plan-8382bd-api-1 Started 
 Container work-item-5-plan-8382bd-web-1 Starting 
 Container work-item-5-plan-8382bd-web-1 Started 
{"campaign":null,"error":{"code":"bad_request","message":"The request could not be read.","problems":[]}}
  <- NUL brief: 400
campaign 1: sending | matched 472
````

</details>

**Bash**: Check that the worker is draining the queue

````bash
docker compose exec -T db psql -U app -d app -At -c "SELECT channel, status, count(*) FROM messages GROUP BY 1,2 ORDER BY 1,2" -c "SELECT id, status FROM campaigns ORDER BY id"; git -C . show main:internal/sender/sender.go 2>/dev/null | grep -n "completed" | head -5
````

<details><summary>Result (6 lines)</summary>

````text
email|pending|3175
email|sent|1825
sms|pending|3175
sms|sent|1825
1|sending
64:		UPDATE campaigns c SET status = 'completed', updated_at = now()
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`

**Bash**: Run the whole suite once more and check how earlier sessions were exported

````bash
make test 2>&1 | grep -E "^(ok|FAIL|---|make|internal/.*: |.*Tests |.*passed|.*failed)" ; echo "make-exit=${pipestatus[1]}"; grep -n -i "export" docs/PLAN.md | head -8; tail -5 ai-sessions/08-verification-rails.md | cut -c1-300
````

<details><summary>Result (21 lines)</summary>

````text
internal/campaign/audience_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.416s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.168s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.028s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.056s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.004s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.067s
[2m Test Files [22m [1m[32m1 passed[39m[22m[90m (1)[39m
[2m      Tests [22m [1m[32m1 passed[39m[22m[90m (1)[39m
make-exit=0
63:   - The session is exported to `ai-sessions/NN-title.md` with `python3 ai-sessions/render.py`, which removes keys and personal data. Read the page before committing it.
70:1. **Types and stubs.** Exported types and function signatures, with doc comments that state the contract. Stub bodies return zero values and `ErrNotImplemented`, so each test fails on its own assertion. You review them; they are the spec.
607:- **`ai-sessions/`:** every Claude Code session exported, the Claude Design share link, and an index in order. Keys and personal data are removed. Other AI tools are named.
-rw-r--r--@ 1 user  staff  3723850 Nov 30 14:15 ~/Downloads/session-export-1796037324399.zip
-rw-r--r--@ 1 user  staff  1767419 Nov 30 14:48 ~/Downloads/session-export-1796039308520.zip
` ` ` `

</details>
````

</details>

`make test` is green after the review fixes. Committing the docs, then exporting the session.

**Bash**: Commit the documentation updates

````bash
git add CLAUDE.md DECISIONS.md docs/API.md docs/PLAN.md && git commit -q -m "$(cat <<'EOF'
docs: item 5 done; decisions 3, 5 and 22 carry the evidence

DECISIONS: the contract choices made in the stubs, the red and green
commits, the fuzz numbers, and the audience count against the seeded
cohort. API.md: the rule's limits and day boundary, and the differences
table without the rows item 5 applied. PLAN: status, and a note for item 9
on what it builds on.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
)" && git log --oneline -6 && git status --short
````

<details><summary>Result (6 lines)</summary>

````text
b535d8c docs: item 5 done; decisions 3, 5 and 22 carry the evidence
d10e2c8 fix(httpapi): a brief with a NUL character answers 400, not 500
fbf573e feat(segment): validator, compiler and audience (green)
5ece4ed test(segment): spec tests (red)
9f38c99 feat(httpapi): error envelope and brief validation
e48449a feat(segment): types, catalog and stubs
````

</details>

**export_transcript** `{"session_id": "self"}`
