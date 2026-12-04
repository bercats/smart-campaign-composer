# Session 22: Audit before submission

Not a work item: before item 18 the human asked for a /ponytail-audit of the whole repo, as a report only. It found no bug in sending, consent or the rule, and six other things. The first is item 18's README, which still describes the walking skeleton. The human chose the other five to be fixed: the api refuses a request from another site, a reply of Claude's with a NUL character is asked for again, a crashed worker starts again, an interface with one user is gone, and three comments are reworded. /ponytail-review then ran on the fixes and corrected three sentences of evidence that said more than was measured.

Claude Code session, 04 Dec 2026 08:43 to 04 Dec 2026 09:15 UTC. Model `claude-fable-5-2`. 5 prompts, 116 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The export was made before the commit of this page, the merge to main, the push and the closing message, so they are not in it. One raw NUL byte from a test's output is shown as \x00: the first copy of this page held the byte itself, and a later commit replaced it.

---

## Prompt 1 (04 Dec 08:43 UTC)

Before we start item 18, run /ponytail-audit on the whole repo. Report only:
do not edit anything yet. Rank the findings, and for each one say
whether it breaks something in CLAUDE.md or a requirement in, and how big the fix is. I will choose what gets fixed
today; the rest goes into the README as known limitations.

### Claude

**Skill** `ponytail:ponytail-audit`

**Plan**

- [ ] Load the audit skill and requirements
- [ ] Read backend packages and SQL
- [ ] Read frontend, compose and tooling
- [ ] Verify suspect findings against code
- [ ] Rank findings and report

**Bash**: List tracked files with line counts

````bash
LC_ALL=C git ls-files | grep -v '^ai-sessions/' | grep -v '^design/' | xargs wc -l 2>/dev/null | sort -k2 | awk '{print $1"\t"$2}' | column -t | head -300
````

<details><summary>Result (149 lines)</summary>

````text
65     .claude/agents/spec-writer.md
40     .claude/hooks/spec_guard.py
103    .claude/hooks/spec_guard_test.py
27     .claude/settings.json
7      .dockerignore
38     .env.example
16     .github/workflows/ci.yml
37     .gitignore
104    CLAUDE.md
746    DECISIONS.md
11     Dockerfile
48     Makefile
23     README.md
34     cmd/api/main.go
292    cmd/eval/eval_test.go
224    cmd/eval/golden.json
246    cmd/eval/grade.go
361    cmd/eval/main.go
212    cmd/eval/report.go
38     cmd/mockprovider/main.go
50     cmd/setup/main.go
39     cmd/setup/seed.sql
73     cmd/setup/setup_test.go
62     cmd/worker/main.go
27     cmd/worker/main_test.go
136    compose.yaml
473    docs/API.md
93     docs/CASE.md
90     docs/CASE.tr.md
437    docs/DESIGN_BRIEF.md
… (cut; 149 lines in total)
````

</details>

**Bash**: Read the case requirements

````bash
cat docs/CASE.md
````

<details><summary>Result (93 lines)</summary>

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
… (cut; 93 lines in total)
````

</details>

**Bash**: Read deploy config, migrations and entry points

````bash
for f in README.md compose.yaml Makefile Dockerfile .env.example .dockerignore .github/workflows/ci.yml web/Dockerfile web/nginx.conf migrations/00001_init.sql migrations/migrations.go cmd/setup/main.go cmd/setup/seed.sql cmd/api/main.go cmd/worker/main.go cmd/mockprovider/main.go internal/db/db.go; do echo "=== $f ==="; cat -n "$f"; done
````

<details><summary>Result (662 lines)</summary>

````text
=== README.md ===
     1	# Smart Campaign Composer
     2	
     3	A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves, a worker sends through a queue to a mock provider, and a dashboard shows delivery live.
     4	
     5	**Status: walking skeleton.** Every component runs and talks to the next, on fake logic: the audience is every seeded user and the copy is canned. The work order is in [docs/PLAN.md](docs/PLAN.md), the reasons are in [DECISIONS.md](DECISIONS.md).
     6	
     7	## Run
     8	
     9	```
    10	docker compose up --build
    11	```
    12	
    13	Then open http://localhost:8080. It needs Docker only: no API key and no `.env`.
    14	
    15	`make down` stops it. `make reset` also drops the database, so the next start seeds again.
    16	
    17	## Test
    18	
    19	```
    20	make test
    21	```
    22	
    23	The tests run in containers, so the host needs only Docker, make and the checksum tool it already has (`shasum` or `sha256sum`).
=== compose.yaml ===
     1	# docker compose up --build, then http://localhost:8080. No .env is needed.
     2	
     3	x-go: &go
     4	  build: .
     5	
… (cut; 662 lines in total)
````

</details>

**Bash**: Outline the plan document headings

````bash
grep -n '^#\|^\*\*Status\|Status:' docs/PLAN.md | head -120
````

<details><summary>Result (27 lines)</summary>

````text
1:# Plan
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
565:### 13. Design handoff review
617:### 14. Frontend: foundation, brief, audience
646:### 15. Frontend: content screen and email layout
684:### 16. Frontend: approval, dashboard, states
730:### 17. Scheduled sending (optional)
740:### 18. Submission (mandatory)
752:## Suggested pace
768:## Deferred and out of scope
````

</details>

**Bash**: Read the rule compiler and audience query

````bash
cat -n internal/segment/segment.go internal/campaign/audience.go
````

<details><summary>Result (557 lines)</summary>

````text
1	// Package segment turns a segment rule into an audience query. It does no I/O.
     2	//
     3	// A rule is data that came from Claude. Nothing in it ever becomes SQL text: a field name is
     4	// only a key into the catalog, and every value travels as a query argument.
     5	package segment
     6	
     7	import (
     8		"errors"
     9		"fmt"
    10		"maps"
    11		"slices"
    12		"strconv"
    13		"strings"
    14	)
    15	
    16	const (
    17		// MaxConditions is the most conditions a rule may hold. The least is one.
    18		MaxConditions = 10
    19		// MinDays and MaxDays bound an event condition's WithinDays, both inclusive.
    20		MinDays = 1
    21		MaxDays = 365
    22	)
    23	
    24	// The operators. Attribute fields take OpEq and OpIn, event fields take OpDid and OpDidNot.
    25	const (
    26		OpEq     = "eq"      // the user's value equals Value
    27		OpIn     = "in"      // the user's value is one of the list in Value
    28		OpDid    = "did"     // the user has at least one such event in the last WithinDays days
    29		OpDidNot = "did_not" // the user has no such event in the last WithinDays days
    30	)
… (cut; 557 lines in total)
````

</details>

**Bash**: Read campaign state machine and delivery counts

````bash
cat -n internal/campaign/campaign.go internal/campaign/delivery.go
````

<details><summary>Result (482 lines)</summary>

````text
1	// Package campaign owns the campaigns table and every campaign status change. It inserts a
     2	// campaign's messages at approval and reads them; from then on the worker, internal/sender,
     3	// is what changes them.
     4	package campaign
     5	
     6	import (
     7		"context"
     8		"errors"
     9		"fmt"
    10		"slices"
    11		"strconv"
    12		"time"
    13	
    14		"github.com/jackc/pgx/v5"
    15		"github.com/jackc/pgx/v5/pgconn"
    16		"github.com/jackc/pgx/v5/pgxpool"
    17	
    18		"github.com/bercats/smart-campaign-composer/internal/content"
    19		"github.com/bercats/smart-campaign-composer/internal/segment"
    20	)
    21	
    22	var (
    23		ErrNotFound = errors.New("campaign not found")
    24		// ErrConflict means the campaign is not in the status the action needs.
    25		ErrConflict = errors.New("campaign is in the wrong status for this action")
    26		// ErrAudienceEmpty means an approval would have queued no message to send. It is an
    27		// ErrConflict: errors.Is(ErrAudienceEmpty, ErrConflict) holds.
    28		ErrAudienceEmpty = fmt.Errorf("%w: nobody can receive it", ErrConflict)
    29	)
    30	
… (cut; 482 lines in total)
````

</details>

**Bash**: Read content validator and email layout

````bash
cat -n internal/content/content.go internal/content/email.go internal/content/email.html
````

<details><summary>Result (270 lines)</summary>

````text
1	// Package content is a campaign's copy: what it may hold, how long it may be, and how a
     2	// recipient's first name gets into it. It does no I/O.
     3	//
     4	// The copy is text that Claude or the marketer wrote. It is never parsed as a template. The
     5	// only thing ever replaced in it is the exact text {{first_name}}.
     6	//
     7	// # Variables
     8	//
     9	// A variable is two opening braces, then any text that holds no brace, then two closing
    10	// braces. {{first_name}}, {{last_name}}, {{ first_name }}, {{.Foo}} and {{}} are variables.
    11	// A text is read from left to right, and a brace belongs to at most one variable.
    12	//
    13	// One variable is known: {{first_name}}, written exactly like that. Every other variable is
    14	// unknown, and so is {{ first_name }} with its spaces.
    15	//
    16	// A brace that belongs to no variable is malformed: both braces of {first_name}, all three of
    17	// {{first_name}, and the outer two of {{{first_name}}}, which holds the variable
    18	// {{first_name}} between them.
    19	package content
    20	
    21	import (
    22		"fmt"
    23		"regexp"
    24		"slices"
    25		"strings"
    26		"unicode/utf8"
    27	)
    28	
    29	// The limits of a text as a recipient receives it, in Unicode code points.
    30	const (
… (cut; 270 lines in total)
````

</details>

**Bash**: Read the LLM client, adapter and validation loop

````bash
cat -n internal/llm/llm.go internal/llm/claude.go internal/llm/rule.go internal/llm/content.go
````

<details><summary>Result (44 lines)</summary>

````text
<persisted-output>
Output too large (30.2KB). Full output saved to: ~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tool-results/b6vlalqm4.txt

Preview (first 2KB):
     1	// Package llm is the application's only way to a language model.
     2	//
     3	// A model's reply is data. It stays text until the validation loop of this package has decoded
     4	// and validated it, and only then does the rest of the application see it.
     5	//
     6	// A Client is one call to a model. There are three: the Claude adapter, the demo fake for
     7	// running without an API key, and Scripted for tests. Rule and Content are the validation
     8	// loop over a Client, for the rule and for the copy.
     9	package llm
    10	
    11	import (
    12		"context"
    13		"errors"
    14	
    15		"github.com/bercats/smart-campaign-composer/internal/content"
    16	)
    17	
    18	// The errors of a Client. Check them with errors.Is.
    19	var (
    20		// ErrRefused means the model declined the request. It is never retried.
    21		ErrRefused = errors.New("llm: the model declined the request")
    22		// ErrTruncated means the reply reached MaxTokens and was cut off before it was complete.
    23		ErrTruncated = errors.New("llm: the reply was cut off before it was complete")
    24		// ErrUnavailable means the model could not be reached, timed out, answered with an error
    25		// or rejected the API key. The Client has already retried what can be retried.
    26		ErrUnavailable = errors.New("llm: the model is unavailable")
… (cut; 44 lines in total)
````

</details>

**Read** `~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tool-results/b6vlalqm4.txt`

**Bash**: Read demo fake, stream field parser, metrics

````bash
cat -n internal/llm/demo.go internal/llm/fields.go internal/llm/metrics.go internal/llm/scripted.go
````

<details><summary>Result (324 lines)</summary>

````text
1	package llm
     2	
     3	import (
     4		"context"
     5		"encoding/json"
     6		"strings"
     7		"time"
     8	
     9		"github.com/bercats/smart-campaign-composer/internal/segment"
    10	)
    11	
    12	// Demo is the Client for running without an API key. Its replies are canned and slowed down,
    13	// so that every screen can be seen working. A marker in the brief selects a scenario. Without
    14	// one, the reply is the rule and the copy of the case's example brief, whatever the brief says.
    15	//
    16	// Which attempt a call belongs to is read from the request: Feedback is empty on a first one.
    17	// So a Demo holds no state and can serve any number of campaigns at once.
    18	type Demo struct {
    19		// Delay is the pause before each piece of the copy. A rule takes twenty times as long.
    20		Delay time.Duration
    21	}
    22	
    23	var _ Client = (*Demo)(nil)
    24	
    25	// Scenario is one state the demo can show: its label for the menu, and a ready-made brief
    26	// that carries the marker.
    27	type Scenario struct {
    28		Label string `json:"label"`
    29		Brief string `json:"brief"`
    30	}
… (cut; 324 lines in total)
````

</details>

**Bash**: Read HTTP routes and handlers

````bash
cat -n internal/httpapi/httpapi.go
````

<details><summary>Result (409 lines)</summary>

````text
1	// Package httpapi is the HTTP surface of the api service: routes, handlers and streams.
     2	package httpapi
     3	
     4	import (
     5		"cmp"
     6		"context"
     7		"encoding/json"
     8		"errors"
     9		"fmt"
    10		"io"
    11		"log/slog"
    12		"net/http"
    13		"strconv"
    14		"strings"
    15		"time"
    16		"unicode/utf8"
    17	
    18		"github.com/jackc/pgx/v5/pgxpool"
    19		"github.com/prometheus/client_golang/prometheus/promhttp"
    20	
    21		"github.com/bercats/smart-campaign-composer/internal/campaign"
    22		"github.com/bercats/smart-campaign-composer/internal/content"
    23		"github.com/bercats/smart-campaign-composer/internal/llm"
    24		"github.com/bercats/smart-campaign-composer/internal/segment"
    25	)
    26	
    27	type server struct {
    28		db  *pgxpool.Pool
    29		llm llm.Client
    30	}
… (cut; 409 lines in total)
````

</details>

Still reading: backend packages are about two-thirds done (segment, campaign, content, llm, routes). Next the content handlers, the worker and the mock provider, then the frontend.

**Bash**: Read content handlers and the worker package

````bash
cat -n internal/httpapi/content.go internal/sender/policy.go internal/sender/queue.go internal/sender/sender.go internal/sender/metrics.go
````

<details><summary>Result (54 lines)</summary>

````text
<persisted-output>
Output too large (38KB). Full output saved to: ~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tool-results/bbi4e46i5.txt

Preview (first 2KB):
     1	package httpapi
     2	
     3	import (
     4		"context"
     5		"encoding/json"
     6		"errors"
     7		"fmt"
     8		"log/slog"
     9		"net/http"
    10		"strings"
    11		"time"
    12		"unicode/utf8"
    13	
    14		"github.com/bercats/smart-campaign-composer/internal/campaign"
    15		"github.com/bercats/smart-campaign-composer/internal/content"
    16		"github.com/bercats/smart-campaign-composer/internal/llm"
    17	)
    18	
    19	const (
    20		// contentDeadline bounds a whole generation, every attempt included.
    21		contentDeadline = 2 * time.Minute
    22		// contentLease is how long a generation holds the campaign. It is longer than the deadline,
    23		// so a generation that is still running always holds its lease. After a crash it is how
    24		// long the campaign waits for the next one.
    25		contentLease = contentDeadline + 15*time.Second
    26	
… (cut; 54 lines in total)
````

</details>

**Read** `~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tool-results/bbi4e46i5.txt`

**Bash**: Read the mock provider and test harness

````bash
cat -n internal/mockprovider/mockprovider.go internal/db/dbtest.go
````

<details><summary>Result (403 lines)</summary>

````text
1	// Package mockprovider is the fake SMS and email provider the worker sends to. It fails the
     2	// way a real one does, and it keeps a ledger of what it delivered, so a test can ask it what
     3	// really reached a recipient.
     4	//
     5	// Requests:
     6	//
     7	//	POST /sms     {"to": "+900000001234", "text": "…"}
     8	//	POST /email   {"to": "[email removed]", "subject": "…", "html": "…"}
     9	//	GET  /stats   the Stats of both channels: {"sms": {…}, "email": {…}}
    10	//	POST /reset   forget everything, as Reset does
    11	//	GET  /health
    12	//
    13	// A send needs an Idempotency-Key header. The first request with a key that gets as far as
    14	// processing is delivered: it is recorded in the ledger and answered 200 with
    15	// {"status":"accepted","id":"<delivery id>"}. Every later request with that key replays that
    16	// answer, delivers nothing and is counted as a suppressed duplicate. Keys are one namespace
    17	// across both channels.
    18	//
    19	// A send is answered in this order, and the first rule that applies decides:
    20	//
    21	//  1. Over the channel's limit of requests in this second: 429 with Retry-After.
    22	//  2. No Idempotency-Key, or a body that is not the JSON above with every field filled: 400.
    23	//  3. An invalid recipient: 400. Nothing in 1 to 3 is recorded.
    24	//  4. The failure drawn for this attempt of this key, see Config.
    25	//
    26	// The clock second of rule 1 is a fixed window: at most Limit requests are let through
    27	// between one tick of the provider's clock and the next, whatever they are answered.
    28	package mockprovider
    29	
    30	import (
… (cut; 403 lines in total)
````

</details>

**Bash**: Read frontend API client and pure modules

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/web && cat -n src/api.ts src/steps.ts src/format.ts src/reveal.ts src/delivery.ts src/main.ts src/App.vue package.json vite.config.ts index.html
````

<details><summary>Result (468 lines)</summary>

````text
1	// Client for the API, written from docs/API.md. A shape that changes there changes here.
     2	
     3	export type Status = 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed' | 'cancelled'
     4	export type Channel = 'sms' | 'email'
     5	
     6	export interface Content {
     7	  sms: string
     8	  email_subject: string
     9	  email_body: string
    10	}
    11	
    12	export interface Rule {
    13	  // field, op, value and within_days are the stored rule. The UI renders only text.
    14	  conditions: { field: string; op: string; value: string | string[] | null; within_days: number | null; text: string }[]
    15	  unmapped: string[]
    16	}
    17	
    18	export interface Reach {
    19	  reachable: number
    20	  no_consent: number
    21	}
    22	
    23	export interface Audience {
    24	  matched: number
    25	  sms: Reach
    26	  email: Reach
    27	  sample: { first_name: string; city: string; sms_consent: boolean; email_consent: boolean }[]
    28	}
    29	
    30	export interface Length {
… (cut; 468 lines in total)
````

</details>

Backend is read; now on the Vue components (scripts and templates, skipping the CSS), then I verify the suspects before ranking.

**Bash**: Read script and template of the two largest components

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/web/src && for f in CampaignPage.vue ContentStep.vue; do echo "=== $f ==="; awk '/^<style/{exit} {printf "%d\t%s\n", NR, $0}' "$f"; done
````

<details><summary>Result (43 lines)</summary>

````text
<persisted-output>
Output too large (43KB). Full output saved to: ~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tool-results/bnbrttqn2.txt

Preview (first 2KB):
=== CampaignPage.vue ===
1	<script setup lang="ts">
2	import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
3	import AppIcon from './AppIcon.vue'
4	import ApproveDialog from './ApproveDialog.vue'
5	import AudienceStep from './AudienceStep.vue'
6	import ConfirmDialog from './ConfirmDialog.vue'
7	import ContentStep from './ContentStep.vue'
8	import DeliveryStep from './DeliveryStep.vue'
9	import DropMenu from './DropMenu.vue'
10	import StatusLabel from './StatusLabel.vue'
11	import { ApiError, type Campaign, cancelCampaign, deriveAudience, getCampaign } from './api'
12	import { num, people } from './format'
13	import { stepOf, stepState, stepWords } from './steps'
14	
15	// One campaign. The page is a projection of the campaign on the server: the step it shows is
16	// the one the status dictates, so a refresh, a second tab and a pasted link show the same thing.
17	const props = defineProps<{ id: string }>()
18	
19	const campaign = ref<Campaign>()
20	const fault = ref<'not_found' | 'error'>() // shown in place of the step
21	const changed = ref(false) // the "changed in another tab" notice
22	const deriving = ref(false) // the brief is being read
23	const deriveError = ref<ApiError>() // why the last reading failed
24	const editing = ref(false) // the brief is open in the strip
25	const draft = ref('') // the brief in the editor
… (cut; 43 lines in total)
````

</details>

**Read** `~/.claude/projects/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tool-results/bnbrttqn2.txt`

**Bash**: Grep for unsafe HTML use; read remaining component scripts

````bash
grep -rn "v-html\|innerHTML\|eval(\|localStorage\|sessionStorage" . ; for f in HomePage.vue AudienceStep.vue DeliveryStep.vue ApproveDialog.vue; do echo "=== $f ==="; awk '/^<template/{exit} {printf "%d\t%s\n", NR, $0}' "$f"; done
````

<details><summary>Result (254 lines)</summary>

````text
CampaignPage.vue:72:  if (sessionStorage.getItem('derive') === props.id) {
CampaignPage.vue:73:    sessionStorage.removeItem('derive')
HomePage.vue:51:    sessionStorage.setItem('derive', String(campaign.id))
=== HomePage.vue ===
1	<script setup lang="ts">
2	import { computed, ref } from 'vue'
3	import AppIcon from './AppIcon.vue'
4	import StatusLabel from './StatusLabel.vue'
5	import { ApiError, type Summary, createCampaign, listCampaigns } from './api'
6	import { age, codePoints, num } from './format'
7	
8	const LIMIT = 2000 // docs/API.md; the server is the validator, this only spares a round trip
9	const SHOW_COUNT_AT = 0.9 // tokens.css, --counter-show-at
10	
11	const examples = [
12	  ['Cart reminder in İstanbul', "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."],
13	  ['Thank recent buyers', 'Thank people in Ankara and İzmir who purchased in the last 14 days, and offer 10% off their next order.'],
14	  ['Win back after 60 days', "Remind people in Antalya who haven't purchased in the last 60 days that we miss them."],
15	]
16	
17	const brief = defineModel<string>({ required: true })
18	const campaigns = ref<Summary[]>() // undefined while the list loads
19	const listFailed = ref(false)
20	const busy = ref(false)
21	const failure = ref('') // why the campaign was not created
22	
23	const length = computed(() => codePoints(brief.value))
24	const tooLong = computed(() => length.value > LIMIT)
25	const counting = computed(() => length.value >= LIMIT * SHOW_COUNT_AT)
26	
… (cut; 254 lines in total)
````

</details>

**Bash**: Check interface callers, dependencies, ignore rules, compose restart policy

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40 && echo "--- transition/execer"; grep -rn "transition(\|execer" internal --include=*.go | grep -v _test; echo "--- go.mod direct"; awk '/^require \(/{f++} f==1' go.mod | grep -v indirect; echo "--- gitignore"; cat .gitignore; echo "--- testdata sizes"; wc -c internal/llm/testdata/*; echo "--- restart policy"; grep -n "restart\|scale\|replicas\|stop_grace" compose.yaml; echo "--- go"; which go && go version
````

<details><summary>Result (63 lines)</summary>

````text
--- transition/execer
(eval):1: no matches found: --include=*.go
--- go.mod direct
require (
	github.com/anthropics/anthropic-sdk-go/v2 v2.15.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/pressly/goose/v3 v3.30.2
	github.com/prometheus/client_golang v1.25.0
	golang.org/x/time v0.16.0
)

--- gitignore
# If you prefer the allow list template instead of the deny list, see community template:
# https://github.com/github/gitignore/blob/main/community/Golang/Go.AllowList.gitignore
#
# Binaries for programs and plugins
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary, built with `go test -c`
*.test

# Code coverage profiles and other test artifacts
*.out
coverage.html
coverage.txt
coverage.xml
… (cut; 63 lines in total)
````

</details>

**Bash**: Read plan items 17, 18 and the deferred list

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40 && sed -n '730,820p' docs/PLAN.md
````

<details><summary>Result (91 lines)</summary>

````text
### 17. Scheduled sending (optional)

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

**From item 12.** The tour should show the metrics and the health checks, which the case lists: the three `docker compose exec … wget` lines of `docs/API.md`, "Health and metrics for an operator", and `curl -i localhost:8080/api/health` before and after `docker compose stop db`. The diagrams need nothing from item 12.

## Suggested pace

A suggestion, not a commitment. Adjust it as the days go.

| Day | Items |
|---|---|
| Sat 28 Nov | 1, 2, with 3 in parallel |
| Sun 29 Nov | 4, 5, 6. In the evening, after item 3, you run the Claude Design session |
… (cut; 91 lines in total)
````

</details>

*Progress note:* Reading is finished, and since the project's Deferred list already covers many obvious gaps, I'm now checking the remaining suspects with vet, a dead-code grep, the session exports, and docs against code.

**Bash**: Check interface use and run go vet

````bash
echo "--- transition/execer"; grep -rn 'transition(\|execer' internal cmd | grep -v _test.go; echo "--- vet"; go vet -tags integration ./... 2>&1 | tail -20; echo "--- staticcheck/deadcode available?"; ls ~/go/bin 2>/dev/null
````

<details><summary>Result (11 lines, error)</summary>

````text
Exit code 1
--- transition/execer
internal/campaign/campaign.go:171:	return transition(ctx, db, `
internal/campaign/campaign.go:226:	return transition(ctx, db, saveContent+`generating_until = $5`, id, c, lengths, contentOpen, lease)
internal/campaign/campaign.go:233:	return transition(ctx, db, saveContent+`content_version = $5 AND `+free, id, c, lengths, contentOpen, version)
internal/campaign/campaign.go:317:	return transition(ctx, db, `
internal/campaign/campaign.go:335:// execer is what a pool and a transaction share.
internal/campaign/campaign.go:336:type execer interface {
internal/campaign/campaign.go:342:func transition(ctx context.Context, db execer, sql string, args ...any) error {
--- vet
--- staticcheck/deadcode available?
````

</details>

**Bash**: Scan session exports for key-shaped strings and personal data, counts only

````bash
ls ai-sessions | head -50; echo "--- count"; ls ai-sessions | wc -l; echo "--- key-shaped strings (file:count, values not printed)"; grep -rIc -E 'sk-ant-[A-Za-z0-9_-]{20,}' ai-sessions | grep -v ':0$' | head; echo "--- other token shapes"; grep -rIlE 'ghp_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|AKIA[0-9A-Z]{16}|xox[bp]-[0-9A-Za-z-]{20,}' ai-sessions | head; echo "--- distinct email domains"; grep -rIhoE '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[a-z]{2,}' ai-sessions | sed 's/.*@//' | sort | uniq -c | sort -rn | head -15; echo "--- home paths"; grep -rIc '/Users/' ai-sessions | grep -v ':0$' | head -5
````

<details><summary>Result (35 lines)</summary>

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
19-dashboard-metrics-health.md
20-frontend-approval-dashboard.md
21-after-testing.md
render.py
--- count
      22
--- key-shaped strings (file:count, values not printed)
--- other token shapes
--- distinct email domains
  70 anthropic.com
   2 b.co
--- home paths
… (cut; 35 lines in total)
````

</details>

**Bash**: Check session exports for home paths and names

````bash
grep -rInoE '/Users/[A-Za-z0-9._-]+' ai-sessions | sort | uniq -c | head -20; echo "--- git author name or mail user part inside exports (count only)"; n=$(LC_ALL=C git config user.name); grep -rIc "$n" ai-sessions | grep -v ':0$' | head; echo "--- [redacted]"; grep -rIc -i '[redacted]' ai-sessions | grep -v ':0$' | head; echo "--- render.py head"; sed -n '1,40p' ai-sessions/render.py
````

<details><summary>Result (50 lines)</summary>

````text
1 ai-sessions/01-planning.md:2581:/Users/jane
   1 ai-sessions/01-planning.md:2589:/Users/jane
   1 ai-sessions/01-planning.md:2590:/Users/jane
   1 ai-sessions/10-llm-layer.md:2753:/Users/jane
   1 ai-sessions/render.py:291:/Users/jane
   1 ai-sessions/render.py:292:/Users/jane
--- git author name or mail user part inside exports (count only)
ai-sessions/01-planning.md:1
--- [redacted]
--- render.py head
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
… (cut; 50 lines in total)
````

</details>

**Bash**: Read the spec guard hook and run verify-spec

````bash
cat -n .claude/hooks/spec_guard.py .claude/settings.json; echo "--- lock"; cat spec-tests.lock | cut -c67-; echo "--- verify-spec"; make verify-spec 2>&1 | tail -12
````

<details><summary>Result (88 lines)</summary>

````text
1	"""PreToolUse hook for Edit and Write: refuse spec-tests.lock and the spec tests it lists.
     2	
     3	Exit 2 blocks the tool call and sends stderr to the agent. A shell command walks past
     4	this hook; `make verify-spec` catches that afterwards.
     5	"""
     6	import json
     7	import os
     8	import sys
     9	
    10	LOCK = "spec-tests.lock"
    11	
    12	
    13	def refuse(name):
    14	    print(
    15	        f"{name} is frozen: it is the spec-test lock or a spec test listed in it. "
    16	        "Do not change it by any other route. Stop and tell the human what looks wrong "
    17	        "and why; they decide (CLAUDE.md invariant 12, docs/PLAN.md TDD protocol step 5).",
    18	        file=sys.stderr,
    19	    )
    20	    sys.exit(2)
    21	
    22	
    23	path = os.path.realpath(json.load(sys.stdin)["tool_input"]["file_path"])
    24	if os.path.basename(path) == LOCK:
    25	    refuse(LOCK)
    26	
    27	# The nearest lock above the file belongs to its checkout, so a worktree is judged by its own lock.
    28	root = os.path.dirname(path)
    29	while not os.path.isfile(os.path.join(root, LOCK)):
    30	    if root == os.path.dirname(root):
… (cut; 88 lines in total)
````

</details>

**Bash**: Locate the one author-name occurrence and check for a sessions index

````bash
n=$(LC_ALL=C git config user.name); grep -In "$n" ai-sessions/01-planning.md | cut -c1-220; echo "--- index/readme in ai-sessions?"; ls ai-sessions | grep -i -E 'index|readme'; echo "--- sessions vs commits: design share link present?"; grep -rIl -i 'claude.ai/design\|share link\|claude design' ai-sessions | head -5
````

<details><summary>Result (8 lines)</summary>

````text
1134:[redacted] <email hidden>
--- index/readme in ai-sessions?
--- sessions vs commits: design share link present?
ai-sessions/02-tooling.md
ai-sessions/03-walking-skeleton.md
ai-sessions/17-frontend-content-screen.md
ai-sessions/05-api-contract-design-brief.md
ai-sessions/16-frontend-foundation-audience.md
````

</details>

**Bash**: Check Docker is up and confirm a stdlib API exists

````bash
(docker info --format '{{.ServerVersion}}' 2>&1 | head -2); ls compose.override.yaml 2>&1; docker compose ls 2>&1 | head; echo "--- CrossOriginProtection in this Go"; go doc net/http.CrossOriginProtection 2>&1 | head -30
````

<details><summary>Result (34 lines)</summary>

````text
29.8.2
ls: compose.override.yaml: No such file or directory
NAME                STATUS              CONFIG FILES
--- CrossOriginProtection in this Go
package http // import "net/http"

type CrossOriginProtection struct {
	// Has unexported fields.
}
    CrossOriginProtection implements protections against Cross-Site Request
    Forgery (CSRF) by rejecting non-safe cross-origin browser requests.

    Cross-origin requests are currently detected with the Sec-Fetch-Site header,
    available in all browsers since 2023, or by comparing the hostname of the
    Origin header with the Host header.

    The GET, HEAD, and OPTIONS methods are safe methods and are always allowed.
    It's important that applications do not perform any state changing actions
    due to requests with safe methods.

    Requests without Sec-Fetch-Site or Origin headers are currently assumed to
    be either same-origin or non-browser requests, and are allowed.

    The zero value of CrossOriginProtection is valid and has no trusted origins
    or bypass patterns.

[Sec-Fetch-Site]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Sec-Fetch-Site
[Origin]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Origin
[Cross-Site Request Forgery (CSRF)]: https://developer.mozilla.org/en-US/docs/Web/Security/Attacks/CSRF
[safe methods]: https://developer.mozilla.org/en-US/docs/Glossary/Safe/HTTP
… (cut; 34 lines in total)
````

</details>

Docker is up, so I'm running `make test` in the background for a baseline while I confirm two suspects by running them (without touching the repo).

**Bash**: Run the full test suite, output to the scratchpad

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad && mkdir -p "$S" && make test > "$S/make-test.log" 2>&1; echo "exit=$?" >> "$S/make-test.log"
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: b5s8z42z1. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tasks/b5s8z42z1.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Probe a cross-site POST against the handler via a build overlay

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad && mkdir -p "$S" && cat > "$S/probe_test.go" <<'EOF'
package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// A cross-site form-style POST: text/plain needs no CORS preflight in a browser.
func TestProbeCrossSite(t *testing.T) {
	req := httptest.NewRequest("POST", "/campaigns", strings.NewReader(`{"brief":""}`))
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
… (cut; 21 lines in total)
````

<details><summary>Result (5 lines)</summary>

````text
=== RUN   TestProbeCrossSite
    zz_probe_test.go:17: status 422 body {"campaign":null,"error":{"code":"validation_failed","message":"The brief needs a change.","problems":[{"field":"brief","code":"required","message":"Write a brief first.","limit":null,"actual":null}]}}
--- PASS: TestProbeCrossSite (0.00s)
PASS
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.561s
````

</details>

**Bash**: Find what the decisions record about the rate cap

````bash
grep -n -i 'peak\|rate_limited\|101\|burst' DECISIONS.md | cut -c1-260 | head -30
````

<details><summary>Result (3 lines)</summary>

````text
40:| 13 | Rate limiting | One `x/time/rate` limiter per channel, 100 per second, burst 1, in exactly one worker process. Every request waits on it, retries included. | A strict cap needs a burst of about one, and a single process keeps the limit exact without 
59:| 37 | How the rate cap is proved | The chaos run times every request on arrival, retries included. For any two requests of a channel, the number from one to the other is at most 100 × the seconds between them + 11. The same bound is checked on the ledger 
696:- **What the tests could not see.** They passed on the first run of the implementation: 13 tests, 194 cases, the chaos run in 9.0 s. So 32 guards were broken one at a time in a scratch copy. 25 failed a locked test. 7 failed only an ordinary test written f
````

</details>

**Bash**: List test names per package

````bash
grep -rhn '^func Test\|^func Fuzz' internal cmd | sed 's/(.*//' | awk '{print $2}' | wc -l; for d in internal/httpapi internal/sender internal/mockprovider internal/campaign cmd/worker cmd/setup internal/content internal/llm; do echo "== $d"; grep -h '^func Test\|^func Fuzz' $d/*_test.go | sed 's/(t \*testing.T).*//; s/^func //' | tr '\n' ' ' | fold -w 230; echo; done
````

<details><summary>Result (37 lines)</summary>

````text
158
== internal/httpapi
TestApproveNeedsAVersionAndACampaign TestApprovalIsRefusedWhenNobodyCanReceive TestAudienceIsFixedAtApproval TestCancel TestContentIsStreamedValidatedAndSaved TestDemoMessageScenarios TestContentCarriesTheNoteAndTheFeedback TestAN
oteTravelsWithTheSavedCopy TestAGenerationStartsOnlyFromTheVersionItsTabShows TestContentAnswersForTheModelsFailures TestOneGenerationAtATime TestALeavingClientEndsTheGeneration TestApprovalWinsOverARunningGeneration TestSavingEdi
tedCopy TestCheckingCopySavesNothing TestNobodyReachableRefusesContent TestEmailPreview TestEventsFollowTheCampaignUntilItCompletes TestTheStreamOutlivesAFailedSnapshot TestHealthFollowsTheDatabase TestMetricsShowTheModelsCalls Te
stApprovalTwentyAtOnceQueueOneSetOfMessages TestApproveAgainstCancelHasExactlyOneWinner TestApproveWithAStaleVersionCreatesNoRows TestApproveWithAnotherVersionAfterApprovalChangesNothing TestApproveFromDraftOrAudienceReadyIsRefuse
d TestApprovalSkipsTheChannelsWithoutConsent TestApprovalAfterCompletionIsANoOp TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents TestErrorsUseTheEnvelope TestAudienceCanBeDerivedAgainUntilApproval TestAudience
OfAKnownCityNobodyLivesInIsNobody TestAudienceIsTheModelsValidatedRule TestAudienceMatchesNobodyWhenNothingInTheBriefApplies TestAudienceAnswersForTheModelsFailures TestDemoScenarios TestHealthWithAModel TestAudienceStoresTheBrief
TheModelRead 
== internal/sender
TestTheWorkerCountsItsAttempts TestClaimTakesTheRowsDueLongestFirst TestCompleteNeedsEveryMessageFinal TestRunRefusesAnEmptyProviderURL TestATextTooLongForTheRecipientFails TestAMessageThatCannotBePreparedGivesUpAndBlocksNobody Te
stTheRequestIsTheRenderedCopyUnderTheMessageID TestADroppedConnectionIsOneRequestOfTheAttempt TestARequestOverTheTimeoutIsAnAttemptWithoutAnAnswer TestRunTakesBackAStaleClaimAndSendsIt TestRetryAfterIsReadFromTheAnswer TestAnIdleC
hannelDoesNotSendABurst TestACancelFinishesWhatWasClaimedAndLeavesTheRest TestNextGivesTheActionForEachOutcomeAndAttempt TestNextWithDefaultPolicyGivesAMessageEightAttempts TestNextDelayStaysWithinItsBoundsOnEachAttempt TestNextCe
ilingNeverPassesCapAndNeverOverflows TestNextHonoursRetryAfterAndCapsIt TestConcurrentClaimersNeverReceiveTheSameRow TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait TestReapTakesBackOnlyTheClaimsOlderThanStale TestFinali
zeWithAStaleAttemptNumberChangesNothing TestFinalizeOfTheCurrentClaimWritesTheAction 
… (cut; 37 lines in total)
````

</details>

**Bash**: Outline the API contract and spot-check limits

````bash
grep -n '^#\+ ' docs/API.md | head -60; echo ---; grep -n -i '2,000\|2000\|500 \|64\|65536\|kilobyte\|KiB\|body larger\|too large\|Content-Type\|Origin\|cross' docs/API.md | cut -c1-220 | head -30
````

<details><summary>Result (37 lines)</summary>

````text
1:# API contract
9:## Conventions
19:### Status codes
32:### Error envelope
63:### Problem
91:## The campaign
146:### Rule
158:### Audience
169:### Delivery
202:### Campaign summary
211:## State table
239:### Generation lease
254:## Endpoints
272:### GET /health
290:### POST /campaigns
299:### GET /campaigns
303:### GET /campaigns/{id}
307:### POST /campaigns/{id}/audience
325:### POST /campaigns/{id}/content
383:### POST /campaigns/{id}/content/check
392:### PUT /campaigns/{id}/content
408:### GET /campaigns/{id}/email-preview
415:### POST /campaigns/{id}/approve
428:### POST /campaigns/{id}/cancel
436:### GET /campaigns/{id}/events
452:## Health and metrics for an operator
---
12:- **JSON.** UTF-8, `snake_case`. A request body is at most 64 KiB. Unknown request fields are ignored.
25:| 400 | The request could not be read: malformed JSON, body too large. | `error` |
30:| 500 | A bug or a database failure. | `error` |
… (cut; 37 lines in total)
````

</details>

**Bash**: Skim the small shared components

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/web/src && for f in ConfirmDialog.vue DropMenu.vue CharCounter.vue RollingNumber.vue SampleText.vue StatusLabel.vue DemoBanner.vue NotApplied.vue; do echo "=== $f ==="; awk '/^<style/{exit} {print}' "$f"; done | head -330
````

<details><summary>Result (247 lines)</summary>

````text
=== ConfirmDialog.vue ===
<script setup lang="ts">
import { onMounted, ref } from 'vue'

// A question before something that cannot be taken back. A native <dialog>: it traps focus,
// closes on Escape and dims the page. Focus opens on the safe button. The approval fills the
// two slots: more than a sentence to say, and a button whose words change.
const props = defineProps<{ title: string; body?: string; keep: string; confirm?: string; danger?: boolean; busy?: boolean; disabled?: boolean; wide?: boolean }>()
const emit = defineEmits<{ confirm: []; close: [] }>()

const dialog = ref<HTMLDialogElement>()
onMounted(() => dialog.value!.showModal())

// While it is busy it cannot be closed: the answer to what it started must find it open. A
// browser lets a page refuse Escape once and closes the dialog on the second press, so one
// that closed while busy opens again. Seen with two real presses during an approval: the page
// stayed on "Awaiting approval" while the campaign was sending.
function closed() {
  if (props.busy) dialog.value!.showModal()
  else emit('close')
}
</script>

<template>
  <dialog ref="dialog" :class="{ wide }" aria-labelledby="dialog-title" @cancel="busy && $event.preventDefault()" @close="closed">
    <h2 id="dialog-title">{{ title }}</h2>
    <slot>
      <p>{{ body }}</p>
    </slot>
    <div class="actions">
… (cut; 247 lines in total)
````

</details>

**Bash**: Find stale markers and the marked shortcuts

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40 && grep -rnI -i 'TODO\|FIXME\|XXX\|for now\|skeleton\b\|first version\|until submission\|not yet\|will be added\|placeholder' cmd internal migrations web/src compose.yaml Makefile Dockerfile web/nginx.conf .env.example 2>/dev/null | grep -v '_test.go' | grep -v 'class="sk\|\.sk\b\|skeletons\? mean\|a skeleton, or' | cut -c1-200; echo "--- shortcut ledger"; grep -rnI 'shortcut:\|ponytail:' cmd internal web/src migrations compose.yaml | cut -c1-220
````

<details><summary>Result (20 lines)</summary>

````text
internal/llm/claude.go:113:// contentPrompt is the first version. Item 7 owns the content call and its limits.
internal/content/email.go:10:// The layout of the design handoff, design/email/email-layout.html, with its placeholders as
internal/db/dbtest.go:44:// are edited in place until submission. Every caller shares one database: tests must not use
migrations/00001_init.sql:2:-- The whole data model. Until submission this file is edited in place and the database recreated with `make reset`.
web/src/steps.test.ts:12:  expect(states('draft', null)).toEqual([1, 'current', 'todo', 'todo'])
web/src/steps.test.ts:13:  expect(states('audience_ready', null)).toEqual([1, 'current', 'todo', 'todo'])
web/src/steps.test.ts:14:  expect(states('content_ready', content)).toEqual([2, 'done', 'current', 'todo'])
web/src/steps.test.ts:20:  expect(states('audience_ready', null, true)).toEqual([2, 'done', 'current', 'todo'])
web/src/steps.test.ts:24:  expect(states('cancelled', null)).toEqual([1, 'stopped', 'todo', 'todo'])
web/src/steps.test.ts:25:  expect(states('cancelled', content)).toEqual([2, 'done', 'stopped', 'todo'])
web/src/steps.test.ts:29:  expect([1, 2, 3].map((n) => stepState(n, 0))).toEqual(['todo', 'todo', 'todo'])
web/src/ContentStep.vue:565:        <textarea id="note" v-model="note" rows="2" :maxlength="NOTE_LIMIT" placeholder="Shorter, and say the discount ends on Sunday"></textarea>
web/src/steps.ts:13:export const stepWords = { done: 'Done', current: 'Current', todo: 'Not started', stopped: 'Stopped here' }
web/src/steps.ts:17:  if (n > step) return 'todo'
web/src/HomePage.vue:73:        placeholder="Example: Send a 30% discount reminder to people in İstanbul who added to cart in the last 30 days but didn't buy. Friendly and short."
--- shortcut ledger
cmd/eval/main.go:173:	// shortcut: the results are written once, here, so a run that is killed keeps nothing. Write
internal/mockprovider/mockprovider.go:151:	// shortcut: the ledger and its indexes live in memory and grow until Reset, about 1 MB for
internal/segment/segment.go:88:// shortcut: Turkey only, replace with a table of the places the business serves when it has users elsewhere.
web/src/DropMenu.vue:7:// shortcut: Tab moves between the items, not the arrow keys; add roving focus when a menu holds more than a handful.
````

</details>

The test run finished; reading its result, then two last checks before I write the report.

**Bash**: Summarise the test run and confirm nothing is left running or changed

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad; grep -E '^(ok|FAIL|---|\?|exit=| Test Files| +Tests|panic)' "$S/make-test.log" | cut -c1-160 | tail -30; cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40 && docker compose ps -a --format '{{.Name}} {{.State}}' 2>/dev/null | head; LC_ALL=C git status --short | head -5
````

<details><summary>Result (15 lines)</summary>

````text
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.023s
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.451s
ok  	github.com/bercats/smart-campaign-composer/cmd/worker	0.027s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.339s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.004s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.029s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	3.152s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.037s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.538s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.056s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.136s
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
exit=0
````

</details>

**Bash**: Read the Vitest summary and check three small facts

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad; grep -a -E 'Test Files|Tests |passed|failed' "$S/make-test.log" | sed 's/\x1b\[[0-9;]*m//g' | tail -6; cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40 && echo "--- nginx Host header passed on?"; grep -n 'proxy_set_header' web/nginx.conf; echo "--- api.test covers"; grep -n "^test(\|^  test(\|^describe(\|it(" web/src/api.test.ts | cut -c1-140; echo "--- cmd/eval shortcut"; sed -n '168,180p' cmd/eval/main.go
````

<details><summary>Result (22 lines)</summary>

````text
Test Files  5 passed (5)
      Tests  22 passed (22)
--- nginx Host header passed on?
--- api.test covers
4:test('a delivery stream the browser gave up on is opened again, and a completed campaign ends it', () => {
49:test('a failed call is an ApiError with the envelope, or without one when the answer is not the api’s', async () => {
65:test('generateContent sends the version the page shows', async () => {
78:test('ndjson yields whole values when the stream cuts a multi-byte letter and a line', async () => {
--- cmd/eval shortcut
	}

	slices.SortFunc(trials, func(a, b trial) int {
		return strings.Compare(fmt.Sprint(a.Call, a.Model, a.Case, a.Repeat), fmt.Sprint(b.Call, b.Model, b.Case, b.Repeat))
	})
	// shortcut: the results are written once, here, so a run that is killed keeps nothing. Write
	// a line as each trial ends when a run costs more than the few dollars these do.
	var lines, sideBySide bytes.Buffer
	enc := json.NewEncoder(&lines)
	enc.SetEscapeHTML(false) // the copy is read by a person
	for _, t := range trials {
		enc.Encode(t)
	}
````

</details>

**Bash**: List interfaces and check for unreferenced exports

````bash
echo "--- interfaces"; grep -rn 'interface {' cmd internal | grep -v _test.go; echo "--- exported funcs/consts never referenced outside their own file (quick pass)"; for sym in CanDeriveAudience CanWriteContent ErrAudienceEmpty Scenarios QueueDepth DefaultPolicy Deliveries Reset MaxConditions UnknownField Snapshot Totals; do n=$(grep -rnw "$sym" cmd internal | grep -v _test.go | wc -l | tr -d ' '); t=$(grep -rnw "$sym" cmd internal | grep _test.go | wc -l | tr -d ' '); echo "$sym code=$n tests=$t"; done; echo "--- web exports unused?"; for sym in codePoints lasting clock age people share failureLine secondsLeft phaseOf toSend waiting settled behind advance pieces stepWords; do n=$(grep -rnw "$sym" web/src --include='*.vue' --include='*.ts' | grep -v '\.test\.ts' | wc -l | tr -d ' '); echo "$sym=$n"; done | tr '\n' ' '
````

<details><summary>Result (18 lines)</summary>

````text
--- interfaces
internal/llm/llm.go:40:type Client interface {
internal/campaign/campaign.go:336:type execer interface {
--- exported funcs/consts never referenced outside their own file (quick pass)
CanDeriveAudience code=4 tests=0
CanWriteContent code=3 tests=0
ErrAudienceEmpty code=7 tests=0
Scenarios code=3 tests=7
QueueDepth code=3 tests=1
DefaultPolicy code=4 tests=12
Deliveries code=3 tests=8
Reset code=6 tests=0
MaxConditions code=6 tests=5
UnknownField code=3 tests=10
Snapshot code=8 tests=5
Totals code=5 tests=6
--- web exports unused?
codePoints=3 lasting=4 clock=6 age=7 people=20 share=6 failureLine=4 secondsLeft=3 phaseOf=3 toSend=3 waiting=19 settled=3 behind=7 advance=3 pieces=4 stepWords=4
````

</details>

**Bash**: Confirm the stdlib method the fix would use

````bash
go doc net/http.CrossOriginProtection.Handler 2>&1 | head -12; go doc net/http.CrossOriginProtection.Check 2>&1 | sed -n '1,6p'
````

<details><summary>Result (15 lines)</summary>

````text
package http // import "net/http"

func (c *CrossOriginProtection) Handler(h Handler) Handler
    Handler returns a handler that applies cross-origin checks before invoking
    the handler h.

    If a request fails cross-origin checks, the request is rejected
    with a 403 Forbidden status or handled with the handler passed to
    CrossOriginProtection.SetDenyHandler.

package http // import "net/http"

func (c *CrossOriginProtection) Check(req *Request) error
    Check applies cross-origin checks to a request. It returns an error if the
    request should be rejected.
````

</details>

**What this repo does:** A marketer writes a brief. Claude turns it into an audience rule and SMS and email copy, and the backend checks both. After a human approves, one worker sends the messages through a Postgres queue to a mock provider, and a dashboard shows delivery live.

**Load I assumed:** one marketer on one machine, 5,000 seeded users, about 10,000 messages per campaign, exactly one worker.

Nothing was edited. `make test` is green on this branch (every Go package ok, Vitest 22 passed), `make verify-spec` is OK and `go vet` is clean. I found no bug that sends a message twice, ignores consent, or lets Claude's output reach SQL.

#### Must fix

1. **The README describes a system that no longer exists** (`README.md:5`)
   - **What this is:** The first file a reviewer reads.
   - **Problem:** It says "walking skeleton… the audience is every seeded user and the copy is canned". That stopped being true at items 5 to 7. It has no architecture summary and no list of what is unfinished.
   - **Fix:** This is item 18 itself, so no extra work: rewrite it as the plan says.
   - **If we skip it:** A reviewer believes the audience and the copy are fake.
   - **Breaks:** `docs/CASE.md` Deliverables (README with setup and architecture summary, unfinished items listed). **Size:** medium, writing only.

#### Should fix

2. **Another website can press the app's buttons** (`internal/httpapi/httpapi.go:33-51` and `:324-331`, `web/nginx.conf:18-32`)
   - **What this is:** The API has no login. It trusts that only this machine can reach it.
   - **Problem:** A page open in the same browser can still POST to `localhost:8080`. A `text/plain` body needs no permission check from the browser, and the API reads it as JSON. I confirmed it: a POST with `Origin: https://evil.example` and `Sec-Fetch-Site: cross-site` got the normal 422 validation answer, so it was read like any other request. Such a page can approve a campaign or start paid Claude calls.
   - **Fix:** In `New`, return `http.NewCrossOriginProtection().Handler(mux)` (standard library). Add `proxy_set_header Host $http_host;` in nginx, one test that expects 403, and one line in `docs/API.md`.
   - **If we skip it:** A reviewer with a real key who opens a hostile page while the stack runs can lose API credit. Nobody real receives a message.
   - **Breaks:** no numbered invariant. It falls under "security… permissions" in the case's extra expectations. **Size:** small, about 2 lines of code plus the test and the doc line.

3. **A NUL character from Claude ends in "Something went wrong"** (`internal/llm/content.go:52-63`, `internal/llm/rule.go:101-114`)
   - **What this is:** The loop that checks Claude's reply and asks again with the reason when it is wrong.
   - **Problem:** Postgres cannot store a NUL character. The marketer's text is checked for it (`httpapi/content.go:226`, `httpapi.go:348`); Claude's is not. A reply with `\u0000` passes validation, then the save fails with a 500 and no retry. Read from the code, not run.
   - **Fix:** In both check functions, treat a NUL as one more reason to refuse, so the loop retries. About 6 lines and two small tests.
   - **If we skip it:** Very rare. When it happens the marketer sees an internal error and has to press Try again.
   - **Breaks:** no invariant. It is a gap in the case's "Claude's output must be made reliable". **Size:** small.

4. **An interface with one user** (`internal/campaign/campaign.go:335-348`)
   - **What this is:** `execer`, described as "what a pool and a transaction share", taken by `transition`.
   - **Problem:** All four callers pass the pool. No transaction ever uses it.
   - **Fix:** Delete the interface and let `transition` take `*pgxpool.Pool`.
   - **If we skip it:** Nothing breaks. A reader looks for the second implementation and finds none.
   - **Breaks:** CLAUDE.md Conventions, "An interface only where there are two implementations". **Size:** tiny, minus 5 lines.

#### Nice to have

5. **A worker that dies is not started again** (`compose.yaml:53-59`)
   - **What this is:** The one process that sends, takes back stale claims and completes campaigns.
   - **Problem:** Compose has no restart policy. After a crash, every campaign stays "Sending" and the take-back code never runs.
   - **Fix:** `restart: on-failure` on the worker, one line. The 503 case stays as it is on the deferred list.
   - **If we skip it:** Already half covered by two lines of the deferred list in `docs/PLAN.md`, so the README has it.
   - **Breaks:** nothing numbered. **Size:** tiny.

6. **Three comments that turn false at submission** (`internal/llm/claude.go:113`, `migrations/00001_init.sql:2`, `internal/db/dbtest.go:43-44`)
   - **What this is:** Notes left from earlier items.
   - **Problem:** "contentPrompt is the first version. Item 7 owns…" sits on the finished prompt. The other two say the migration is edited in place "until submission".
   - **Fix:** Reword the three lines.
   - **If we skip it:** The prompt file is the one a reviewer of the LLM part reads most, and it calls itself a first version.
   - **Breaks:** nothing. **Size:** tiny.

I left out 4 smaller ones: the database-ping health handler written twice, a constant repeated in two components, idle provider connections that are closed and reopened, and CI running twice on a pull request.

**Verdict:** healthy. Write the README (1), then close the cross-site hole (2); the rest is optional today.

**Lean:** -5 lines, -0 dependencies possible.

**Not checked:**
- I did not run the stack end to end in a browser, and made no call with a real key.
- I read the tests by name and ran them, not line by line.
- `DECISIONS.md` and `docs/API.md` were only spot-checked against the code.
- `cmd/eval`, `design/`, the CSS and the CI run on GitHub were not reviewed.
- `ai-sessions/` was scanned for key-shaped strings and email addresses (none found), not read. It has no index yet, which item 18 owns.

Which numbers do I fix today?

## Prompt 2 (04 Dec 09:00 UTC)

Fix 2 to 6. First one is the item 18 itself.

### Claude

**Plan**

- [ ] Read the tests, contract and decisions format
- [ ] Write failing tests for 2 and 3
- [ ] Fix 2: refuse cross-site requests
- [ ] Fix 3: retry a reply with NUL
- [ ] Fix 4 to 6: interface, restart, comments
- [ ] Update API.md, DECISIONS.md, PLAN.md
- [ ] Run make test and check in a browser

**Bash**: Read the API test helpers and the envelope test

````bash
head -5 internal/httpapi/*_test.go | cut -c1-120; echo "--- helpers in httpapi_test.go"; grep -n '^func \|Origin\|Sec-Fetch' internal/httpapi/httpapi_test.go | cut -c1-170; echo "--- TestErrorsUseTheEnvelope"; awk '/^func TestErrorsUseTheEnvelope/,/^}/' internal/httpapi/httpapi_test.go
````

<details><summary>Result (97 lines)</summary>

````text
==> internal/httpapi/approval_spec_test.go <==
//go:build integration

package httpapi_test

// Spec tests for work item 9, "Approval and materialization": approving once or twenty times

==> internal/httpapi/approval_test.go <==
//go:build integration

package httpapi_test

import (

==> internal/httpapi/content_test.go <==
//go:build integration

package httpapi_test

import (

==> internal/httpapi/delivery_test.go <==
//go:build integration

package httpapi_test

import (

==> internal/httpapi/httpapi_test.go <==
//go:build integration
… (cut; 97 lines in total)
````

</details>

**Bash**: Read the contract's error section and the decisions format

````bash
sed -n 9,62p docs/API.md; echo "--- DECISIONS head"; sed -n 1,22p DECISIONS.md | cut -c1-400; echo "--- table rows tail"; grep -n '^| [0-9]' DECISIONS.md | tail -6 | cut -c1-330; echo "--- headings"; grep -n '^#' DECISIONS.md | tail -30
````

<details><summary>Result (104 lines)</summary>

````text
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

### Error envelope

```json
{
  "error": {
    "code": "stale_version",
    "message": "The messages changed since this page loaded.",
… (cut; 104 lines in total)
````

</details>

**Bash**: Read the model-layer test patterns and the worktree port note

````bash
cat internal/llm/rule_test.go; echo "--- content_test.go (first 80 lines)"; sed -n 1,80p internal/llm/content_test.go; echo "--- memory"; cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/docker-runtime-is-orbstack.md; echo "--- CrossOriginProtection.Check doc"; go doc net/http.CrossOriginProtection.Check; grep -rn 'in place\|until submission' DECISIONS.md docs/PLAN.md CLAUDE.md | cut -c1-200
````

<details><summary>Result (155 lines)</summary>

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

	var nothing *llm.NothingApplies
	if !errors.As(err, &nothing) || !slices.Equal(nothing.Unmapped, []string{"users that live in Elazığ"}) {
		t.Fatalf("want a NothingApplies that quotes the part, got %v", err)
	}
	if len(rule.Conditions) != 0 || len(model.RuleRequests) != 1 {
		t.Fatalf("want no rule after one call, got %+v after %d calls", rule, len(model.RuleRequests))
	}
}

… (cut; 155 lines in total)
````

</details>

**Bash**: Read the host test loop note, the exclude list and the API test helper

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/integration-tests-from-the-host.md | sed -n 1,40p; cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40 && echo "--- exclude"; cat "$(LC_ALL=C git rev-parse --git-common-dir)/info/exclude" | grep -v '^#'; echo "--- request helper + envelope"; sed -n 20,44p internal/httpapi/httpapi_test.go; sed -n 93,114p internal/httpapi/httpapi_test.go; echo "--- 8018 free?"; lsof -nP -iTCP:8018 -sTCP:LISTEN | head -3
````

<details><summary>Result (74 lines)</summary>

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
--- exclude
.claude/worktrees/
compose.override.yaml
.claude/launch.json
--- request helper + envelope
)

// demo is the model layer of a run without a key, with no delay: for any brief without a
// marker it writes the rule of the case's example brief.
… (cut; 74 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/compose.override.yaml` (4 lines)

**Bash**: Start the test database and check how Postgres answers a NUL in jsonb

````bash
docker compose --profile test up -d --wait test-db 2>&1 | tail -2; name=$(docker compose --profile test ps -q test-db); ip=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$name"); echo "ip=$ip"; echo "--- what Postgres says to a NUL in jsonb"; docker compose --profile test exec -T test-db psql -U app -d app_test -c "SELECT '{\"sms\":\"a\\u0000b\"}'::jsonb" 2>&1 | head -4; LC_ALL=C git status --short
````

<details><summary>Result (8 lines)</summary>

````text
Container ponytail-audit-findings-b93c40-test-db-1 Waiting 
 Container ponytail-audit-findings-b93c40-test-db-1 Healthy 
ip=192.168.163.2
--- what Postgres says to a NUL in jsonb
ERROR:  unsupported Unicode escape sequence
LINE 1: SELECT '{"sms":"a\u0000b"}'::jsonb
               ^
DETAIL:  \u0000 cannot be converted to text.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
// request sends one call and decodes the answer into out, when out is not nil.
````

With:

````text
// The app has no login, and a page of another site can send a POST the browser asks no
// permission for: text/plain, which the api reads as JSON all the same. So the api goes by
// what the browser says about where a request comes from. The page's own requests get
// through, and so does a client that is no browser and says nothing.
func TestARequestFromAnotherSiteIsRefused(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
	defer api.Close()
	host := strings.TrimPrefix(api.URL, "http://")

	for name, tc := range map[string]struct {
		header, value string
		status        int
… (cut; 50 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/rule_test.go`

<details><summary>Change</summary>

Replaced:

````text
// Told that its rule selects nobody, the model quotes something to get past: "all our users",
````

With:

````text
// Postgres cannot store the character \u0000, and JSON can write it. A reply that holds one is
// asked for again, like any other the database could not take: stored as it is, it would be a
// 500 for the marketer. The reply here has no condition, the shape that ends the loop first.
func TestRuleAsksAgainForAReplyThatCannotBeStored(t *testing.T) {
	model := &llm.Scripted{Replies: []llm.Reply{
		{Text: `{"conditions":[],"unmapped":["premium\u0000 members"]}`},
		{Text: `{"conditions":[{"field":"city","op":"eq","value":"Ankara"}],"unmapped":[]}`},
	}}
	rule, err := llm.Rule(context.Background(), model, "a brief", segment.Values{"city": {"Ankara"}})
	if err != nil || len(rule.Conditions) != 1 {
		t.Fatalf("want the second reply's rule, got %+v, %v", rule, err)
	}
… (cut; 18 lines in total)
````

</details>

**Bash**: Read the neighbouring copy test to match its style

````bash
grep -n '^func Test' internal/llm/content_test.go; awk '/^func TestContentRetriesWithTheValidatorsMessage/,/^}/' internal/llm/content_test.go
````

<details><summary>Result (33 lines)</summary>

````text
61:func TestContentAcceptsValidCopyAndReportsItsDraft(t *testing.T) {
84:func TestContentWithoutANoteLeavesTheSavedCopyOut(t *testing.T) {
96:func TestContentRetriesWithTheValidatorsMessage(t *testing.T) {
126:func TestContentFailsAfterThreeRefusedReplies(t *testing.T) {
148:func TestContentRetriesACutOffReplyWithMoreTokens(t *testing.T) {
165:func TestDemoMessageScenariosThroughTheLoop(t *testing.T) {
func TestContentRetriesWithTheValidatorsMessage(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{{Text: copyTooLong}, {Text: copyValid}}}
	got, events, err := trace(t, c)
	if err != nil || got.SMS != "Selam {{first_name}}!" {
		t.Fatalf("got %+v, %v", got, err)
	}
	want := []string{
		"attempt 1", "draft 1 sms", "draft 1 email_subject", "draft 1 email_body", "rejected 1 sms:too_long",
		"attempt 2", "draft 2 sms", "draft 2 email_subject", "draft 2 email_body",
	}
	if !slices.Equal(events, want) {
		t.Errorf("events %q, want %q", events, want)
	}
	var refused content.Content
	refused.SMS = "{{first_name}}" + strings.Repeat("a", 157)
	refused.EmailSubject, refused.EmailBody = "Sepetin seni bekliyor", "Merhaba"
	problems := content.Validate(refused, "Ayşe")
	if len(problems) != 1 || len(c.ContentRequests) != 2 {
		t.Fatalf("%d problems and %d calls, want 1 and 2", len(problems), len(c.ContentRequests))
	}
	if r := c.ContentRequests[1]; r.Rejected != copyTooLong || !slices.Equal(r.Feedback, []string{problems[0].Message}) || r.Note != "Shorter" {
		t.Errorf("the second request: rejected %.30q, feedback %q, note %q", r.Rejected, r.Feedback, r.Note)
	}
	if r := c.ContentRequests[1]; r.Current == nil || *r.Current != saved {
… (cut; 33 lines in total)
````

</details>

Writing the third failing test (a copy reply with a NUL), then I run all three to see them red before fixing.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/content_test.go`

<details><summary>Change</summary>

Replaced:

````text
func TestContentFailsAfterThreeRefusedReplies(t *testing.T) {
````

With:

````text
// As for the rule: copy that holds \u0000 passes content.Validate and cannot be saved.
func TestContentAsksAgainForAReplyThatCannotBeStored(t *testing.T) {
	c := &llm.Scripted{Replies: []llm.Reply{
		{Text: `{"sms":"Selam\u0000 {{first_name}}!","email_subject":"Konu","email_body":"Merhaba"}`},
		{Text: copyValid},
	}}
	got, events, err := trace(t, c)
	if err != nil || got.SMS != "Selam {{first_name}}!" {
		t.Fatalf("want the second reply's copy, got %+v, %v", got, err)
	}
	if !slices.Contains(events, "rejected 1 undecodable") || len(c.ContentRequests) != 2 || len(c.ContentRequests[1].Feedback) != 1 {
		t.Fatalf("want a second call that carries one reason, got events %q and %d calls", events, len(c.ContentRequests))
… (cut; 16 lines in total)
````

</details>

**Bash**: Run the three new tests before the fixes

````bash
gofmt -l internal/ ; gofmt -w internal/httpapi/httpapi_test.go && echo "--- llm (red expected)"; go test -count=1 ./internal/llm/ -run 'CannotBeStored' 2>&1 | tail -15; echo "--- httpapi (red expected)"; TEST_DATABASE_URL="postgres://app:app@192.168.163.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ -run 'TestARequestFromAnotherSiteIsRefused' 2>&1 | tail -20
````

<details><summary>Result (18 lines)</summary>

````text
internal/httpapi/httpapi_test.go
--- llm (red expected)
--- FAIL: TestContentAsksAgainForAReplyThatCannotBeStored (0.00s)
    content_test.go:134: want the second reply's copy, got {SMS:Selam\x00 {{first_name}}! EmailSubject:Konu EmailBody:Merhaba}, <nil>
--- FAIL: TestRuleAsksAgainForAReplyThatCannotBeStored (0.00s)
    rule_test.go:41: want the second reply's rule, got {Conditions:[] Unmapped:[]}, llm: no condition can express ["premium\x00 members"]
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/llm	0.555s
FAIL
--- httpapi (red expected)
--- FAIL: TestARequestFromAnotherSiteIsRefused (0.05s)
    --- FAIL: TestARequestFromAnotherSiteIsRefused/an_older_browser,_another_site (0.00s)
        httpapi_test.go:130: want 403, got 201
    --- FAIL: TestARequestFromAnotherSiteIsRefused/another_site (0.00s)
        httpapi_test.go:130: want 403, got 201
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	0.547s
FAIL
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	mux.HandleFunc("GET /campaigns/{id}/events", s.events)
	return mux
}
````

With:

````text
	mux.HandleFunc("GET /campaigns/{id}/events", s.events)

	// The app has no login, so where a request comes from is the only thing to go by. A page of
	// another site can POST here without the browser asking first, and this refuses it: by
	// Sec-Fetch-Site, or by Origin against Host in a browser that sends no such header.
	sameSite := http.NewCrossOriginProtection()
	sameSite.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusForbidden, "forbidden", "This request came from another site.", nil, nil)
	}))
	return sameSite.Handler(mux)
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/web/nginx.conf`

<details><summary>Change</summary>

Replaced:

````text
        proxy_pass $api;
        # Content chunks
````

With:

````text
        proxy_pass $api;
        # The host the browser asked for, not "api:8080": the api compares it with the Origin
        # of a request to tell the page's own from another site's.
        proxy_set_header Host $http_host;
        # Content chunks
````

</details>

**Bash**: Locate the doc lines that state when a reply is accepted

````bash
python3 - <<'EOF'
print("read only")
EOF
grep -n 'A reply that did not decode into a segment.Rule\|error that is neither such\|Invalid: the reply did not decode\|Message of every problem in Validate\|decode. Feedback holds\|A reply is accepted when its text decodes with\|segment.Validate(rule, allowed) reports no problem\|decodes with encoding/json into a content.Content' internal/llm/rule.go internal/llm/content.go
````

<details><summary>Result (9 lines)</summary>

````text
read only
internal/llm/content.go:33:// decodes with encoding/json into a content.Content and content.Validate reports no problem.
internal/llm/rule.go:28:	//   - A reply that did not decode into a segment.Rule, or into a content.Content: one
internal/llm/rule.go:29:	//     error that is neither such a Problem nor ErrTruncated.
internal/llm/rule.go:59:// A reply is accepted when its text decodes with encoding/json into a segment.Rule and
internal/llm/rule.go:60:// segment.Validate(rule, allowed) reports no problem. Rule then returns that rule with a nil
internal/llm/rule.go:66://   - Invalid: the reply did not decode, or segment.Validate reported problems. When an
internal/llm/rule.go:68://     Message of every problem in Validate's order, or one sentence when the reply did not
internal/llm/rule.go:69://     decode. Feedback holds the reasons of the latest invalid reply only.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
	//   - A reply that did not decode into a segment.Rule, or into a content.Content: one
	//     error that is neither such a Problem nor ErrTruncated.
````

With:

````text
	//   - A reply that did not decode into a segment.Rule, or into a content.Content, or that
	//     cannot be stored (see Rule): one error that is neither such a Problem nor ErrTruncated.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
//   - Invalid: the reply did not decode, or segment.Validate reported problems. When an
//     attempt is left, the next call carries the reply's text in Rejected, and in Feedback the
//     Message of every problem in Validate's order, or one sentence when the reply did not
//     decode. Feedback holds the reasons of the latest invalid reply only.
````

With:

````text
//   - Invalid: the reply did not decode, or segment.Validate reported problems, or a text of
//     its Unmapped holds the character U+0000, which JSON can write and the database cannot
//     store. When an attempt is left, the next call carries the reply's text in Rejected, and
//     in Feedback the Message of every problem in Validate's order, or one sentence when the
//     reply did not decode or cannot be stored. Feedback holds the reasons of the latest
//     invalid reply only.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
				return []error{errors.New("The reply is not the JSON of a rule.")}, nil
			}
			if len(rule.Conditions) == 0
````

With:

````text
				return []error{errors.New("The reply is not the JSON of a rule.")}, nil
			}
			// Before the answer below, which ends the loop. A value of a condition needs no such
			// check: Validate takes only the values the database holds.
			if strings.ContainsRune(strings.Join(rule.Unmapped, ""), 0) {
				return []error{errNUL}, nil
			}
			if len(rule.Conditions) == 0
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
// attempt is what one call of the loop carries from the calls before it.
````

With:

````text
// errNUL is why a reply that holds the character U+0000 is not accepted: saving it would fail.
// A sentence, like a Problem's Message: it is sent back to the model as it is.
var errNUL = errors.New(`The reply holds the character \u0000, which cannot be stored. Write it without.`)

// attempt is what one call of the loop carries from the calls before it.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
	"fmt"
	"time"
````

With:

````text
	"fmt"
	"strings"
	"time"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/content.go`

<details><summary>Change</summary>

Replaced:

````text
				return []error{errors.New("The reply is not the JSON of the three texts.")}, nil
			}
````

With:

````text
				return []error{errors.New("The reply is not the JSON of the three texts.")}, nil
			}
			if strings.ContainsRune(accepted.SMS+accepted.EmailSubject+accepted.EmailBody, 0) {
				return []error{errNUL}, nil
			}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/content.go`

<details><summary>Change</summary>

Replaced:

````text
	"errors"

	"github.com/bercats/smart-campaign-composer/internal/content"
````

With:

````text
	"errors"
	"strings"

	"github.com/bercats/smart-campaign-composer/internal/content"
````

</details>

**Bash**: Show the copy loop's doc lines to reword

````bash
sed -n 29,36p internal/llm/content.go
````

<details><summary>Result (8 lines)</summary>

````text
//
// It is the loop of Rule with the copy in place of the rule: the same attempts, the same
// feedback, and the same answer to a reply that was cut off, to a refusal, to any other error
// and to a ctx that is done. Every call is c.StreamContent with the brief and with note, the
// marketer's wish for this version, which may be empty. A reply is accepted when its text
// decodes with encoding/json into a content.Content and content.Validate reports no problem.
//
// current is the copy as it is saved, or nil when there is none. A note is about that copy,
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/content.go`

<details><summary>Change</summary>

Replaced:

````text
// decodes with encoding/json into a content.Content and content.Validate reports no problem.
//
````

With:

````text
// decodes with encoding/json into a content.Content, content.Validate reports no problem and
// no text holds the character U+0000, which the database cannot store.
//
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// execer is what a pool and a transaction share.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// transition runs one conditional UPDATE (WHERE status = expected), so the database decides a race.
// It returns ErrConflict when no row matched: the campaign is missing or in another status.
func transition(ctx context.Context, db execer, sql string, args ...any) error {
````

With:

````text
// transition runs one conditional UPDATE (WHERE status = expected), so the database decides a race.
// It returns ErrConflict when no row matched: the campaign is missing or in another status.
func transition(ctx context.Context, db *pgxpool.Pool, sql string, args ...any) error {
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
````

With:

````text
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
````

</details>

Fixes 2 to 4 are in; now the restart line and the three comments, then the tests.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/compose.yaml`

<details><summary>Change</summary>

Replaced:

````text
    command: ["worker"]
    environment:
````

With:

````text
    command: ["worker"]
    # Nothing else sends, takes back a dead worker's claims or completes a campaign. A worker
    # that crashed starts again; one that was stopped, which exits 0, stays stopped.
    restart: on-failure
    environment:
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/claude.go`

<details><summary>Change</summary>

Replaced:

````text
// contentPrompt is the first version. Item 7 owns the content call and its limits.
````

With:

````text
// contentPrompt writes the limits out as numbers: they are content.SMSLimit and
// content.SubjectLimit, and content.Validate is what enforces them.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/migrations/00001_init.sql`

<details><summary>Change</summary>

Replaced:

````text
-- The whole data model. Until submission this file is edited in place and the database recreated with `make reset`.
````

With:

````text
-- The whole data model. It was edited in place until submission. A change after that is a new file:
-- goose does not run this one again on a database that has it.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/db/dbtest.go`

<details><summary>Change</summary>

Replaced:

````text
// The first call in a test binary drops the schema and migrates from scratch, because migrations
// are edited in place until submission. Every caller shares one database: tests must not use
````

With:

````text
// The first call in a test binary drops the schema and migrates from scratch, so the tests run
// on the schema of this checkout, whatever an earlier run left. Every caller shares one database: tests must not use
````

</details>

**Bash**: Build, vet and run the touched packages after the fixes

````bash
gofmt -l cmd internal; go build ./... && go vet -tags integration ./... && echo "--- llm"; go test -count=1 ./internal/llm/ 2>&1 | tail -5; echo "--- httpapi + campaign (integration, host)"; TEST_DATABASE_URL="postgres://app:app@192.168.163.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ ./internal/campaign/ 2>&1 | tail -12
````

<details><summary>Result (5 lines)</summary>

````text
--- llm
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.652s
--- httpapi + campaign (integration, host)
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.027s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.804s
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/db/dbtest.go`

<details><summary>Change</summary>

Replaced:

````text
// The first call in a test binary drops the schema and migrates from scratch, so the tests run
// on the schema of this checkout, whatever an earlier run left. Every caller shares one database: tests must not use
// t.Parallel, and `make test` runs packages one at a time (-p 1).
````

With:

````text
// The first call in a test binary drops the schema and migrates from scratch, so the tests run
// on the schema of this checkout, whatever an earlier run left. Every caller shares one
// database: tests must not use t.Parallel, and `make test` runs packages one at a time (-p 1).
````

</details>

**Bash**: Read the doc places the fixes touch

````bash
sed -n 254,272p docs/API.md; echo "--- PLAN deferred line"; grep -n 'Compose healthchecks' docs/PLAN.md; echo "--- DECISIONS rows 38-39 full + end of table"; sed -n 60,62p DECISIONS.md; echo "--- CLAUDE status"; grep -n 'serve `/metrics`' CLAUDE.md | cut -c1-80; echo "--- decision 20 compose topology (evidence part)"; sed -n 500,546p DECISIONS.md | cut -c1-260
````

<details><summary>Result (74 lines)</summary>

````text
## Endpoints

| Method and path | Purpose |
|---|---|
| `GET /health` | Liveness, LLM mode, demo scenarios |
| `GET /metrics` | Prometheus metrics, for an operator; not proxied to the browser |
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
--- PLAN deferred line
799:- Compose healthchecks for the api and the worker. Their `/health` answers 503 without the database, and nothing restarts them on it.
--- DECISIONS rows 38-39 full + end of table
| 38 | What the worker's stubs decided | A reaped row is tried again whatever its attempts. Completion is a sweep once a second. A cancel stops claiming and finishes what was claimed. An attempt is exactly one request. A claim is half a second of sending. The worker has no settings in env. | Only another attempt with the same key can find out whether a lost attempt was delivered. Two attempts that end the last two messages at one moment do not see each other's write, so neither would complete the campaign; `TestCompleteNeedsEveryMessageFinal` covers the sweep. A request cut short is one whose outcome nobody knows, and half a second of sending plus one timeout fits the ten seconds Docker gives: `docker compose stop worker` took 0.23 s when idle and exited 0, and `TestACancelFinishesWhatWasClaimedAndLeavesTheRest` sees no row left `sending` and as many requests as rows sent. The human approved these among eleven points before the spec tests were written (decision 22). Nothing needed the rate, the attempts or the timeouts to change without a rebuild. |
| 39 | What the delivery counts, and the metrics | A retry that is with the worker counts as Retrying: in `delivery` such a row is under `retry`, not `sending`. "Finishing up" is `sending` with nothing Waiting. A snapshot that fails is skipped and the stream stays open. The counters live where the event happens, the 
… (cut; 74 lines in total)
````

</details>

**Bash**: Start this worktree's stack on port 8018

````bash
docker compose up --build -d 2>&1 | tail -8; curl -s --retry 40 --retry-delay 1 --retry-all-errors -o /dev/null -w 'health %{http_code}\n' http://localhost:8018/api/health; docker compose ps --format '{{.Service}} {{.State}} {{.Ports}}'
````

<details><summary>Result (15 lines)</summary>

````text
Container ponytail-audit-findings-b93c40-setup-1 Exited 
 Container ponytail-audit-findings-b93c40-setup-1 Exited 
 Container ponytail-audit-findings-b93c40-worker-1 Starting 
 Container ponytail-audit-findings-b93c40-api-1 Starting 
 Container ponytail-audit-findings-b93c40-worker-1 Started 
 Container ponytail-audit-findings-b93c40-api-1 Started 
 Container ponytail-audit-findings-b93c40-web-1 Starting 
 Container ponytail-audit-findings-b93c40-web-1 Started 
health 200
api running 
db running 5432/tcp
mockprovider running 
test-db running 5432/tcp
web running 127.0.0.1:8018->80/tcp
worker running
````

</details>

The stack is up on port 8018 with the fixes; now checking them through nginx with curl, then in the browser.

**Bash**: Send same-site and cross-site requests through nginx

````bash
u=http://localhost:8018/api/campaigns; post() { curl -s -o /tmp/claude-probe.out -w "%{http_code}" -X POST -H 'Content-Type: text/plain' "$@" -d '{"brief":"audit probe: delete me"}' $u; }; S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad; cd "$S"; post() { curl -s -o "$S/probe.out" -w "%{http_code}" -X POST -H 'Content-Type: text/plain' "$@" -d '{"brief":"audit probe: delete me"}' $u; }
echo "another site (Sec-Fetch-Site):      $(post -H 'Sec-Fetch-Site: cross-site')  $(cat $S/probe.out | cut -c1-120)"
echo "another site (Origin only):         $(post -H 'Origin: https://evil.example')"
echo "the page, older browser (Origin):   $(post -H 'Origin: http://localhost:8018')"
echo "the page (Sec-Fetch-Site):          $(post -H 'Sec-Fetch-Site: same-origin')"
echo "no browser (curl):                  $(post)"
echo "another site, GET:                  $(curl -s -o /dev/null -w '%{http_code}' -H 'Sec-Fetch-Site: cross-site' $u)"
echo "campaigns now: $(curl -s $u | python3 -c 'import sys,json; print([c["id"] for c in json.load(sys.stdin)])')"
````

<details><summary>Result (8 lines)</summary>

````text
another site (Sec-Fetch-Site):      403  {"campaign":null,"error":{"code":"forbidden","message":"This request came from another site.","problems":[]}}
another site (Origin only):         403
the page, older browser (Origin):   201
the page (Sec-Fetch-Site):          201
no browser (curl):                  201
another site, GET:                  200
campaigns now: [3, 2, 1]
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8018/"}}, {"name": "find", "input": {"query": "brief"}}, {"name": "find", "input": {"query": "Find audience"}}, {"name": "find", "`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_13", "action_summary": "Fills the brief box with the İstanbul cart reminder example"}}, {"name": "computer", "input": {"`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_69", "action_summary": "Starts writing the messages for campaign 4"}}, {"name": "computer", "input": {"action": "wait", `

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_99", "action_summary": "Opens the approval dialog for campaign 4"}}, {"name": "computer", "input": {"action": "wait", "`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_117", "action_summary": "Approves campaign 4: queues 781 messages to the mock provider on this test stack"}}, {"name": "`

The page's own requests all pass in the browser (campaign 4 ran to Completed, 771 of 781 sent). Now checking that a crashed worker comes back.

**Bash**: Crash the worker from inside and see whether Compose starts it again

````bash
w=$(docker compose ps -q worker); echo "before: restarts=$(docker inspect -f '{{.RestartCount}}' $w) started=$(docker inspect -f '{{.State.StartedAt}}' $w)"; docker compose exec -T worker kill -QUIT 1; curl -s --retry 15 --retry-delay 1 --retry-all-errors -o /dev/null http://localhost:8018/api/health; docker compose exec -T worker wget -qO- --tries=10 --retry-connrefused --waitretry=1 http://localhost:8081/health 2>&1 | head -2; echo; echo "after:  restarts=$(docker inspect -f '{{.RestartCount}}' $w) exit=$(docker inspect -f '{{.State.ExitCode}}' $w) state=$(docker inspect -f '{{.State.Status}}' $w) started=$(docker inspect -f '{{.State.StartedAt}}' $w)"; echo "--- a stopped worker stays stopped"; docker compose stop worker 2>&1 | tail -1; echo "state=$(docker inspect -f '{{.State.Status}} exit={{.State.ExitCode}} restarts={{.RestartCount}}' $w)"; docker compose start worker 2>&1 | tail -1
````

<details><summary>Result (8 lines)</summary>

````text
before: restarts=0 started=2026-12-04T09:05:10.014688518Z
Error response from daemon: Container c95a64693f4836abde186aced66cb71ea74d20c0789fb0acb5b839babfb70efd is restarting, wait until the container is running

after:  restarts=1 exit=0 state=running started=2026-12-04T09:06:37.715480643Z
--- a stopped worker stays stopped
 Container ponytail-audit-findings-b93c40-worker-1 Stopped 
state=exited exit=0 restarts=1
 Container ponytail-audit-findings-b93c40-worker-1 Started
````

</details>

**Bash**: Check the eval records for the character and locate doc anchors

````bash
echo "replies in docs/evals with the escape: $(grep -c 'u0000' docs/evals/*.jsonl | awk -F: '{s+=$2} END {print s}') in $(cat docs/evals/*.jsonl | wc -l | tr -d ' ') lines"; sed -n 796,800p docs/PLAN.md | cut -c1-200; grep -n 'From item 12' docs/PLAN.md; sed -n 33,34p DECISIONS.md | cut -c1-200; grep -n 'sixteen decisions\|thirty\|twenty' DECISIONS.md | head -5 | cut -c1-200
````

<details><summary>Result (14 lines)</summary>

````text
replies in docs/evals with the escape: 0 in 704 lines
- A throughput chart on the dashboard.
- A hint on the dashboard when the worker is not running.
- Something that scrapes the metrics. `/metrics` is served by the api and the worker, and Compose has no Prometheus or Grafana. A counter's series appears with its first event.
- Compose healthchecks for the api and the worker. Their `/health` answers 503 without the database, and nothing restarts them on it.
- Time to the first token of the copy as a metric. The LLM latency is the whole call.
695:**From item 12.**
750:**From item 12.** The tour should show the metrics and the health checks, which the case lists: the three `docker compose exec … wget` lines of `docs/API.md`, "Health and metrics for an operator", and `curl -i localhost:8080/api/health` before and after `docker compose stop db`. The diagrams need nothing from item 12.
## Smaller decisions

3:Why the system is built the way it is. The two tables are the short version: every decision, the choice, and the reason in one line. The sixteen decisions in the first table shaped the system. Each 
43:| 17 | Live updates and streaming transport | Generation is a POST read as a fetch stream of newline-delimited JSON, one event per line. The dashboard is an `EventSource` fed by one aggregate query
394:**Status:** built (items 9 and 11). **Evidence.** The first row: twenty concurrent approvals leave one row for each (user, channel) and one `approved_at` (`TestApprovalTwentyAtOnceQueueOneSetOfMes
619:- **Tests.** `web/src/delivery.test.ts` holds the phase, the time left, the parts of a bar and the failure lines in 6 tests; `web/src/format.test.ts` gained 2 for lengths of time and times of day;
````

</details>

Now the docs: the contract, three decision rows, the plan's notes and the status line.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- **Every action answers with the campaign.** A successful action returns the whole campaign as it is afterwards, so the page never has to guess the next state.
````

With:

````text
- **Every action answers with the campaign.** A successful action returns the whole campaign as it is afterwards, so the page never has to guess the next state.
- **This site only.** The app has no login. A `POST` or `PUT` that a browser marks as coming from another site is answered 403: by `Sec-Fetch-Site`, or by `Origin` against `Host` in a browser that sends no such header. A `GET` is not checked, and neither is a client that is no browser and sends neither header.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| 400 | The request could not be read: malformed JSON, body too large. | `error` |
| 404 | No such campaign. | `error` |
````

With:

````text
| 400 | The request could not be read: malformed JSON, body too large. | `error` |
| 403 | The request came from another site. | `error` |
| 404 | No such campaign. | `error` |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| `not_found` | 404 | No such campaign, or no content to preview. |
````

With:

````text
| `forbidden` | 403 | A `POST` or `PUT` from another site. See "This site only" above. |
| `not_found` | 404 | No such campaign, or no content to preview. |
````

</details>

**Bash**: Find where the contract describes an invalid reply

````bash
grep -n 'did not decode\|invalid_reply\|NUL\|u0000' docs/API.md | cut -c1-240; echo ---; sed -n 61,62p DECISIONS.md | cut -c1-60; awk 'NR==62' DECISIONS.md | wc -c
````

<details><summary>Result (7 lines)</summary>

````text
53:| `bad_request` | 400 | Malformed JSON, body too large, or a brief or a saved text that holds a NUL character. |
91:| `invalid_reply` | `null` | Claude's reply was not the JSON that was asked for. Structured outputs rule this out for a complete reply, so it is a safeguard. |
402:- **400** `bad_request` when a text holds a NUL character.
---
| 39 | What the delivery counts, and the metrics | A retry t

       1
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| `invalid_reply` | `null` | Claude's reply was not the JSON that was asked for. Structured outputs rule this out for a complete reply, so it is a safeguard. |
````

With:

````text
| `invalid_reply` | `null` | Claude's reply was not the JSON that was asked for, or it holds a NUL character, which cannot be stored. Structured outputs rule the first out for a complete reply, so it is a safeguard. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Not built: a scraper, Compose healthchecks for the api and the worker, time to the first token. |
````

With:

````text
Not built: a scraper, Compose healthchecks for the api and the worker, time to the first token. |
| 40 | Requests from another site | The api refuses a `POST` or `PUT` that a browser marks as coming from another site, with 403 `forbidden` in the error envelope. It is `http.CrossOriginProtection` of the standard library: by `Sec-Fetch-Site`, or by `Origin` against `Host` in a browser without that header. nginx passes the browser's `Host` on. A `GET` and a client that is no browser are not checked. | Found by the `/ponytail-audit` before item 18. The app has no login and listens on this machine only (decision 20), but a page of another site that is open in the same browser could still POST to it: a `text/plain` body needs no preflight, and the api read it as JSON. Red: `
… (cut; 4 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Compose healthchecks for the api and the worker. Their `/health` answers 503 without the database, and nothing restarts them on it.
````

With:

````text
- Compose healthchecks for the api and the worker. Their `/health` answers 503 without the database, and nothing restarts them on it. A worker that crashes is started again (`restart: on-failure`, decision 42); the api is not.
- DNS rebinding. The api refuses a `POST` or `PUT` from another site (decision 40), but not one from a site whose name was made to point at this machine: the browser calls that same-origin. A list of allowed `Host` names would stop it.
- Four small things the audit before item 18 named and left. The database ping behind `/health` is written twice, in the api and in the worker. `SHOW_COUNT_AT` is repeated in two components. The worker's HTTP client keeps two idle connections to the provider, Go's default, and opens new ones beyond that. CI runs twice for a push to a 
… (cut; 3 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**From item 12.** The tour should show the metrics and the health checks, which the case lists:
````

With:

````text
**From the audit before this item.** `/ponytail-audit` ran on the whole repo. It found no bug in sending, consent or the rule, and six other things. The first is this item's README, which still describes the walking skeleton. The other five were fixed before this item started: the api refuses a request from another site, a reply with a NUL character is asked for again, a crashed worker starts again (decisions 40 to 42), an interface with one user is gone from `internal/campaign`, and three comments no longer speak of a time before submission. The tour can show the first: `curl -i -X POST -H 'Sec-Fetch-Site: cross-site' -d '{"brief":"x"}' localhost:8080/api/campaigns` answers 403. The commit hashes in decisions 40 to 42 are still to fill.

**From item 12.** The tour should show the metrics 
… (cut; 3 lines in total)
````

</details>

**Bash**: Find the status sentence to extend

````bash
grep -o 'their `/health` answers 503 without the database (item 12)\. [^.]*\.' CLAUDE.md
````

<details><summary>Result (1 lines)</summary>

````text
their `/health` answers 503 without the database (item 12). The email layout is the handoff's (item 15).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The marketer's text has been refused for it with a 400 since items 3 and 7. Claude's was not:
````

With:

````text
The marketer's text is refused for it with a 400, the brief and the edited copy alike. Claude's was not:
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The check sits in the loop and not in `content.Validate`, whose spec is locked and which the marketer's path already guards before it. Commit: to fill. |
````

With:

````text
The check sits in the loop, next to the one for a reply that did not decode, and not in `content.Validate`: the marketer's path refuses the character before it validates. Commit: to fill. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
their `/health` answers 503 without the database (item 12). The email layout
````

With:

````text
their `/health` answers 503 without the database (item 12). The api refuses a `POST` or `PUT` that a browser marks as coming from another site with 403, and Compose starts a crashed worker again (the audit before item 18). The email layout
````

</details>

**Bash**: Run the full test suite after the fixes

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad && make test > "$S/make-test-after.log" 2>&1; echo "exit=$?" >> "$S/make-test-after.log"
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: byzp7zhp5. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tasks/byzp7zhp5.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Review the whole change

````bash
LC_ALL=C git status --short; LC_ALL=C git diff --stat | tail -16; echo "--- code diff (no tests, no docs)"; LC_ALL=C git diff -- internal/httpapi/httpapi.go internal/llm/rule.go internal/llm/content.go internal/campaign/campaign.go compose.yaml web/nginx.conf internal/llm/claude.go migrations internal/db/dbtest.go | grep '^[+-]' | grep -v '^+++\|^---'
````

<details><summary>Result (99 lines)</summary>

````text
M CLAUDE.md
 M DECISIONS.md
 M compose.yaml
 M docs/API.md
 M docs/PLAN.md
 M internal/campaign/campaign.go
 M internal/db/dbtest.go
 M internal/httpapi/httpapi.go
 M internal/httpapi/httpapi_test.go
 M internal/llm/claude.go
 M internal/llm/content.go
 M internal/llm/content_test.go
 M internal/llm/rule.go
 M internal/llm/rule_test.go
 M migrations/00001_init.sql
 M web/nginx.conf
 DECISIONS.md                     |  3 +++
 compose.yaml                     |  3 +++
 docs/API.md                      |  5 +++-
 docs/PLAN.md                     |  6 ++++-
 internal/campaign/campaign.go    |  8 +------
 internal/db/dbtest.go            |  6 ++---
 internal/httpapi/httpapi.go      | 10 +++++++-
 internal/httpapi/httpapi_test.go | 49 ++++++++++++++++++++++++++++++++++++++++
 internal/llm/claude.go           |  3 ++-
 internal/llm/content.go          |  7 +++++-
 internal/llm/content_test.go     | 15 ++++++++++++
 internal/llm/rule.go             | 24 +++++++++++++++-----
 internal/llm/rule_test.go        | 17 ++++++++++++++
 migrations/00001_init.sql        |  3 ++-
… (cut; 99 lines in total)
````

</details>

**Bash**: Check formatting, the new table rows and the nginx config in the running container

````bash
gofmt -l cmd internal; echo "gofmt clean: $?"; grep -c '^| 4[0-2] |' DECISIONS.md; awk -F'|' '/^\| 4[0-2] \|/ {print NF-2 " cells in row " $2}' DECISIONS.md; docker compose exec -T web nginx -t 2>&1 | tail -2
````

<details><summary>Result (7 lines)</summary>

````text
gofmt clean: 0
3
4 cells in row  40 
4 cells in row  41 
4 cells in row  42 
nginx: the configuration file /etc/nginx/nginx.conf syntax is ok
nginx: configuration file /etc/nginx/nginx.conf test is successful
````

</details>

All five fixes are in and checked on a live stack; the full `make test` is still running, and I'll report as soon as it finishes.

## Prompt 3 (04 Dec 09:09 UTC)

<task-notification>
<task-id>byzp7zhp5</task-id>
<tool-use-id>toolu_01GvhKR5RxRLGQ3LRQBJhqsk</tool-use-id>
<output-file>/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tasks/byzp7zhp5.output</output-file>
<status>completed</status>
<summary>Background command "Run the full test suite after the fixes" completed (exit code 0)</summary>
</task-notification>

### Claude

**Bash**: Read the result of the full test run

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad; grep -a -E '^(ok|FAIL|---|exit=|panic)|: OK$|: FAILED|not locked yet' "$S/make-test-after.log" | cut -c1-140; grep -a -E 'Test Files|Tests ' "$S/make-test-after.log" | sed 's/\x1b\[[0-9;]*m//g'
````

<details><summary>Result (23 lines)</summary>

````text
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.011s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.418s
ok  	github.com/bercats/smart-campaign-composer/cmd/worker	0.028s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.334s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.026s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	3.252s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.032s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.487s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.054s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.170s
exit=0
 Test Files  5 passed (5)
      Tests  22 passed (22)
````

</details>

**Bash**: Stop this worktree's test stack and drop the database it created

````bash
docker volume ls --format '{{.Name}}' | grep -i ponytail-audit; docker compose --profile test down --volumes 2>&1 | tail -3; echo "left: $(docker compose --profile test ps -aq | wc -l | tr -d ' ') containers, $(docker volume ls -q | grep -c ponytail-audit) volumes"; LC_ALL=C git status --short | wc -l
````

<details><summary>Result (6 lines)</summary>

````text
ponytail-audit-findings-b93c40_dbdata
 Network ponytail-audit-findings-b93c40_default Removing 
 Volume ponytail-audit-findings-b93c40_dbdata Removed 
 Network ponytail-audit-findings-b93c40_default Removed 
left: 0 containers, 0 volumes
      16
````

</details>

Findings 2 to 6 are fixed and `make test` is green: every Go package ok, Vitest 22 passed, the nine locked spec tests unchanged. Nothing is committed.

| # | Fix | How it was checked |
|---|---|---|
| 2 | The api answers 403 `forbidden` to a `POST` or `PUT` that a browser marks as coming from another site. nginx now passes the browser's `Host` on. | New test, red first ("want 403, got 201"), then green. Through nginx on a live stack: 403 for a cross-site request, 201 for the page and for curl. In the browser the whole flow ran from brief to Completed. |
| 3 | A reply from Claude that holds a NUL character is asked for again, for the rule and for the copy. | Two new tests, red first. Postgres itself confirmed it refuses that character in `jsonb`. |
| 4 | The `execer` interface is gone; `transition` takes the pool. | Builds, tests pass. |
| 5 | `restart: on-failure` on the worker only. | I crashed the worker inside its container and Compose started it again. A stopped worker stays stopped. |
| 6 | The three comments are reworded. | Read only. |

Two things differ from what the audit proposed:
- **The 403 uses the error envelope.** The contract says every error does, so the fix is about 8 lines, not 2.
- **The api has no restart policy.** It stops on purpose on a wrong `LLM_PROVIDER`, and a restart would loop on that error.

Docs changed in the same pass:
- `docs/API.md` has the 403 and the wider `invalid_reply`.
- `DECISIONS.md` has rows 40 to 42 with the evidence. Their commit hashes say "to fill".
- `docs/PLAN.md` has a note for item 18 and three new lines on the deferred list: the worker restart, DNS rebinding (which the 403 does not stop), and the four small things the audit left out.
- `CLAUDE.md` has one sentence in the status.

For the checks I ran this worktree's stack on port 8018, through an untracked `compose.override.yaml`. The stack and its database are removed again; the override file stays, so a later `make up` here keeps off 8080.

Not done: `/ponytail-review` has not run, since the session is not at its end. The cross-site check was driven in Chromium only.

Should I commit these fixes?

## Prompt 4 (04 Dec 09:11 UTC)

Run /ponytail-review on these changes first, fix what it says should
be fixed. Then commit, export, merge to main,
push.

### Claude

**Skill** `ponytail:ponytail-review`

**Plan**

- [ ] Review the uncommitted changes
- [ ] Fix what the review says
- [ ] Run make test
- [ ] Commit the code, then the docs
- [ ] Export the session and commit it
- [ ] Merge into main and push

**Bash**: Re-read the new tests and check two doc claims

````bash
LC_ALL=C git diff -- internal/httpapi/httpapi_test.go internal/llm/rule_test.go internal/llm/content_test.go | grep '^[+-]' | grep -v '^+++\|^---' | cut -c1-200; echo "--- other lists of error codes"; grep -rn 'bad_request\|wrong_status' --include='*.md' --include='*.ts' --include='*.vue' docs web/src CLAUDE.md README.md 2>/dev/null | grep -v 'docs/API.md\|docs/PLAN.md' | cut -c1-160 | head; echo "--- what one eval line is"; head -c 400 docs/evals/default.jsonl; echo; echo "lines with a reply field: $(cat docs/evals/*.jsonl | grep -c '"reply"\|"Reply"\|"text"\|"Text"')"; python3 - <<'EOF'
import json,glob
n=0;keys=set()
for f in glob.glob('docs/evals/*.jsonl'):
    for line in open(f):
        d=json.loads(line); n+=1; keys|=set(d)
print(n, sorted(keys))
EOF
````

<details><summary>Result (88 lines)</summary>

````text
+// The app has no login, and a page of another site can send a POST the browser asks no
+// permission for: text/plain, which the api reads as JSON all the same. So the api goes by
+// what the browser says about where a request comes from. The page's own requests get
+// through, and so does a client that is no browser and says nothing.
+func TestARequestFromAnotherSiteIsRefused(t *testing.T) {
+	api := httptest.NewServer(httpapi.New(db.Open(t), demo))
+	defer api.Close()
+	host := strings.TrimPrefix(api.URL, "http://")
+
+	for name, tc := range map[string]struct {
+		header, value string
+		status        int
+	}{
+		"another site":                   {"Sec-Fetch-Site", "cross-site", http.StatusForbidden},
+		"the page itself":                {"Sec-Fetch-Site", "same-origin", http.StatusCreated},
+		"no browser":                     {"", "", http.StatusCreated},
+		"an older browser, another site": {"Origin", "https://evil.example", http.StatusForbidden},
+		"an older browser, the page":     {"Origin", "http://" + host, http.StatusCreated},
+		"another site, reading":          {"Sec-Fetch-Site", "cross-site", http.StatusOK},
+	} {
+		t.Run(name, func(t *testing.T) {
+			method, path, body := "POST", "/campaigns", `{"brief": "a brief"}`
+			if tc.status == http.StatusOK {
+				method, path, body = "GET", "/campaigns", "" // a read changes nothing, and the browser keeps its answer from the other site
+			}
+			req, _ := http.NewRequest(method, api.URL+path, strings.NewReader(body))
+			req.Header.Set("Content-Type", "text/plain")
+			if tc.header != "" {
+				req.Header.Set(tc.header, tc.value)
+			}
… (cut; 88 lines in total)
````

</details>

**Review of the uncommitted changes** (load assumed: one marketer, one worker, as before)

**What this change does:** The api now refuses a write that a browser marks as coming from another site. Claude's reply is asked for again when it holds a character the database cannot store. A crashed worker restarts, one unused interface is gone, and three comments and four docs are updated.

I found no bug in the code. The three "should fix" items are sentences I wrote that say more than I measured.

**Should fix**

1. **A decision cites replies that are not replies** (`DECISIONS.md`, row 41)
   - **What this is:** The evidence that no real reply ever held the NUL character.
   - **Problem:** It says "the 704 recorded replies". The files hold 704 trials, each with the copy or rule that was accepted, not every raw reply.
   - **Fix:** Say "704 recorded trials hold none in their copy or rule".
   - **If we skip it:** A reviewer who opens `docs/evals/` finds the claim does not match the files.

2. **A decision states an exit code I did not measure** (`DECISIONS.md`, row 42)
   - **What this is:** The evidence for the worker restart.
   - **Problem:** It says a Go program "exits 2" on `kill -QUIT`. I saw the restart count go to 1, not the code.
   - **Fix:** Say "exits with an error", which the restart itself proves.
   - **If we skip it:** One number in the evidence is from memory, against the file's own rule.

3. **"Values the database holds" is not what the validator allows** (`internal/llm/rule.go`, the new comment; `DECISIONS.md`, row 41)
   - **What this is:** The reason a condition's value needs no NUL check.
   - **Problem:** The allowed values are the database's plus the 81 provinces. The conclusion holds; the reason given is wrong.
   - **Fix:** Say "only the allowed values".
   - **If we skip it:** A reader who knows the province list doubts the check.

**Nice to have**

4. **The new test picks GET by the status it expects** (`internal/httpapi/httpapi_test.go`, `TestARequestFromAnotherSiteIsRefused`)
   - **What this is:** One table drives six requests.
   - **Problem:** A row that expects 200 silently becomes a GET. A reader has to decode that.
   - **Fix:** Give the table a `method` column.
   - **If we skip it:** Nothing breaks; the next row someone adds may surprise them.

**Verdict:** fix 1 to 3, then ship. I am fixing 4 as well, since it is my own test and three lines.

**Not checked:** the nginx `Host` line has no automated test; it was checked by hand through the running stack.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The 704 recorded replies of `docs/evals/` hold none, so this is a safeguard, like `invalid_reply`.
````

With:

````text
The 704 recorded trials of `docs/evals/` hold none in their copy or rule, so this is a safeguard, like `invalid_reply`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
`kill -QUIT 1` inside the container, on which a Go program exits 2, and the container was `running` again with `RestartCount` 1;
````

With:

````text
`kill -QUIT 1` inside the container, which ends a Go program with an error, and the container was `running` again with `RestartCount` 1;
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
A condition's value needs no check, because the validator takes only values the database holds. |
````

With:

````text
A condition's value needs no check, because the validator takes only the allowed values. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/llm/rule.go`

<details><summary>Change</summary>

Replaced:

````text
			// check: Validate takes only the values the database holds.
````

With:

````text
			// check: Validate takes only the allowed values.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	for name, tc := range map[string]struct {
		header, value string
		status        int
	}{
		"another site":                   {"Sec-Fetch-Site", "cross-site", http.StatusForbidden},
		"the page itself":                {"Sec-Fetch-Site", "same-origin", http.StatusCreated},
		"no browser":                     {"", "", http.StatusCreated},
		"an older browser, another site": {"Origin", "https://evil.example", http.StatusForbidden},
		"an older browser, the page":     {"Origin", "http://" + host, http.StatusCreated},
		"another site, reading":          {"Sec-Fetch-Site", "cross-site", http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
… (cut; 17 lines in total)
````

With:

````text
	for name, tc := range map[string]struct {
		method, header, value string
		status                int
	}{
		"another site":                   {"POST", "Sec-Fetch-Site", "cross-site", http.StatusForbidden},
		"the page itself":                {"POST", "Sec-Fetch-Site", "same-origin", http.StatusCreated},
		"no browser":                     {"POST", "", "", http.StatusCreated},
		"an older browser, another site": {"POST", "Origin", "https://evil.example", http.StatusForbidden},
		"an older browser, the page":     {"POST", "Origin", "http://" + host, http.StatusCreated},
		// A read changes nothing, and the browser keeps its answer from the other site.
		"another site, reading": {"GET", "Sec-Fetch-Site", "cross-site", http.StatusOK},
	} {
… (cut; 14 lines in total)
````

</details>

**Bash**: Run the full test suite on the reviewed change

````bash
gofmt -l cmd internal; go vet -tags integration ./internal/httpapi/ && S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad && make test > "$S/make-test-final.log" 2>&1; echo "exit=$?" >> "$S/make-test-final.log"
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: b4kvxu3r1. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tasks/b4kvxu3r1.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Read the notes on merging to main and exporting a session

````bash
M=~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory; sed -n 1,60p $M/parallel-sessions-land-on-main.md; echo "=========="; sed -n 1,80p $M/export-the-session-yourself.md
````

<details><summary>Result (37 lines)</summary>

````text
---
name: parallel-sessions-land-on-main
description: The user runs several Claude sessions on this repo at once and each merges to main; check main before building shared tooling and right before merging
metadata:
  node_type: memory
  type: project
  originSessionId: a1a21bb9-d901-413d-8304-77cb67d2833b
  modified: 2026-12-02T10:45:54.109Z
---

On 2026-11-29 two sessions each wrote a session-export script in the same minute. The planning session merged `ai-sessions/render.py` to `main` while the tooling session committed `ai-sessions/to_markdown.py` on its own branch. The fast-forward was refused and the second script was not merged.

**Why:** the user runs sessions in parallel (the backend and design tracks in `docs/PLAN.md` are planned the same way), and each session merges to `main` when it ends.

**How to apply (my interpretation, not a user instruction):** before writing shared tooling or shared doc lines, run `git log main` and look for the same thing from another session. Merge to `main` only with `--ff-only`, and look at `main` again right before merging. If another session's work overlaps, do not merge a duplicate: tell the user and recommend one.

**When main has moved** (2026-12-02, work item 11, while items 14 and 15 landed): merge `main` into the branch, do not rebase. `DECISIONS.md` cites the stub, red and green commit hashes as evidence, and a rebase would change them. Then fast-forward: `LC_ALL=C git -C <main checkout> merge --ff-only <branch>`; main's history already has merge commits. The conflicts were in the shared doc lines: the status paragraph of `CLAUDE.md`, adjacent rows of the smaller-decisions table, and the differences table of `docs/API.md`. Those table rows are single lines of over a thousand characters, too long to resolve by hand through Edit. What worked: abort the merge, put my edits to those lines back to main's text with small Edits, amend my last unpushed docs commit, merge cleanly, then re-apply my sentences in a commit after the merge. See [[file-edits-go-through-edit-and-write]] and [[git-speaks-turkish-here]].
==========
---
name: export-the-session-yourself
description: "The end-of-session export to ai-sessions/ needs no zip from the user; export_transcript(\"self\") writes it to ~/Downloads"
metadata:
  node_type: memory
  type: reference
  originSessionId: dee38c37-0b83-4464-b588-08af416d2142
  modified: 2026-12-02T09:04:47.871Z
---

The session protocol in `docs/PLAN.md` ends with an export to `ai-sessions/
… (cut; 37 lines in total)
````

</details>

**Bash**: Read how the export renderer redacts and how the last page was titled

````bash
sed -n 40,110p ai-sessions/render.py; echo "--- args"; grep -n 'add_argument\|def main\|selftest' ai-sessions/render.py | head -20; echo "--- last page head"; sed -n 1,14p ai-sessions/21-after-testing.md | cut -c1-500; echo "--- last commits"; LC_ALL=C git log --oneline -6; LC_ALL=C git show --stat --format='%s%n%b' 66fae56 | head -12
````

<details><summary>Result (113 lines)</summary>

````text
KEEP_EMAILS = {"noreply@anthropic.com"}  # the commit attribution line, not personal
KEY = re.compile(r"\b(?:sk-ant-[A-Za-z0-9_-]{8,}|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})")
BASH_INPUT = re.compile(
    r"<bash-input>(.*?)</bash-input>\s*<bash-stdout>(.*?)</bash-stdout>\s*<bash-stderr>(.*?)</bash-stderr>", re.S
)


def scrub(text, home=None):
    """Replace this machine's home directory and user name, emails and keys. Returns (text, counts)."""
    home = str(home or Path.home())
    name = home.rsplit("/", 1)[-1]
    counts = {"home paths": text.count(home)}
    text = text.replace(home, "~")
    # shortcut: the user name is replaced as a whole word, which garbles text when the name
    # is an ordinary word (root, max); limit it to paths and listings if that ever happens.
    text, counts["user name"] = re.subn(rf"\b{re.escape(name)}\b", "user", text)
    counts["emails"] = sum(1 for m in EMAIL.findall(text) if m not in KEEP_EMAILS)
    text = EMAIL.sub(lambda m: m.group() if m.group() in KEEP_EMAILS else "[email removed]", text)
    text, counts["keys"] = KEY.subn("[key removed]", text)
    return text, counts


def clean(text):
    return REMINDER.sub("", text or "").strip()


def cut(text, n):
    """The first n characters, without a word that the cut would split: half an address, key or path gets past scrub."""
    return text if len(text) <= n else re.sub(r"[\w.%+@-]+\Z", "", text[:n])

… (cut; 113 lines in total)
````

</details>

**Bash**: Check where main and the remote are before committing

````bash
LC_ALL=C git fetch origin 2>&1 | tail -2; echo "branch base vs main:"; LC_ALL=C git log --oneline -1 main; LC_ALL=C git log --oneline -1 origin/main; LC_ALL=C git merge-base HEAD main | cut -c1-7; echo "ahead/behind main: $(LC_ALL=C git rev-list --left-right --count main...HEAD)"; LC_ALL=C git worktree list | sed "s#$HOME#~#"; echo "main checkout status:"; LC_ALL=C git -C ~/projects/smart-campaign-composer status --short --branch | head -8
````

<details><summary>Result (32 lines)</summary>

````text
branch base vs main:
66fae56 docs: export the after-testing session
66fae56 docs: export the after-testing session
66fae56
ahead/behind main: 0	0
~/projects/smart-campaign-composer                                                      66fae56 [main]
~/projects/smart-campaign-composer/.claude/worktrees/case-study-architecture-2d3d30     c9c6d29 [claude/case-study-architecture-2d3d30]
~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def 38a2150 [claude/concurrent-campaign-content-f67def]
~/projects/smart-campaign-composer/.claude/worktrees/elegant-snyder-eb0f22              38bd62c [claude/elegant-snyder-eb0f22]
~/projects/smart-campaign-composer/.claude/worktrees/messages-page-testing-f6bd56       66fae56 [claude/messages-page-testing-f6bd56]
~/projects/smart-campaign-composer/.claude/worktrees/phantom-rule-unknown-cities-3a716e e7529a5 [claude/phantom-rule-unknown-cities-3a716e]
~/projects/smart-campaign-composer/.claude/worktrees/plan-work-item-4-54ca6e            ca84150 [claude/plan-work-item-4-54ca6e]
~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40     66fae56 [claude/ponytail-audit-findings-b93c40]
~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6       df42329 [claude/ponytail-docs-tooling-ffbec6]
~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959  7f4f40e [claude/product-screens-api-design-8ba959]
~/projects/smart-campaign-composer/.claude/worktrees/regeneration-race-condition-273126 5adaa88 [claude/regeneration-race-condition-273126]
~/projects/smart-campaign-composer/.claude/worktrees/wizardly-joliot-db5f91             3326f77 [claude/project-setup-bb31ea]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7                a147911 [claude/work-item-10-ebe1c7]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f         c0761c9 [claude/work-item-11-docker-b0ce5f]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-12-801af1                8d23700 [claude/work-item-12-801af1]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-13-design-review-93a162  ac2695f [claude/work-item-13-design-review-93a162]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1         6020e4d [claude/work-item-14-docker-f944d1]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2       6a81621 [claude/
… (cut; 32 lines in total)
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`

The review's four points are fixed and the full `make test` is running on that state. When it is green I commit the code, then the docs with the commit hash filled in, then export, merge and push.

## Prompt 5 (04 Dec 09:15 UTC)

<task-notification>
<task-id>b4kvxu3r1</task-id>
<tool-use-id>toolu_01VcTGZP8wFYNzJFDuCBhRMD</tool-use-id>
<output-file>/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/tasks/b4kvxu3r1.output</output-file>
<status>completed</status>
<summary>Background command "Run the full test suite on the reviewed change" completed (exit code 0)</summary>
</task-notification>

### Claude

**Bash**: Read the final test result and the state of the tree

````bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-audit-findings-b93c40/6466b2d8-bb0f-470c-9ebf-8f5b185caefb/scratchpad; grep -a -c ': OK$' "$S/make-test-final.log"; grep -a -E '^(ok|FAIL|---|exit=|panic)|FAILED' "$S/make-test-final.log" | cut -c1-120; grep -a -E 'Test Files|Tests ' "$S/make-test-final.log" | sed 's/\x1b\[[0-9;]*m//g'; cd ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40 && docker compose --profile test ps -aq | wc -l; LC_ALL=C git status --short
````

<details><summary>Result (32 lines)</summary>

````text
9
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.020s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.413s
ok  	github.com/bercats/smart-campaign-composer/cmd/worker	0.026s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.384s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.004s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.028s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	3.194s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.032s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.499s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.055s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.133s
exit=0
 Test Files  5 passed (5)
      Tests  22 passed (22)
       0
 M CLAUDE.md
 M DECISIONS.md
 M compose.yaml
 M docs/API.md
 M docs/PLAN.md
 M internal/campaign/campaign.go
 M internal/db/dbtest.go
 M internal/httpapi/httpapi.go
 M internal/httpapi/httpapi_test.go
 M internal/llm/claude.go
 M internal/llm/content.go
 M internal/llm/content_test.go
 M internal/llm/rule.go
 M internal/llm/rule_test.go
… (cut; 32 lines in total)
````

</details>

**Bash**: Commit the code, tests and contract change

````bash
LC_ALL=C git add compose.yaml docs/API.md internal migrations web/nginx.conf && LC_ALL=C git commit -q -F - <<'EOF'
fix: audit before item 18: requests from another site, a reply with NUL, a crashed worker

The api answers 403 forbidden to a POST or PUT that a browser marks as coming
from another site (http.CrossOriginProtection), and nginx passes the browser's
Host on. A reply of Claude's that holds U+0000, which a jsonb cannot store, is
an invalid attempt and is asked for again, for the rule and for the copy. The
worker has restart: on-failure. The execer interface, which only the pool ever
used, is gone, and three comments no longer speak of a time before submission.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
LC_ALL=C git log --oneline -1; LC_ALL=C git show --stat --format= HEAD | tail -14; LC_ALL=C git status --short
````

<details><summary>Result (18 lines)</summary>

````text
605a8a5 fix: audit before item 18: requests from another site, a reply with NUL, a crashed worker
 compose.yaml                     |  3 +++
 docs/API.md                      |  5 ++++-
 internal/campaign/campaign.go    |  8 +------
 internal/db/dbtest.go            |  6 +++---
 internal/httpapi/httpapi.go      | 10 ++++++++-
 internal/httpapi/httpapi_test.go | 46 ++++++++++++++++++++++++++++++++++++++++
 internal/llm/claude.go           |  3 ++-
 internal/llm/content.go          |  7 +++++-
 internal/llm/content_test.go     | 15 +++++++++++++
 internal/llm/rule.go             | 24 +++++++++++++++------
 internal/llm/rule_test.go        | 17 +++++++++++++++
 migrations/00001_init.sql        |  3 ++-
 web/nginx.conf                   |  3 +++
 13 files changed, 129 insertions(+), 21 deletions(-)
 M CLAUDE.md
 M DECISIONS.md
 M docs/PLAN.md
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Commit: to fill. |
````

With:

````text
Commit `605a8a5`. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
 answers 403. The commit hashes in decisions 40 to 42 are still to fill.
````

With:

````text
 answers 403. The fixes are commit `605a8a5`; `/ponytail-review` ran on them and named three sentences of evidence that said more than was measured, which were corrected before the commit.
````

</details>

**Bash**: Commit the decisions, plan note and status line

````bash
grep -c 'to fill' DECISIONS.md; grep -c '605a8a5' DECISIONS.md docs/PLAN.md; LC_ALL=C git add CLAUDE.md DECISIONS.md docs/PLAN.md && LC_ALL=C git commit -q -F - <<'EOF'
docs: audit before item 18; decisions 40 to 42, a note for item 18, three deferred

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
LC_ALL=C git log --oneline -3; LC_ALL=C git status --short | wc -l
````

<details><summary>Result (7 lines)</summary>

````text
0
DECISIONS.md:3
docs/PLAN.md:1
ab82057 docs: audit before item 18; decisions 40 to 42, a note for item 18, three deferred
605a8a5 fix: audit before item 18: requests from another site, a reply with NUL, a crashed worker
66fae56 docs: export the after-testing session
       0
````

</details>
