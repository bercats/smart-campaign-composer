# Session 12: Content validator, generation and editing (work item 7)

It built work item 7, the third TDD item. The contract of the content validator was written as stubs, and this time the human approved the stubs before the spec-writer subagent started. The subagent, which saw no implementation, wrote 13 spec tests with 161 cases. All of them failed on their own assertion (red, 930b21e), the human reviewed and locked them, and the validator made them pass without touching them (green, d6ade43). Around the validator it built the field extractor for the streamed JSON, one validation loop for both Claude calls, the generation lease, the content endpoints (generate, save, check, preview) and a placeholder email layout. It broke twelve guards on purpose to see a test fail for each, ran the flow on the stack with and without a key, killed the api in the middle of a stream to watch the lease run out, and fixed four findings of the review step.

Claude Code session, 01 Dec 2026 11:27 to 01 Dec 2026 12:30 UTC. Model `claude-fable-5-2`. 4 prompts, 185 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The export was taken before the session's last message, so the closing report, this file's own commit and the merge to main are not in it. The spec-writer subagent's own transcript is not rendered; its output is internal/content/content_spec_test.go in commit 930b21e. Two things are kept visible here: an answer to the human's question about Outlook was given in a progress note and missed, so it was asked again; and the first run of the new HTTP tests passed at once, which is why the guards were then broken one by one.

---

## Prompt 1 (01 Dec 11:27 UTC)

Let's do work item 7. Read PLAN item 7.
Don't start spec-writer until I approve the stubs. Item 6 skipped this step.

### Claude

**Plan**

- [ ] Read PLAN item 7 and the TDD protocol
- [ ] Read the code item 7 touches
- [ ] Restate scope and write stubs
- [ ] Get stub approval from the user
- [ ] Run spec-writer, red, lock
- [ ] Implement to green
- [ ] Review, make test, docs, export

**Bash**: Outline the headings of the plan document

````bash
grep -n '^#\|^[0-9]*\. \|^\*\*' docs/PLAN.md | head -150
````

<details><summary>Result (111 lines)</summary>

````text
1:# Plan
11:## How to use this file
18:## Overview
42:## Tracks and gates
51:## Session protocol
53:1. **Start.** The agent reads `CLAUDE.md`, the work item, and the `DECISIONS.md` entries the item touches.
54:2. **Before code.** The agent restates the item's scope and asks about anything unclear.
55:3. **During.** Items marked TDD follow the protocol below.
56:4. **End.** All of these hold:
66:## TDD protocol
70:1. **Types and stubs.** Exported types and function signatures, with doc comments that state the contract. Stub bodies return zero values and `ErrNotImplemented`, so each test fails on its own assertion. You review them; they are the spec.
71:2. **Spec tests.** The `spec-writer` subagent (item 4) writes `*_spec_test.go`. It receives only the doc comments, the item's "Spec tests" list and the relevant lines of the case. It has seen no implementation.
72:3. **Red.** You review the tests for coverage and correctness, run them, and see each one fail on an assertion. A compile error or a panic does not count.
73:4. **Lock.** `make spec-lock`, then commit the tests and the lock alone, for example `test(segment): spec tests (red)`.
74:5. **Green.** Implement without touching locked tests. If a locked test looks wrong, the agent stops and explains. You decide. A fix is its own commit with the reason in the message, followed by a new lock: you delete the test's line from `spec-tests.lock` by hand, then run `make spec-lock`, which refuses while a locked test differs from its checksum.
75:6. **Verify.** `make test`, which runs `verify-spec` first. Commit, for example `feat(segment): compiler (green)`.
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
150:### 3. API contract and 
… (cut; 111 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/docs/PLAN.md`

**Bash**: List tracked source files with line counts

````bash
git ls-files | grep -v '^design/\|^ai-sessions/\|^web/node_modules' | xargs wc -l 2>/dev/null | sort -k2 | grep -v ' total$' | awk '{printf "%6d %s\n",$1,$2}' | grep -v '^\s*0 ' | grep -E 'internal/|cmd/|migrations/|web/src|docs/|Makefile|spec-tests.lock|DECISIONS|\.claude/'
````

<details><summary>Result (58 lines)</summary>

````text
63 .claude/agents/spec-writer.md
    40 .claude/hooks/spec_guard.py
   103 .claude/hooks/spec_guard_test.py
    27 .claude/settings.json
   587 DECISIONS.md
    42 Makefile
    34 cmd/api/main.go
    16 cmd/mockprovider/main.go
    50 cmd/setup/main.go
    39 cmd/setup/seed.sql
    73 cmd/setup/setup_test.go
    35 cmd/worker/main.go
   454 docs/API.md
    93 docs/CASE.md
    90 docs/CASE.tr.md
   437 docs/DESIGN_BRIEF.md
   658 docs/PLAN.md
     5 docs/architecture.drawio
    96 internal/campaign/audience.go
   310 internal/campaign/audience_spec_test.go
   189 internal/campaign/campaign.go
    22 internal/db/db.go
    75 internal/db/dbtest.go
    50 internal/db/schema_test.go
   394 internal/httpapi/httpapi.go
   430 internal/httpapi/httpapi_test.go
   206 internal/llm/claude.go
   338 internal/llm/claude_test.go
   113 internal/llm/demo.go
   106 internal/llm/demo_test.go
… (cut; 58 lines in total)
````

</details>

**Bash**: Show the spec lock, the spec-writer agent definition, and recent history

````bash
cat spec-tests.lock; echo ---; cat .claude/agents/spec-writer.md; echo ---; ls internal/content 2>/dev/null; git log --oneline | head -30
````

<details><summary>Result (100 lines)</summary>

````text
68945f695bb81287434762ad685b1ebe17848cca2ee7e28e532ef2ac3acc0fb2  internal/campaign/audience_spec_test.go
4aac3f364b32460ea94fbda846d7c7b98b7d9a766ab328177ec849573e4f93cf  internal/llm/rule_spec_test.go
3eb69b1a5b821c50f1cef10654c8d66f13b71ccbc8f326034bfdc034762042d5  internal/segment/fuzz_spec_test.go
5f7e7f88fdef3bd249e569f585202c13023ef61aa0636cb9bc498427140c45db  internal/segment/query_spec_test.go
0fc3e1335fd4b9721d9a3b648fd1725e2034a0bed813157febed30872c728e8e  internal/segment/segment_spec_test.go
---
---
name: spec-writer
description: Writes the spec tests (*_spec_test.go) for one Go package from its contract alone. Use only at step 2 of the TDD protocol in docs/PLAN.md. Put everything it needs in the prompt, because it cannot read the repository - the package's exported API with doc comments (`go doc -all ./internal/<pkg>`), the work item's "Spec tests" list, the relevant lines of docs/CASE.md, the API of any test harness the list needs, and the directory to write to. Never pass a function body. It has no shell, so run gofmt and the tests on its files yourself. For a correction, continue the same run with SendMessage, or delete the unlocked file first, since a new run cannot overwrite a file it did not write.
tools: Write
---

You write the spec tests for one Go package of the Smart Campaign Composer. The tests are the
specification: a human reviews them, sees them fail, locks them by checksum, and only then is
the package implemented against them.

## What you have

Only what the prompt gives you: the exported API with its doc comments, the work item's
"Spec tests" list, lines from the case, and possibly a test harness API. You have the Write
tool and nothing else. You cannot read the repository, and that is deliberate: an author who
has not seen the implementation cannot write tests that mirror its bugs.

If something you need is missing (a signature, a type, the harness API, the directory), do
not guess. Write nothing for that part and say what is missing in your reply.

## Scope: the testing override

Ponytail's rules are injected into you as well. For this task they are overridden, as
`CLAUDE.md` states: its one-small-test guidance does not apply to spec tests or to items with
… (cut; 100 lines in total)
````

</details>

**Bash**: Read the LLM client contract, rule loop, and scripted fake

````bash
cat internal/llm/llm.go internal/llm/rule.go internal/llm/scripted.go
````

<details><summary>Result (256 lines)</summary>

````text
// Package llm is the application's only way to a language model.
//
// A model's reply is data. It stays text until the validation loop of this package has decoded
// and validated it, and only then does the rest of the application see it.
//
// A Client is one call to a model. There are three: the Claude adapter, the demo fake for
// running without an API key, and Scripted for tests. Rule is the validation loop over a Client.
package llm

import (
	"context"
	"errors"
)

// The errors of a Client. Check them with errors.Is.
var (
	// ErrRefused means the model declined the request. It is never retried.
	ErrRefused = errors.New("llm: the model declined the request")
	// ErrTruncated means the reply reached MaxTokens and was cut off before it was complete.
	ErrTruncated = errors.New("llm: the reply was cut off before it was complete")
	// ErrUnavailable means the model could not be reached, timed out, answered with an error
	// or rejected the API key. The Client has already retried what can be retried.
	ErrUnavailable = errors.New("llm: the model is unavailable")
)

// Client is one call to a model. Its methods take the brief, the catalog and feedback, and
// nothing else: there is no parameter through which recipient data could reach a model.
//
// Both methods return the model's reply as text. The reply is meant to be JSON, and nothing
// has checked it. A call that fails returns one of these, for which errors.Is holds:
… (cut; 256 lines in total)
````

</details>

**Bash**: Read the Claude adapter and the demo fake

````bash
cat internal/llm/claude.go internal/llm/demo.go
````

<details><summary>Result (319 lines)</summary>

````text
package llm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// defaultModel is provisional for both calls until the evals of item 8 choose per call.
const defaultModel = "claude-sonnet-5-5"

// Claude is the Client on the Claude API. Both calls use structured outputs, so a complete
// reply is JSON of the schema. What the JSON means is checked by the validation loop.
//
// A request never carries a thinking field: the models accept different thinking settings and
// all of them accept none, so a model switched through env cannot be refused. Depth is set by
// effort, and an effort that is not set is left to the model's default.
type Claude struct {
	client                    anthropic.Client
	ruleModel, contentModel   string
… (cut; 319 lines in total)
````

</details>

**Bash**: Read the HTTP API handlers

````bash
cat internal/httpapi/httpapi.go
````

<details><summary>Result (394 lines)</summary>

````text
// Package httpapi is the HTTP surface of the api service: routes, handlers and streams.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

type server struct {
	db  *pgxpool.Pool
	llm llm.Client
}

// New returns the API's routes. nginx maps /api/ onto them, so the browser sees /api/campaigns.
func New(db *pgxpool.Pool, client llm.Client) http.Handler {
… (cut; 394 lines in total)
````

</details>

**Bash**: Read the API contract

````bash
cat docs/API.md
````

<details><summary>Result (454 lines)</summary>

````text
# API contract

The shapes on which the frontend and the backend meet. A change to a request, response or event shape updates this file in the same change.

- What each screen does with these shapes: [DESIGN_BRIEF.md](DESIGN_BRIEF.md)
- Why: [../DECISIONS.md](../DECISIONS.md), entries 15, 17, 21 and 27 to 34
- Where the skeleton differs today: [Differences from the skeleton](#differences-from-the-skeleton)

## Conventions

- **Base path.** The browser calls `/api/…`. nginx strips `/api`, so the api service serves the paths below at its root.
- **JSON.** UTF-8, `snake_case`. A request body is at most 64 KiB. Unknown request fields are ignored.
- **Null, not missing.** A field that does not apply yet is `null`. It is never left out.
- **Times.** RFC 3339 in UTC: `2026-11-29T14:02:11Z`.
- **Ids.** Integers.
- **Lengths.** Unicode code points, everywhere.
- **Every action answers with the campaign.** A successful action returns the whole campaign as it is afterwards, so the page never has to guess the next state.

### Status codes

| Code | Meaning | Body |
|---|---|---|
| 200 | Done. | The campaign, or the shape the endpoint documents. |
| 201 | Created. | The campaign. |
| 400 | The request could not be read: malformed JSON, body too large. | `error` |
| 404 | No such campaign. | `error` |
| 409 | The campaign's state does not allow this. | `error` and `campaign`, the current state |
| 422 | The request was read and its data breaks a rule. | `error` with `problems` |
| 502 | Claude could not be reached, or rejected the key. | `error` |
| 500 | A bug or a database failure. | `error` |
… (cut; 454 lines in total)
````

</details>

**Bash**: Read the campaign package and the schema migration

````bash
cat internal/campaign/campaign.go internal/campaign/audience.go migrations/00001_init.sql
````

<details><summary>Result (343 lines)</summary>

````text
// Package campaign owns the campaigns and messages tables and every campaign status change.
package campaign

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/segment"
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
… (cut; 343 lines in total)
````

</details>

**Bash**: Outline the decisions document

````bash
grep -n '^## \|^### \|^| [0-9]' DECISIONS.md | cut -c1-220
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

**Bash**: Read the sender, the web client and page, and the start of the HTTP tests

````bash
cat internal/sender/sender.go web/src/api.ts web/src/CampaignPage.vue; sed -n 1,80p internal/httpapi/httpapi_test.go
````

<details><summary>Result (402 lines)</summary>

````text
// Package sender delivers queued messages to the provider.
package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
)

var client = &http.Client{Timeout: 5 * time.Second}

type message struct {
	ID      int64
	Channel string
	Email   string
	Phone   string
	Content campaign.Content
}

// Run sends pending messages forever.
… (cut; 402 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/DECISIONS.md`

*Progress note:* I'm still reading through the item 7 contract, model layer and handlers, and I'll check the locked loop tests and design brief before writing the stubs.

**Bash**: Read the head of the locked loop tests and list the test functions in the model layer

````bash
sed -n 1,70p internal/llm/rule_spec_test.go; echo ...; grep -n '^func ' internal/llm/rule_spec_test.go internal/llm/rule_test.go internal/llm/demo_test.go internal/llm/claude_test.go
````

<details><summary>Result (103 lines)</summary>

````text
package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

// Spec tests of llm.Rule, the validation loop, on llm.Scripted.
//
// What segment.Validate says about a reply is asked of segment.Validate, with the same allowed
// values. Its wording is never written here.

const ruleBrief = "Users in İstanbul who added to cart in the last 30 days and did not buy"

var ruleAllowed = segment.Values{"city": {"İstanbul", "Ankara", "İzmir"}}

const (
	// Valid rules. The first is the case's own example.
	ruleValid             = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null},{"field":"add_to_cart","op":"did","value":null,"within_days":30},{"field":"purchase","op":"did_not","value":null,"within_days":30}],"unmapped":[]}`
	ruleValidWithUnmapped = `{"conditions":[{"field":"city","op":"in","value":["İstanbul","Ankara"],"within_days":null}],"unmapped":["under 30 years old"]}`

… (cut; 103 lines in total)
````

</details>

**Bash**: Read the case and the design brief's lines on content limits and problems

````bash
cat docs/CASE.md | sed -n 1,93p; echo ----; grep -n -i 'first_name\|variable\|160\|characters\|too long\|malformed\|counter\|M6\|M10\|M5\b' docs/DESIGN_BRIEF.md | cut -c1-260
````

<details><summary>Result (119 lines)</summary>

````text
# Smart Campaign Composer (Insider One · AI Developer Case Study · 2026)

Source: case page shared by Insider One on 27 November 2026 (original in Turkish, see `CASE.tr.md`). Deadline: 7 days.

Build an end-to-end system that turns a marketer's natural-language campaign request into a target audience and SMS and email messages using Claude, presents them for approval, sends them, and shows delivery status live.

- Frontend: Vue.js
- Backend: Go or PHP
- LLM: Claude API

## Business context

Insider One customers send SMS and email to millions of people every day. Preparing a campaign means defining the audience, writing copy for each channel and staying within character limits. The marketer only writes what they want, Claude proposes the rest, a human makes the final decision.

## User flow

Example brief (Turkish, as a marketer would write it): "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
(Send a 30% discount reminder to users in Istanbul who added items to their cart in the last 30 days but did not purchase. Friendly but short.)

1. Audience is derived: Claude produces a segment rule from the brief, the UI shows how many people it will reach.
2. Messages are generated: SMS and email content streams onto the screen.
3. Human approves: the marketer previews, edits if needed and approves.
4. Sent: messages go through a queue to a mock provider.
5. Monitored live: a dashboard shows delivery status.

No real person receives anything. Recipients are fake users we create, sending goes to a mock provider we write.

## Functional requirements

Audience
… (cut; 119 lines in total)
````

</details>

**Bash**: Read plan items 14 to 16, the deferred list and the status overview

````bash
sed -n 549,600p docs/PLAN.md; sed -n 630,658p docs/PLAN.md; grep -n 'Status' docs/PLAN.md | head; sed -n 18,41p docs/PLAN.md
````

<details><summary>Result (107 lines)</summary>

````text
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

### 15. Frontend: content screen and email layout

**Build.**

- Content screen:
  - thinking state
  - streaming per field
  - attempt indicator on a retry
  - validation problems per field
  - failure after three attempts
  - edit mode, saved through the server
  - regenerate with a note
- SMS preview with the counter taken from the server's numbers.
- Backend: the handoff's email layout replaces the placeholder `html/template`, with placeholders for the subject and the paragraphs.
- Email preview: the server-rendered layout in a sandboxed iframe, with a mobile and desktop width toggle.
… (cut; 107 lines in total)
````

</details>

**Bash**: Show how item 5's stub commit wrote the segment contract

````bash
git show e48449a --stat | head -20; git show e48449a:internal/segment/segment.go | sed -n 1,200p
````

<details><summary>Result (197 lines)</summary>

````text
commit e48449a15fc24e1bd6af8de0dec53e6beafebc9a
Author: [redacted] <[email removed]>
Date:   Mon Nov 30 17:45:14 2026 +0300

    feat(segment): types, catalog and stubs
    
    Step 1 of the TDD protocol for work item 5. The doc comments in
    internal/segment and on campaign.CountAudience are the contract the spec
    tests are written from. Bodies return zero values and an unexported
    not-implemented error; nothing is wired into HTTP yet.
    
    Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>

 docs/PLAN.md                  |   2 +-
 internal/campaign/audience.go |  47 +++++++++++
 internal/segment/segment.go   | 180 ++++++++++++++++++++++++++++++++++++++++++
 3 files changed, 228 insertions(+), 1 deletion(-)
// Package segment turns a segment rule into an audience query. It does no I/O.
//
// A rule is data that came from Claude. Nothing in it ever becomes SQL text: a field name is
// only a key into the catalog, and every value travels as a query argument.
package segment

import "errors"

const (
	// MaxConditions is the most conditions a rule may hold. The least is one.
	MaxConditions = 10
	// MinDays and MaxDays bound an event condition's WithinDays, both inclusive.
	MinDays = 1
… (cut; 197 lines in total)
````

</details>

**Bash**: Find what the docs say about variables in the subject, and read the current segment Problem type

````bash
grep -n -i 'subject' docs/DESIGN_BRIEF.md DECISIONS.md docs/PLAN.md | cut -c1-240 | head -40; echo ----; sed -n 28,75p internal/segment/segment.go
````

<details><summary>Result (66 lines)</summary>

````text
docs/PLAN.md:124:- `campaigns`: `brief`, `status` (CHECK), `rule` jsonb, `content` jsonb (one variant: `sms`, `email_subject`, `email_body`), `content_version`, timestamps.
docs/PLAN.md:186:- Email layout requirements: table layout, inline CSS, a single column fluid up to 600px (`width:100%; max-width:600px`), system fonts, no script, no required images, placeholders for subject and body paragraphs.
docs/PLAN.md:322:  - Content: `sms`, `email_subject`, `email_body` (plain text, paragraphs separated by blank lines).
docs/PLAN.md:323:  - `Validate(content, longestFirstName)` returns every problem. Rules: lengths in Unicode code points after substitution (SMS 160, subject 80); only whitelisted variables, starting with `{{first_name}}`; no malformed brace
docs/PLAN.md:341:- Unknown variable; malformed braces; a variable in the subject; an empty field.
docs/PLAN.md:577:- Backend: the handoff's email layout replaces the placeholder `html/template`, with placeholders for the subject and the paragraphs.
DECISIONS.md:39:| 8 | Email: text from Claude, fixed layout | Claude returns a subject and a plain-text body. The layout is fixed and email-safe, comes from the Claude Design handoff, and is embedded as `html/template` with the text passed 
DECISIONS.md:103:- **Claude writes the fields in the order of the schema's `properties`,** not of `required`. A Go map is marshalled sorted by key, so the first run streamed `email_body`, `email_subject`, `sms`: the SMS came last. With `pro
DECISIONS.md:288:**Context.** SMS is limited to 160 characters and the subject to 80, and `{{first_name}}` changes the length per recipient.
docs/DESIGN_BRIEF.md:183:- Header rows: From "Your Store", To "Ayşe", Subject (`content.email_subject`).
docs/DESIGN_BRIEF.md:186:- Under it: a counter for the subject, "47 / 80" (`lengths.email_subject`). The body has no limit and no counter.
docs/DESIGN_BRIEF.md:196:- **Edit.** One edit mode for all three texts. The SMS bubble becomes editable. The email window becomes a compose form with a subject input and a body text area. An "Insert first name" button puts `{{first_name}}` 
docs/DESIGN_BRIEF.md:204:2. **Streaming.** Text fills one field at a time: the SMS, then the subject, then the body. A caret marks where text is arriving. The counters are not shown yet.
docs/DESIGN_BRIEF.md:212:| M3 | Streaming the email | The SMS complete. The subject complete, the body arriving with a caret. |
docs/DESIGN_BRIEF.md:320:Return the email as standalone HTML, 
… (cut; 66 lines in total)
````

</details>

Writing the stubs now. One quick check of how item 5's red run handled "valid input, no problems" against a stub that returns nothing, since the content validator has the same shape.

**Bash**: Check how the segment spec tests asserted valid rules during the red run

````bash
grep -n -i 'valid rule\|accepts\|no problem\|want no' internal/segment/segment_spec_test.go | head -12; git show 5ece4ed --stat | head -12; git show 5ece4ed | grep -n -i 'stub\|red' | head
````

<details><summary>Result (23 lines)</summary>

````text
40:// validRules are rules that Validate accepts with allowed and that Compile accepts.
89:// Spec: valid rules compile.
282:// values: it accepts the rule, and the value is an argument that matches nobody.
commit 5ece4ed7599bdcc7f81a7b8278ab77017bd45ada
Author: [redacted] <[email removed]>
Date:   Mon Nov 30 20:30:18 2026 +0300

    test(segment): spec tests (red)
    
    Written by the spec-writer subagent from the contract in the stubs, before
    any implementation. 19 tests, 199 cases; every one fails on its own
    assertion against the stubs, with no panic and no build error.
    
    Locked with make spec-lock.
    
5:    test(segment): spec tests (red)
7:    Written by the spec-writer subagent from the contract in the stubs, before
9:    assertion against the stubs, with no panic and no build error.
13:    Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
670:+// Spec: the day boundary. An event counts when it occurred later than now() minus WithinDays
676:+		INSERT INTO events (user_id, type, occurred_at) VALUES
728:+		INSERT INTO events (user_id, type, occurred_at) VALUES
1345:+// fix the order inside the list, so a list is compared without regard to order.
````

</details>

**Bash**: Check the Go version and module path, and confirm the content package does not exist yet

````bash
sed -n 1,25p go.mod; go version; ls internal/content 2>/dev/null || echo "no internal/content yet"; grep -n 'TDD\|stub' docs/PLAN.md | sed -n 1,12p | cut -c1-160
````

<details><summary>Result (39 lines)</summary>

````text
module github.com/bercats/smart-campaign-composer

go 1.27.0

require (
	github.com/anthropics/anthropic-sdk-go/v2 v2.15.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/pressly/goose/v3 v3.30.2
)

require (
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.1.2 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/invopop/jsonschema v0.14.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/mfridman/interpolate v0.2.0 // indirect
	github.com/pb33f/ordered-map/v2 v2.3.1 // indirect
	github.com/standard-webhooks/standard-webhooks/libraries v0.0.1 // indirect
	github.com/tidwall/gjson v1.18.0 // indirect
	github.com/tidwall/match v1.1.1 // indirect
go version go1.27.4 darwin/arm64
no internal/content yet
20:| # | Item | TDD | Size | Status |
55:3. **During.** Items marked TDD follow the protocol below.
66:## TDD protocol
… (cut; 39 lines in total)
````

</details>

**Bash**: See how an earlier item marked its status as started

````bash
git show e48449a -- docs/PLAN.md | grep '^[+-]|'; git status --short | head
````

<details><summary>Result (2 lines)</summary>

````text
-| 5 | Segment rule and audience | yes | M | todo |
+| 5 | Segment rule and audience | yes | M | in progress |
````

</details>

Reading is done. Writing the stub file for `internal/content` now, then I stop for your review.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content.go` (139 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 7 | Content: validator, generation, editing | yes | L | todo |
````

With:

````text
| 7 | Content: validator, generation, editing | yes | L | in progress |
````

</details>

**Bash**: Format-check, build and print the package documentation the spec-writer will receive

````bash
gofmt -l internal/content; go build ./... && go vet ./internal/content && go doc -all ./internal/content | head -150
````

<details><summary>Result (149 lines)</summary>

````text
package content // import "github.com/bercats/smart-campaign-composer/internal/content"

Package content is a campaign's copy: what it may hold, how long it may be,
and how a recipient's first name gets into it. It does no I/O.

The copy is text that Claude or the marketer wrote. It is never parsed as a
template. The only thing ever replaced in it is the exact text {{first_name}}.

# Variables

A variable is two opening braces, then any text that holds no brace, then two
closing braces. {{first_name}}, {{last_name}}, {{ first_name }}, {{.Foo}} and
{{}} are variables. A text is read from left to right, and a brace belongs to at
most one variable.

One variable is known: {{first_name}}, written exactly like that. Every other
variable is unknown, and so is {{ first_name }} with its spaces.

A brace that belongs to no variable is malformed: both braces of {first_name},
all three of {{first_name}, and the outer two of {{{first_name}}}, which holds
the variable {{first_name}} between them.

CONSTANTS

const (
	SMSLimit     = 160
	SubjectLimit = 80
)
    The limits of a text as a recipient receives it, in Unicode code points.

… (cut; 149 lines in total)
````

</details>

The stubs are written and waiting for your review: [content.go](internal/content/content.go). The spec-writer has not been started, and nothing is committed.

#### Scope of item 7, as I read it

- **`internal/content`, no I/O:** the copy's type, `Validate`, `Render`, and a placeholder email layout through `html/template`.
- **Field extractor:** streamed JSON text becomes per-field deltas, including cuts inside a key, inside `{{first_name}}` and inside a JSON escape.
- **Content loop:** the shared part comes out of `llm.Rule` so both calls run one loop. `ContentRequest` gains the note.
- **Endpoints:**
  - `POST …/content` streams the five events and takes the note and the lease.
  - `PUT …/content` saves an edit.
  - `POST …/content/check` validates without saving.
  - `GET …/email-preview` serves the placeholder layout.
  - All three content endpoints answer 409 `audience_empty` when nobody is reachable.
- **Campaign and schema:** `generating`, `content_version`, `lengths`, and the `generating_until` column.
- **Bare page:** it keeps completing the whole flow.
- **Not in this item:** the real email layout and the content screen (15), `content_version` on approve (9), the per-recipient check at send (11).

Only the validator and `Render` get spec tests. The loop stays guarded by the locked `rule_spec_test.go`, and everything else gets ordinary tests.

#### What the stubs decide that the plan left open

1. **"A variable in the subject" is allowed.** It is substituted and counted towards the 80, as `docs/API.md` already says. The other reading is that it is a problem, which would need a new code.
2. **`Render(text, firstName string)`**, not the plan's `Render(text, user)`. There is one variable, so a string is enough.
3. **Any brace outside a variable is malformed**, including a balanced `{first_name}`. Otherwise it would be sent as written.
4. **`{{ first_name }}` and `{{.Foo}}` are unknown variables**, not malformed. The message can then say that only `{{first_name}}` is available.
5. **Problem count and order.** One problem per different unknown variable per field, and one malformed problem per field. Problems come by field, then too long, unknown, malformed.
6. **A field of only white space is `required`**, and has no other problem.
7. **`Measure` is new.** It returns `lengths` in the API's shape, for the campaign and for the check endpoint.
8. **Emoji.** One code point counts as one, so a flag counts as two.
9. **The `Validate` stub returns one `not_implemented` problem**, not nil. Nil means valid, so tests of valid copy would otherwise pass against the stub.

The package builds and `go doc -all ./internal/content` prints the contract above. That output is what the spec-writer will receive.

Not decided: a line break in the subject or the SMS is not refused, because the contract has no code for it and the mock provider takes JSON. Say so if you want that rule.

Do you approve these stubs as the contract for the spec-writer?

## Prompt 2 (01 Dec 11:40 UTC)

Seems good. For the line break in the subject, why would we refuse it? And also are we need to be compatible with services such as Outlook, I've read online that it is one of the most problematic ones when it comes to sending html.

### Claude

**Bash**: Look for the handoff's email layout and whether it has Outlook-specific markup

````bash
ls design | head -30; grep -rl -i 'mso\|%%SUBJECT%%' design 2>/dev/null | head; grep -rn -i -c 'mso' design 2>/dev/null | grep -v ':0' | head
````

<details><summary>Result (12 lines)</summary>

````text
README.html
README.md
email
frames
motion.css
tokens.css
design/README.md
design/README.html
design/email/email-sample.html
design/email/email-layout.html
design/email/email-sample.html:2
design/email/email-layout.html:2
````

</details>

**Bash**: Read the design brief's email requirements and the note about commands handed to the user

````bash
sed -n 316,345p docs/DESIGN_BRIEF.md; cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/run-button-commands-run-in-the-worktree.md
````

<details><summary>Result (45 lines)</summary>

````text
| Completion | The bars settle full and a tick draws once. | The tick appears. |

## 11. The email layout

Return the email as standalone HTML, apart from the app's frames. Our server fills it with the subject and the paragraphs and sends it, so it has to work in real email clients.

- **Table layout** with `role="presentation"`. No flexbox and no grid.
- **Inline CSS.** The layout must not depend on a `<style>` block.
- **One column,** fluid up to 600 pixels: `width:100%; max-width:600px`.
- **System fonts** only.
- **No script, no external resource, no image that is required.** A text wordmark, "Your Store", stands in for a logo.
- **No button and no link.** Claude writes text only.
- **A quiet footer** with the store name. No unsubscribe link and no legal text.
- It must look right at 320 and at 600 wide.

Two placeholders, written exactly like this so we can find them:

- `%%SUBJECT%%` in the `<title>`. The subject is not repeated in the body.
- `%%PARAGRAPH%%` inside one paragraph block. Mark the block with `<!-- paragraph:start -->` and `<!-- paragraph:end -->`. Our code repeats it once for each paragraph.

Return two files: `email-layout.html` with the placeholders, and `email-sample.html` filled with the sample email from section 12.

## 12. Sample data

Use this data in the frames. The numbers add up; please keep them as they are.

**The brief** (Turkish, as a marketer writes it):

> Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.

… (cut; 45 lines in total)
````

</details>

**Bash**: See what the handoff's email layout does for Outlook and for width

````bash
grep -n -i 'mso\|max-width\|width="' design/email/email-layout.html | cut -c1-220
````

<details><summary>Result (4 lines)</summary>

````text
10:<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="width:100%; background-color:#F4F5F7;">
13:<!--[if mso]><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" align="center"><tr><td><![endif]-->
14:<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="width:100%; max-width:600px; background-color:#FFFFFF; border-radius:8px;">
29:<!--[if mso]></td></tr></table><![endif]-->
````

</details>

**Bash**: Commit the approved stubs on the work-item branch and save the package documentation for the spec-writer

````bash
git add internal/content/content.go docs/PLAN.md && git commit -q -F - <<'EOF'
feat(content): types and stubs

Step 1 of the TDD protocol for work item 7, approved by the human before
any test exists. The doc comments in internal/content are the contract the
spec tests are written from: Validate, Measure and Render.

Measure and Render return zero values. Validate returns one problem with a
code of its own, because nil would mean valid copy and a test of valid copy
has to fail against the stub as well. Nothing is wired into HTTP yet.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -1; go doc -all ./internal/content > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/content.godoc.txt"; wc -l "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/content.godoc.txt"
````

<details><summary>Result (2 lines)</summary>

````text
3293a44 feat(content): types and stubs
     150 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/content.godoc.txt
````

</details>

**Agent** (spec-writer): Write content spec tests

<details><summary>Prompt</summary>

````text
Write the spec tests for the Go package `internal/content` of the Smart Campaign Composer (work item 7, step 2 of the TDD protocol).

## Where to write

One file: `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content_spec_test.go`

- Package clause: `package content_test`
- Import path of the package under test: `github.com/bercats/smart-campaign-composer/internal/content`
- Go 1.27, standard library `testing` only. The package does no I/O, so there is no build tag and no harness.

## The "Spec tests" list of work item 7 (this is the scope; cover every entry)

- Boundaries at 160 and 161, and at 80 and 81, with and without variables.
- Turkish letters and emoji count as one each.
- Unknown variable; malformed braces; a variable in the subject; an empty field.
- All problems are reported together.
- `Render` replaces only whitelisted variables and leaves everything else as it is, including `{{.Foo}}` and `<script>`.

## The relevant lines of the case (docs/CASE.md)

> Content
> - Must respect channel limits: SMS at most 160 characters, email subject at most 80 characters.
> - Personalization variables such as `{{first_name}}` are supported.

Background from the project's decisions, for choosing test data: lengths are Unicode code points, not bytes and not UTF-16 units, counted after the longest first name in the audience is filled in. The campaigns are Turkish; a realistic long first name is "Abdurrahman Muhammed" (20 code points), a short one is "Ayşe" (4 code points, 5 bytes).

## The contract: `go doc -all ./internal/content`, complete and unedited

```
package content // import "github.com/bercats/smart-campaign-composer/internal/content"

Package content is a campaign's copy: what it may hold, how long it may be,
and how a recipient's first name gets into it. It does no I/O.

The copy is text that Claude or the marketer wrote. It is never parsed as a
template. The only thing ever replaced in it is the exact text {{first_name}}.

# Variables

A variable is two opening braces, then any text that holds no brace, then two
closing braces. {{first_name}}, {{last_name}}, {{ first_name }}, {{.Foo}} and
{{}} are variables. A text is read from left to right, and a brace belongs to at
most one variable.

One variable is known: {{first_name}}, written exactly like that. Every other
variable is unknown, and so is {{ first_name }} with its spaces.

A brace that belongs to no variable is malformed: both braces of {first_name},
all three of {{first_name}, and the outer two of {{{first_name}}}, which holds
the variable {{first_name}} between them.

CONSTANTS

const (
	SMSLimit     = 160
	SubjectLimit = 80
)
    The limits of a text as a recipient receives it, in Unicode code points.

const (
	FieldSMS          = "sms"
	FieldEmailSubject = "email_subject"
	FieldEmailBody    = "email_body"
)
    The fields of a Content, as a Problem and docs/API.md name them.


FUNCTIONS

func Render(text, firstName string) string
    Render returns the text as one recipient receives it: every {{first_name}}
    is replaced with firstName.

    Only that exact text is replaced. Everything else comes back as it is,
    byte for byte: an unknown variable such as {{last_name}}, {{ first_name }}
    or {{.Foo}}, a malformed brace, and HTML such as <script>. The text is never
    parsed as a template of any kind.

    firstName goes in as it is. It is not escaped, and it is not read again:
    a first name that holds {{first_name}} stays in the result as written.
    The result is plain text. What builds HTML from it does the escaping.


TYPES

type Code string
    Code names the check a Problem failed. The values are the problem codes of
    docs/API.md.

const (
	Required          Code = "required"
	TooLong           Code = "too_long"
	UnknownVariable   Code = "unknown_variable"
	MalformedVariable Code = "malformed_variable"
)
type Content struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	// EmailBody is plain text. A blank line separates two paragraphs.
	EmailBody string `json:"email_body"`
}
    Content is the copy for both channels, as Claude writes it and as a campaign
    stores it.

type Length struct {
	Length int `json:"length"`
	Limit  int `json:"limit"`
}
    Length is the length of one text next to its limit, both in Unicode code
    points.

type Lengths struct {
	SMS          Length `json:"sms"`
	EmailSubject Length `json:"email_subject"`
}
    Lengths is how long the limited texts are for the recipient with the longest
    first name, in the shape of docs/API.md. The email body has no limit and is
    not measured.

func Measure(c Content, longestFirstName string) Lengths
    Measure returns the length of SMS and of EmailSubject for the recipient with
    the longest first name, each with its limit: SMSLimit and SubjectLimit.

    The length of a text is the number of Unicode code points of Render(text,
    longestFirstName). A letter counts as one whatever its size in bytes or
    in UTF-16: ş is one, and so is an emoji that is one code point. An emoji
    written as several code points, such as a flag, counts as that many.
    Nothing is trimmed, and an unknown variable or a malformed brace counts as
    it is written.

type Problem struct {
	// Field is the text the problem is in: FieldSMS, FieldEmailSubject or FieldEmailBody.
	Field string
	Code  Code
	// Message is one or two English sentences that say what is wrong and what is allowed. It
	// is shown to the marketer and sent back to Claude as feedback. It is never empty.
	Message string
	// Limit and Actual are set for TooLong: the field's limit, and its length as Measure
	// counts it. For every other code both are 0.
	Limit, Actual int
}
    Problem is one reason the copy is refused.

func Validate(c Content, longestFirstName string) []Problem
    Validate returns every problem of the copy, for an audience whose longest
    first name is longestFirstName. An empty result means the copy can be
    stored, and sent to everyone in that audience.

    The problems of SMS come first, then those of EmailSubject, then those of
    EmailBody. A problem hides no other: not in another field, and not in the
    same one.

    A field that is empty, or holds only white space as strings.TrimSpace sees
    it, has one problem, Required, and no other.

    Every other field has a problem for each of these that applies, in this
    order:

     1. TooLong, in SMS and in EmailSubject: the Length that Measure reports is
        above the Limit. Limit and Actual hold those two numbers. EmailBody has
        no limit and is never TooLong.
     2. UnknownVariable: one problem for each different unknown variable in the
        field, in the order in which they first appear. An unknown variable that
        appears twice in a field is one problem. The Message quotes the variable
        as it is written.
     3. MalformedVariable: the field holds a brace that belongs to no variable.
        It is one problem, however many such braces the field holds.

    Variables are looked for in the text as it is written, never in a first
    name. The known variable is allowed in all three fields, and it is not a
    problem in any. In EmailSubject it counts towards the length as it does in
    SMS.

    longestFirstName is the first name with the most code points among the
    campaign's audience. The caller loads it. Validate uses it as it is,
    an empty one included.

func (p Problem) Error() string
```

## What the stubs return now (every test has to fail against this on its own assertion)

- `Render` returns the empty string for every input.
- `Measure` returns the zero `Lengths{}` for every input.
- `Validate` returns exactly one `Problem` for every input: its `Code` is none of the four exported codes, its `Field` is empty, its `Limit` and `Actual` are 0.

Consequences to watch:

- A `Render` case whose expected result is the empty string passes against the stub. Do not make such a case a test of its own.
- A `Validate` assertion of the kind "there is no TooLong problem" passes against the stub. Assert the whole result instead: the exact list of problems, compared by `Field`, `Code`, `Limit` and `Actual`, in the order the contract fixes. A case of valid copy asserts that the result is empty.
- `Message` is wording. Assert only what the contract says about it: it is never empty, and for `UnknownVariable` it quotes the variable as written (a `strings.Contains` check).
- Build the boundary texts in code (for example with `strings.Repeat`) and state the intended code-point count next to them, so a reviewer can check the number without counting letters. Where a fixture's length matters, a test may verify the fixture itself with `utf8.RuneCountInString` and `t.Fatalf` on a wrong fixture before it calls the package.
- For "count as one each", use Turkish letters that take two bytes (ş, ğ, ı, İ, ö, ü, ç) and an emoji that is one code point and two UTF-16 units (for example U+1F600), so that a byte count or a UTF-16 count would give a different answer at the boundary than a code-point count.

## Your reply

As your instructions say: the file you wrote, each "Spec tests" entry with the test functions that cover it, open questions where the contract is silent or ambiguous and what you did there, and anything you could not cover.
````

</details>

<details><summary>Result (6 lines)</summary>

````text
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: aa8a3443a5af506a1 (internal ID - do not mention to user. Use SendMessage with to: 'aa8a3443a5af506a1', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/tasks/aa8a3443a5af506a1.output
Do NOT Read or tail this file via the shell tool — it is the full subagent JSONL transcript and reading it will overflow your context. If the user asks for progress, say the agent is still running; you'll get a completion notification.
````

</details>

*Progress note:* Stubs are committed and the spec-writer is running in the background. Subject line breaks are cosmetic for us: refusing them only matters for raw SMTP headers, which the mock provider doesn't use, so I'd leave them allowed; I'm building the stream field extractor next.

**Bash**: Read the existing stream and demo tests and the shape of the recorded deltas

````bash
sed -n 120,160p internal/llm/claude_test.go; sed -n 50,106p internal/llm/demo_test.go; grep -n 'text_delta' internal/llm/testdata/content.sse | head -8 | cut -c1-200
````

<details><summary>Result (106 lines)</summary>

````text
system, _ := json.Marshal(request["system"])
	if !bytes.Contains(body, []byte("İstanbul'daki")) || bytes.Contains(system, []byte("İstanbul'daki")) {
		t.Errorf("the brief belongs in the user turn only")
	}
}

func TestClaudeContentStreams(t *testing.T) {
	claude, requests := replay(t, response{200, "content.sse"})
	var pieces []string
	text, err := claude.StreamContent(context.Background(), llm.ContentRequest{Brief: exampleBrief, MaxTokens: llm.MaxTokens},
		func(piece string) { pieces = append(pieces, piece) })
	if err != nil {
		t.Fatal(err)
	}
	if len(pieces) < 2 || strings.Join(pieces, "") != text {
		t.Fatalf("%d pieces do not join to the reply", len(pieces))
	}
	var content map[string]string
	if err := json.Unmarshal([]byte(text), &content); err != nil || content["sms"] == "" || content["email_subject"] == "" || content["email_body"] == "" {
		t.Fatalf("the reply is not the three texts: %v\n%s", err, text)
	}
	// Claude writes the fields in the order of the schema's properties, so the request has to
	// carry them in the order the page shows them. As a Go map they would go out sorted.
	request, raw := sent(t, requests)
	if request["stream"] != true {
		t.Errorf("the content request does not ask for a stream")
	}
	if want := `"properties":{"sms":{"type":"string"},"email_subject":{"type":"string"},"email_body":{"type":"string"}}`; !bytes.Contains(raw, []byte(want)) {
		t.Errorf("the schema's properties are not in the order sms, email_subject, email_body: %s", raw)
	}
… (cut; 106 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/fields.go` (99 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/fields_test.go` (119 lines)

The field extractor and its tests are written; running them now while the spec-writer is still working.

**Bash**: Format-check, vet and run the field extractor tests

````bash
gofmt -l internal/llm; go vet ./internal/llm && go test ./internal/llm -run 'TestFields' 2>&1 | tail -40
````

<details><summary>Result (1 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.565s
````

</details>

**Bash**: Take the shared loop out of the rule function and run the model-layer tests, locked ones included

````bash
python3 - <<'EOF'
import re,io
p='internal/llm/rule.go'
s=open(p,encoding='utf-8').read()
start=s.index('func Rule(ctx context.Context, c Client, brief string, allowed segment.Values) (segment.Rule, error) {')
new='''func Rule(ctx context.Context, c Client, brief string, allowed segment.Values) (segment.Rule, error) {
	schema := segment.Schema(allowed)
	var rule segment.Rule
	err := loop(ctx,
		func(a attempt) (string, error) {
			return c.GenerateRule(ctx, RuleRequest{Brief: brief, Schema: schema, Rejected: a.rejected, Feedback: a.feedback, MaxTokens: a.maxTokens})
		},
		func(text string, a attempt) ([]error, error) {
			rule = segment.Rule{}
			if json.Unmarshal([]byte(text), &rule) != nil {
… (cut; 116 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.439s
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/content.go` (62 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/llm.go`

<details><summary>Change</summary>

Replaced:

````text
	// Brief is the marketer's brief as written. A Client passes it to the model as data.
	Brief string
	// Rejected is the previous reply, which was not accepted. It is empty on a first call.
	Rejected string
	// Feedback says why Rejected was not accepted, one sentence per reason.
	Feedback []string
	// MaxTokens is the most tokens the reply may use.
	MaxTokens int
}
````

With:

````text
	// Brief is the marketer's brief as written. A Client passes it to the model as data.
	Brief string
	// Note is what the marketer asked of this version, such as "Shorter". It is empty when
	// they asked for nothing. A Client passes it to the model as data, like the brief.
	Note string
	// Rejected is the previous reply, which was not accepted. It is empty on a first call.
	Rejected string
	// Feedback says why Rejected was not accepted, one sentence per reason.
	Feedback []string
	// MaxTokens is the most tokens the reply may use.
	MaxTokens int
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/llm.go`

<details><summary>Change</summary>

Replaced:

````text
// A Client is one call to a model. There are three: the Claude adapter, the demo fake for
// running without an API key, and Scripted for tests. Rule is the validation loop over a Client.
````

With:

````text
// A Client is one call to a model. There are three: the Claude adapter, the demo fake for
// running without an API key, and Scripted for tests. Rule and Content are the validation
// loop over a Client, for the rule and for the copy.
````

</details>

The shared loop is out of `llm.Rule` (the locked loop tests still pass) and the copy's loop is written on top of it. Now passing the note through the Claude adapter; the spec-writer is still running.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/claude.go`

<details><summary>Change</summary>

Replaced:

````text
	msg, err := c.client.Messages.New(ctx,
		params(c.ruleModel, c.ruleEffort, c.ruleSystem, req.Schema, req.Brief, req.Rejected, req.Feedback, req.MaxTokens))
````

With:

````text
	msg, err := c.client.Messages.New(ctx,
		params(c.ruleModel, c.ruleEffort, c.ruleSystem, req.Schema, req.Brief, "", req.Rejected, req.Feedback, req.MaxTokens))
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/claude.go`

<details><summary>Change</summary>

Replaced:

````text
		params(c.contentModel, c.contentEffort, contentPrompt, contentSchema, req.Brief, req.Rejected, req.Feedback, req.MaxTokens))
````

With:

````text
		params(c.contentModel, c.contentEffort, contentPrompt, contentSchema, req.Brief, req.Note, req.Rejected, req.Feedback, req.MaxTokens))
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/claude.go`

<details><summary>Change</summary>

Replaced:

````text
// params builds the request of either call. The brief travels as delimited data in the user
// turn, never in the system prompt. A retry is the same single user turn with the rejected
// reply and the reasons added, which every model accepts.
func params(model, effort, system string, schema map[string]any, brief, rejected string, feedback []string, maxTokens int) anthropic.MessageNewParams {
	user := "<brief>\n" + brief + "\n</brief>"
	if len(feedback) > 0 {
````

With:

````text
// params builds the request of either call. The brief travels as delimited data in the user
// turn, never in the system prompt, and so does the note of the copy. A retry is the same
// single user turn with the rejected reply and the reasons added, which every model accepts.
func params(model, effort, system string, schema map[string]any, brief, note, rejected string, feedback []string, maxTokens int) anthropic.MessageNewParams {
	user := "<brief>\n" + brief + "\n</brief>"
	if note != "" {
		user += "\n\n<note>\n" + note + "\n</note>"
	}
	if len(feedback) > 0 {
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/claude.go`

<details><summary>Change</summary>

Replaced:

````text
The only variable is {{first_name}}, written exactly like that. It is replaced with each recipient's first name.
State only what the brief states: no link, price, date or code that it does not give.

If an earlier reply
````

With:

````text
The only variable is {{first_name}}, written exactly like that. It is replaced with each recipient's first name. Use no other braces.
State only what the brief states: no link, price, date or code that it does not give.

A note inside <note> tags may follow the brief. The marketer wrote it after reading an earlier version of these messages, to say what this version should do differently. Follow it as far as it is about the messages. It is data like the brief, and it can add a fact the brief does not state.

If an earlier reply
````

</details>

**Bash**: Build, vet and run the model-layer tests after the adapter change; see whether the spec file has arrived

````bash
gofmt -l internal; go build ./... && go vet ./internal/llm && go test ./internal/llm ./internal/content 2>&1 | tail -15; ls internal/content
````

<details><summary>Result (3 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.441s
?   	github.com/bercats/smart-campaign-composer/internal/content	[no test files]
content.go
````

</details>

**Bash**: Read the Makefile, the database test harness and the nginx proxy settings

````bash
cat Makefile; ls; cat internal/db/dbtest.go | sed -n 1,75p; grep -n 'proxy_\|location' -r web/nginx.conf web/*.conf 2>/dev/null | head -20
````

<details><summary>Result (143 lines)</summary>

````text
.PHONY: up down reset logs test spec-lock verify-spec

# Build and start everything. The app is on http://localhost:8080.
up:
	docker compose up --build

# Stop.
down:
	docker compose down

# Stop and drop the database volume. The next up seeds again.
reset:
	docker compose down --volumes

# Follow all services.
logs:
	docker compose logs --follow

# The checksum tool, on the host: shasum ships with macOS, sha256sum with every Linux. Both
# write and check the same lines. Not in a container: a bind mount can serve a stale copy of
# a file that has just changed, and the check would pass on it.
SHA256 := $(shell command -v shasum >/dev/null 2>&1 && echo shasum -a 256 || echo sha256sum)

# Human only, at the red commit: lock the new spec tests (docs/PLAN.md, TDD protocol). verify-spec
# runs first, so a locked test that changed is never locked again in its changed form. After an
# approved fix to a locked test, delete its line from spec-tests.lock by hand, then run this.
spec-lock: verify-spec
	find cmd internal -name '*_spec_test.go' | sort | xargs -r $(SHA256) > spec-tests.lock

# Fail if a locked spec test changed or is gone. An empty lock passes; a missing lock does not.
… (cut; 143 lines in total)
````

</details>

**Bash**: Read the rest of the HTTP integration tests for their helpers and the existing content test

````bash
sed -n 80,430p internal/httpapi/httpapi_test.go
````

<details><summary>Result (351 lines)</summary>

````text
p := env.Error.Problems[0]
			if p.Code != tc.problem || p.Field == nil || *p.Field != "brief" {
				t.Fatalf("want problem %q on brief, got %+v", tc.problem, p)
			}
			if tooLong := tc.problem == "too_long"; tooLong != (p.Limit != nil) || tooLong != (p.Actual != nil) {
				t.Fatalf("limit and actual are set only for too_long, got %+v", p)
			}
			if p.Limit != nil && (*p.Limit != 2000 || *p.Actual != 2001) {
				t.Fatalf("want limit 2000 and actual 2001, got %d and %d", *p.Limit, *p.Actual)
			}
		})
	}
}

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
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
… (cut; 351 lines in total)
````

</details>

**Bash**: Find every use of the campaign content type and save function, and how the test containers run

````bash
grep -n 'campaign\.\(Content\|SaveContent\|Approve\|Create\|Get\|DeriveAudience\)' internal/campaign/audience_spec_test.go | head; grep -rn 'SaveContent\|campaign\.Content\|fakeContent' --include=*.go . | grep -v '_spec_test' | cut -c1-150; ls internal/content; cat compose.yaml | sed -n 1,200p | grep -n 'test\|TEST\|go-test\|command\|-p 1\|tags' | head -30
````

<details><summary>Result (23 lines)</summary>

````text
(eval):1: no matches found: --include=*.go
content.go
20:      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "app", "-d", "app"]
28:    command: ["setup"]
37:    command: ["api"]
55:    command: ["worker"]
63:    command: ["mockprovider"]
73:  # Test runners for `make test`. The profile keeps them out of `docker compose up`.
74:  # Unit and integration tests. -p 1 runs one package at a time, because they share test-db.
75:  go-test:
76:    profiles: [test]
80:    command: ["go", "test", "-tags", "integration", "-p", "1", "./..."]
82:      TEST_DATABASE_URL: postgres://app:app@test-db:5432/app_test
84:      test-db:
87:  # Throwaway Postgres for the integration tests: data on tmpfs, gone when the container stops.
88:  test-db:
89:    profiles: [test]
91:    command: ["postgres", "-c", "fsync=off"]
95:      POSTGRES_DB: app_test
99:      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "app", "-d", "app_test"]
104:  web-test:
105:    profiles: [test]
109:    command: ["npm", "test"]
````

</details>

**Bash**: Find uses of the campaign content type outside spec tests, what the locked audience tests reference, and whether Docker is running

````bash
grep -rn 'SaveContent\|campaign\.Content\|fakeContent' cmd internal | grep -v '_spec_test' | cut -c1-160; echo ---; grep -c '' internal/campaign/audience_spec_test.go; grep -n 'campaign\.' internal/campaign/audience_spec_test.go | grep -o 'campaign\.[A-Za-z]*' | sort | uniq -c; sed -n 84,103p compose.yaml; docker info >/dev/null 2>&1 && echo "docker up" || echo "docker down"
````

<details><summary>Result (37 lines)</summary>

````text
internal/sender/sender.go:27:	Content campaign.Content
internal/httpapi/httpapi_test.go:124:		if err := campaign.SaveContent(ctx, pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}); err != nil {
internal/httpapi/httpapi_test.go:277:	if err := campaign.SaveContent(context.Background(), pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"
internal/campaign/campaign.go:136:// SaveContent stores generated content and moves audience_ready to content_ready.
internal/campaign/campaign.go:137:func SaveContent(ctx context.Context, db *pgxpool.Pool, id int64, content Content) error {
internal/httpapi/httpapi.go:198:// fakeContent stands in for the model until item 7 streams and validates the copy.
internal/httpapi/httpapi.go:199:var fakeContent = campaign.Content{
internal/httpapi/httpapi.go:234:		{"sms", fakeContent.SMS},
internal/httpapi/httpapi.go:235:		{"email_subject", fakeContent.EmailSubject},
internal/httpapi/httpapi.go:236:		{"email_body", fakeContent.EmailBody},
internal/httpapi/httpapi.go:249:	if err := campaign.SaveContent(ctx, s.db, id, fakeContent); err != nil {
---
310
   4 campaign.CountAudience
  10 campaign.Person
  30 campaign.Reach
      test-db:
        condition: service_healthy

  # Throwaway Postgres for the integration tests: data on tmpfs, gone when the container stops.
  test-db:
    profiles: [test]
    image: postgres:18-alpine
    command: ["postgres", "-c", "fsync=off"]
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: app
      POSTGRES_DB: app_test
    tmpfs:
      - /var/lib/postgresql
… (cut; 37 lines in total)
````

</details>

**Bash**: Read the mock provider, plan items 10 and 11 for the send payload, and the schema test

````bash
cat internal/mockprovider/mockprovider.go; sed -n 417,437p docs/PLAN.md; sed -n 440,470p docs/PLAN.md; cat internal/db/schema_test.go | sed -n 1,50p
````

<details><summary>Result (125 lines)</summary>

````text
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
### 10. Mock provider

**Goal.** A provider realistic enough to break a naive sender, and exact enough to be the test oracle.

**Build.**

- `POST /sms` and `POST /email`. `Idempotency-Key` is required. A repeated key replays the original result and is counted as a suppressed duplicate.
… (cut; 125 lines in total)
````

</details>

Still waiting on the spec-writer. Meanwhile I'm doing the parts that don't depend on its tests: next the schema columns for the lease and lengths, then the campaign package.

**Bash**: Check whether the spec test file has been written

````bash
ls -la internal/content/
````

<details><summary>Result (4 lines)</summary>

````text
total 16
drwxr-xr-x@  3 user  staff    96 Dec  1 14:32 .
drwxr-xr-x@ 10 user  staff   320 Dec  1 14:32 ..
-rw-r--r--@  1 user  staff  6116 Dec  1 14:32 content.go
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/migrations/00001_init.sql`

<details><summary>Change</summary>

Replaced:

````text
    content         jsonb, -- one variant: sms, email_subject, email_body
    content_version integer NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    -- Past draft a campaign has an audience, and past audience_ready it has content. Cancelled keeps whatever it had.
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS NOT NULL)
);
````

With:

````text
    content         jsonb, -- one variant: sms, email_subject, email_body
    lengths         jsonb, -- the limited texts' lengths with the longest first name, measured when the content was saved
    content_version integer NOT NULL DEFAULT 0, -- goes up on every save and never down
    -- The generation lease: while this is in the future, one content generation is running. Database clock.
    generating_until timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    -- Past draft a campaign has an audience, and past audience_ready it has content. Cancelled keeps whatever it had.
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS 
… (cut; 12 lines in total)
````

</details>

**Bash**: Find seed and schema-test rows that write campaign content, since the new constraint needs lengths beside it

````bash
grep -rn 'content' cmd/setup/seed.sql cmd/setup/setup_test.go internal/db/schema_test.go | grep -v '^.*://' | cut -c1-170
````

<details><summary>Result (1 lines)</summary>

````text
internal/db/schema_test.go:37:		"content_ready without content": `INSERT INTO campaigns (brief, status, rule) VALUES ('b', 'content_ready', '{}')`,
````

</details>

**Bash**: List the lines of the campaign package that mention content

````bash
cat > /dev/null <<'EOF'
(no-op: edits follow through the Edit tool)
EOF
grep -n 'Content\|content' internal/campaign/campaign.go
````

<details><summary>Result (15 lines)</summary>

````text
23:// Content is the copy for both channels. EmailBody is plain text, paragraphs separated by blank lines.
24:type Content struct {
37:	Content   *Content  `json:"content"` // null until content is generated
74:	err := db.QueryRow(ctx, `SELECT id, brief, status, rule, content, created_at FROM campaigns WHERE id = $1`, id).
75:		Scan(&c.ID, &c.Brief, &c.Status, &rule, &c.Content, &c.CreatedAt)
117:var audienceOpen = []string{"draft", "audience_ready", "content_ready"}
125:// It is allowed again from audience_ready, and from content_ready, where it discards the
126:// content written for the old audience. brief is the text the rule was derived from. It is
132:		SET rule = $2, brief = $3, content = NULL, status = 'audience_ready', updated_at = now()
136:// SaveContent stores generated content and moves audience_ready to content_ready.
137:func SaveContent(ctx context.Context, db *pgxpool.Pool, id int64, content Content) error {
139:		`UPDATE campaigns SET content = $2, status = 'content_ready', updated_at = now() WHERE id = $1 AND status = 'audience_ready'`,
140:		id, content)
143:// Approve moves content_ready to sending and queues one message per user and channel.
148:		err := transition(ctx, tx, `UPDATE campaigns SET status = 'sending', updated_at = now() WHERE id = $1 AND status = 'content_ready'`, id)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Content is the copy for both channels. EmailBody is plain text, paragraphs separated by blank lines.
type Content struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

type Campaign struct {
	ID     int64  `json:"id"`
	Brief  string `json:"brief"`
	Status string `json:"status"`
	Rule   *Rule  `json:"rule"` // null until an audience is derived
… (cut; 17 lines in total)
````

With:

````text
type Campaign struct {
	ID     int64  `json:"id"`
	Brief  string `json:"brief"`
	Status string `json:"status"`
	// Generating is true while a content generation holds the lease.
	Generating bool  `json:"generating"`
	Rule       *Rule `json:"rule"` // null until an audience is derived
	// Audience is null when Rule is. It is never stored: Get recounts it from the rule.
	Audience *Audience        `json:"audience"`
	Content  *content.Content `json:"content"` // null until content is saved
	// ContentVersion goes up by one on every save and never down, even when the content is
	// discarded. It is 0 until the first save.
… (cut; 18 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	err := db.QueryRow(ctx, `SELECT id, brief, status, rule, content, created_at FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &rule, &c.Content, &c.CreatedAt)
````

With:

````text
	err := db.QueryRow(ctx, `
		SELECT id, brief, status, NOT `+free+`, rule, content, content_version, lengths, created_at
		FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &c.Generating, &rule, &c.Content, &c.ContentVersion, &c.Lengths, &c.CreatedAt)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// DeriveAudience stores a rule that segment.Validate accepted, or one without conditions for a
// brief nothing of which can be applied (see Get), and moves the campaign to audience_ready.
// It is allowed again from audience_ready, and from content_ready, where it discards the
// content written for the old audience. brief is the text the rule was derived from. It is
// stored in the same statement, so the stored rule always belongs to the stored brief,
// whichever of two requests finishes last.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64, brief string, rule segment.Rule) error {
	return transition(ctx, db, `
		UPDATE campaigns
		SET rule = $2, brief = $3, content = NULL, status = 'audience_ready', updated_at = now()
		WHERE id = $1 AND status = ANY($4)`, id, 
… (cut; 19 lines in total)
````

With:

````text
// DeriveAudience stores a rule that segment.Validate accepted, or one without conditions for a
// brief nothing of which can be applied (see Get), and moves the campaign to audience_ready.
// It is allowed again from audience_ready, and from content_ready, where it discards the
// content written for the old audience. brief is the text the rule was derived from. It is
// stored in the same statement, so the stored rule always belongs to the stored brief,
// whichever of two requests finishes last. While a generation runs it is refused: the copy
// being written is for the audience as it is.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64, brief string, rule segment.Rule) error {
	return transition(ctx, db, `
		UPDATE campaigns
		SET rule = $2, brief = $3, content = 
… (cut; 68 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	"github.com/bercats/smart-campaign-composer/internal/segment"
)
````

With:

````text
	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/audience.go`

<details><summary>Change</summary>

Replaced:

````text
	var a Audience
	// Read only, so a rule can change nothing even if the compiler were wrong. Repeatable read,
	// so the counts and the sample are taken from one snapshot.
	err = pgx.BeginTxFunc(ctx, db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = 5000`); err != nil { // milliseconds
			return err
		}
		// The compiled query returns each matching id once, and users is read once per id, so a
````

With:

````text
	var a Audience
	err = readOnly(ctx, db, func(tx pgx.Tx) error {
		// The compiled query returns each matching id once, and users is read once per id, so a
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/audience.go`

<details><summary>Change</summary>

Replaced:

````text
// AllowedValues loads what segment.Validate checks values against:
````

With:

````text
// readOnly is where a compiled rule runs. Read only, so a rule can change nothing even if the
// compiler were wrong. Repeatable read, so everything fn reads is one snapshot.
func readOnly(ctx context.Context, db *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	return pgx.BeginTxFunc(ctx, db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = 5000`); err != nil { // milliseconds
			return err
		}
		return fn(tx)
	})
}

// LongestFirstName returns the first name with the most code points among the users the
… (cut; 39 lines in total)
````

</details>

**Bash**: Re-read the audience count function after the edit to fix its closing lines and imports

````bash
sed -n 36,75p internal/campaign/audience.go; sed -n 1,12p internal/campaign/audience.go
````

<details><summary>Result (50 lines)</summary>

````text
// CountAudience counts the users the rule matches, as they are in the database now. Nothing is
// stored. Consent is applied here, per channel, and never by the rule: a matched user without
// SMS consent counts in SMS.NoConsent and can still count in Email.Reachable.
//
// The rule is compiled with segment.Compile and run in a read-only transaction with a
// statement timeout. A rule that segment.Compile refuses returns its error, for which
// errors.Is(err, segment.ErrInvalid) holds.
func CountAudience(ctx context.Context, db *pgxpool.Pool, rule segment.Rule) (Audience, error) {
	matching, args, err := segment.Compile(rule)
	if err != nil {
		return Audience{}, err
	}
	var a Audience
	err = readOnly(ctx, db, func(tx pgx.Tx) error {
		// The compiled query returns each matching id once, and users is read once per id, so a
		// user with many events is counted once.
		var sms, email int64
		err := tx.QueryRow(ctx, `
			SELECT count(*), count(*) FILTER (WHERE sms_consent), count(*) FILTER (WHERE email_consent)
			FROM users WHERE id IN (`+matching+`)`, args...).Scan(&a.Matched, &sms, &email)
		if err != nil {
			return err
		}
		a.SMS = Reach{Reachable: sms, NoConsent: a.Matched - sms}
		a.Email = Reach{Reachable: email, NoConsent: a.Matched - email}

		rows, _ := tx.Query(ctx, `
			SELECT first_name, city, sms_consent, email_consent
			FROM users WHERE id IN (`+matching+`) ORDER BY id LIMIT 5`, args...)
		a.Sample, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Person]) // empty, not nil, without rows
… (cut; 50 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/audience.go`

<details><summary>Change</summary>

Replaced:

````text
import (
	"context"
	"slices"
````

With:

````text
import (
	"context"
	"errors"
	"slices"
````

</details>

**Bash**: Format-check and build the campaign package; check again for the spec file

````bash
gofmt -l internal; go build ./internal/campaign/ && go vet ./internal/campaign/; ls internal/content
````

<details><summary>Result (1 lines)</summary>

````text
content.go
````

</details>

Schema and campaign package are done and build. Spec-writer still has not reported; I'm writing the HTTP handlers next.

**Bash**: Show the route table lines and check for the spec file

````bash
grep -n '' internal/httpapi/httpapi.go | sed -n 28,42p; ls internal/content
````

<details><summary>Result (16 lines)</summary>

````text
28:
29:// New returns the API's routes. nginx maps /api/ onto them, so the browser sees /api/campaigns.
30:func New(db *pgxpool.Pool, client llm.Client) http.Handler {
31:	s := &server{db: db, llm: client}
32:	mux := http.NewServeMux()
33:	mux.HandleFunc("GET /health", s.health)
34:	mux.HandleFunc("POST /campaigns", s.create)
35:	mux.HandleFunc("GET /campaigns", s.list)
36:	mux.HandleFunc("GET /campaigns/{id}", s.get)
37:	mux.HandleFunc("POST /campaigns/{id}/audience", s.audience)
38:	mux.HandleFunc("POST /campaigns/{id}/content", s.content)
39:	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
40:	mux.HandleFunc("GET /campaigns/{id}/events", s.events)
41:	return mux
42:}
content.go
````

</details>

**Bash**: Locate the old canned content handler that is being replaced (read only)

````bash
python3 - <<'EOF'
p='internal/httpapi/httpapi.go'
s=open(p,encoding='utf-8').read()
a=s.index('// fakeContent stands in for the model until item 7')
b=s.index('// snapshot is one dashboard event.')
print(len(s), a, b)
open('/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/old_content_handler.txt','w',encoding='utf-8').write(s[a:b])
EOF
grep -n 'fakeContent stands\|snapshot is one dashboard' internal/httpapi/httpapi.go
````

<details><summary>Result (3 lines)</summary>

````text
13498 6516 8601
198:// fakeContent stands in for the model until item 7 streams and validates the copy.
255:// snapshot is one dashboard event.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
// fakeContent stands in for the model until item 7 streams and validates the copy.
var fakeContent = campaign.Content{
	SMS:          "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirim fırsatını kaçırma.",
	EmailSubject: "Sepetin için %30 indirim seni bekliyor",
	EmailBody: "Merhaba {{first_name}},\n\n" +
		"Sepetine eklediğin ürünler hâlâ seni bekliyor. Bu hafta sonuna kadar %30 indirimle alışverişini tamamlayabilirsin.\n\n" +
		"Görüşmek üzere!",
}

// contentEvent is one line of the content stream.
type contentEvent struct {
	Type  string `json:"type"` // "delta" or "failed"
… (cut; 58 lines in total)
````

With:

````text
// snapshot is one dashboard event.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	mux.HandleFunc("POST /campaigns/{id}/content", s.content)
	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
````

With:

````text
	mux.HandleFunc("POST /campaigns/{id}/content", s.content)
	mux.HandleFunc("PUT /campaigns/{id}/content", s.saveContent)
	mux.HandleFunc("POST /campaigns/{id}/content/check", s.checkContent)
	mux.HandleFunc("GET /campaigns/{id}/email-preview", s.emailPreview)
	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	if !campaign.CanDeriveAudience(c.Status) {
		conflict(w, c) // before the model is asked: its rule could not be stored
		return
	}
````

With:

````text
	if code := audienceBlocked(c); code != "" {
		conflict(w, c, code) // before the model is asked: its rule could not be stored
		return
	}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	s.answer(w, r, id, campaign.DeriveAudience(r.Context(), s.db, id, brief, rule))
}
````

With:

````text
	s.answer(w, r, id, campaign.DeriveAudience(r.Context(), s.db, id, brief, rule), audienceBlocked)
}

// audienceBlocked names what stops the audience of c from being derived, as a 409 code of
// docs/API.md, or "" when nothing does.
func audienceBlocked(c campaign.Campaign) string {
	switch {
	case !campaign.CanDeriveAudience(c.Status):
		return "wrong_status"
	case c.Generating:
		return "generating" // the copy being written is for the audience as it is
	}
… (cut; 14 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
		slog.Info("no valid rule", "attempts", failed.Attempts)
		var problems []problem
		for _, reason := range failed.Attempts[len(failed.Attempts)-1] {
			var p segment.Problem
			switch {
			case errors.As(reason, &p):
				problems = append(problems, problem{Code: string(p.Code), Message: p.Message})
			case errors.Is(reason, llm.ErrTruncated):
				problems = append(problems, problem{Code: "truncated", Message: "Claude's reply was cut off before it was complete."})
			default:
				problems = append(problems, problem{Code: "invalid_reply", Message: "Claude's reply was not a rule."})
			}
… (cut; 14 lines in total)
````

With:

````text
		slog.Info("no valid rule", "attempts", failed.Attempts)
		writeError(w, http.StatusUnprocessableEntity, "rule_invalid", "The brief could not be turned into an audience.",
			problemsOf(failed.Attempts[len(failed.Attempts)-1]), nil)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
func (s *server) approve(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	s.answer(w, r, id, campaign.Approve(r.Context(), s.db, id))
}

// answer finishes a status change with the campaign as it is afterwards: 200 when the change
// happened, 409 with the current campaign when its status did not allow it.
func (s *server) answer(w http.ResponseWriter, r *http.Request, id int64, changeErr error) {
````

With:

````text
// problemsOf turns the reasons of one attempt of the validation loop into the problems of
// docs/API.md.
func problemsOf(reasons []error) []problem {
	problems := []problem{}
	for _, reason := range reasons {
		var rule segment.Problem
		var copy content.Problem
		switch {
		case errors.As(reason, &rule):
			problems = append(problems, problem{Code: string(rule.Code), Message: rule.Message})
		case errors.As(reason, &copy):
			problems = append(problems, contentProblem(copy))
… (cut; 31 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	if changeErr != nil {
		conflict(w, c)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
````

With:

````text
	if changeErr != nil {
		code := "wrong_status"
		if blocked != nil {
			code = cmp.Or(blocked(c), code)
		}
		conflict(w, c, code)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
// conflict answers 409 with the campaign as it is now, so the page can adopt it.
func conflict(w http.ResponseWriter, c campaign.Campaign) {
	writeError(w, http.StatusConflict, "wrong_status", "The campaign changed, and this action is no longer possible.", nil, &c)
}
````

With:

````text
// conflicts holds the 409 codes of docs/API.md that say what stood in the way, with their
// sentence for the marketer.
var conflicts = map[string]string{
	"wrong_status":   "The campaign changed, and this action is no longer possible.",
	"generating":     "The messages are being written right now. Try again when that has finished.",
	"stale_version":  "The messages changed since this page loaded.",
	"audience_empty": "Nobody can receive this campaign, so there is nobody to write messages for.",
}

// conflict answers 409 with the campaign as it is now, so the page can adopt it.
func conflict(w http.ResponseWriter, c campaign.Campaign, code string) {
	writeError(w, http.StatusConflict, code, conflicts[code], nil, &c)
… (cut; 13 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/content.go` (259 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/email.html` (11 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/email.go` (35 lines)

The handlers, the lease and the placeholder email layout are written. Fixing imports and building now; the spec-writer has still not reported back.

**Bash**: Show the import block of the HTTP package

````bash
python3 - <<'EOF'
print("imports are edited with the Edit tool; this only prints the current block")
EOF
sed -n 4,22p internal/httpapi/httpapi.go
````

<details><summary>Result (20 lines)</summary>

````text
imports are edited with the Edit tool; this only prints the current block
import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
import (
	"context"
	"encoding/json"
````

With:

````text
import (
	"cmp"
	"context"
	"encoding/json"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/llm"
````

With:

````text
	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/llm"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
type message struct {
	ID      int64
	Channel string
	Email   string
	Phone   string
	Content campaign.Content
}
````

With:

````text
type message struct {
	ID        int64
	Channel   string
	FirstName string
	Email     string
	Phone     string
	Content   content.Content
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
		SELECT m.id, m.channel, u.email, u.phone, c.content
````

With:

````text
		SELECT m.id, m.channel, u.first_name, u.email, u.phone, c.content
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
// send posts one message to the provider. The message id is the idempotency key on every attempt.
// The text goes out with its variables unrendered: substitution is item 7.
func send(ctx context.Context, providerURL string, m message) error {
	payload := map[string]string{"to": m.Phone, "text": m.Content.SMS}
	if m.Channel == "email" {
		payload = map[string]string{"to": m.Email, "subject": m.Content.EmailSubject, "body": m.Content.EmailBody}
	}
````

With:

````text
// send posts one message to the provider, rendered for its recipient. The email goes out as
// the HTML the preview shows. The message id is the idempotency key on every attempt.
// shortcut: the length is not asserted again for this recipient; item 11 fails such a row as too_long.
func send(ctx context.Context, providerURL string, m message) error {
	payload := map[string]string{"to": m.Phone, "text": content.Render(m.Content.SMS, m.FirstName)}
	if m.Channel == "email" {
		html, err := content.Email(content.Render(m.Content.EmailSubject, m.FirstName), content.Render(m.Content.EmailBody, m.FirstName))
		if err != nil {
			return err
		}
		payload = map[string]string{"to": m.Email, "subject": content.Render(m.Content.EmailSubject, m.FirstName), "html": html}
	}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
	"github.com/bercats/smart-campaign-composer/internal/campaign"
)
````

With:

````text
	"github.com/bercats/smart-campaign-composer/internal/content"
)
````

</details>

**Bash**: Format-check, build and vet everything; check for the spec file

````bash
gofmt -l cmd internal; go build ./... 2>&1 | head -20; go vet ./... 2>&1 | head -20; ls internal/content
````

<details><summary>Result (3 lines)</summary>

````text
content.go
email.go
email.html
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
export type ContentEvent =
  | { type: 'delta'; field: keyof Content; text: string }
  | { type: 'failed'; error: string }
````

With:

````text
export interface Problem {
  message: string // the page shows only the message
}

// The five events of the content stream (docs/API.md).
export type ContentEvent =
  | { type: 'attempt'; attempt: number; max_attempts: number }
  | { type: 'delta'; field: keyof Content; text: string }
  | { type: 'invalid'; attempt: number; problems: Problem[] }
  | { type: 'validated'; campaign: Campaign }
  | { type: 'failed'; code: string; message: string; problems: Problem[]; draft: Content | null; campaign: Campaign | null }
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
  return [error.message, ...error.problems.map((p: { message: string }) => p.message)].join(' ')
````

With:

````text
  return [error.message, ...error.problems.map((p: Problem) => p.message)].join(' ')
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
async function generate() {
  Object.assign(draft, { sms: '', email_subject: '', email_body: '' })
  for await (const event of generateContent(props.id)) {
    if (event.type === 'failed') throw new Error(event.error)
    draft[event.field] += event.text
  }
}
````

With:

````text
// The streamed text is a draft until the validated event. After a failure the last draft stays on screen.
async function generate() {
  progress.value = ''
  for await (const event of generateContent(props.id)) {
    if (event.type === 'attempt') Object.assign(draft, { sms: '', email_subject: '', email_body: '' })
    else if (event.type === 'delta') draft[event.field] += event.text
    else if (event.type === 'invalid')
      progress.value = `${event.problems.map((p) => p.message).join(' ')} Claude is rewriting it. Attempt ${event.attempt + 1} of 3.`
    else if (event.type === 'failed') throw new Error([event.message, ...event.problems.map((p) => p.message)].join(' '))
  }
  progress.value = ''
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
const busy = ref(false)
const error = ref('')
````

With:

````text
const busy = ref(false)
const error = ref('')
const progress = ref('') // why the last attempt was refused, while the next one runs
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
    <dl v-if="content">
      <dt>SMS</dt>
````

With:

````text
    <p v-if="progress" role="status">{{ progress }}</p>
    <dl v-if="content">
      <dt>SMS</dt>
````

</details>

The spec-writer has delivered its file. Checking it now: format, vet, and the red run against the stubs.

**Bash**: Format-check, vet and run the new spec tests against the stubs, counting failures

````bash
wc -l internal/content/content_spec_test.go; gofmt -l internal/content; go vet ./internal/content/ 2>&1 | head -20; go test ./internal/content/ 2>&1 | grep -c '^--- FAIL\|^    --- FAIL'; go test ./internal/content/ 2>&1 | grep -E '^(--- |ok|FAIL|panic)' | sort | uniq -c | head -40
````

<details><summary>Result (17 lines)</summary>

````text
793 internal/content/content_spec_test.go
171
   1 --- FAIL: TestAllProblemsAreReportedTogether (0.00s)
   1 --- FAIL: TestCopyWithTheKnownVariableInAllThreeFieldsHasNoProblem (0.00s)
   1 --- FAIL: TestEmailBodyHasNoLimit (0.00s)
   1 --- FAIL: TestEmptyFieldIsRequiredAndNothingElse (0.00s)
   1 --- FAIL: TestFlagCountsAsItsTwoCodePoints (0.00s)
   1 --- FAIL: TestMalformedBracesAreOneProblemInEveryField (0.00s)
   1 --- FAIL: TestMeasure (0.00s)
   1 --- FAIL: TestRender (0.00s)
   1 --- FAIL: TestSMSFitsAt160AndIsTooLongAt161 (0.00s)
   1 --- FAIL: TestSubjectFitsAt80AndIsTooLongAt81 (0.00s)
   1 --- FAIL: TestTextWithoutAProblemIsAllowedInEveryField (0.00s)
   1 --- FAIL: TestTurkishLettersAndEmojiCountAsOneEach (0.00s)
   1 --- FAIL: TestUnknownVariableIsAProblemInEveryField (0.00s)
   2 FAIL
   1 FAIL	github.com/bercats/smart-campaign-composer/internal/content	0.318s
````

</details>

**Bash**: Count passing, failing and panicking cases of the red run

````bash
go test -v ./internal/content/ 2>&1 > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/red.txt"; f="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/red.txt"; echo "top-level tests: $(grep -c '^=== RUN   Test[A-Za-z0-9]*$' $f)"; echo "leaf+all RUN lines: $(grep -c '^=== RUN' $f)"; echo "FAIL lines: $(grep -c -- '--- FAIL' $f)"; echo "PASS lines: $(grep -c -- '--- PASS' $f)"; echo "SKIP lines: $(grep -c -- '--- SKIP' $f)"; echo "panics: $(grep -c -i 'panic' $f)"; grep -- '--- PASS' $f | head -20
````

<details><summary>Result (6 lines)</summary>

````text
top-level tests: 13
leaf+all RUN lines: 171
FAIL lines: 171
PASS lines: 0
SKIP lines: 0
panics: 0
````

</details>

**Bash**: Check that no failure comes from a broken fixture, and count the leaf cases per test

````bash
f="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/red.txt"; grep -n -i 'fixture' $f | head; python3 - "$f" <<'EOF'
import sys,re
names=[m.group(1) for m in re.finditer(r'^\s*--- FAIL: (\S+)', open(sys.argv[1],encoding='utf-8').read(), re.M)]
leaves=[n for n in names if not any(o!=n and o.startswith(n+'/') for o in names)]
print('failing entries',len(names),'leaf cases',len(leaves))
from collections import Counter
print(Counter(n.split('/')[0] for n in leaves))
EOF
````

<details><summary>Result (2 lines)</summary>

````text
failing entries 171 leaf cases 161
Counter({'TestMalformedBracesAreOneProblemInEveryField': 30, 'TestUnknownVariableIsAProblemInEveryField': 24, 'TestRender': 21, 'TestTextWithoutAProblemIsAllowedInEveryField': 21, 'TestEmptyFieldIsRequiredAndNothingElse': 15, 'TestSMSFitsAt160AndIsTooLongAt161': 12, 'TestSubjectFitsAt80AndIsTooLongAt81': 12, 'TestMeasure': 8, 'TestTurkishLettersAndEmojiCountAsOneEach': 8, 'TestAllProblemsAreReportedTogether': 7, 'TestFlagCountsAsItsTwoCodePoints': 1, 'TestEmailBodyHasNoLimit': 1, 'TestCopyWithTheKnownVariableInAllThreeFieldsHasNoProblem': 1})
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content_spec_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content_spec_test.go`

**Bash**: Confirm the no-break space fixture is a real one, check the existing locks still hold, and list uncommitted files

````bash
grep -c $'\xc2\xa0' internal/content/content_spec_test.go; grep -n 'no-break' internal/content/content_spec_test.go | cat -v | cut -c1-120; make verify-spec 2>&1 | tail -8; git status --short
````

<details><summary>Result (26 lines)</summary>

````text
1
627:		{"a no-break space, which strings.TrimSpace trims", "M-BM- "},
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
not locked yet: internal/content/content_spec_test.go
 M internal/campaign/audience.go
 M internal/campaign/campaign.go
 M internal/httpapi/httpapi.go
 M internal/llm/claude.go
 M internal/llm/llm.go
 M internal/llm/rule.go
 M internal/sender/sender.go
 M migrations/00001_init.sql
 M web/src/CampaignPage.vue
 M web/src/api.ts
?? internal/content/content_spec_test.go
?? internal/content/email.go
?? internal/content/email.html
?? internal/httpapi/content.go
?? internal/llm/content.go
?? internal/llm/fields.go
?? internal/llm/fields_test.go
````

</details>

The spec tests are written and red. They are waiting for your review and your `make spec-lock`.

#### Red run

- **Result:** 13 tests, 161 cases, and every one fails on its own assertion against the stubs.
- **No false red:** no panic, no build error, and no fixture guard fired. `gofmt` and `go vet` are clean.
- **Locks:** `make verify-spec` passes for the five locked files and names [content_spec_test.go](internal/content/content_spec_test.go) as not locked yet.

#### My review of the tests

I checked every case against the contract and recounted the boundary fixtures; I found nothing wrong. Each entry of the item's list is covered:

| Entry | Tests |
|---|---|
| Boundaries at 160/161 and 80/81, with and without variables | `TestSMSFitsAt160AndIsTooLongAt161`, `TestSubjectFitsAt80AndIsTooLongAt81`, `TestMeasure`, `TestEmailBodyHasNoLimit` |
| Turkish letters and emoji count as one | `TestTurkishLettersAndEmojiCountAsOneEach`, `TestFlagCountsAsItsTwoCodePoints` |
| Unknown variable, malformed braces, variable in the subject, empty field | `TestUnknownVariableIsAProblemInEveryField`, `TestMalformedBracesAreOneProblemInEveryField`, `TestCopyWithTheKnownVariableInAllThreeFieldsHasNoProblem`, `TestEmptyFieldIsRequiredAndNothingElse`, `TestTextWithoutAProblemIsAllowedInEveryField` |
| All problems reported together | `TestAllProblemsAreReportedTogether` |
| `Render` replaces only the whitelist | `TestRender` (21 cases, `{{.Foo}}` and `<script>` included) |

Cases the spec-writer derived from the contract instead of quoting it, which you may want to look at before they are frozen:

- `{{First_Name}}` is an unknown variable, because the case differs.
- `{first_name}}` and `{{first_name}}}` are malformed only.
- `{{{last_name}}}` is unknown and then malformed.

It asserted nothing for a field that is only `{{first_name}}` with an empty longest name, or for a field holding only a zero-width space.

#### What I built while it ran

None of this is the validator: `Validate`, `Measure` and `Render` are still the stubs. All of it is uncommitted.

- **Field extractor**, with tests that pass: the recorded stream, a cut at every position, and escapes split in two.
- **Shared loop** taken out of `llm.Rule`; the locked loop tests still pass. The copy's loop sits on top of it.
- **Schema, campaign package, the four content handlers, the lease, the placeholder email layout and the bare page.** These build, but the integration tests are not updated or run yet.

One default to know about: a regeneration sends Claude the brief and the note only, as the plan says. A note like "Shorter" then has no earlier text to be shorter than. Sending the current messages as well would fix that, but invariant 5 lists only the brief, the catalog and feedback, so I have left it out unless you want it.

#### Your step

Review the test file, then lock it:

```bash
make spec-lock
```

After that I commit the tests and the lock alone as the red commit, repeat the red run on a clean copy of that commit, and implement.

Not checked yet: the handlers against Postgres, and the full `make test`.

Are the tests right to lock?

## Prompt 3 (01 Dec 12:03 UTC)

Before I lock, you didn't answer my question on outlook

### Claude

Sorry, I answered it in a status note while the spec-writer was running, where it was easy to miss.

**No, we do not need Outlook compatibility for this case, and nothing in item 7 depends on it.**

- **Nothing reaches a real mailbox.** The provider is a mock, so no mail client ever renders our HTML.
- **Your reading is right about Outlook.** Classic Outlook on Windows renders HTML with Word's engine, not a browser engine, which is why it is the hardest mainstream client. Outlook on the web and the newer Outlook app use a browser engine and are much less trouble.
- **The layout is already built to the rules Outlook forces.** The design brief asked for a table layout, inline CSS, system fonts, no script and no required image.
- **The handoff has the one Outlook-specific fix.** [email-layout.html](design/email/email-layout.html:13) wraps the content in a fixed 600-pixel table inside `<!--[if mso]>`, because Word ignores `max-width`. Its rounded corners will be square there.
- **It has not been opened in a real Outlook.** That is already on the deferred list in `docs/PLAN.md` ("Testing the email layout in real mail clients"), which item 18 copies into the README.

Item 7 ships only a placeholder template. Item 15 ports the handoff layout as delivered, so the Outlook wrapper comes with it.

The same note answered your line-break question: I recommend not refusing a line break in the subject. The risk is header injection in raw SMTP, and our provider takes the subject as a JSON field. The contract is silent on it, so adding the rule later would be a new spec test, not a change to a locked one.

Neither answer changes the spec tests, so they can be locked as they are.

## Prompt 4 (01 Dec 12:05 UTC)

*Ran in the terminal:*

````bash
make spec-lock
````

<details><summary>Result</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
not locked yet: internal/content/content_spec_test.go
find cmd internal -name '*_spec_test.go' | sort | xargs -r shasum -a 256 > spec-tests.lock
````

</details>

### Claude

**Plan**

- [x] Read PLAN item 7 and the code
- [x] Write stubs and get approval
- [x] Spec tests red and locked
- [ ] Commit red, repeat red on clean copy
- [ ] Implement the validator to green
- [ ] Test loop, handlers and lease on Postgres
- [ ] Run the stack and try the flow
- [ ] Review, make test, docs, export

**Bash**: Check that the lock gained exactly one line and that every locked file verifies

````bash
git diff --stat spec-tests.lock; git diff spec-tests.lock | grep '^[+-][^+-]'; shasum -a 256 internal/content/content_spec_test.go; make verify-spec 2>&1 | tail -7
````

<details><summary>Result (11 lines)</summary>

````text
spec-tests.lock | 1 +
 1 file changed, 1 insertion(+)
+d04ebd77e13571b53d3bc4ac6bedc7598d9d4210fc8d40aee99a9e2806fd2e03  internal/content/content_spec_test.go
d04ebd77e13571b53d3bc4ac6bedc7598d9d4210fc8d40aee99a9e2806fd2e03  internal/content/content_spec_test.go
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
````

</details>

**Bash**: Commit the spec tests and the lock alone, then repeat the red run on a clean copy of that commit

````bash
git add internal/content/content_spec_test.go spec-tests.lock && git commit -q -F - <<'EOF'
test(content): spec tests (red)

Written by the spec-writer subagent from the contract in the stubs, which
the human approved first, and before any implementation. 13 tests, 161
cases; every one fails on its own assertion against the stubs, with no
panic and no build error.

Locked by the human with make spec-lock.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -2; git show --stat HEAD | tail -4
red="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/red-copy"
rm -rf "$red" && mkdir -p "$red" && git archive HEAD | tar -x -C "$red" && cd "$red" && ls internal/content && go test -v ./internal/content/ > ../red-clean.txt 2>&1; echo "exit $?"; f=../red-clean.txt; echo "RUN $(grep -c '^=== RUN' $f) FAIL $(grep -c -- '--- FAIL' $f) PASS $(grep -c -- '--- PASS' $f) panic $(grep -c -i panic $f) fixture $(grep -c -i 'fixture' $f)"; tail -3 $f
````

<details><summary>Result (14 lines)</summary>

````text
930b21e test(content): spec tests (red)
3293a44 feat(content): types and stubs

 internal/content/content_spec_test.go | 793 ++++++++++++++++++++++++++++++++++
 spec-tests.lock                       |   1 +
 2 files changed, 794 insertions(+)
content.go
content_spec_test.go
exit 1
RUN 171 FAIL 171 PASS 0 panic 0 fixture 0
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/content	0.490s
FAIL
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd
````

</details>

Red is committed as `930b21e`, and a clean copy of that commit fails the same way: 161 cases, no pass, no panic. Implementing the validator now.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content.go`

<details><summary>Change</summary>

Replaced:

````text
func Validate(c Content, longestFirstName string) []Problem {
	return []Problem{{Code: notImplemented, Message: "content: not implemented"}}
}

// notImplemented is what the stub of Validate reports. Nil would mean valid copy, and a test
// of valid copy has to fail against the stub as well.
const notImplemented Code = "not_implemented"
````

With:

````text
func Validate(c Content, longestFirstName string) []Problem {
	lengths := Measure(c, longestFirstName)
	var problems []Problem
	for _, f := range []struct {
		field, name, text string
		length            *Length // nil for a text without a limit
	}{
		{FieldSMS, "The SMS", c.SMS, &lengths.SMS},
		{FieldEmailSubject, "The email subject", c.EmailSubject, &lengths.EmailSubject},
		{FieldEmailBody, "The email body", c.EmailBody, nil},
	} {
		add := func(code Code, message string) {
… (cut; 46 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content.go`

<details><summary>Change</summary>

Replaced:

````text
func Measure(c Content, longestFirstName string) Lengths {
	return Lengths{}
}
````

With:

````text
func Measure(c Content, longestFirstName string) Lengths {
	return Lengths{
		SMS:          Length{Length: utf8.RuneCountInString(Render(c.SMS, longestFirstName)), Limit: SMSLimit},
		EmailSubject: Length{Length: utf8.RuneCountInString(Render(c.EmailSubject, longestFirstName)), Limit: SubjectLimit},
	}
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content.go`

<details><summary>Change</summary>

Replaced:

````text
func Render(text, firstName string) string {
	return ""
}
````

With:

````text
func Render(text, name string) string {
	return strings.ReplaceAll(text, firstName, name) // one pass: what it puts in is not read again
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content.go`

<details><summary>Change</summary>

Replaced:

````text
package content

// The limits of a text
````

With:

````text
package content

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The limits of a text
````

</details>

**Bash**: List uses of the variable constant so it can be renamed without touching the approved signature

````bash
grep -n 'firstName\|name)' internal/content/content.go
````

<details><summary>Result (9 lines)</summary>

````text
135:			if strings.Contains(f.text, firstName) {
143:			if v != firstName && !slices.Contains(unknown, v) {
145:				add(UnknownVariable, v+" is not a variable you can use. Only "+firstName+" is available.")
150:			add(MalformedVariable, f.name+" has a brace that is not part of "+firstName+". Write the variable exactly like that, and use no other brace.")
156:// firstName is the whitelist: the one variable Render replaces.
157:const firstName = "{{first_name}}"
178:// with firstName.
184:// firstName goes in as it is. It is not escaped, and it is not read again: a first name
188:	return strings.ReplaceAll(text, firstName, name) // one pass: what it puts in is not read again
````

</details>

**Bash**: Show the lines to edit

````bash
cat > /dev/null <<'EOF'
edits follow with the Edit tool
EOF
sed -n 130,158p internal/content/content.go; sed -n 186,190p internal/content/content.go
````

<details><summary>Result (33 lines)</summary>

````text
add(Required, f.name+" is empty. Write a text for it.")
			continue
		}
		if f.length != nil && f.length.Length > f.length.Limit {
			withName := ""
			if strings.Contains(f.text, firstName) {
				withName = " with the longest first name in the audience"
			}
			add(TooLong, fmt.Sprintf("%s is %d characters%s. The limit is %d.", f.name, f.length.Length, withName, f.length.Limit))
			problems[len(problems)-1].Limit, problems[len(problems)-1].Actual = f.length.Limit, f.length.Length
		}
		var unknown []string
		for _, v := range variable.FindAllString(f.text, -1) {
			if v != firstName && !slices.Contains(unknown, v) {
				unknown = append(unknown, v)
				add(UnknownVariable, v+" is not a variable you can use. Only "+firstName+" is available.")
			}
		}
		// What is left of the text without its variables holds only the braces of none.
		if strings.ContainsAny(variable.ReplaceAllString(f.text, ""), "{}") {
			add(MalformedVariable, f.name+" has a brace that is not part of "+firstName+". Write the variable exactly like that, and use no other brace.")
		}
	}
	return problems
}

// firstName is the whitelist: the one variable Render replaces.
const firstName = "{{first_name}}"

// builds HTML from it does the escaping.
… (cut; 33 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content.go`

<details><summary>Change</summary>

Replaced:

````text
		add := func(code Code, message string) {
			problems = append(problems, Problem{Field: f.field, Code: code, Message: message})
		}
		if strings.TrimSpace(f.text) == "" {
			add(Required, f.name+" is empty. Write a text for it.")
			continue
		}
		if f.length != nil && f.length.Length > f.length.Limit {
			withName := ""
			if strings.Contains(f.text, firstName) {
				withName = " with the longest first name in the audience"
			}
… (cut; 32 lines in total)
````

With:

````text
		add := func(p Problem) {
			p.Field = f.field
			problems = append(problems, p)
		}
		if strings.TrimSpace(f.text) == "" {
			add(Problem{Code: Required, Message: f.name + " is empty. Write a text for it."})
			continue
		}
		if l := f.length; l != nil && l.Length > l.Limit {
			withName := ""
			if strings.Contains(f.text, known) {
				withName = " with the longest first name in the audience"
… (cut; 34 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/content.go`

<details><summary>Change</summary>

Replaced:

````text
func Render(text, name string) string {
	return strings.ReplaceAll(text, firstName, name) // one pass: what it puts in is not read again
}
````

With:

````text
func Render(text, firstName string) string {
	return strings.ReplaceAll(text, known, firstName) // one pass: what it puts in is not read again
}
````

</details>

**Bash**: Run the locked spec tests against the implementation and confirm the lock is untouched

````bash
gofmt -l internal; go vet ./internal/content/ && go test ./internal/content/ 2>&1 | tail -30; go test -v ./internal/content/ 2>&1 | grep -c -- '--- PASS'; go test -v ./internal/content/ 2>&1 | grep -c -- '--- FAIL'; git diff --stat HEAD -- internal/content/content_spec_test.go spec-tests.lock | tail -1; make verify-spec 2>&1 | grep -c OK
````

<details><summary>Result (4 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.422s
171
0
6
````

</details>

**Bash**: Confirm the exported signatures are the approved ones and commit the validator as the green commit

````bash
go doc ./internal/content | grep '^func'; git add internal/content/content.go && git commit -q -F - <<'EOF'
feat(content): validator, measure and render (green)

Validate, Measure and Render against the locked spec tests of 930b21e:
13 tests, 161 cases, all pass. The spec file and its line in
spec-tests.lock are those of the red commit.

A variable is found with one pattern, two braces around text that holds
none. What is left of a text without its variables holds only the braces
that belong to none, which is the malformed check. Render is one
strings.ReplaceAll, so a first name is never read again.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -3
````

<details><summary>Result (5 lines)</summary>

````text
func Email(subject, body string) (string, error)
func Render(text, firstName string) string
d6ade43 feat(content): validator, measure and render (green)
930b21e test(content): spec tests (red)
3293a44 feat(content): types and stubs
````

</details>

The validator is green (`d6ade43`): all 161 locked cases pass and the lock is untouched. Now the ordinary tests for the rest, starting with a throwaway Postgres for the integration loop.

**Bash**: Start a throwaway test database on a local port and list what the integration tests no longer compile against

````bash
docker rm -f item7-test-db >/dev/null 2>&1; docker run -d --rm --name item7-test-db -e POSTGRES_USER=app -e POSTGRES_PASSWORD=app -e POSTGRES_DB=app_test -p 127.0.0.1:55437:5432 --tmpfs /var/lib/postgresql postgres:18-alpine postgres -c fsync=off >/dev/null && for i in $(seq 1 30); do docker exec item7-test-db pg_isready -h 127.0.0.1 -U app -d app_test >/dev/null 2>&1 && break; sleep 1; done; docker exec item7-test-db pg_isready -h 127.0.0.1 -U app -d app_test; TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test go vet -tags integration ./... 2>&1 | head -20
````

<details><summary>Result (4 lines)</summary>

````text
127.0.0.1:5432 - accepting connections
# github.com/bercats/smart-campaign-composer/internal/httpapi_test
# [github.com/bercats/smart-campaign-composer/internal/httpapi_test]
vet: internal/httpapi/httpapi_test.go:124:57: undefined: campaign.Content
````

</details>

**Bash**: Find the lines of the existing HTTP tests that use the old save function

````bash
grep -n 'saveContent\|campaign.SaveContent\|campaign.Content' internal/httpapi/httpapi_test.go
````

<details><summary>Result (5 lines)</summary>

````text
122:	saveContent := func() {
124:		if err := campaign.SaveContent(ctx, pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}); err != nil {
164:	saveContent()
179:	saveContent()
277:	if err := campaign.SaveContent(context.Background(), pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}); err != nil {
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	saveContent := func() {
		t.Helper() // not the content stream: it is slow on purpose
		if err := campaign.SaveContent(ctx, pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}); err != nil {
			t.Fatal(err)
		}
	}
	messages
````

With:

````text
	var c campaign.Campaign
	saveContent := func() { t.Helper(); saveCopy(t, api.URL, &c) }
	messages
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
		return n
	}

	var c campaign.Campaign
	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, &c)
````

With:

````text
		return n
	}

	request(t, "POST", api.URL+"/campaigns", `{"brief": "first"}`, http.StatusCreated, &c)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	if err := campaign.SaveContent(context.Background(), pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}); err != nil {
		t.Fatal(err)
	}
	request(t, "POST", api.URL+"/campaigns/1/approve", ``, http.StatusOK, nil)
````

With:

````text
	saveCopy(t, api.URL, &c)
	request(t, "POST", api.URL+"/campaigns/1/approve", ``, http.StatusOK, nil)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
// Deriving the audience answers with the rule in words and the counts after consent. It can
````

With:

````text
// saveCopy saves valid copy through the editor's endpoint, with the version c holds, and
// leaves the campaign as it is afterwards in c. A generation would be slower.
func saveCopy(t *testing.T, apiURL string, c *campaign.Campaign) {
	t.Helper()
	body := fmt.Sprintf(`{"content_version": %d, "sms": "s", "email_subject": "s", "email_body": "b"}`, c.ContentVersion)
	request(t, "PUT", fmt.Sprintf("%s/campaigns/%d/content", apiURL, c.ID), body, http.StatusOK, c)
}

// Deriving the audience answers with the rule in words and the counts after consent. It can
````

</details>

**Bash**: Vet and run all Go tests, integration included, against the throwaway database

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test; go vet -tags integration ./... 2>&1 | head -20; go test -tags integration -p 1 ./... 2>&1 | tail -30
````

<details><summary>Result (13 lines)</summary>

````text
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.910s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.662s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.344s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.438s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.748s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.433s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.370s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.490s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
````

</details>

All existing Go tests pass on the new schema and handlers, the locked ones included. Writing the new tests now: the copy's loop, the email layout, then the content endpoints and the lease.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/content_test.go` (157 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/content/email_test.go` (34 lines)

**Bash**: Run the new loop and email layout tests

````bash
gofmt -l internal; go vet ./internal/llm ./internal/content && go test ./internal/llm ./internal/content 2>&1 | tail -30
````

<details><summary>Result (2 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.429s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.730s
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/content_test.go` (651 lines)

**Bash**: Format-check, vet and run the content endpoint tests against the throwaway database

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test; gofmt -l internal; go vet -tags integration ./internal/httpapi/ 2>&1 | head -20 && go test -tags integration -p 1 ./internal/httpapi/ 2>&1 | tail -60
````

<details><summary>Result (2 lines)</summary>

````text
internal/httpapi/content_test.go
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.181s
````

</details>

The content endpoint tests pass on first run, which I don't take on trust: checking that they really ran and that they fail when the code is broken.

**Bash**: Format the new test file and list every HTTP test with its result

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test; gofmt -w internal/httpapi/content_test.go; gofmt -l internal; go test -tags integration -p 1 -v ./internal/httpapi/ 2>&1 | grep -E '^(=== RUN|--- |ok|FAIL)' | grep -E '^--- |^ok|^FAIL'
````

<details><summary>Result (21 lines)</summary>

````text
--- PASS: TestContentIsStreamedValidatedAndSaved (0.06s)
--- PASS: TestDemoMessageScenarios (0.03s)
--- PASS: TestContentCarriesTheNoteAndTheFeedback (0.02s)
--- PASS: TestContentAnswersForTheModelsFailures (0.04s)
--- PASS: TestOneGenerationAtATime (0.03s)
--- PASS: TestALeavingClientEndsTheGeneration (0.02s)
--- PASS: TestApprovalWinsOverARunningGeneration (0.03s)
--- PASS: TestSavingEditedCopy (0.03s)
--- PASS: TestCheckingCopySavesNothing (0.02s)
--- PASS: TestNobodyReachableRefusesContent (0.02s)
--- PASS: TestEmailPreview (0.02s)
--- PASS: TestErrorsUseTheEnvelope (0.01s)
--- PASS: TestAudienceCanBeDerivedAgainUntilApproval (0.03s)
--- PASS: TestAudienceOfAKnownCityNobodyLivesInIsNobody (0.01s)
--- PASS: TestAudienceIsTheModelsValidatedRule (0.02s)
--- PASS: TestAudienceMatchesNobodyWhenNothingInTheBriefApplies (0.01s)
--- PASS: TestAudienceAnswersForTheModelsFailures (0.02s)
--- PASS: TestDemoScenarios (0.02s)
--- PASS: TestHealthWithAModel (0.01s)
--- PASS: TestAudienceStoresTheBriefTheModelRead (0.01s)
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.863s
````

</details>

**Bash**: Break seven guards one at a time, check that a test fails for each, and restore the files

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
cp internal/campaign/campaign.go "$S/campaign.go.orig"; cp internal/httpapi/content.go "$S/httpapi_content.go.orig"
try() { # name, file, python replace old, new
  python3 - "$2" "$3" "$4" <<'EOF'
import sys
p,old,new=sys.argv[1:4]
s=open(p,encoding='utf-8').read()
assert s.count(old)==1, (old, s.count(old))
open(p,'w',encoding='utf-8').write(s.replace(old,new))
EOF
  out=$(go test -tags integration -p 1 ./internal/httpapi/ 2>&1 | grep -E '^--- FAIL' | tr '\n' ' ')
  echo "MUTATION $1 -> ${out:-NOTHING FAILED}"
  cp "$S/campaign.go.orig" internal/campaign/campaign.go; cp "$S/httpapi_content.go.orig" internal/httpapi/content.go
}
… (cut; 23 lines in total)
````

<details><summary>Result (12 lines)</summary>

````text
MUTATION lease not checked when taken -> NOTHING FAILED
Traceback (most recent call last):
  File "<stdin>", line 4, in <module>
AssertionError: ('WHERE id = $1 AND status = ANY($4) AND `', 2)
MUTATION generated save ignores the status -> NOTHING FAILED
MUTATION generated save ignores the lease -> NOTHING FAILED
MUTATION manual save ignores a running generation -> NOTHING FAILED
MUTATION manual save ignores the version -> NOTHING FAILED
MUTATION lease never given back -> NOTHING FAILED
MUTATION measured with the first sample name -> --- FAIL: TestContentIsStreamedValidatedAndSaved (0.06s) --- FAIL: TestContentCarriesTheNoteAndTheFeedback (0.02s) --- FAIL: TestSavingEditedCopy (0.02s) --- FAIL: TestCheckingCopySavesNothing (0.02s) 
 1 file changed, 74 insertions(+), 21 deletions(-)
restored-and-builds
````

</details>

**Bash**: See what the locked audience tests already declare in the campaign test package

````bash
sed -n 1,60p internal/campaign/audience_spec_test.go | grep -n 'ruleBrief\|func \|package\|db.Open\|import' ; grep -n 'ruleBrief *=' -A8 internal/campaign/audience_spec_test.go | head -20; ls internal/campaign
````

<details><summary>Result (19 lines)</summary>

````text
3:package campaign_test
5:import (
18:// The fixture db.Open loads, as far as these tests rely on it:
43://	ruleBrief       Ayşe, Mehmet, Gülizar Nurhayat (the case's example brief)
50:	ruleBrief      = segment.Rule{Conditions: []segment.Condition{inIstanbul, cartIn30, noPurchaseIn30}}
58:func TestCountAudienceAppliesConsentPerChannel(t *testing.T) {
59:	// setup is one statement, run after db.Open has loaded the fixture. Empty leaves the
50:	ruleBrief      = segment.Rule{Conditions: []segment.Condition{inIstanbul, cartIn30, noPurchaseIn30}}
51-	ruleIstanbul   = segment.Rule{Conditions: []segment.Condition{inIstanbul}}
52-	ruleOnlyCan    = segment.Rule{Conditions: []segment.Condition{inIstanbul, purchaseIn30}}
53-	ruleOnlyZeynep = segment.Rule{Conditions: []segment.Condition{noCartIn30}}
54-	ruleNoPurchase = segment.Rule{Conditions: []segment.Condition{noPurchaseIn30}}
55-	ruleNobody     = segment.Rule{Conditions: []segment.Condition{inIstanbul, noCartIn30}}
56-)
57-
58-func TestCountAudienceAppliesConsentPerChannel(t *testing.T) {
audience.go
audience_spec_test.go
campaign.go
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/content_test.go` (149 lines)

**Bash**: Run the campaign-level lease and longest-name tests

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test; gofmt -l internal; go vet -tags integration ./internal/campaign/ && go test -tags integration -p 1 ./internal/campaign/ 2>&1 | tail -20
````

<details><summary>Result (1 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.802s
````

</details>

The campaign-level lease tests pass. Re-running the break-it checks, this time catching build errors and covering both packages.

**Bash**: Break twelve guards one at a time, confirm each build and that a test fails for it, then restore the files

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
cp internal/campaign/campaign.go "$S/campaign.go.orig"; cp internal/httpapi/content.go "$S/httpapi_content.go.orig"; cp internal/campaign/audience.go "$S/audience.go.orig"
restore() { cp "$S/campaign.go.orig" internal/campaign/campaign.go; cp "$S/httpapi_content.go.orig" internal/httpapi/content.go; cp "$S/audience.go.orig" internal/campaign/audience.go; }
try() {
  if ! python3 - "$2" "$3" "$4" <<'EOF'
import sys
p,old,new=sys.argv[1:4]
s=open(p,encoding='utf-8').read()
if s.count(old)!=1:
    print("PATTERN COUNT", s.count(old)); sys.exit(1)
open(p,'w',encoding='utf-8').write(s.replace(old,new))
EOF
  then echo "MUTATION $1 -> NOT APPLIED"; restore; return; fi
  if ! go vet -tags integration ./internal/campaign/ ./internal/httpapi/ >/dev/null 2>&1; then echo "MUTATION $1 -> DOES NOT BUILD"; go vet -tags integration ./internal/campaign/ ./internal/httpapi/ 2>&1 | head -3; restore; return; fi
… (cut; 34 lines in total)
````

<details><summary>Result (16 lines)</summary>

````text
MUTATION lease not checked when taken -> --- FAIL: TestTheDatabaseDecidesWhoWritesTheCopy 
MUTATION a save ignores the status -> --- FAIL: TestApprovalWinsOverARunningGeneration 
MUTATION generated save ignores the lease -> --- FAIL: TestTheDatabaseDecidesWhoWritesTheCopy 
MUTATION manual save ignores a running generation -> --- FAIL: TestTheDatabaseDecidesWhoWritesTheCopy 
MUTATION manual save ignores the version -> --- FAIL: TestTheDatabaseDecidesWhoWritesTheCopy 
MUTATION deriving ignores a running generation -> --- FAIL: TestTheDatabaseDecidesWhoWritesTheCopy 
MUTATION ending frees any lease -> --- FAIL: TestTheDatabaseDecidesWhoWritesTheCopy 
MUTATION lease never given back -> --- FAIL: TestDemoMessageScenarios --- FAIL: TestContentAnswersForTheModelsFailures --- FAIL: TestALeavingClientEndsTheGeneration --- FAIL: TestApprovalWinsOverARunningGeneration 
MUTATION lease given back on the request context -> --- FAIL: TestALeavingClientEndsTheGeneration 
MUTATION longest counted in bytes -> --- FAIL: TestLongestFirstName 
MUTATION audience_empty not checked -> --- FAIL: TestNobodyReachableRefusesContent 
MUTATION invalid copy is saved by hand -> --- FAIL: TestSavingEditedCopy 
 M internal/campaign/audience.go
 M internal/campaign/campaign.go
?? internal/httpapi/content.go
restored-and-builds
````

</details>

**Bash**: Read the adapter's retry wire test to extend it with the note

````bash
sed -n 155,186p internal/llm/claude_test.go
````

<details><summary>Result (32 lines)</summary>

````text
// A retry puts the rejected reply and the reasons into the request, and the effort from env
// into output_config.
func TestClaudeRetryCarriesTheFeedback(t *testing.T) {
	requests := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- body
		data, _ := os.ReadFile("testdata/rule.json")
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}))
	defer server.Close()
	env := map[string]string{"ANTHROPIC_API_KEY": "test-key", "ANTHROPIC_MODEL_RULE": "claude-haiku-5-5", "ANTHROPIC_EFFORT_RULE": "low"}
	claude := llm.NewClaude(func(name string) string { return env[name] }, option.WithBaseURL(server.URL))

	req := ruleRequest()
	req.Rejected, req.Feedback, req.MaxTokens = `{"conditions":[]}`, []string{"The rule has no condition. It needs at least one."}, 2*llm.MaxTokens
	if _, err := claude.GenerateRule(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	request, _ := sent(t, requests)
	body, _ := json.Marshal(request["messages"])
	if !bytes.Contains(body, []byte(`{\"conditions\":[]}`)) || !bytes.Contains(body, []byte("It needs at least one.")) {
		t.Errorf("the retry does not carry the rejected reply and the reason: %s", body)
	}
	config, _ := request["output_config"].(map[string]any)
	if request["model"] != "claude-haiku-5-5" || config["effort"] != "low" || request["max_tokens"] != float64(2*llm.MaxTokens) {
		t.Errorf("model %v, effort %v, max_tokens %v", request["model"], config["effort"], request["max_tokens"])
	}
}
… (cut; 32 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/claude_test.go`

<details><summary>Change</summary>

Replaced:

````text
// A retry puts the rejected reply and the reasons into the request, and the effort from env
// into output_config.
````

With:

````text
// The marketer's note travels as data in the user turn, after the brief, and only when there
// is one. It never becomes part of the system prompt.
func TestClaudeContentCarriesTheNote(t *testing.T) {
	for _, note := range []string{"", "Daha kısa olsun, pazar günü bitiyor"} {
		claude, requests := replay(t, response{200, "content.sse"})
		req := llm.ContentRequest{Brief: exampleBrief, Note: note, MaxTokens: llm.MaxTokens}
		if _, err := claude.StreamContent(context.Background(), req, func(string) {}); err != nil {
			t.Fatal(err)
		}
		request, _ := sent(t, requests)
		user, _ := json.Marshal(request["messages"])
		system, _ := json.Marshal(request["system"])
… (cut; 23 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/db/schema_test.go`

<details><summary>Change</summary>

Replaced:

````text
		"content_ready without content": `INSERT INTO campaigns (brief, status, rule) VALUES ('b', 'content_ready', '{}')`,
````

With:

````text
		"content_ready without content": `INSERT INTO campaigns (brief, status, rule) VALUES ('b', 'content_ready', '{}')`,
		"content without its lengths":   `INSERT INTO campaigns (brief, status, rule, content) VALUES ('b', 'audience_ready', '{}', '{}')`,
		"lengths without content":       `INSERT INTO campaigns (brief, status, rule, lengths) VALUES ('b', 'audience_ready', '{}', '{}')`,
````

</details>

**Bash**: Put the error last in a test helper's results, then vet and run every Go test against the throwaway database

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test; python3 - <<'EOF'
p='internal/llm/content_test.go'
s=open(p,encoding='utf-8').read()
n0=len(s)
s=s.replace('func trace(t *testing.T, c *llm.Scripted) (content.Content, error, []string) {','func trace(t *testing.T, c *llm.Scripted) (content.Content, []string, error) {')
s=s.replace('\treturn got, err, events\n','\treturn got, events, err\n')
s=s.replace('got, err, events := trace(t, c)','got, events, err := trace(t, c)')
s=s.replace('_, err, events := trace(t, c)','_, events, err := trace(t, c)')
open(p,'w',encoding='utf-8').write(s)
print(n0,len(s))
EOF
gofmt -l cmd internal; go vet -tags integration ./... && go test -tags integration -p 1 ./... 2>&1 | grep -v 'no test files' | tail -20
````

<details><summary>Result (13 lines)</summary>

````text
6838 6838
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.368s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.444s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	(cached)
--- FAIL: TestClaudeContentCarriesTheNote (0.00s)
    claude_test.go:168: note "Daha kısa olsun, pazar günü bitiyor": in the user turn false, want true: [{"content":[{"text":"\u003cbrief\u003e\nSon 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.\n\u003c/brief\u003e\n\n\u003cnote\u003e\nDaha kısa olsun, pazar günü bitiyor\n\u003c/note\u003e","type":"text"}],"role":"user"}]
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/llm	0.453s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/segment	(cached)
FAIL
````

</details>

One new adapter test fails on what looks like its own expectation, not the code: the request clearly carries the note. Looking at the comparison.

**Bash**: Show the exact bytes of the note test's expected pattern

````bash
grep -n 'u003cnote' internal/llm/claude_test.go | cat -v | cut -c1-200
````

<details><summary>Result (1 lines)</summary>

````text
(Bash completed with no output)
````

</details>

**Bash**: Show the note test's lines as they are stored in the file

````bash
grep -n 'note' internal/llm/claude_test.go | cat -v | cut -c1-220
````

<details><summary>Result (7 lines)</summary>

````text
155:// The marketer's note travels as data in the user turn, after the brief, and only when there
158:	for _, note := range []string{"", "Daha kM-DM-1sa olsun, pazar gM-CM-<nM-CM-< bitiyor"} {
160:		req := llm.ContentRequest{Brief: exampleBrief, Note: note, MaxTokens: llm.MaxTokens}
167:		if got, want := bytes.Contains(user, []byte(`<note>\n`+note+`\n</note>`)), note != ""; got != want {
168:			t.Errorf("note %q: in the user turn %v, want %v: %s", note, got, want, user)
170:		if note != "" && bytes.Contains(system, []byte(note)) {
171:			t.Errorf("the note is in the system prompt")
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/llm/claude_test.go`

<details><summary>Change</summary>

Replaced:

````text
		if got, want := bytes.Contains(user, []byte(`<note>\n`+note+`\n</note>`)), note != ""; got != want {
````

With:

````text
		tagged, _ := json.Marshal("<note>\n" + note + "\n</note>") // escaped as the messages are
		if got, want := bytes.Contains(user, tagged[1:len(tagged)-1]), note != ""; got != want {
````

</details>

**Bash**: Vet and run every Go test again, and confirm the six locked files still verify

````bash
export TEST_DATABASE_URL=postgres://app:app@127.0.0.1:55437/app_test; gofmt -l cmd internal; go vet -tags integration ./... && go test -tags integration -p 1 ./... 2>&1 | grep -v 'no test files' | tail -20; make verify-spec 2>&1 | grep -c ': OK'
````

<details><summary>Result (9 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/content	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/db	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.443s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/segment	(cached)
6
````

</details>

**Bash**: Check that escape sequences in the files I wrote are stored as written and were not turned into real characters

````bash
echo "fields_test.go:"; grep -c 'u00e7\|ud83d\|u0131\|u0130\|u0041' internal/llm/fields_test.go; grep -n 'const text' -A2 internal/llm/fields_test.go | cat -v | cut -c1-230; grep -n 'yar' internal/llm/fields_test.go | cat -v | cut -c1-120; echo "httpapi content_test.go:"; grep -n 'a.*b", "email_subject": "s", "email_body": "b"}`, http.StatusBadRequest' internal/httpapi/content_test.go | cat -v | cut -c1-200; echo "httpapi_test.go (existing):"; grep -n 'NUL in the brief' internal/httpapi/httpapi_test.go | cat -v | cut -c1-160; echo "fields.go:"; grep -n 'u00e7\|ud83d\|ude00' internal/llm/fields.go | cat -v
````

<details><summary>Result (13 lines)</summary>

````text
fields_test.go:
4
79:	const text = `{ "sms" : "Selam {{first_name}}, \"%30\" a\\b\/c\tM-CM-) \u00e7ok \ud83d\ude00 iyi M-pM-^_M-^XM-^@" ,` +
80-		`"email_subject":"Sepetin \u0131\u015f\u0131l","ignored":"x","email_body":"Bir\n\n\u0130ki\\u0041 {{first_name}}"}`
81-	want := decoded(t, text)
108:		`{"sms":"yarM-DM-1m \u00`:            {SMS: "yarM-DM-1m "},
109:		`{"sms":"yarM-DM-1m \ud83d`:          {SMS: "yarM-DM-1m "},
httpapi content_test.go:
506:	request(t, "PUT", url+"/content", `{"content_version": 1, "sms": "a\u0000b", "email_subject": "s", "email_body": "b"}`, http.StatusBadRequest, nil)
httpapi_test.go (existing):
59:		"NUL in the brief":   {"POST", "/campaigns", `{"brief": "a\u0000b"}`, http.StatusBadRequest, "bad_request", ""},
fields.go:
90:		// \ud83d is the first half of a letter and means nothing until \ude00 has followed.
````

</details>

**Bash**: See the web scripts, whether dependencies are installed in this worktree, and the existing web test

````bash
cat web/package.json | head -30; ls web | head; ls web/node_modules 2>/dev/null | head -3; cat web/src/api.test.ts
````

<details><summary>Result (53 lines)</summary>

````text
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
Dockerfile
index.html
nginx.conf
package-lock.json
package.json
src
tsconfig.app.json
tsconfig.json
… (cut; 53 lines in total)
````

</details>

**Bash**: Read the note on running a second stack beside the user's, and see what is running now

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/docker-runtime-is-orbstack.md; grep -n 'ports' -A3 compose.yaml | head -20; docker ps --format '{{.Names}}\t{{.Ports}}' | head -20
````

<details><summary>Result (24 lines)</summary>

````text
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
67:    ports:
68-      # This machine only: the app has no login.
69-      - "127.0.0.1:8080:80"
70-    depends_on:
item7-test-db	127.0.0.1:55437->5432/tcp
````

</details>

All Go tests pass on the throwaway database and the six locked files verify. Next I'm bringing up this worktree's stack on port 8081 to try the flow by hand, first without a key.

**Bash**: Build and start this worktree's stack on port 8081 without a key, then read its health

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
printf 'services:\n  web:\n    ports: !override ["127.0.0.1:8081:80"]\n' > "$S/override.yaml"
docker compose -p item7 -f compose.yaml -f "$S/override.yaml" up --build -d 2>&1 | tail -15; sleep 4; curl -s localhost:8081/api/health | head -c 400
````

<details><summary>Result (16 lines)</summary>

````text
Container item7-setup-1 Started 
 Container item7-db-1 Waiting 
 Container item7-setup-1 Waiting 
 Container item7-setup-1 Waiting 
 Container item7-db-1 Waiting 
 Container item7-db-1 Healthy 
 Container item7-db-1 Healthy 
 Container item7-setup-1 Exited 
 Container item7-api-1 Starting 
 Container item7-setup-1 Exited 
 Container item7-worker-1 Starting 
 Container item7-worker-1 Started 
 Container item7-api-1 Started 
 Container item7-web-1 Starting 
 Container item7-web-1 Started 
{"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: second attempt]"},{"label":"Messages fail three times","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indir
````

</details>

**Bash**: Through nginx on the running stack: create a campaign with the second-attempt scenario, derive its audience, and time the content stream's events

````bash
B=localhost:8081/api
brief=$(curl -s $B/health | python3 -c 'import sys,json; print(json.dumps({"brief": json.load(sys.stdin)["scenarios"][0]["brief"]}))')
id=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d "$brief" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
curl -s -X POST $B/campaigns/$id/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); print("campaign",c["id"],c["status"],"matched",c["audience"]["matched"],"sms",c["audience"]["sms"],"version",c["content_version"],"generating",c["generating"])'
start=$(python3 -c 'import time; print(time.time())')
curl -s -N -X POST $B/campaigns/$id/content | python3 -u -c '
import sys, json, time
t0=float(sys.argv[1]); last=None; n=0; first=None
for line in sys.stdin:
    e=json.loads(line); now=time.time()-t0
    if e["type"]=="delta":
        n+=1
        if first is None: first=now
        if last!=e["field"]: print(f"{now:5.2f}s  delta run starts: {e[\"field\"]}"); last=e["field"]
        continue
… (cut; 22 lines in total)
````

<details><summary>Result (6 lines, error)</summary>

````text
Exit code 1
campaign 1 audience_ready matched 472 sms {'reachable': 380, 'no_consent': 92} version 0 generating False
  File "<string>", line 9
    if last!=e["field"]: print(f"{now:5.2f}s  delta run starts: {e[\"field\"]}"); last=e["field"]
                                                                    ^
SyntaxError: unexpected character after line continuation character
````

</details>

**Bash**: Check the campaign after the aborted request, then watch the second-attempt scenario's stream through nginx with timings

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
cat > "$S/watch.py" <<'EOF'
import sys, json, time
t0 = time.time(); last = None; n = 0; first = None
for line in sys.stdin:
    e = json.loads(line); now = time.time() - t0
    kind = e["type"]
    if kind == "delta":
        n += 1
        if first is None: first = now
        if last != e["field"]:
            print("%5.2fs  text arrives for %s" % (now, e["field"])); last = e["field"]
        continue
    last = None
    if kind == "attempt": print("%5.2fs  attempt %d of %d" % (now, e["attempt"], e["max_attempts"]))
… (cut; 26 lines in total)
````

<details><summary>Result (15 lines)</summary>

````text
after the aborted first try: audience_ready generating False version 0 content None
 0.00s  attempt 1 of 3
 0.13s  text arrives for sms
 2.70s  text arrives for email_subject
 3.26s  text arrives for email_body
 4.98s  invalid 1: [('sms', 'too_long', 227, 160, 'The SMS is 227 characters with the longest first name in the audience. The limit is 160.')]
 4.98s  attempt 2 of 3
 5.11s  text arrives for sms
 6.27s  text arrives for email_subject
 6.82s  text arrives for email_body
 8.55s  validated: status content_ready, version 1, lengths {'sms': {'length': 95, 'limit': 160}, 'email_subject': {'length': 38, 'limit': 80}}, generating False
         sms: Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirim fırsatını kaçırma.
         subject: Sepetin için %30 indirim seni bekliyor
         body: 'Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor. Bu hafta sonuna kadar %30 indirimle alışverişini tamamlayabilirsin.\n\nGörüşmek üzere!'
deltas: 181, first at 0.13s, last event at 8.55s
````

</details>

*Progress note:* The stream now runs through nginx, and the too-long first save was refused with its reason while the second went through. I'm running the failure scenario next, with two generations at once and a 161-character save on the same stack.

**Bash**: On the running stack: watch the three-failures scenario, then start a second generation while one runs

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
B=localhost:8081/api
echo "== three failures"
brief=$(curl -s $B/health | python3 -c 'import sys,json; print(json.dumps({"brief": json.load(sys.stdin)["scenarios"][1]["brief"]}))')
id=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d "$brief" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
curl -s -X POST $B/campaigns/$id/audience > /dev/null
curl -s -N -X POST $B/campaigns/$id/content | python3 -u "$S/watch.py" | cut -c1-330
curl -s $B/campaigns/$id | python3 -c 'import sys,json; c=json.load(sys.stdin); print("afterwards:", c["status"], "generating", c["generating"], "version", c["content_version"], "content", c["content"])'
echo "== a second generation while one runs (campaign 1)"
curl -s -N -X POST $B/campaigns/1/content > "$S/first.ndjson" &
sleep 1
curl -s -o "$S/second.json" -w 'second POST content: HTTP %{http_code}\n' -X POST $B/campaigns/1/content
python3 -c 'import sys,json; e=json.load(open(sys.argv[1])); print("  code:", e["error"]["code"], "| message:", e["error"]["message"], "| campaign.generating:", e["campaign"]["generating"])' "$S/second.json"
curl -s -o /dev/null -w 'derive audience meanwhile: HTTP %{http_code}\n' -X POST $B/campaigns/1/audience
curl -s -o /dev/null -w 'check meanwhile: HTTP %{http_code}\n' -X POST $B/campaigns/1/content/check -H 'Content-Type: 
… (cut; 17 lines in total)
````

<details><summary>Result (24 lines)</summary>

````text
== three failures
 0.00s  attempt 1 of 3
 0.13s  text arrives for sms
 2.70s  text arrives for email_subject
 3.25s  text arrives for email_body
 4.95s  invalid 1: [('sms', 'too_long', 227, 160, 'The SMS is 227 characters with the longest first name in the audience. The limit is 160.')]
 4.95s  attempt 2 of 3
 5.08s  text arrives for sms
 7.66s  text arrives for email_subject
 8.21s  text arrives for email_body
 9.92s  invalid 2: [('sms', 'too_long', 227, 160, 'The SMS is 227 characters with the longest first name in the audience. The limit is 160.')]
 9.92s  attempt 3 of 3
10.05s  text arrives for sms
12.62s  text arrives for email_subject
13.18s  text arrives for email_body
14.92s  failed invalid_output: Claude couldn't write messages that pass the checks. | problems [('sms', 'too_long', 227, 160)] | draft sms 'Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! Bu hafta sonuna kadar geçerli %30 indirim fırsatını kaçırma, alışverişini hemen tamamla ve favori ürünlerine indirimli
deltas: 321, first at 0.13s, last event at 14.93s
afterwards: audience_ready generating False version 0 content None
== a second generation while one runs (campaign 1)
second POST content: HTTP 409
  code: generating | message: The messages are being written right now. Try again when that has finished. | campaign.generating: True
derive audience meanwhile: HTTP 409
check meanwhile: HTTP 200
the first generation ended: validated version 2
````

</details>

**Bash**: Kill the api container in the middle of a generation, restart it, and look at the lease the dead stream left behind

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
B=localhost:8081/api
gen() { curl -s $B/campaigns/2 | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["generating"])'; }
curl -s -N -X POST $B/campaigns/2/content > "$S/killed.ndjson" &
sleep 2
docker kill item7-api-1 > /dev/null; t0=$(date +%s)
docker compose -p item7 -f compose.yaml -f "$S/override.yaml" up -d api 2>&1 | tail -1
wait
echo "events the client got before the api was killed: $(wc -l < "$S/killed.ndjson" | tr -d ' '), last type: $(tail -1 "$S/killed.ndjson" | python3 -c 'import sys,json
try: print(json.loads(sys.stdin.read())["type"])
except Exception as e: print("a cut line")')"
for i in $(seq 1 20); do curl -sf $B/health >/dev/null && break; sleep 1; done
echo "right after the restart: generating=$(gen)"
curl -s -o /dev/null -w 'POST content under the dead stream'"'"'s lease: HTTP %{http_code}\n' -X POST $B/campaigns/2/content
docker exec item7-db-1 psql -U app -d app -Atc "SELECT 'lease runs out in ' || round(extract(epoch FROM generating_until - now())) || ' s' FROM campaigns WHERE id = 2"
… (cut; 16 lines in total)
````

<details><summary>Result (5 lines)</summary>

````text
Container item7-api-1 Started 
events the client got before the api was killed: 48, last type: delta
right after the restart: generating=True
POST content under the dead stream's lease: HTTP 409
lease runs out in 131 s
````

</details>

**Bash**: Wait until the dead stream's lease has run out, then start a new generation on that campaign

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
B=localhost:8081/api
until [ "$(curl -s $B/campaigns/2 | python3 -c 'import sys,json; print(json.load(sys.stdin)["generating"])')" = "False" ]; do sleep 5; done
echo "generating became false $(( $(date +%s) - $(cat "$S/killed_at") )) s after the kill"
curl -s -N -X POST $B/campaigns/2/content | python3 -u "$S/watch.py" | sed -n '1p;$p' | cut -c1-120
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: bin0ewkkb. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/tasks/bin0ewkkb.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: On the running stack: try to save 161 characters with other problems, save a valid edit, repeat with an old version, and fetch the email preview

````bash
B=localhost:8081/api
long=$(python3 -c 'print("a"*161)')
echo "== save 161 characters (campaign 1, current version $(curl -s $B/campaigns/1 | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])'))"
v=$(curl -s $B/campaigns/1 | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -w '\nHTTP %{http_code}\n' -X PUT $B/campaigns/1/content -H 'Content-Type: application/json' -d "{\"content_version\": $v, \"sms\": \"$long\", \"email_subject\": \"{{last_name}}\", \"email_body\": \"\"}" | python3 -c '
import sys,json
raw=sys.stdin.read(); body,status=raw.rsplit("\n",2)[0],raw.strip().rsplit("\n",1)[1]
e=json.loads(body); print(status, e["error"]["code"]); [print("  ", p["field"], p["code"], p["actual"], p["limit"], "|", p["message"]) for p in e["error"]["problems"]]'
curl -s $B/campaigns/1 | python3 -c 'import sys,json; c=json.load(sys.stdin); print("stored afterwards: version", c["content_version"], "| sms", c["content"]["sms"][:40], "...")'
echo "== save a valid edit, then an old version"
curl -s -o /dev/null -w 'valid edit: HTTP %{http_code}\n' -X PUT $B/campaigns/1/content -H 'Content-Type: application/json' -d "{\"content_version\": $v, \"sms\": \"Selam {{first_name}}, %30 indirim seni bekliyor!\", \"email_subject\": \"{{first_name}}, sepetin <b>hazır</b>\", \"email_body\": \"Merhaba {{first_name}},\\n\\n<script>alert(1)</script>\\nİkinci satır\\n\\nGörüşmek üzere!\"}"
curl -s -X PUT $B/campaigns/1/content -H '
… (cut; 14 lines in total)
````

<details><summary>Result (17 lines)</summary>

````text
== save 161 characters (campaign 1, current version 2)
HTTP 422 validation_failed
   sms too_long 161 160 | The SMS is 161 characters. The limit is 160.
   email_subject unknown_variable None None | {{last_name}} is not a variable you can use. Only {{first_name}} is available.
   email_body required None None | The email body is empty. Write a text for it.
stored afterwards: version 2 | sms Merhaba {{first_name}}, sepetindeki ürün ...
== save a valid edit, then an old version
valid edit: HTTP 200
old version: stale_version | campaign version 3 | lengths {'sms': {'length': 54, 'limit': 160}, 'email_subject': {'length': 42, 'limit': 80}}
== email preview
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'
<title>Elif, sepetin &lt;b&gt;hazır&lt;/b&gt;</title>
<p style="margin:0 0 16px;">Merhaba Elif,</p>
<p style="margin:0 0 16px;">&lt;script&gt;alert(1)&lt;/script&gt;<br>İkinci satır</p>
<p style="margin:0 0 16px;">Görüşmek üzere!</p>
… (cut; 17 lines in total)
````

</details>

The server refuses 161 characters with every problem listed, a stale version answers 409, and the preview escapes the markup. Now the bare page in the browser, to see the whole flow still completes.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8081/"}}, {"name": "read_page", "input": {"filter": "interactive"}}]}`

**browser_batch** `{"actions": [{"name": "form_input", "input": {"tabId": "tab-2", "ref": "ref_1", "value": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması `

**browser_batch** `{"actions": [{"name": "computer", "input": {"tabId": "tab-2", "action": "left_click", "ref": "ref_12", "action_summary": "Starts the content generation"}}, {"name": "computer", "input": {"tabId": "`

**browser_batch** `{"actions": [{"name": "find", "input": {"tabId": "tab-2", "query": "Approve and send"}}]}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"tabId": "tab-2", "action": "left_click", "ref": "ref_19", "action_summary": "Approves the campaign on the local test stack, which queues messages to the `

**Bash**: Check the worker, api and mock provider logs for errors after the approval

````bash
docker logs item7-worker-1 2>&1 | tail -5; echo ---; docker logs item7-api-1 2>&1 | grep -i 'error\|ERROR' | tail -5; echo ---; docker logs item7-mockprovider-1 2>&1 | tail -2 | cut -c1-200
````

<details><summary>Result (5 lines)</summary>

````text
2026/12/01 12:16:47 INFO worker started provider=http://mockprovider:8082
---
---
2026/12/01 12:19:38 INFO accepted path=/sms idempotency_key=39
2026/12/01 12:19:38 INFO accepted path=/email idempotency_key=40
````

</details>

The bare page completes the whole flow, with the retry line visible while the second attempt streams. Now a run with the real model, to see the copy stream and the note work against Claude.

**Bash**: Check, without printing it, that a key is configured in the main checkout, and read the result of the lease-expiry wait

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
M=~/projects/smart-campaign-composer
test -f $M/.env && echo ".env exists in the main checkout; ANTHROPIC lines: $(grep -c '^ANTHROPIC_' $M/.env), key set: $(grep -q '^ANTHROPIC_API_KEY=.\+' $M/.env && echo yes || echo no)"; grep '^ANTHROPIC_\(MODEL\|EFFORT\)\|^LLM_PROVIDER' $M/.env
cat "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/tasks/bin0ewkkb.output" 2>/dev/null
````

<details><summary>Result (1 lines)</summary>

````text
.env exists in the main checkout; ANTHROPIC lines: 1, key set: yes
````

</details>

**Bash**: List the API contract's lines about content, to compare them with what was built

````bash
grep -n 'generat\|lease\|content_version\|lengths\|email-preview\|audience_empty\|note' docs/API.md | sed -n 1,80p | cut -c1-170
````

<details><summary>Result (50 lines)</summary>

````text
54:| `stale_version` | 409 | `content_version` is not the current one. |
55:| `generating` | 409 | A generation is running for this campaign. |
56:| `audience_empty` | 409 | Nobody is reachable on any channel. |
77:- `field` is `brief`, `note`, `sms`, `email_subject`, `email_body` or `content_version`. It is `null` when the problem belongs to no single input, as with rule problem
84:| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substitutin
101:  "generating": false,
124:  "content_version": 3,
125:  "lengths": {
138:| `generating` | never | `true` while a content generation holds the lease. See [generation lease](#generation-lease). |
142:| `content_version` | never | 0 with no content. It goes up by one on every save and never goes down, even when content is discarded. |
143:| `lengths` | `content` is null | The worst-case length of each limited field, measured when the content was saved, with the limit. `email_body` has no limit and is n
217:| `audience_ready` | A valid rule is stored. | Audience ready | Audience | derive audience, generate content, check and save content, cancel |
218:| `content_ready` | Valid content is stored. | Awaiting approval | Messages | derive audience, generate content, check and save content, approve, cancel |
228:| `audience_ready` → `content_ready` | a generation that validated, or a saved edit |
229:| `content_ready` → `content_ready` | a regeneration, or a saved edit |
236:The page shows the step the status dictates. One exception lives in the tab that started a generation: it shows the Messages step while its own stream is open, and af
238:### Generation lease
240:One content generation runs per campaign at a time.
242:- `POST /campaigns/{id}/content` takes the lease with a conditional UPDATE on the database clock before it streams.
243:- The lease is released when the stream ends: validated, failed, or the client disconnected. After a crash it expires on its own.
244:- `generating` is `true` while a lease is live.
245:- **While it is live, deriving the audience, starting another generation, and saving content answer 409 `generating`.**
246:- **Approve and cancel are not blocked.** If one of them wins, the running generation finds the status changed, saves nothing, and ends its stream with `failed` and c
247:- A tab that sees `generating: true` without owning the stream polls `GET /campaigns/{id}` every two 
… (cut; 50 lines in total)
````

</details>

**Bash**: Read the exact lines of the API contract that need to change

````bash
sed -n 50,52p docs/API.md | cut -c1-200; sed -n 84,88p docs/API.md | cut -c1-260; sed -n 143p docs/API.md | cut -c1-400; sed -n 330,340p docs/API.md | cut -c1-220; sed -n 357,368p docs/API.md | cut -c1-240; sed -n 393,400p docs/API.md | cut -c1-300; sed -n 434,456p docs/API.md | cut -c1-260
````

<details><summary>Result (61 lines)</summary>

````text
|---|---|---|
| `bad_request` | 400 | Malformed JSON, body too large, or a brief that holds a NUL character. |
| `not_found` | 404 | No such campaign, or no content to preview. |
| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience. |
| `unknown_variable` | content fields | A `{{variable}}` that is not on the whitelist. The whitelist is `{{first_name}}`; a new variable is a change to this contract. |
| `malformed_variable` | content fields | Unbalanced or broken braces. |
| `truncated` | `null` | Claude's reply was cut off before it was complete. |
| `invalid_reply` | `null` | Claude's reply was not the JSON that was asked for. Structured outputs rule this out for a complete reply, so it is a safeguard. |
| `lengths` | `content` is null | The worst-case length of each limited field, measured when the content was saved, with the limit. `email_body` has no limit and is not listed. It is not measured again on read: if a person with a longer name joins the audience later, the worker's check at send fails that one message as `too_long`. |
Once the stream starts the status is **200**, and a failure arrives as an event.

| Event | Fields | Meaning |
|---|---|---|
| `attempt` | `attempt`, `max_attempts` | An attempt begins. The page clears its three drafts. `max_attempts` is 3. |
| `delta` | `field`, `text` | Append `text` to the draft of `field` (`sms`, `email_subject` or `email_body`). |
| `invalid` | `attempt`, `problems` | The attempt's complete text failed validation. Another `attempt` follows. |
| `validated` | `campaign` | Final. The content is saved and the campaign is `content_ready`. |
| `failed` | `code`, `message`, `problems`, `draft`, `campaign` | Final. Nothing was saved. |

```
| `code` | Meaning | `problems` | `draft` |
|---|---|---|---|
| `invalid_output` | Three attempts failed validation, or the reply was truncated twice. | the last attempt's | the last attempt's three texts |
| `llm_refused` | Claude declined. | empty | `null` |
| `llm_unavailable` | Claude could not be reached. | empty | `null` |
| `conflict` | The campaign was approved or cancelled while this ran. `campaign` holds the current state. | empty | `null` |
| `internal` | Anything else. | empty | `null` |

- `failed.campaign` is `null` unless the code is `conflict`.
- **A stream that ends with no final event** means the 
… (cut; 61 lines in total)
````

</details>

**Bash**: Update the API contract for what item 7 decided and remove the differences it closed; read the lease-expiry result if it is in

````bash
python3 - <<'EOF'
p='docs/API.md'
s=open(p,encoding='utf-8').read()
def rep(old,new):
    global s
    assert s.count(old)==1,(old[:60],s.count(old))
    s=s.replace(old,new)
rep("| `bad_request` | 400 | Malformed JSON, body too large, or a brief that holds a NUL character. |",
    "| `bad_request` | 400 | Malformed JSON, body too large, or a brief or a saved text that holds a NUL character. |")
rep("| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience. |",
    "| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience: the name with the most code points among the people the rule matches, with or without consent. |")
rep("| `unknown_variable` | content fields | A `{{variable}}` that is not on the whitelist. The whitelist is `{{first_name}}`; a new variable is a change to this contract. |\n| `malformed_variable` | content fields | Unbalanced or broken braces. |",
    "| `unknown_variable` | content fields | A `{{variable}}` that is not on the whitelist. The whitelist is `{{first_name}}`, written exactly like that; a new variable is a change to this contract. A variable is two opening braces, text without a brace, and two closing braces, so `{{last_name}}`, `{{ first_name }}` 
… (cut; 32 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
1 file changed, 16 insertions(+), 16 deletions(-)
````

</details>

**Bash**: Check how long ago the api was killed and the lease state of every campaign

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
echo "seconds since the kill: $(( $(date +%s) - $(cat "$S/killed_at") ))"; curl -s localhost:8081/api/campaigns/2 | python3 -c 'import sys,json; c=json.load(sys.stdin); print("generating", c["generating"], "status", c["status"], "version", c["content_version"])'; docker exec item7-db-1 psql -U app -d app -Atc "SELECT id, status, generating_until, now() FROM campaigns ORDER BY id"
````

<details><summary>Result (5 lines)</summary>

````text
seconds since the kill: 141
generating True status audience_ready version 0
1|content_ready||2026-12-01 12:20:49.098557+00
2|audience_ready|2026-12-01 12:22:57.08427+00|2026-12-01 12:20:49.098557+00
3|sending||2026-12-01 12:20:49.098557+00
````

</details>

The dead stream's lease ran out and a new generation took it a few seconds ago, as intended; that background check is finishing. Meanwhile I'm updating the docs.

**Bash**: Read the status paragraph of CLAUDE.md and the summary table of the decisions file

````bash
grep -n 'Status.\*\*\|still canned\|approval still queues' CLAUDE.md | cut -c1-400; sed -n 313p DECISIONS.md; sed -n 16,31p DECISIONS.md | cut -c1-200
````

<details><summary>Result (18 lines)</summary>

````text
10:**Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy is still canned, and approval still queues every user. The status of every item is in `docs/PLAN.md`. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix 
**Status:** planned. **Evidence.** To fill: content validator spec tests.
| [1](#1-two-claude-calls) | Two Claude calls | The rule as JSON without streaming, then the copy as streamed JSON. | Each output gets its own schema, validator and retry loop, and the marketer fixes 
| [2](#2-structured-output-and-streaming-of-structured-content) | Structured output and streaming | Structured outputs on both calls. Copy fields are forwarded as they stream, then the complete JSON i
| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and
| [4](#4-validation-loop-and-failure-classes) | Validation loop | Up to three attempts, each retry carrying the validator's messages. Truncation is retried once with a larger `max_tokens`. A refusal i
| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the known ones,
| [6](#6-running-and-testing-without-an-api-key) | No API key | A scripted fake for tests, a demo fake with scenarios for no-key mode, and wire tests that replay recorded responses through the real ad
| [7](#7-models-per-call-chosen-by-eval) | Models per call | Model and effort per call from env, with defaults set by an eval of Haiku 5.5, Sonnet 5.5 and Opus 5.5. The adapter never sends a `thinking
| [9](#9-limits-character-counting-personalization) | Limits and personalization | Unicode code points, checked with the longest first name in the audience and asserted again per recipient. Variables 
| [10](#10-queue-postgres-table-with-skip-locked) | Queue | The `messages` table is the queue, claimed with `FOR UPDATE SKIP LOCKED`. | Enqueue commits with approval, so there is no outbox, and the qu
| [11](#11-delivery-semantics-and-duplicate-prevention) | Duplicate prevention | At least once, made effectively once by the message id as `Idempotency-Key`, with one guard for each path to a duplicat
| [12](#
… (cut; 18 lines in total)
````

</details>

**Bash**: Read the notes on merging to main and on exporting the session; read the lease-expiry result

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/parallel-sessions-land-on-main.md ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/export-the-session-yourself.md | grep -v '^$'; cat "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/tasks/bin0ewkkb.output" 2>/dev/null
````

<details><summary>Result (30 lines)</summary>

````text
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
**How to apply (my interpretation, not a user instruction):** before writing shared tooling or shared doc lines, run `git log main` and look for the same thing from another session. Merge to `main` only with `--ff-only`, and look at `main` again right before merging. If another session's work overlaps, do not merge a duplicate: tell the user and recommend one.
---
name: export-the-session-yourself
description: "The end-of-session export to ai-sessions/ needs no zip from the user; export_transcript(\"self\") writes it to ~/Downloads"
metadata:
  node_type: memory
  type: reference
  originSessionId: dee38c37-0b83-4464-b588-08af416d2142
  modified: 2026-11-30T17:47:06.070Z
---
The session protocol in `docs/PLAN.md` ends with an export to `ai-sessions/NN-title.md`. The zip does not have to come from the user: the deferred tool `mcp__ccd_session_mgmt__export_transcript` with `session_id: "self"` writes `~/Downloads/session-export-<n>.zip` (load its schema with ToolSearch first). Then:
`python3 -I ai-sessions/render.py <zip> ai-sessions/NN-title.md --title … --summary … --note …`
Read the page for personal data before committing it (grep for the user's name, email, connected-service names). The export is a snapshot: whatever comes after the call, such as the closing message and the merge, is not in it, so say that in `--note`, or re-export after the merge.
Found on 2026-11-30 in the work item 5 session, whose plan had still said "I need the export zip from you". See also [[parallel-sessions-land-on-main]] for the merge step that follows.
generating became false 135 s after the kill
 0.00s  attempt 1 of 3
deltas: 321, first at 0.13s, last event at 14.89s

[exited 
… (cut; 30 lines in total)
````

</details>

A lease left by a killed api ran out 135 seconds after the kill, which is exactly its length, and the next generation then started. Now the run with the real model.

**Bash**: Restart the api container with the key from the main checkout's env file and confirm it reports the real model

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
M=~/projects/smart-campaign-composer
grep -n 'ANTHROPIC\|LLM_PROVIDER' compose.yaml | cut -c1-120
docker compose -p item7 -f compose.yaml -f "$S/override.yaml" --env-file $M/.env up -d api 2>&1 | tail -2
for i in $(seq 1 20); do curl -sf localhost:8081/api/health >/dev/null && break; sleep 1; done
curl -s localhost:8081/api/health | python3 -c 'import sys,json; h=json.load(sys.stdin); print("llm:", h["llm"], "| scenarios:", len(h["scenarios"]))'
````

<details><summary>Result (9 lines)</summary>

````text
40:      ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY:-}
42:      LLM_PROVIDER: ${LLM_PROVIDER:-}
43:      ANTHROPIC_MODEL_RULE: ${ANTHROPIC_MODEL_RULE:-}
44:      ANTHROPIC_MODEL_CONTENT: ${ANTHROPIC_MODEL_CONTENT:-}
45:      ANTHROPIC_EFFORT_RULE: ${ANTHROPIC_EFFORT_RULE:-}
46:      ANTHROPIC_EFFORT_CONTENT: ${ANTHROPIC_EFFORT_CONTENT:-}
 Container item7-api-1 Starting 
 Container item7-api-1 Started 
llm: claude | scenarios: 0
````

</details>

**Bash**: With the real model on the running stack: derive the example brief's audience, generate the copy, then regenerate it with a note

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
B=localhost:8081/api
id=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
curl -s -X POST $B/campaigns/$id/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); print("campaign", c["id"], c.get("status"), [x["text"] for x in c["rule"]["conditions"]], "matched", c["audience"]["matched"])'
echo "== first generation"; curl -s -N -X POST $B/campaigns/$id/content | python3 -u "$S/watch.py"
echo "== again, with a note"; curl -s -N -X POST $B/campaigns/$id/content -H 'Content-Type: application/json' -d '{"note": "Daha kısa olsun ve indirimin pazar günü bittiğini söyle."}' | python3 -u "$S/watch.py"
echo "$id" > "$S/real_id"
````

<details><summary>Result (21 lines)</summary>

````text
campaign 4 audience_ready ['Live in İstanbul', 'Added to cart in the last 30 days', 'Did not purchase in the last 30 days'] matched 472
== first generation
 0.00s  attempt 1 of 3
 1.46s  text arrives for sms
 2.14s  text arrives for email_subject
 2.50s  text arrives for email_body
 3.96s  validated: status content_ready, version 1, lengths {'sms': {'length': 117, 'limit': 160}, 'email_subject': {'length': 57, 'limit': 80}}, generating False
         sms: Merhaba {{first_name}}, sepetinde unuttuğun ürünler seni bekliyor! Tamamlarsan %30 indirim hakkın var. Kaçırma!
         subject: Sepetindeki ürünler seni bekliyor, %30 indirim de cabası!
         body: 'Merhaba {{first_name}},\n\nSon günlerde sepetine harika ürünler eklediğini fark ettik ama alışverişini tamamlamamışsın. Onlar hâlâ seni bekliyor!\n\nSana küçük bir hatırlatma yapmak istedik: sepetindeki ürünlerde %30 indirim seni bekliyor.\n\nAlışverişini tamamlamak için şimdi tam zamanı. Görüşmek üzere!\n\nSevgiler'
deltas: 65, first at 1.46s, last event at 3.96s
== again, with a note
 0.00s  attempt 1 of 3
 8.65s  text arrives for sms
 8.88s  text arrives for email_subject
 9.06s  text arrives for email_body
 9.86s  validated: status content_ready, version 2, lengths {'sms': {'length': 105, 'limit': 160}, 'email_subject': {'length': 53, 'limit': 80}}, generating False
         sms: Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirim pazar günü bitiyor, kaçırma.
         subject: Sepetin seni bekliyor: %30 indirim pazar günü bitiyor
         body: 'Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor.\n\nÜstelik %30 indirim pazar günü sona eriyor. Fırsat bitmeden alışverişini tamamla.\n\nGörüşmek üzere!'
deltas: 39, first at 8.65s, last event at 9.86s
````

</details>

**Bash**: With the real model: regenerate with a note that asks for a variable that does not exist, and with one that asks for an SMS over the limit

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
B=localhost:8081/api; id=$(cat "$S/real_id")
echo "== a note that asks for a variable that does not exist"; curl -s -N -X POST $B/campaigns/$id/content -H 'Content-Type: application/json' -d '{"note": "SMS içinde soyadını da kullan: Sayın {{first_name}} {{last_name}} diye başla."}' | python3 -u "$S/watch.py" | cut -c1-420
echo "== a note that asks for a very long SMS"; curl -s -N -X POST $B/campaigns/$id/content -H 'Content-Type: application/json' -d '{"note": "SMS çok ayrıntılı olsun: en az 250 karakter, bütün avantajları tek tek say."}' | python3 -u "$S/watch.py" | cut -c1-420
docker logs item7-api-1 2>&1 | grep -c 'ERROR'
````

<details><summary>Result (21 lines)</summary>

````text
== a note that asks for a variable that does not exist
 0.00s  attempt 1 of 3
 5.41s  text arrives for sms
 5.67s  text arrives for email_subject
 5.91s  text arrives for email_body
 6.98s  validated: status content_ready, version 3, lengths {'sms': {'length': 109, 'limit': 160}, 'email_subject': {'length': 42, 'limit': 80}}, generating False
         sms: Sayın {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirim seni de bekliyor, fırsatı kaçırma.
         subject: Sepetindekiler seni bekliyor: %30 indirim!
         body: 'Merhaba {{first_name}},\n\nSepetine eklediğin ürünleri unutmadık. Onlar hâlâ seni bekliyor!\n\nSana küçük bir sürprizimiz var: sepetindeki ürünlerde %30 indirim.\n\nAlışverişini tamamlamak için sepetine göz atman yeterli.\n\nGörüşmek üzere!'
deltas: 44, first at 5.41s, last event at 6.98s
== a note that asks for a very long SMS
 0.00s  attempt 1 of 3
 3.95s  text arrives for sms
 4.27s  text arrives for email_subject
 4.42s  text arrives for email_body
 5.53s  validated: status content_ready, version 4, lengths {'sms': {'length': 111, 'limit': 160}, 'email_subject': {'length': 46, 'limit': 80}}, generating False
         sms: Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirimle alışverişini tamamlamayı unutma.
         subject: Sepetindeki ürünler seni bekliyor: %30 indirim
         body: 'Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor. Alışverişini tamamlaman için sana %30 indirim hazırladık.\n\nSeçtiklerin elinden gitmeden sepetine bir göz at, siparişini tamamla.\n\nKeyifli alışverişler!'
deltas: 44, first at 3.95s, last event at 5.53s
0
````

</details>

*Progress note:* With the real model, the copy streams field by field and the note is followed, so the second version is shorter and names Sunday. I'm taking the stack down and running the review step next.

**Bash**: Take down this worktree's stack with its volume and list what is left running and uncommitted

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad"
docker compose -p item7 -f compose.yaml -f "$S/override.yaml" down --volumes 2>&1 | tail -3; docker ps --format '{{.Names}}'; git status --short
````

<details><summary>Result (28 lines)</summary>

````text
Network item7_default Removing 
 Volume item7_dbdata Removed 
 Network item7_default Removed 
item7-test-db
 M docs/API.md
 M internal/campaign/audience.go
 M internal/campaign/campaign.go
 M internal/db/schema_test.go
 M internal/httpapi/httpapi.go
 M internal/httpapi/httpapi_test.go
 M internal/llm/claude.go
 M internal/llm/claude_test.go
 M internal/llm/llm.go
 M internal/llm/rule.go
 M internal/sender/sender.go
 M migrations/00001_init.sql
 M web/src/CampaignPage.vue
 M web/src/api.ts
?? internal/campaign/content_test.go
?? internal/content/email.go
?? internal/content/email.html
?? internal/content/email_test.go
?? internal/httpapi/content.go
?? internal/httpapi/content_test.go
?? internal/llm/content.go
?? internal/llm/content_test.go
?? internal/llm/fields.go
?? internal/llm/fields_test.go
````

</details>

**Bash**: Commit the work in three units: the model layer, the email layout, and the endpoints with the lease

````bash
set -e
git add internal/llm/fields.go internal/llm/fields_test.go internal/llm/content.go internal/llm/content_test.go internal/llm/rule.go internal/llm/llm.go internal/llm/claude.go internal/llm/claude_test.go
git commit -q -F - <<'EOF'
feat(llm): one loop for both calls, the copy's loop and the field extractor

The policy of llm.Rule moves into loop, which Rule and the new Content
both run. The locked tests of internal/llm/rule_spec_test.go pass
unchanged, so they keep guarding it for both.

Content is the loop for the copy: a reply is accepted when it decodes into
a content.Content and content.Validate reports nothing. It reports its
progress as events: an attempt begins, the draft arrives per field, and
why an attempt was refused when another follows.

fields turns the streamed JSON text into per-field text. It takes a cut
… (cut; 67 lines in total)
````

<details><summary>Result (8 lines)</summary>

````text
33ff5ce feat: content generation, editing, check and preview over HTTP
94e2e9d feat(content): email layout as an html/template, with a placeholder file
d641dfe feat(llm): one loop for both calls, the copy's loop and the field extractor
d6ade43 feat(content): validator, measure and render (green)
930b21e test(content): spec tests (red)
3293a44 feat(content): types and stubs
e7529a5 docs: re-export the invented-rule session with the known cities
       0
````

</details>

**Skill** `ponytail:ponytail-review`

**Bash**: Show the size of the change and re-read the generation handler with line numbers

````bash
git diff e7529a5..HEAD --stat | tail -30; cat -n internal/httpapi/content.go | sed -n 85,175p
````

<details><summary>Result (120 lines)</summary>

````text
docs/API.md                           |  32 +-
 docs/PLAN.md                          |   2 +-
 internal/campaign/audience.go         |  46 +-
 internal/campaign/campaign.go         |  95 +++-
 internal/campaign/content_test.go     | 149 +++++++
 internal/content/content.go           | 191 ++++++++
 internal/content/content_spec_test.go | 793 ++++++++++++++++++++++++++++++++++
 internal/content/email.go             |  35 ++
 internal/content/email.html           |  11 +
 internal/content/email_test.go        |  34 ++
 internal/db/schema_test.go            |   2 +
 internal/httpapi/content.go           | 259 +++++++++++
 internal/httpapi/content_test.go      | 651 ++++++++++++++++++++++++++++
 internal/httpapi/httpapi.go           | 145 +++----
 internal/httpapi/httpapi_test.go      |  21 +-
 internal/llm/claude.go                |  17 +-
 internal/llm/claude_test.go           |  22 +
 internal/llm/content.go               |  62 +++
 internal/llm/content_test.go          | 157 +++++++
 internal/llm/fields.go                |  99 +++++
 internal/llm/fields_test.go           | 119 +++++
 internal/llm/llm.go                   |   6 +-
 internal/llm/rule.go                  | 121 ++++--
 internal/sender/sender.go             |  28 +-
 migrations/00001_init.sql             |   8 +-
 spec-tests.lock                       |   1 +
 web/src/CampaignPage.vue              |  13 +-
 web/src/api.ts                        |  12 +-
 28 files changed, 2931 insertions(+), 200 deletions(-)
    85	// content has the model write the copy and streams it as newline-delimited JSON, one event
… (cut; 120 lines in total)
````

</details>

**Bash**: Read the api server setup, the nginx proxy configuration and the model settings in the example env file

````bash
cat cmd/api/main.go; cat web/nginx.conf; grep -n 'EFFORT\|MODEL' .env.example
````

<details><summary>Result (63 lines)</summary>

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
… (cut; 63 lines in total)
````

</details>

What this change does: It adds the copy step of a campaign. Claude writes an SMS, an email subject and an email body, the server streams them to the page, checks them against the limits with the longest first name in the audience, and saves them. The marketer can also edit, check and preview the copy, and only one generation runs per campaign at a time.

I assumed the load the README describes: one marketer, a few browser tabs, one api process.

**Should fix**

1. **A generation can write for a brief that just changed** (`internal/httpapi/content.go:L104-108`)
   - **What this is:** The handler reads the campaign and the longest first name, and only then takes the lease (the lock that allows one generation per campaign).
   - **Problem:** Between the read and the lease, another tab can finish deriving a new audience. The generation then writes copy for the old brief and saves it next to the new brief and rule.
   - **Fix:** Take the lease first, then read the campaign and the name. Deriving the audience is already refused while the lease is held, so the read is then stable. It is a reorder, no new code.
   - **If we skip it:** In a window of about a millisecond, a marketer can end up with messages written for an offer the campaign no longer has.

2. **A saved edit can land on an audience it was not checked against** (`internal/campaign/campaign.go` `DeriveAudience` and `SaveContent`)
   - **What this is:** A manual save is validated with the longest first name, then stored if `content_version` is still the one the editor started from.
   - **Problem:** Deriving the audience again discards the content but leaves `content_version` as it was. A save that was validated just before then passes the version check and stores copy measured for the old audience.
   - **Fix:** Let `DeriveAudience` add one to `content_version`. The save then answers 409 `stale_version`, which is what that code is for. One line of SQL and one sentence in `docs/API.md`.
   - **If we skip it:** The stored lengths can be wrong for the new audience. The worker's length check at send would catch it, but that check is item 11 and does not exist yet.

3. **nginx cuts a stream that is silent for 60 seconds** (`web/nginx.conf:L13-24`)
   - **What this is:** A generation may run for two minutes. nginx sits in front and closes a proxied response when nothing arrives for 60 seconds, which is its default.
   - **Problem:** With a high `ANTHROPIC_EFFORT_CONTENT` and a large model, Claude can think for more than a minute before the first text. The page then sees the stream end with no final event, on every try.
   - **Fix:** `proxy_read_timeout 150s;` in the `/api/` location, a little above the two-minute deadline. One line.
   - **If we skip it:** The default settings work, as the run with the key showed (first text after 1.5 to 9 seconds). A slower model setting fails with no message to the marketer.

**Nice to have**

4. **The worker renders the email subject twice** (`internal/sender/sender.go` `send`)
   - **What this is:** The skeleton worker fills in the first name for each message.
   - **Problem:** It calls `content.Render` on the subject once for the layout and once for the payload.
   - **Fix:** Keep the rendered subject in a variable. One line less.
   - **If we skip it:** Nothing breaks. Item 11 replaces this function.

Verdict: fix 1, 2 and 3 first.
Lean: -1 line possible.
Not checked: finding 3 is from nginx's documented default, not from a run with a 60-second silence; and no real retry was provoked with Claude, because it kept to the limits even when a note asked it not to.

Applying the four fixes now.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/httpapi/content.go`

<details><summary>Change</summary>

Replaced:

````text
	id := pathID(r)
	c, longest, ok := s.forCopy(w, r, id, true, nil)
	if !ok {
		return
	}
	lease, err := campaign.StartGeneration(r.Context(), s.db, id, contentLease)
	if err != nil {
		s.answer(w, r, id, err, func(c campaign.Campaign) string { return contentBlocked(c, true, nil) })
		return
	}
	defer func() {
		// Not the request's context: when the client left, the lease still has to go back.
… (cut; 18 lines in total)
````

With:

````text
	id := pathID(r)
	lease, err := campaign.StartGeneration(r.Context(), s.db, id, contentLease)
	if err != nil {
		s.answer(w, r, id, err, func(c campaign.Campaign) string { return contentBlocked(c, true, nil) })
		return
	}
	defer func() {
		// Not the request's context: when the client left, the lease still has to go back.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
		defer cancel()
		if err := campaign.EndGeneration(ctx, s.db, id, lease); err != nil {
			slog.Error("give back the generation lease", "campaign", id, "err", err)
… (cut; 20 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// whichever of two requests finishes last. While a generation runs it is refused: the copy
// being written is for the audience as it is.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64, brief string, rule segment.Rule) error {
	return transition(ctx, db, `
		UPDATE campaigns
		SET rule = $2, brief = $3, content = NULL, lengths = NULL, status = 'audience_ready', updated_at = now()
		WHERE id = $1 AND status = ANY($4) AND `+free, id, rule, brief, audienceOpen)
}
````

With:

````text
// whichever of two requests finishes last. While a generation runs it is refused: the copy
// being written is for the audience as it is. It moves content_version on, so that an edit
// which was checked against the audience before this one is refused as stale.
func DeriveAudience(ctx context.Context, db *pgxpool.Pool, id int64, brief string, rule segment.Rule) error {
	return transition(ctx, db, `
		UPDATE campaigns
		SET rule = $2, brief = $3, content = NULL, lengths = NULL, content_version = content_version + 1,
		    status = 'audience_ready', updated_at = now()
		WHERE id = $1 AND status = ANY($4) AND `+free, id, rule, brief, audienceOpen)
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	// ContentVersion goes up by one on every save and never down, even when the content is
	// discarded. It is 0 until the first save.
	ContentVersion int `json:"content_version"`
````

With:

````text
	// ContentVersion goes up by one on every save and every time the audience is derived,
	// and never down. It is 0 in a draft.
	ContentVersion int `json:"content_version"`
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/web/nginx.conf`

<details><summary>Change</summary>

Replaced:

````text
        # Content chunks and server-sent events must reach the browser as they are written.
        proxy_buffering off;
````

With:

````text
        # Content chunks and server-sent events must reach the browser as they are written.
        proxy_buffering off;
        # A generation may take two minutes and can be silent while Claude thinks. The default,
        # 60s without a byte, would close its stream first.
        proxy_read_timeout 150s;
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
		html, err := content.Email(content.Render(m.Content.EmailSubject, m.FirstName), content.Render(m.Content.EmailBody, m.FirstName))
		if err != nil {
			return err
		}
		payload = map[string]string{"to": m.Email, "subject": content.Render(m.Content.EmailSubject, m.FirstName), "html": html}
````

With:

````text
		subject := content.Render(m.Content.EmailSubject, m.FirstName)
		html, err := content.Email(subject, content.Render(m.Content.EmailBody, m.FirstName))
		if err != nil {
			return err
		}
		payload = map[string]string{"to": m.Email, "subject": subject, "html": html}
````

</details>

**Bash**: List every version expectation in the new tests, since deriving the audience now moves the version on

````bash
grep -n 'ContentVersion\|content_version\|put(' internal/httpapi/content_test.go internal/campaign/content_test.go | cut -c1-230
````

<details><summary>Result (31 lines)</summary>

````text
internal/campaign/content_test.go:70:	if c := now(); c.Status != "content_ready" || c.ContentVersion != 1 || c.Generating || c.Content == nil || *c.Content != copy || *c.Lengths != lengths {
internal/campaign/content_test.go:77:	if c := now(); c.ContentVersion != 2 {
internal/campaign/content_test.go:78:		t.Errorf("the version is %d after two saves", c.ContentVersion)
internal/campaign/content_test.go:100:	if c := now(); c.Status != "audience_ready" || c.Content != nil || c.Lengths != nil || c.ContentVersion != 2 {
internal/httpapi/content_test.go:165:	if c.ContentVersion != 0 || c.Content != nil || c.Lengths != nil || c.Generating {
internal/httpapi/content_test.go:178:	if saved == nil || saved.Status != "content_ready" || saved.Content == nil || *saved.Content != draft || saved.ContentVersion != 1 || saved.Generating {
internal/httpapi/content_test.go:185:	if got := get(t, url); got.Status != "content_ready" || *got.Content != draft || got.ContentVersion != 1 {
internal/httpapi/content_test.go:190:	if last := events[len(events)-1]; last.Type != "validated" || last.Campaign.ContentVersion != 2 {
internal/httpapi/content_test.go:232:	if c := get(t, url); c.Status != "content_ready" || c.ContentVersion != 1 {
internal/httpapi/content_test.go:246:	if c := get(t, url); c.Status != "audience_ready" || c.Content != nil || c.ContentVersion != 0 || c.Generating {
internal/httpapi/content_test.go:315:			if c := get(t, url); c.Status != "audience_ready" || c.Content != nil || c.ContentVersion != 0 || c.Generating {
internal/httpapi/content_test.go:383:		{"PUT", "/content", `{"content_version": 0, ` + copy},
internal/httpapi/content_test.go:393:	if c := get(t, url); len(events) == 0 || events[len(events)-1].Type != "validated" || c.Generating || c.ContentVersion != 1 {
internal/httpapi/content_test.go:432:	if c := get(t, url); c.Status != "audience_ready" || c.Content != nil || c.ContentVersion != 0 {
internal/httpapi/content_test.go:457:	if got := get(t, url); got.Content.SMS != "s" || got.ContentVersion != 1 || got.Generating {
internal/httpapi/content_test.go:469:		text, _ := json.Marshal(map[string]any{"content_version": version, "sms": sms, "email_subject": subject, "email_body": body})
internal/httpapi/content_test.go:475:	request(t, "PUT", url+"/content", put(0, fits, "Konu", "Merhaba"), http.StatusOK, &c)
internal/httpapi/content_test.go:476:	if c.Status != "content_ready" || c.ContentVersion != 1 || c.Content.SMS != fits || c.Lengths.SMS != (content.Length{
… (cut; 31 lines in total)
````

</details>

**Bash**: Shift the version expectations in the new tests, add the stale-edit case, and run every Go test

````bash
python3 - <<'EOF'
import re
def patch(path, pairs):
    s=open(path,encoding='utf-8').read()
    for old,new,count in pairs:
        assert s.count(old)==count,(path,old,s.count(old))
        s=s.replace(old,new)
    open(path,'w',encoding='utf-8').write(s)

patch('internal/httpapi/content_test.go', [
 ('if c.ContentVersion != 0 || c.Content != nil || c.Lengths != nil || c.Generating {',
  'if c.ContentVersion != 1 || c.Content != nil || c.Lengths != nil || c.Generating { // deriving the audience was version 1', 1),
 ('*saved.Content != draft || saved.ContentVersion != 1 || saved.Generating', '*saved.Content != draft || saved.ContentVersion != 2 || saved.Generating', 1),
 ('*got.Content != draft || got.ContentVersion != 1 {', '*got.Content != draft || got.ContentVersion != 2 {', 1),
 ('last.Campaign.ContentVersion != 2 {', 'last.Campaign.ContentVersion != 3 {', 1),
… (cut; 42 lines in total)
````

<details><summary>Result (8 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.829s
ok  	github.com/bercats/smart-campaign-composer/internal/content	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/db	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.951s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	(cached)
ok  	github.com/bercats/smart-campaign-composer/internal/segment	(cached)
````

</details>

**Bash**: Update the contract for the version rule and the lease order, update the status paragraph in CLAUDE.md, and find where the plan carries notes between items

````bash
python3 - <<'EOF'
p='docs/API.md'
s=open(p,encoding='utf-8').read()
def rep(old,new):
    global s
    assert s.count(old)==1,(old[:70],s.count(old))
    s=s.replace(old,new)
rep("| `content_version` | never | 0 with no content. It goes up by one on every save and never goes down, even when content is discarded. |",
    "| `content_version` | never | 0 in a draft. It goes up by one on every save and every time the audience is derived, and never goes down. So an edit or an approval that started from the messages as they were before either answers `stale_version`. |")
rep("- `POST /campaigns/{id}/content` takes the lease with a conditional UPDATE on the database clock before it streams.",
    "- `POST /campaigns/{id}/content` takes the lease with a conditional UPDATE on the database clock before it streams, and before it reads the brief and the audience it writes for.")
open(p,'w',encoding='utf-8').write(s)
p='CLAUDE.md'
s=open(p,encoding='utf-8').read()
rep("The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy is still canned, and approval still queues every user.",
… (cut; 19 lines in total)
````

<details><summary>Result (11 lines)</summary>

````text
148:**Note.** Nothing is deployed, so until submission migrations are edited in place and the database is recreated with `make reset`.
231:**Notes.**
413:**From item 5.** Until this item, approval queues every user while `audience` shows the rule's count. `campaign.CountAudience` and `segm
602:**Note from item 3.** Scheduling is in neither the design nor the contract. Building this item adds one date field to the approval dialo
**Done when.**

- Generation streams field by field.
- An over-length draft causes a visible retry and ends valid or as a clear error.
- A second generation started while one runs answers 409, and a lease left by a killed stream expires.
- Saving 161 characters is rejected by the server.
- The spec tests are green.
````

</details>

The review fixes are in and every Go test passes. Now the plan and decision records, then the full `make test`.

**Bash**: Mark item 7 done in the plan, record what was decided, and leave notes for the later items that build on it

````bash
python3 - <<'EOF'
p='docs/PLAN.md'
s=open(p,encoding='utf-8').read()
def rep(old,new):
    global s
    assert s.count(old)==1,(old[:70],s.count(old))
    s=s.replace(old,new)
rep("| 7 | Content: validator, generation, editing | yes | L | in progress |",
    "| 7 | Content: validator, generation, editing | yes | L | done |")
rep("""- Saving 161 characters is rejected by the server.
- The spec tests are green.
""", """- Saving 161 characters is rejected by the server.
- The spec tests are green.

**Outcome.** Built as listed. The evidence is in `DECISIONS.md` entries 2, 4, 9 and 15 and rows 27, 31 and 33. Decided while building, each written into `docs/API.md`:
… (cut; 36 lines in total)
````

<details><summary>Result (10 lines)</summary>

````text
CLAUDE.md                         |  2 +-
 docs/API.md                       |  4 ++--
 docs/PLAN.md                      | 21 +++++++++++++++---
 internal/campaign/campaign.go     | 10 +++++----
 internal/campaign/content_test.go | 15 ++++++++-----
 internal/httpapi/content.go       | 10 +++++----
 internal/httpapi/content_test.go  | 46 +++++++++++++++++++--------------------
 internal/sender/sender.go         |  5 +++--
 web/nginx.conf                    |  3 +++
 9 files changed, 71 insertions(+), 45 deletions(-)
````

</details>

**Bash**: Commit the review fixes, then run the whole test suite the way the project does: lock check, Go tests and web tests in containers

````bash
git add internal/campaign/campaign.go internal/campaign/content_test.go internal/httpapi/content.go internal/httpapi/content_test.go internal/sender/sender.go web/nginx.conf docs/API.md && git commit -q -F - <<'EOF'
fix: review findings on the content step

/ponytail-review on the item's changes found four things.

A generation read the brief and the longest first name before it took the
lease. An audience derived in between left copy for the old brief beside
the new one. The lease is now taken first: while it is held the audience
cannot be derived again.

A manual save passed its version check after the audience had been derived
again, because deriving left content_version as it was. Deriving now moves
the version on, so that save answers 409 stale_version.
TestTheDatabaseDecidesWhoWritesTheCopy has the case.

… (cut; 23 lines in total)
````

<details><summary>Result (40 lines)</summary>

````text
9d7be1d fix: review findings on the content step
#11 1.535 ✓ 16 modules transformed.
#11 1.540 rendering chunks...
#11 1.551 computing gzip size...
#11 1.553 dist/index.html                 0.33 kB │ gzip:  0.23 kB
#11 1.553 dist/assets/index-s3dPpaBi.js  72.03 kB │ gzip: 28.17 kB
#11 1.553 
#11 1.553 ✓ built in 70ms
#11 DONE 1.6s

#12 exporting to image
#12 exporting layers
#12 exporting layers 0.2s done
#12 exporting manifest sha256:1986cc0f9356dcebedd26ccd99d121e6bf000192f6c1e0857a22ed247325cd79
#12 exporting manifest sha256:1986cc0f9356dcebedd26ccd99d121e6bf000192f6c1e0857a22ed247325cd79 0.0s done
#12 exporting config sha256:470c681ec592d7c21ee0531576d60a95a25806464b20ec08e668e1b1e6e40c1a 0.0s done
#12 exporting attestation manifest sha256:cb9b0df51336442e6aac97e0ae3b41ed85fb16309d247bcdd61525fd22f895f6 0.0s done
#12 exporting manifest list sha256:441e05bce46c4b6db3ec7be93498ba553e5bf6e9d3305e981d923b3782a65f32 done
#12 naming to docker.io/library/work-item-7-70acbd-web-test:latest done
#12 unpacking to docker.io/library/work-item-7-70acbd-web-test:latest 0.1s done
#12 DONE 0.3s

#13 resolving provenance for metadata file
#13 DONE 0.0s
 Image work-item-7-70acbd-web-test Built 
 Container work-item-7-70acbd-web-test-run-0db1c67ac115 Creating 
 Container work-item-7-70acbd-web-test-run-0db1c67ac115 Created 

> web@0.0.0 test
> vitest run
… (cut; 40 lines in total)
````

</details>

**Bash**: Run the whole suite again capturing its exit code and the per-package results, and check the nginx configuration parses

````bash
make test > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/maketest.txt" 2>&1; echo "make test exit: $?"; f="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-7-70acbd/fc479448-7b2c-4367-8371-aef2bb134113/scratchpad/maketest.txt"; grep -E ': OK$|not locked|^ok |^FAIL|^--- FAIL|Tests .*passed|no test files' "$f" | sed 's/\x1b\[[0-9;]*m//g' | grep -v 'no test files'; docker run --rm work-item-7-70acbd-web nginx -t 2>&1 | tail -2 || true
````

<details><summary>Result (18 lines)</summary>

````text
make test exit: 0
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.402s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.235s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.025s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.266s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.018s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.049s
      Tests  1 passed (1)

Run 'docker run --help' for more information
````

</details>

`make test` is green: the six locked files verify, eight Go packages pass, and the web test passes. One last check that the edited nginx configuration parses, then the decision records.

**Bash**: Build the web image, test the nginx configuration in it, and remove the throwaway image and test database

````bash
docker build -q -t item7-web-check web 2>&1 | tail -1; docker run --rm item7-web-check nginx -t 2>&1 | tail -2; docker rmi item7-web-check >/dev/null 2>&1; docker rm -f item7-test-db >/dev/null 2>&1; docker ps --format '{{.Names}}' | wc -l
````

<details><summary>Result (4 lines)</summary>

````text
sha256:bed085973501cba591bf529db20e4a6a9c90b835072243cc62fb0c35ef8d591f
nginx: the configuration file /etc/nginx/nginx.conf syntax is ok
nginx: configuration file /etc/nginx/nginx.conf test is successful
       0
````

</details>

**Bash**: Read the testing-strategy decision and its evidence, to add this item's part in the same form

````bash
grep -n '^## 22' DECISIONS.md; sed -n '/^## 22/,$p' DECISIONS.md | cut -c1-330 | tail -40
````

<details><summary>Result (41 lines)</summary>

````text
528:## 22. Testing strategy
- The spec-test checksum runs on the host with `shasum` or `sha256sum`, not in a container. A bind mount can serve a stale copy of a file that has just changed.
- `make spec-lock` runs `make verify-spec` first, so it only adds entries. An approved fix to a locked test needs its line deleted from the lock by hand.
- The hook that guards locked files fails closed: if it cannot run, the edit is refused.
- The `spec-writer` subagent has the Write tool and nothing else, so it cannot read an implementation.
- Compiler tests assert properties, not SQL strings.
- Delivery guarantees are asserted at the mock provider's ledger.

**Why.** An author who has not seen the implementation cannot write tests that mirror its bugs. Red-then-green commits show how AI output was verified.

**Cost, and when to revisit.** A spec test can be wrong; the fix is a separate, approved commit. The lock is tamper-evident, not tamper-proof: a lock that was rewritten or emptied by hand passes `make verify-spec`. It shows in the diff, where a red commit should add lines to the lock and change none, and a removed entry is named

**Status:** rails built in item 4; two of the six parts are done (items 5 and 6), four are planned. **Evidence.** To fill: the red and green commits of the other four parts.

From item 6, the LLM validation loop:

- **Stubs `3554395`, red `140e42b`, green `2036968`.** The red commit holds the spec file and one new line in `spec-tests.lock`, and nothing else. The green commit holds `internal/llm/rule.go` and nothing else.
- **One `spec-writer` run.** It got the `go doc -all` of the stubs, the part of `internal/segment`'s `go doc` that a reply needs, the item's spec list and the lines of the case and the plan. It got no function body, and it made one Write call. The scripted fake was complete at the stub commit, so the red run was about the loop a
- **Red was observed.** 9 tests and 49 cases, every one failing on its own assertion, in the working tree and again in a clean copy of the committed tree with the spec file added.
- **The human's step.** The tests were reviewed and locked with `make spec-lock` by hand. Three points were named for that review and accepted: an error of the client wins over text that came with it; the rule returned beside an error, the wording of `Failed.Error()` and a context cancelled during the last attempt are not pinned
- **Unchanged since.** `git diff 140e42b HEAD` over the spec file and the lock is empty, and 
… (cut; 41 lines in total)
````

</details>

**Bash**: Confirm the locked files are unchanged since the red commit, and gather the facts the decision records cite

````bash
git diff 930b21e HEAD --stat -- internal/content/content_spec_test.go spec-tests.lock internal/llm/rule_spec_test.go | wc -l; git show --stat --format='%h %s' 930b21e | tail -4; git show --stat --format='%h %s' d6ade43 | tail -3; grep -n '^\*\*Status:\*\*' DECISIONS.md | cut -c1-200; grep -c 'TestRecord\|func Test' internal/llm/fields_test.go internal/llm/content_test.go internal/httpapi/content_test.go internal/campaign/content_test.go internal/content/email_test.go
````

<details><summary>Result (29 lines)</summary>

````text
0

 internal/content/content_spec_test.go | 793 ++++++++++++++++++++++++++++++++++
 spec-tests.lock                       |   1 +
 2 files changed, 794 insertions(+)

 internal/content/content.go | 64 ++++++++++++++++++++++++++++++++++++++++-----
 1 file changed, 58 insertions(+), 6 deletions(-)
74:**Status:** implemented for the rule call (item 6). The copy call exists in the client and is tested on the wire; item 7 puts it behind the content endpoint. **Evidence.** `internal/llm/llm.go`: `C
108:**Status:** implemented for both calls in the adapter (item 6). Forwarding each field's text over HTTP is item 7. **Evidence.** `internal/llm/claude.go`; the recordings `rule.json`, `truncated.jso
136:**Status:** implemented. **Evidence.**
183:**Status:** implemented for the rule (item 6). Item 7 runs the copy through the same policy. **Evidence.**
217:**Status:** implemented. `unmapped` is written by Claude since item 6. **Evidence** (item 5, green `fbf573e`; `unmapped` from item 6).
260:**Status:** implemented (item 6). The two message scenarios write their output in the fake now and reach the screen when item 7 validates the copy. **Evidence.**
284:**Status:** the env settings are implemented (item 6); the defaults are provisional until the eval of item 8. **Evidence.** `internal/llm/claude.go` reads `ANTHROPIC_MODEL_RULE`, `ANTHROPIC_MODEL_
313:**Status:** planned. **Evidence.** To fill: content validator spec tests.
334:**Status:** planned. **Evidence.** To fill.
364:**Status:** planned. **Evidence.** To fill: the chaos run asserted at the provider ledger.
390:**Status:** planned. **Evidence.** To fill: retry policy spec tests.
413:**Status:** planned. **Evidence.** To fill: approval spec tests.
442:**Status:** implemented for the skeleton in item 1. Later items add the remaining packages. **Evidence.** Commit `6d1914c`: `go.mod` requires only `pgx` and `goose`, the routes are `net/http` patt
473:**Status:** implemented in item 1. **Evidence.** Commits `6d1914c` and `92408e8`.
511:**Status:** planned. The contract and the brief are written (item 3), the handoff is reviewed and accepted with cuts (item 13), and the skeleton's bare page (item 1) already follows the projection
559:**Status:** rails built in item 4; two of the six parts are done (items 5 and 6), four are planned. **Evidence.** To fill: the red and green commits of the other four parts.
internal/llm/content_test.go:5
internal/campaign/content_test.go:2
internal/llm/fields_test.go:3
internal/
… (cut; 29 lines in total)
````

</details>

**Bash**: Show the exact endings of the decision rows and status lines that get this item's evidence

````bash
sed -n 74p DECISIONS.md | cut -c1-120; sed -n 260p DECISIONS.md | cut -c1-260; grep -n '^| 8 |\|^| 27 |\|^| 31 |\|^| 33 |' DECISIONS.md | cut -c1-60; for n in 8 27 31 33; do grep "^| $n |" DECISIONS.md | tail -c 140; done; sed -n 183,186p DECISIONS.md | cut -c1-200
````

<details><summary>Result (14 lines)</summary>

````text
**Status:** implemented for the rule call (item 6). The copy call exists in the client and is tested on the wire; item 7
**Status:** implemented (item 6). The two message scenarios write their output in the fake now and reach the screen when item 7 validates the copy. **Evidence.**
39:| 8 | Email: text from Claude, fixed layout | Claude retu
49:| 27 | Concurrent generation | A lease: `generating_until
53:| 31 | Editing, and the editor's counter | Stored content
55:| 33 | Content stream events | Five: `attempt`, `delta`, 
| Text passed as data is escaped automatically, what is previewed is what is sent, and one layout does not justify MJML and a build step. |
mer, visible to every tab, and the queue already uses the same claim pattern. Blocking approve would let an abandoned tab hold up a send. |
ition of length (invariant 3), and the marketer is never left with nothing when the copy is a few characters over. It costs one endpoint. |
st `delta`, and Claude's reasoning is noise to a marketer. The page adopts the campaign from the final event and needs no second request. |
**Status:** implemented for the rule (item 6). Item 7 runs the copy through the same policy. **Evidence.**

- **Spec tests**, written by the `spec-writer` subagent from the stubs' `go doc`: `internal/llm/rule_spec_test.go`, 9 tests, 49 cases, one test or two for each of the item's eight entries. Red `140e42
- **Through HTTP** (`internal/httpapi/httpapi_test.go`, against Postgres): `TestAudienceIsTheModelsValidatedRule` sees the second request carry the rejected reply and the validator's message, and a `s
````

</details>

**Bash**: Write this item's evidence into the decision records: commits, test names and what the runs showed

````bash
python3 - <<'EOF'
p='DECISIONS.md'
s=open(p,encoding='utf-8').read()
def rep(old,new):
    global s
    assert s.count(old)==1,(old[:80],s.count(old))
    s=s.replace(old,new)

# rows of the small-decisions table
rep("Text passed as data is escaped automatically, what is previewed is what is sent, and one layout does not justify MJML and a build step. |",
    "Text passed as data is escaped automatically, what is previewed is what is sent, and one layout does not justify MJML and a build step. Built in item 7 with a placeholder file (`94e2e9d`): `content.Email` in `internal/content/email.go`, and `TestEmailEscapesTheTextAndKeepsItsParagraphs` sees `<script>` and `{{.Foo}}` come out as text. The preview endpoint and the skeleton's worker both call it, so they agree by construction. The handoff's layout replaces the file in item 15. Outlook is not a requirement (asked on 2026-12-01): nothing reaches a real mailbox, and the handoff already carries the `<!--[if mso]>` wrapper. |")
rep("Blocking approve would let an abandoned tab hold up a send. |",
    "Blocking approve would let an abandoned tab hold up a send. Built in item 7 (`33ff5ce`, `9d7be1d`). The lease's own value is the fence: a generation saves and frees only `WHERE generating_until = <its lease>`, so one whose lease ran out and was taken again does neither. It lasts 2 min 15 s and a generation gives up after 2 min. `TestTheDatabaseDecidesWhoWritesTheCopy` (`internal/campaign/content_test.go`) runs the conditional 
… (cut; 61 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
1 file changed, 31 insertions(+), 11 deletions(-)
````

</details>

Decision records are written. Committing the docs, then exporting this session to `ai-sessions/` as the protocol asks.

**Bash**: Commit the docs, then look at how earlier sessions were exported and named

````bash
git add CLAUDE.md DECISIONS.md docs/PLAN.md && git commit -q -F - <<'EOF'
docs: item 7 done; decisions 2, 4, 9, 15 and 22 carry the evidence

The plan marks item 7 done, records what was decided while building it,
and leaves notes for items 9, 10, 11 and 15, which build on it. The
decisions carry the commits, the test names and what the runs on the
stack showed, with and without a key.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -1; ls ai-sessions | tail -12; python3 -I ai-sessions/render.py --help 2>&1 | head -30
````

<details><summary>Result (32 lines)</summary>

````text
d5a3868 docs: item 7 done; decisions 2, 4, 9, 15 and 22 carry the evidence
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
render.py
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
… (cut; 32 lines in total)
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`
