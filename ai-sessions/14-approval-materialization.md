# Session 14: Approval and materialization (work item 9)

Work item 9, by the TDD protocol. Stubs for campaign.Approve and campaign.Cancel with the contract in their doc comments, shown to the human with six points they decided beyond the plan and approved before anything else. The spec-writer subagent, which saw no implementation, wrote eight tests through HTTP for the plan's seven entries; all eight failed on their own assertions against the stubs, the human locked them, and they were committed alone. The implementation is one transaction: a conditional UPDATE on status and content_version that sets approved_at, and one INSERT from the compiled rule with pending or skipped by consent. A repeat answers 200, an approval that would send nothing rolls back as audience_empty, the audience of an approved campaign is read from its message rows, and cancel is one conditional UPDATE. The spec tests passed on the first run, so seven guards were broken on purpose and each failed a test. On the running stack twenty approvals at once left 944 rows for 472 people, and a double click on the bare page sent one request.

Claude Code session, 01 Dec 2026 15:56 to 01 Dec 2026 17:44 UTC. Model `claude-fable-5-2`. 3 prompts, 146 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The export was taken before the session's last steps, so the closing report, the merge to main and this file's own commit are not in it. The spec-writer's own transcript is not rendered here; its prompt and its report are. Three things are kept visible: one run of the HTTP tests from the host failed and its output had been cut, so it could not be explained, and about fifty runs of the whole package after it passed, as did fifty more of the concurrency tests; the first guard check used SQL that was not valid, hung for two minutes and proved nothing, and was redone; the approve-against-cancel test mostly ends with the cancel winning, which was measured (the approval won one, two and none of ten rounds in three runs).

---

## Prompt 1 (01 Dec 15:56 UTC)

Let's start work item 9

### Claude

**Plan**

- [ ] Read item 9 and the code it touches
- [ ] Restate scope and propose stubs
- [ ] Get stubs approved
- [ ] Spec tests from spec-writer, red commit
- [ ] Lock spec tests (human)
- [ ] Implement to green
- [ ] Review, make test, docs, export session

**Bash**: Find work item 9 and the section headings in the plan

````bash
grep -n -i -E '^#{1,4} |item 9|\b9\b\.' docs/PLAN.md | head -80
````

<details><summary>Result (28 lines)</summary>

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
144:- The skeleton's status changes, which item 1 could only check by hand: a repeated audience or approve call answers 409 and adds no rows. Item 9 replaces this test with its spec tests.
150:### 3. API contract and design brief
210:### 4. Verification rails: spec-test lock, hook, CI
237:### 5. Segment rule and audience (TDD)
271:### 6. LLM layer and validation loop (TDD)
315:### 7. Content: validator, generation, editing (TDD)
363:### 8. Evals and model defaults
403:### 9. Approval and materialization (TDD)
436:### 10. Mock provider
460:### 11. Worker (TDD)
506:### 12. Dashboard stream, metrics, health
524:### 13. Design handoff review
570:### 14. Frontend: foundation, brief, audience
585:### 15. Frontend: content screen and email layout
607:### 16. Frontend: approval, dashboard, states
618:### 17. Scheduled sending (optional)
628:### 18. Submission (mandatory)
638:## Suggested pace
654:## Deferred and out of scope
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/PLAN.md`

**Bash**: List the campaign, HTTP and migration files and show the spec lock

````bash
ls internal/campaign internal/httpapi internal/db migrations && wc -l internal/campaign/*.go internal/httpapi/*.go && cat spec-tests.lock | head -40
````

<details><summary>Result (35 lines)</summary>

````text
internal/campaign:
audience.go
audience_spec_test.go
campaign.go
content_test.go

internal/db:
db.go
dbtest.go
schema_test.go

internal/httpapi:
content.go
content_test.go
httpapi.go
httpapi_test.go

migrations:
00001_init.sql
migrations.go
     130 internal/campaign/audience.go
     310 internal/campaign/audience_spec_test.go
     247 internal/campaign/campaign.go
     172 internal/campaign/content_test.go
     272 internal/httpapi/content.go
     739 internal/httpapi/content_test.go
     379 internal/httpapi/httpapi.go
     431 internal/httpapi/httpapi_test.go
    2680 total
68945f695bb81287434762ad685b1ebe17848cca2ee7e28e532ef2ac3acc0fb2  internal/campaign/audience_spec_test.go
… (cut; 35 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/audience.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/migrations/00001_init.sql`

**Bash**: Outline the API contract and find its approval, cancel and delivery lines

````bash
wc -l docs/API.md DECISIONS.md && grep -n -E '^#{1,4} ' docs/API.md && grep -n -i -E 'approv|cancel|delivery|audience_empty|materiali' docs/API.md | head -120
````

<details><summary>Result (76 lines)</summary>

````text
464 docs/API.md
     619 DECISIONS.md
    1083 total
1:# API contract
9:## Conventions
19:### Status codes
32:### Error envelope
63:### Problem
91:## The campaign
146:### Rule
158:### Audience
169:### Delivery
201:### Campaign summary
210:## State table
238:### Generation lease
253:## Endpoints
270:### GET /health
288:### POST /campaigns
297:### GET /campaigns
301:### GET /campaigns/{id}
305:### POST /campaigns/{id}/audience
323:### POST /campaigns/{id}/content
381:### POST /campaigns/{id}/content/check
390:### PUT /campaigns/{id}/content
406:### GET /campaigns/{id}/email-preview
413:### POST /campaigns/{id}/approve
426:### POST /campaigns/{id}/cancel
431:### GET /campaigns/{id}/events
446:## Differences from the skeleton
56:| `audience_empty` | 409 | Nobody is reachable on any channel. |
… (cut; 76 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/API.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/API.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/db/dbtest.go`

**Bash**: Outline DECISIONS.md and find its approval and idempotency entries

````bash
grep -n -i -E '^#{1,3} |approv|materiali|idempot' DECISIONS.md | head -120
````

<details><summary>Result (50 lines)</summary>

````text
1:# Decisions
12:## Summary
20:| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the known ones, and the rule rendered as text with the count and sample users. | The marketer approves what the system will do, rendered from the same data the SQL is compiled from. |
24:| [10](#10-queue-postgres-table-with-skip-locked) | Queue | The `messages` table is the queue, claimed with `FOR UPDATE SKIP LOCKED`. | Enqueue commits with approval, so there is no outbox, and the queue never needs more than 200 dequeues a second. |
25:| [11](#11-delivery-semantics-and-duplicate-prevention) | Duplicate prevention | At least once, made effectively once by the message id as `Idempotency-Key`, with one guard for each path to a duplicate. | Each layer closes one concrete path, and the last line of defence sits at the receiver. |
27:| [15](#15-campaign-state-machine-idempotent-approval-content-version) | State machine and approval | A conditional UPDATE for every transition. Approval and message insert are one transaction. Approve, save and generate carry `content_version`. | The database decides the winner of a race, and what was approved is what was previewed. |
33:## Smaller decisions
41:| 14 | Consent enforcement | In backend SQL at materialization and again at send, never in the rule. Users without consent get a `skipped` row. | The rule cannot remove a filter it never contained, and the second check covers a revocation between approval and send. |
42:| 16 | Rendering at send time | Each message is rendered at send, from the immutable approved content. | Queue rows stay narrow, materialization stays one set-based insert, and consent and length are re-checked against current user data. The exact text sent is not stored per message. |
45:| 23 | Scheduled sending | Optional (item 17). `send_at` on approval sets the initial `next_attempt_at`. It is in neither the design nor the contract. | The queue already refuses to claim a row before its time, so scheduling needs no new component. It leaves out cancelling a scheduled campaign and recipient time zones. A schedule that cannot be cancelled is not a state worth designing, so item 3 left it out; building it adds one date field to the approval dialog. |
46:| 24 | Content in the recipient's language | Designed, not built. `users.language`; the primary variant comes from the brief and the others are 
… (cut; 50 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/audience_spec_test.go`

**Bash**: Show the spec-writer agent, the sender code and the page's approve calls

````bash
cat .claude/agents/spec-writer.md; echo ---; ls internal/sender web/src; echo ---; cat internal/sender/*.go | head -150; echo ---; grep -n -i -E 'approve|cancel' -r web/src | head -30
````

<details><summary>Result (180 lines)</summary>

````text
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
a "Spec tests" list. There the TDD protocol in `docs/PLAN.md` wins.

- The "Spec tests" list is the scope. Cover every entry, with as many cases as the entry
  needs: each rule, each rejection, each boundary on both sides.
- Add nothing the list and the contract do not call for.
- Ponytail still applies to how a test is written: no helper, fixture or abstraction that the
… (cut; 180 lines in total)
````

</details>

**Bash**: Find every caller of approve and show the bare page and its API client

````bash
grep -rn -E 'Approve\(|/approve|approve\(' --include='*.go' --include='*.ts' --include='*.vue' . | grep -v node_modules; echo ---; cat web/src/api.ts; echo ---; sed -n 1,140p web/src/CampaignPage.vue
````

<details><summary>Result (258 lines)</summary>

````text
web/src/CampaignPage.vue:127:    <button v-else-if="status === 'content_ready'" :disabled="busy" @click="run(() => approve(id))">
web/src/api.ts:77:export const approve = (id: string) => call<Campaign>('POST', `/campaigns/${id}/approve`)
internal/httpapi/httpapi.go:44:	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
internal/httpapi/httpapi.go:201:func (s *server) approve(w http.ResponseWriter, r *http.Request) {
internal/httpapi/httpapi.go:203:	s.answer(w, r, id, campaign.Approve(r.Context(), s.db, id), nil)
internal/campaign/campaign.go:204:func Approve(ctx context.Context, db *pgxpool.Pool, id int64) error {
internal/httpapi/content_test.go:535:	request(t, "POST", url+"/approve", ``, http.StatusOK, nil)
internal/httpapi/content_test.go:612:	request(t, "POST", url+"/approve", ``, http.StatusOK, nil)
internal/httpapi/httpapi_test.go:183:	request(t, "POST", api.URL+"/campaigns/1/approve", ``, http.StatusOK, nil)
internal/httpapi/httpapi_test.go:188:	for _, path := range []string{"/campaigns/1/audience", "/campaigns/1/approve"} {
internal/httpapi/httpapi_test.go:281:	request(t, "POST", api.URL+"/campaigns/1/approve", ``, http.StatusOK, nil)
---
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

export interface Reach {
  reachable: number
  no_consent: number
}

… (cut; 258 lines in total)
````

</details>

**Bash**: List the content tests, the Makefile and recent history, and check main

````bash
grep -n -E '^func Test|approve' internal/httpapi/content_test.go | head -60; echo ---; grep -n -E '^func |^// ' internal/campaign/content_test.go | head -40; echo ---; cat Makefile; echo ---; git log --oneline | head -30; git fetch -q origin 2>/dev/null; git log --oneline -3 main
````

<details><summary>Result (106 lines)</summary>

````text
170:func TestContentIsStreamedValidatedAndSaved(t *testing.T) {
214:func TestDemoMessageScenarios(t *testing.T) {
262:func TestContentCarriesTheNoteAndTheFeedback(t *testing.T) {
297:func TestANoteTravelsWithTheSavedCopy(t *testing.T) {
330:func TestAGenerationStartsOnlyFromTheVersionItsTabShows(t *testing.T) {
365:func TestContentAnswersForTheModelsFailures(t *testing.T) {
446:func TestOneGenerationAtATime(t *testing.T) {
504:func TestALeavingClientEndsTheGeneration(t *testing.T) {
527:func TestApprovalWinsOverARunningGeneration(t *testing.T) {
535:	request(t, "POST", url+"/approve", ``, http.StatusOK, nil)
546:		t.Errorf("the approved content changed: %+v", got)
552:func TestSavingEditedCopy(t *testing.T) {
612:	request(t, "POST", url+"/approve", ``, http.StatusOK, nil)
625:func TestCheckingCopySavesNothing(t *testing.T) {
654:func TestNobodyReachableRefusesContent(t *testing.T) {
686:func TestEmailPreview(t *testing.T) {
---
16:// The database decides every race about the copy. These are the conditional UPDATEs on their
17:// own: the handler looks at the campaign first, and that look is not what makes it safe.
18:func TestTheDatabaseDecidesWhoWritesTheCopy(t *testing.T) {
128:// The longest first name is counted in code points, like the limits, over everyone the rule
129:// matches, with or without consent.
130:func TestLongestFirstName(t *testing.T) {
---
.PHONY: up down reset logs test spec-lock verify-spec eval

# Build and start everything. The app is on http://localhost:8080.
up:
	docker compose up --build

… (cut; 106 lines in total)
````

</details>

*Progress note:* I'm reading the item 9 API contract and the current approval code, then checking the tests that call approve and the insert compiler before I restate the scope and show the stubs.

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/content_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/content_test.go`

**Bash**: Show the segment package's API, the content handlers' head and the deferred list

````bash
go doc -all ./internal/segment | sed -n 1,140p; echo ---; sed -n 1,80p internal/httpapi/content.go; echo ---; grep -n -B2 -A12 'Deferred and out of scope' docs/PLAN.md | tail -40
````

<details><summary>Result (262 lines)</summary>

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
… (cut; 262 lines in total)
````

</details>

**Bash**: Check direct status updates in tests, schema tests, taken test names and the Docker runtime

````bash
grep -rn -E "status = '(sending|completed|cancelled)'|SET status" --include='*.go' . | grep -v '^./internal/campaign/campaign.go' ; echo --- updated_at; grep -rn 'updated_at' --include='*.go' --include='*.sql' . | grep -v campaign.go; echo --- schema_test; grep -n -E '^func |approved|CHECK|violat' internal/db/schema_test.go | head -30; echo --- toplevel names in httpapi_test; grep -h -o -E '^(func|var|const|type) \(?[A-Za-z_]+' internal/httpapi/*_test.go | sort | uniq | tr '\n' ' '; echo; echo --- docker; (orbctl status 2>&1 | head -2); docker compose ps --format '{{.Name}} {{.State}}' 2>&1 | head; grep -n -A12 'go-test:' docker-compose.yml
````

<details><summary>Result (19 lines, error)</summary>

````text
Exit code 2
internal/sender/sender.go:60:		if _, err := db.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = now() WHERE id = $1`, m.ID); err != nil {
internal/sender/sender.go:65:		UPDATE campaigns c SET status = 'completed', updated_at = now()
internal/sender/sender.go:66:		WHERE c.status = 'sending'
internal/campaign/campaign.go:206:		err := transition(ctx, tx, `UPDATE campaigns SET status = 'sending', updated_at = now() WHERE id = $1 AND status = 'content_ready'`, id)
internal/db/schema_test.go:40:		"sent without sent_at":          `UPDATE messages SET status = 'sent' WHERE id = 1`,
--- updated_at
migrations/00001_init.sql:36:    updated_at      timestamptz NOT NULL DEFAULT now(),
internal/sender/sender.go:65:		UPDATE campaigns c SET status = 'completed', updated_at = now()
--- schema_test
17:func TestSchemaRejectsInvalidRows(t *testing.T) {
28:		"unknown campaign status":                           `INSERT INTO campaigns (brief, status) VALUES ('b', 'approved')`,
46:			// Class 23 is integrity constraint violation: unique, check, foreign key, not null.
48:				t.Fatalf("want a constraint violation, got %v", err)
--- toplevel names in httpapi_test
const exampleRule const longest func (h func (m func TestAGenerationStartsOnlyFromTheVersionItsTabShows func TestALeavingClientEndsTheGeneration func TestANoteTravelsWithTheSavedCopy func TestApprovalWinsOverARunningGeneration func TestAudienceAnswersForTheModelsFailures func TestAudienceCanBeDerivedAgainUntilApproval func TestAudienceIsTheModelsValidatedRule func TestAudienceMatchesNobodyWhenNothingInTheBriefApplies func TestAudienceOfAKnownCityNobodyLivesInIsNobody func TestAudienceStoresTheBriefTheModelRead func TestCheckingCopySavesNothing func TestContentAnswersForTheModelsFailures func TestContentCarriesTheNoteAndTheFeedback func TestContentIsStreamedValidatedAndSaved func TestDemoMessageScenarios func TestDemoScenarios func TestEmailPreview func TestErrorsUseTheEnvelope func TestHealthWithAModel func TestNobodyReachableRefusesContent func TestOneGenerationAtATime func TestSavingEditedCopy func asking func conflictCode func drafted func generate func get func hold func ready func request func saveCopy func shape func start func stream type envelope type event type held type meanwhile var demo 
--- docker
Running
ugrep: warning: docker-compose.yml: No such file or directory
````

</details>

Reading is done; I'm writing the stubs now (the new `Approve` and `Cancel` signatures with their contracts, the `approved_at` column) and will show them to you for a yes before the spec-writer runs.

**Bash**: Show the compose test service, the schema test and any earlier ErrNotImplemented

````bash
ls *.y*ml; sed -n 1,60p internal/db/schema_test.go; grep -n -B2 -A14 'go-test' compose.y*ml | head -60; grep -rn 'ErrNotImplemented' --include='*.go' . | head -5; python3 --version
````

<details><summary>Result (71 lines)</summary>

````text
compose.yaml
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

// The schema itself refuses rows that break an invariant, whatever code path writes them.
func TestSchemaRejectsInvalidRows(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO campaigns (brief) VALUES ('b');
		INSERT INTO messages (campaign_id, user_id, channel) VALUES (1, 1, 'sms')`); err != nil {
		t.Fatal(err)
	}

	for name, sql := range map[string]string{
		"second message for one campaign, user and channel": `INSERT INTO messages (campaign_id, user_id, channel) VALUES (1, 1, 'sms')`,
		"unknown campaign status":                           `INSERT INTO campaigns (brief, status) VALUES ('b', 'approved')`,
		"unknown message status":                            `INSERT INTO messages (campaign_id, user_id, channel, status) VALUES (1, 2, 'sms', 'queued')`,
… (cut; 71 lines in total)
````

</details>

**Bash**: Show the version check the save handler already uses

````bash
grep -n -A12 '^func versionGiven' internal/httpapi/content.go
````

<details><summary>Result (13 lines)</summary>

````text
79:func versionGiven(w http.ResponseWriter, version *int) bool {
80-	if version == nil {
81-		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The request needs a change.", []problem{{
82-			Field: new("content_version"), Code: "required", Message: "The version of the messages this page shows is missing.",
83-		}}, nil)
84-	}
85-	return version != nil
86-}
87-
88-func contentProblems(found []content.Problem) []problem {
89-	problems := []problem{} // [] in JSON, never null
90-	for _, p := range found {
91-		problems = append(problems, contentProblem(p))
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/migrations/00001_init.sql`

<details><summary>Change</summary>

Replaced:

````text
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    -- Past draft a campaign has an audience, and past audience_ready it has content. Cancelled keeps whatever it had.
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS NOT NULL),
    CHECK ((content IS NULL) = (lengths IS NULL))
````

With:

````text
    approved_at     timestamptz, -- when sending started; database clock
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    -- Past draft a campaign has an audience, and past audience_ready it has content. Cancelled keeps whatever it had.
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS NOT NULL),
    CHECK ((content IS NULL) = (lengths IS NULL)),
    -- A campaign that is sending or completed was approved, and no other was.
    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed')))
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	// ErrConflict means the campaign is not in the status the action needs.
	ErrConflict = errors.New("campaign is in the wrong status for this action")
)
````

With:

````text
	// ErrConflict means the campaign is not in the status the action needs.
	ErrConflict = errors.New("campaign is in the wrong status for this action")
	// ErrAudienceEmpty means an approval would have queued no message to send. It is an
	// ErrConflict: errors.Is(ErrAudienceEmpty, ErrConflict) holds.
	ErrAudienceEmpty = fmt.Errorf("%w: nobody can receive it", ErrConflict)
	// ErrNotImplemented is what a stub returns until its work item is built.
	ErrNotImplemented = errors.New("not implemented")
)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	// Audience is null when Rule is. It is never stored: Get recounts it from the rule.
	Audience *Audience        `json:"audience"`
````

With:

````text
	// Audience is null when Rule is. Until approval it is never stored: Get recounts it from
	// the rule. From approval on Get reads it from the campaign's messages, so it no longer
	// moves with the users: Matched is the people who have messages, a channel's NoConsent its
	// skipped messages and Reachable the others, and Sample the five recipients with the lowest
	// ids, each with the consent their messages were queued with.
	Audience *Audience        `json:"audience"`
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	Lengths   *content.Lengths `json:"lengths"`
	CreatedAt time.Time        `json:"created_at"`
}
````

With:

````text
	Lengths   *content.Lengths `json:"lengths"`
	CreatedAt time.Time        `json:"created_at"`
	// ApprovedAt is when sending started, on the database clock. It is null until the campaign
	// is approved and never changes afterwards.
	ApprovedAt *time.Time `json:"approved_at"`
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
		SELECT id, brief, status, NOT `+free+`, rule, content, content_version, lengths, created_at
		FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &c.Generating, &rule, &c.Content, &c.ContentVersion, &c.Lengths, &c.CreatedAt)
````

With:

````text
		SELECT id, brief, status, NOT `+free+`, rule, content, content_version, lengths, created_at, approved_at
		FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &c.Generating, &rule, &c.Content, &c.ContentVersion, &c.Lengths, &c.CreatedAt, &c.ApprovedAt)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Approve moves content_ready to sending and queues one message per user and channel.
// Both happen in one transaction, so a campaign is never sending without its messages.
// shortcut: queues every user, not the rule's audience, and ignores consent; item 9 materializes from the compiled rule.
func Approve(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		err := transition(ctx, tx, `UPDATE campaigns SET status = 'sending', updated_at = now() WHERE id = $1 AND status = 'content_ready'`, id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO messages (campaign_id, user_id, channel)
			SELECT $1, u.id, c.channel
… (cut; 16 lines in total)
````

With:

````text
// Approve moves a content_ready campaign to sending and inserts its messages, in one
// transaction: a campaign is never sending without its messages, and never has messages
// without being sending. version is the content_version of the copy the marketer saw.
//
// The messages are one row per channel, sms and email, for every user the campaign's rule
// matches when Approve runs: pending for a user who consented to that channel, skipped for
// one who did not. A user is matched once, however many of their events fit the rule. Consent
// is read from users by the statement that inserts, never from the rule.
//
// Approve is idempotent. It returns nil when the campaign is sending or completed and was
// approved with this version, whether this call did that or an earlier one. A repeat 
… (cut; 36 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
func (s *server) approve(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	s.answer(w, r, id, campaign.Approve(r.Context(), s.db, id), nil)
}
````

With:

````text
func (s *server) approve(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ContentVersion *int `json:"content_version"`
	}
	if !readJSON(w, r, &in) || !versionGiven(w, in.ContentVersion) {
		return
	}
	id := pathID(r)
	s.answer(w, r, id, campaign.Approve(r.Context(), s.db, id, *in.ContentVersion), nil)
}

func (s *server) cancel(w http.ResponseWriter, r *http.Request) {
… (cut; 15 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
````

With:

````text
	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
	mux.HandleFunc("POST /campaigns/{id}/cancel", s.cancel)
````

</details>

Stubs are written; compiling them now, then I'll show them.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	"errors"
	"slices"
````

With:

````text
	"errors"
	"fmt"
	"slices"
````

</details>

**Bash**: Format-check, build and vet the stubs, then show what changed

````bash
gofmt -l internal cmd; go build ./... && go vet -tags integration ./internal/campaign/ ./internal/httpapi/ && git status --short && git diff --stat
````

<details><summary>Result (7 lines)</summary>

````text
M internal/campaign/campaign.go
 M internal/httpapi/httpapi.go
 M migrations/00001_init.sql
 internal/campaign/campaign.go | 69 ++++++++++++++++++++++++++++++++-----------
 internal/httpapi/httpapi.go   | 14 ++++++++-
 migrations/00001_init.sql     |  5 +++-
 3 files changed, 68 insertions(+), 20 deletions(-)
````

</details>

**Bash**: Get the line numbers of the stubs for the summary

````bash
grep -n -E 'ErrAudienceEmpty =|ApprovedAt|^func Approve|^func Cancel|^// Approve moves|^// Cancel moves|Audience is null' internal/campaign/campaign.go; grep -n -E 'func \(s \*server\) (approve|cancel)' internal/httpapi/httpapi.go; grep -n 'approved_at' migrations/00001_init.sql
````

<details><summary>Result (14 lines)</summary>

````text
25:	ErrAudienceEmpty = fmt.Errorf("%w: nobody can receive it", ErrConflict)
37:	// Audience is null when Rule is. Until approval it is never stored: Get recounts it from
51:	// ApprovedAt is when sending started, on the database clock. It is null until the campaign
53:	ApprovedAt *time.Time `json:"approved_at"`
92:		Scan(&c.ID, &c.Brief, &c.Status, &c.Generating, &rule, &c.Content, &c.ContentVersion, &c.Lengths, &c.CreatedAt, &c.ApprovedAt)
214:// Approve moves a content_ready campaign to sending and inserts its messages, in one
225:// nothing: no message is added or touched, and ApprovedAt stays. Of any number of concurrent
237:func Approve(ctx context.Context, db *pgxpool.Pool, id int64, version int) error {
241:// Cancel moves a draft, audience_ready or content_ready campaign to cancelled, with one
247:func Cancel(ctx context.Context, db *pgxpool.Pool, id int64) error {
202:func (s *server) approve(w http.ResponseWriter, r *http.Request) {
213:func (s *server) cancel(w http.ResponseWriter, r *http.Request) {
35:    approved_at     timestamptz, -- when sending started; database clock
43:    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed')))
````

</details>

The stubs for item 9 are written and compile, but nothing is committed and the spec-writer has not run. I need your yes on them first.

#### Scope as I read it

- **Approve** carries `content_version`. One transaction moves `content_ready` to `sending`, sets `approved_at`, and inserts one row per matched user and channel: `pending` with consent, `skipped` without.
- **Repeats** answer 200 with the same campaign, whether there is one or twenty.
- **Empty audience**: if no `pending` row would be inserted, the transaction rolls back and the answer is 409 `audience_empty`.
- **Audience after approval** is read from the message rows, not recounted from the rule.
- **Cancel** moves `draft`, `audience_ready` or `content_ready` to `cancelled`, and is refused from `sending` on.
- **Bare page** sends the version on approve, so a double click is harmless.

#### The stubs

- [campaign.go:214](internal/campaign/campaign.go:214): `Approve(ctx, db, id, version)` and `Cancel(ctx, db, id)`, both returning `ErrNotImplemented`, with the contract in their doc comments.
- [campaign.go:25](internal/campaign/campaign.go:25): `ErrAudienceEmpty`.
- [campaign.go:37](internal/campaign/campaign.go:37) and [campaign.go:51](internal/campaign/campaign.go:51): the `Audience` contract after approval, and `ApprovedAt`.
- [00001_init.sql:35](migrations/00001_init.sql:35): the `approved_at` column, with a CHECK that it is set exactly when the status is `sending` or `completed`.
- [httpapi.go:202](internal/httpapi/httpapi.go:202): approve reads `content_version` (422 without it) and the cancel route exists. Both answer 500 until green.

#### Points the stubs decide beyond the plan

1. **Repeat with another version.** An approved campaign asked to approve a different `content_version` answers 409 `stale_version`. `docs/API.md` implies this but does not say it; I would add the sentence.
2. **Idempotency lives in `campaign.Approve`.** It returns nil for a repeat of the approved version, so the handler does not decide it.
3. **`ErrAudienceEmpty` wraps `ErrConflict`.** The rollback leaves no rows at all, not even skipped ones.
4. **Cancel on a cancelled campaign is nil.** This is the 200 that `docs/API.md` already promises for a repeat.
5. **Sample after approval.** It is the five recipients with the lowest ids. Their consent flags come from their message rows, so the sample agrees with the counts; name and city come from `users` as they are now.
6. **Unknown campaign.** Both functions return `ErrConflict`, and the handler's reload turns that into 404, as the other actions do.

#### Tests

- **Spec file**: `internal/httpapi/approval_spec_test.go`, covering the seven entries of the plan's list through HTTP. It will carry its own helpers, so a later change to an ordinary test helper cannot change a locked test.
- **"Completed" in the spec test** is produced by SQL, because no worker runs in the harness.
- **Ordinary tests, written by me at green**: the 422 without a version, `audience_empty` with its rollback, cancel from each status and its repeat, and the audience staying fixed after approval.

Until green, the four existing tests that approve are red along with the spec tests, and the bare page cannot approve. The migration is edited in place, so the running stack needs `make reset` once this lands.

I have not run any integration test yet; only `go build` and `go vet` passed. I am leaving a cancel button off the bare page, since the screen for it is item 16.

Are the stubs and these six points good to go to the spec-writer?

## Prompt 2 (01 Dec 17:06 UTC)

Yes, go ahead

### Claude

**Bash**: Commit the stubs and print the Go docs the spec-writer needs

````bash
git add -A && git commit -q -m "feat(campaign): types and stubs for approval and cancel

Approve takes the content_version and Cancel exists; both return
ErrNotImplemented. Their doc comments are the contract the spec tests
are written from. campaigns.approved_at is set exactly when the status
is sending or completed.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>" && git log --oneline -1; echo --- llm; go doc ./internal/llm Scripted; go doc ./internal/llm Reply; go doc ./internal/llm Demo | head -30; echo --- campaign; go doc -all ./internal/campaign | sed -n 1,400p
````

<details><summary>Result (264 lines)</summary>

````text
ad4d1dc feat(campaign): types and stubs for approval and cancel
--- llm
package llm // import "github.com/bercats/smart-campaign-composer/internal/llm"

type Scripted struct {
	// Replies is the queue. A call removes the first element and returns its Text and Err as
	// they are. A call that finds the queue empty returns an empty text and an error that is
	// none of ErrRefused, ErrTruncated and ErrUnavailable.
	Replies []Reply
	// RuleRequests and ContentRequests hold the request of every call so far, in order,
	// including a call that found the queue empty.
	RuleRequests    []RuleRequest
	ContentRequests []ContentRequest
}
    Scripted is the Client for tests. Each call, to either method, is answered
    with the next queued Reply, and its request is recorded. Scripted does not
    look at ctx, and it is not safe for concurrent use.

func (s *Scripted) GenerateRule(_ context.Context, req RuleRequest) (string, error)
func (s *Scripted) StreamContent(_ context.Context, req ContentRequest, emit func(text string)) (string, error)
package llm // import "github.com/bercats/smart-campaign-composer/internal/llm"

type Reply struct {
	Text string
	Err  error
}
    Reply is what one call to a Scripted returns.

package llm // import "github.com/bercats/smart-campaign-composer/internal/llm"

… (cut; 264 lines in total)
````

</details>

**Bash**: Find the case's lines on approval, consent and duplicates

````bash
grep -n -i -E 'onay|approv|consent|izin|tekrar|duplicate|idempot|mükerrer|çift|aynı' docs/CASE.md | head -40
````

<details><summary>Result (4 lines)</summary>

````text
5:Build an end-to-end system that turns a marketer's natural-language campaign request into a target audience and SMS and email messages using Claude, presents them for approval, sends them, and shows delivery status live.
22:3. Human approves: the marketer previews, edits if needed and approves.
32:- A user without consent for a channel never receives a message on that channel.
54:- Fake user data: a seed of a few thousand users. Fields are our choice (name, email, phone, city, purchase history, channel consents, etc.).
````

</details>

**Bash**: Read the case's flow and rules section

````bash
sed -n 16,40p docs/CASE.md
````

<details><summary>Result (24 lines)</summary>

````text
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
- The segment rule produced by Claude is validated in the backend; LLM output is never executed directly as SQL.
- A user without consent for a channel never receives a message on that channel.

Content
- Must respect channel limits: SMS at most 160 characters, email subject at most 80 characters.
- Personalization variables such as `{{first_name}}` are supported.

Sending
- Asynchronous queue, at most 100 messages per second per channel.
- The same message never reaches the same person twice. The retry strategy is ours to design.
````

</details>

Stubs are committed (`ad4d1dc`). Handing the contract to the spec-writer now.

**Agent** (spec-writer): Spec tests for approval

<details><summary>Prompt</summary>

````text
Write the spec tests for work item 9, "Approval and materialization", of the Smart Campaign Composer. They are integration tests that go through HTTP against real Postgres.

# Where to write

One file: `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/approval_spec_test.go`

- First line `//go:build integration`, then `package httpapi_test`.
- Module path: `github.com/bercats/smart-campaign-composer`. Go 1.26 (range-over-int, `for i := range 20`, is fine; loop variables are per iteration).
- Standard library plus the packages named below. `github.com/jackc/pgx/v5/pgxpool` is available (the harness returns a `*pgxpool.Pool`).

## Names already taken in package httpapi_test

Other (ordinary, unlocked) test files in this directory already declare these top-level names. Do NOT redeclare them and do NOT use them: your file is locked by checksum afterwards and has to stay correct when those helpers change. Declare your own helpers, and start every top-level name you declare with `spec` (functions, types, vars, consts), except the `Test…` functions.

Taken: `exampleRule`, `longest`, `demo`, `envelope`, `event`, `held`, `meanwhile`, `asking`, `conflictCode`, `drafted`, `generate`, `get`, `hold`, `ready`, `request`, `saveCopy`, `shape`, `start`, `stream`.

Taken test names: `TestAGenerationStartsOnlyFromTheVersionItsTabShows`, `TestALeavingClientEndsTheGeneration`, `TestANoteTravelsWithTheSavedCopy`, `TestApprovalWinsOverARunningGeneration`, `TestAudienceAnswersForTheModelsFailures`, `TestAudienceCanBeDerivedAgainUntilApproval`, `TestAudienceIsTheModelsValidatedRule`, `TestAudienceMatchesNobodyWhenNothingInTheBriefApplies`, `TestAudienceOfAKnownCityNobodyLivesInIsNobody`, `TestAudienceStoresTheBriefTheModelRead`, `TestCheckingCopySavesNothing`, `TestContentAnswersForTheModelsFailures`, `TestContentCarriesTheNoteAndTheFeedback`, `TestContentIsStreamedValidatedAndSaved`, `TestDemoMessageScenarios`, `TestDemoScenarios`, `TestEmailPreview`, `TestErrorsUseTheEnvelope`, `TestHealthWithAModel`, `TestNobodyReachableRefusesContent`, `TestOneGenerationAtATime`, `TestSavingEditedCopy`. Start your test names with `TestApproval…` or `TestApprove…`/`TestCancel…` and avoid the one taken name above.

# The "Spec tests" list (this is the scope; cover every entry)

Spec tests, integration through HTTP:

1. Twenty concurrent approvals: one transition, a row count equal to audience times channels, and every response a 200 for the same campaign and `content_version`.
2. Concurrent approve and cancel: exactly one wins, and the other gets 409.
3. A stale version returns 409 and creates no rows.
4. Approval from `draft` or `audience_ready` returns 409.
5. Users without consent get `skipped` rows.
6. Approval after completion is a no-op 200.
7. A user matched through several events gets one row per channel.

Goal of the item: "Approving once or twenty times produces exactly one set of messages, for exactly the content that was approved."

# Lines from the case

- "Human approves: the marketer previews, edits if needed and approves."
- "A user without consent for a channel never receives a message on that channel."
- "The same message never reaches the same person twice."
- "The same message" means one (campaign, user, channel).

# The red state you write against

The two endpoints under test exist as stubs: today `POST /campaigns/{id}/approve` (with a `content_version` in the body) and `POST /campaigns/{id}/cancel` both answer **500** with error code `internal`, and change nothing. Every test must fail on its own assertion in that state: no panic, no nil dereference, no index out of range. So check the status code before you use a decoded body, check lengths before indexing, never dereference a pointer field (for example `approved_at`, `audience`) without a nil check, and use `t.Fatalf` before a step that depends on the previous one. Everything else (create, derive audience, save content, get) already works as described below.

# Harness

```go
package db // import "github.com/bercats/smart-campaign-composer/internal/db"   (build tag: integration)

// Open returns a pool on TEST_DATABASE_URL with empty tables and the fixture loaded.
// Every caller shares one database: tests must not use t.Parallel. The pool is closed by t.Cleanup.
// Each call truncates users, events, campaigns, messages with RESTART IDENTITY and reloads the
// fixture, so after Open the first campaign created has id 1 and the users are ids 1 to 6.
func Open(t *testing.T) *pgxpool.Pool
```

Goroutines inside one test are fine (and needed for entries 1 and 2); `t.Parallel` is not. From a goroutine use `t.Errorf` or send results over a channel; never `t.Fatalf` off the test goroutine.

The fixture `db.Open` loads:

```
id  first name        city      sms_consent  email_consent  add_to_cart  purchase
1   Ayşe              İstanbul  true         true           3 days ago   never
2   Mehmet            İstanbul  false        true           10 days ago  60 days ago
3   Gülizar Nurhayat  İstanbul  true         false          29 days ago  never
4   Can               İstanbul  true         true           5 days ago   4 days ago
5   Elif              Ankara    true         true           2 days ago   never
6   Zeynep            İzmir     false        false          never        never   (one product_view 1 day ago)
```

Each fixture user has at most one event of a type. Event rows are `events (user_id, type, occurred_at)`.

The server:

```go
package httpapi // import "github.com/bercats/smart-campaign-composer/internal/httpapi"

// New returns the API's routes, served at the root: /campaigns, /campaigns/{id}, …
func New(db *pgxpool.Pool, client llm.Client) http.Handler
```

Mount it with `httptest.NewServer(httpapi.New(pool, model))` and `defer api.Close()`.

The model, for deriving an audience (approval and cancel never call the model):

```go
package llm // import "github.com/bercats/smart-campaign-composer/internal/llm"

// Scripted is the Client for tests. Each call, to either method, is answered with the next
// queued Reply. It is not safe for concurrent use.
type Scripted struct {
	// Replies is the queue. A call removes the first element and returns its Text and Err as they are.
	Replies []Reply
	// (two more exported fields record the requests; you do not need them)
}
type Reply struct {
	Text string
	Err  error
}
```

Use a `*llm.Scripted` (pass `&llm.Scripted{Replies: …}`). Each `POST /campaigns/{id}/audience` consumes exactly one reply, whose Text has to be a rule as JSON. Queue one reply per derivation, derive audiences sequentially (not from goroutines). Rules you can use, with whom they match on the unmodified fixture:

```
the case's example brief: Ayşe, Mehmet, Gülizar Nurhayat (users 1, 2, 3)
{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null},{"field":"add_to_cart","op":"did","value":null,"within_days":30},{"field":"purchase","op":"did_not","value":null,"within_days":30}],"unmapped":[]}

everyone in İstanbul: users 1, 2, 3, 4
{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null}],"unmapped":[]}

no purchase in the last 30 days: users 1, 2, 3, 5, 6 (everyone but Can; Zeynep, user 6, has no consent at all)
{"conditions":[{"field":"purchase","op":"did_not","value":null,"within_days":30}],"unmapped":[]}

added to cart in the last 30 days: users 1, 2, 3, 4, 5
{"conditions":[{"field":"add_to_cart","op":"did","value":null,"within_days":30}],"unmapped":[]}
```

Rule semantics: all conditions must hold. `did` within N days: the user has at least one such event later than the database's now() minus N days. A user is matched once, however many of their events match. Consent is never part of a rule.

# Database schema (for setup by SQL and for assertions on rows)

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

CREATE TABLE campaigns (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    brief           text NOT NULL,
    status          text NOT NULL DEFAULT 'draft'
                    CHECK (status IN ('draft', 'audience_ready', 'content_ready', 'sending', 'completed', 'cancelled')),
    rule            jsonb,
    content         jsonb,
    lengths         jsonb,
    content_version integer NOT NULL DEFAULT 0,
    generating_until timestamptz,
    approved_at     timestamptz, -- when sending started; database clock
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS NOT NULL),
    CHECK ((content IS NULL) = (lengths IS NULL)),
    -- A campaign that is sending or completed was approved, and no other was.
    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed')))
);

-- The send queue: one row per (campaign, user, channel) is both the job and its delivery status.
CREATE TABLE messages (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    campaign_id     bigint NOT NULL REFERENCES campaigns (id),
    user_id         bigint NOT NULL REFERENCES users (id),
    channel         text NOT NULL CHECK (channel IN ('sms', 'email')),
    status          text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'sending', 'retry', 'sent', 'failed', 'skipped')),
    attempts        integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    locked_at       timestamptz,
    last_error      text,
    sent_at         timestamptz,
    UNIQUE (campaign_id, user_id, channel),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL))
);
```

No worker runs in these tests: after an approval the campaign stays `sending` and its rows stay as inserted. "Completion" (entry 6) is what the worker does, and the test produces it by SQL on the pool after a successful approval: first `UPDATE messages SET status = 'sent', sent_at = now() WHERE campaign_id = $1 AND status = 'pending'`, then `UPDATE campaigns SET status = 'completed' WHERE id = $1` (leave `approved_at` as it is; the CHECK needs it set).

The message rows are the oracle for what was queued: read them with SQL on the pool (`pool.QueryRow(ctx, …).Scan(…)`, `pool.Query`, `pool.Exec`).

# HTTP contract (docs/API.md), as far as these tests need it

Conventions: JSON, snake_case. A field that does not apply yet is `null`, never missing. Times are RFC 3339. Ids are integers. Every successful action returns the whole campaign as it is afterwards.

Status codes: 200 done (body: the campaign), 201 created (the campaign), 404 no such campaign, 409 the campaign's state does not allow this (body: `error` and `campaign`, the current state), 422 the request's data breaks a rule.

Error envelope:

```json
{
  "error": { "code": "stale_version", "message": "The messages changed since this page loaded.", "problems": [] },
  "campaign": null
}
```

`campaign` is the current campaign on a 409, and `null` otherwise. The 409 codes used here: `wrong_status` (the action is not allowed in the campaign's status), `stale_version` (`content_version` is not the current one), `audience_empty` (nobody is reachable on any channel).

The campaign (only the fields these tests need; the others exist too):

```json
{
  "id": 12,
  "status": "content_ready",
  "approved_at": null,
  "audience": {
    "matched": 3,
    "sms": { "reachable": 2, "no_consent": 1 },
    "email": { "reachable": 2, "no_consent": 1 },
    "sample": [ { "first_name": "Ayşe", "city": "İstanbul", "sms_consent": true, "email_consent": true } ]
  },
  "content": { "sms": "…", "email_subject": "…", "email_body": "…" },
  "content_version": 3
}
```

- `approved_at`: null until the campaign is approved. When sending started, on the database clock. It never changes afterwards.
- `content_version`: 0 in a draft. It goes up by one on every save of the content and every time the audience is derived, and never goes down. So after create → derive audience once → save content once it is 2.
- `audience`: null in a draft. `matched` counts people the rule matches, with or without consent; for each channel `reachable + no_consent = matched`. Until approval it is recounted from the rule on every response. After approval it is read from the campaign's message rows: `matched` is the people who have messages, a channel's `no_consent` is its skipped rows and `reachable` the others.

Statuses: `draft` (no audience yet), `audience_ready` (a valid rule is stored), `content_ready` (valid content is stored), `sending` (approved; messages are queued or going out), `completed` (every message reached a final status), `cancelled` (stopped before sending). Rule and content are immutable from `sending` on. There is no `approved` status: approval and queueing are one transaction.

Endpoints you need to reach a state:

- `POST /campaigns` with `{"brief": "…"}` → 201 with the campaign, `status: "draft"`, `content_version: 0`.
- `GET /campaigns/{id}` → 200 with the campaign.
- `POST /campaigns/{id}/audience` with an empty body → 200 with the campaign, `status: "audience_ready"`, `content_version` one higher. Consumes one Scripted reply (the rule).
- `PUT /campaigns/{id}/content` with `{"content_version": <the campaign's current version>, "sms": "…", "email_subject": "…", "email_body": "…"}` → 200 with the campaign, `status: "content_ready"`, `content_version` one higher. Use short plain texts without braces, for example `"sms": "Merhaba"`, `"email_subject": "Konu"`, `"email_body": "Merhaba"`. A second save (carrying the then-current version) answers 200 again and raises the version again.

The endpoints under test:

## POST /campaigns/{id}/approve

Moves the campaign to `sending` and inserts one message per person and channel, in one transaction. People without consent for a channel get a `skipped` row; people with consent get a `pending` row. The channels are `sms` and `email`. The people are the users the campaign's rule matches at that moment; a user is matched once, however many of their events fit the rule. Users the rule does not match get no row.

Request: `{ "content_version": 3 }`

- **200** with the campaign, `status: "sending"`, with `approved_at` set, and `audience` now read from the messages.
- **A repeat is a 200 too.** If the campaign is already `sending` or `completed` and was approved with this `content_version`, the answer is 200 with the campaign as it is at that moment (`status` is then `sending` or `completed`). A repeat changes nothing: no message row is added or touched, and `approved_at` stays. Of any number of concurrent approvals with the same version exactly one makes the transition, and all of them answer 200 for the same campaign: same `id`, same `content_version`, same `approved_at`.
- **409** `stale_version`: the campaign is `content_ready`, `sending` or `completed`, and the request's `content_version` is not the campaign's. Nothing changes: no row is created, the status and `approved_at` stay. (So a campaign that was approved with version 2 answers 409 `stale_version` to an approval that carries another version.)
- **409** `wrong_status`: the campaign is `draft`, `audience_ready` or `cancelled`, whatever version the request carries, its own current one included. Nothing changes.
- **409** `audience_empty`: no pending message would be queued. Nothing changes. (Not in your list; do not test it.)
- **422** `validation_failed` when `content_version` is missing. (Not in your list; do not test it.)
- Every 409 carries the campaign as it is now in `campaign`.

## POST /campaigns/{id}/cancel

No body.

- **200** with the campaign, `status: "cancelled"`, from `draft`, `audience_ready` or `content_ready`. A repeat on a cancelled campaign is a 200 too. Rule and content stay as they are. A cancelled campaign has no messages and its `approved_at` is null.
- **409** `wrong_status` from `sending` on (`sending`, `completed`), with the campaign as it is.

## Approve against cancel

Of a cancel and an approve that run at the same time exactly one wins: one answers 200 and the other 409 `wrong_status`. If the approve won, the campaign is `sending` with its messages (matched users × 2 rows) and `approved_at` set; if the cancel won, it is `cancelled`, has no message row and `approved_at` is null. Which one wins is not defined, so run entry 2 for several rounds (a fresh campaign per round, for example 10 rounds, each with its own Scripted reply queued) and assert the invariant in every round; do not assert that both orders occurred.

# Notes per entry

1. Fire the twenty requests from goroutines, released together (for example by closing a channel), each with the same `content_version`. Collect status and decoded campaign from each. Assert all twenty are 200, all for the same id, `content_version` and non-null identical `approved_at`, status `sending`; the `messages` row count for the campaign equals matched users × 2 (take the expected number from the fixture and the rule, not from the response alone); no (user, channel) pair has more than one row; the campaign row is `sending`.
3. Cover a stale version before approval (an older version than the current one, and a version that is not reached yet) with no rows created and the campaign still `content_ready` with `approved_at` null; that the current version then still approves; and a different version after approval: 409 `stale_version` with the rows unchanged.
4. Cover `draft` and `audience_ready`, each with the campaign's own current version: 409 `wrong_status`, the envelope's campaign in that status, no rows, status unchanged on a GET.
5. Assert the exact (user_id, channel, status) rows. Cover a user without consent for one channel only (the other row is `pending`), a user without consent for both (both rows `skipped`), and that an unmatched user has no row. The response's `audience` after approval can be asserted against the rows as the contract above says.
6. Approve, complete by SQL as described, then approve again with the same version: 200, `status: "completed"`, same `approved_at`, and the rows exactly as they were before the repeat (same count, same statuses; nothing went back to `pending`).
7. Give a matched user several events that all fit the rule (insert more `add_to_cart` rows within the window by SQL before approving), approve, and assert that this user has exactly one row per channel and that the total is matched users × 2.

Compare `approved_at` values as the raw JSON strings or as parsed times with `Equal`; either is fine as long as a null one fails the test with a message, not a panic.

Reply with: the file you wrote, each entry of the list with the test functions that cover it, open questions, and anything you could not cover.
````

</details>

<details><summary>Result (6 lines)</summary>

````text
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: acc0165e9b3f73f40 (internal ID - do not mention to user. Use SendMessage with to: 'acc0165e9b3f73f40', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-9-65818c/68aee90c-0b5b-47f0-9016-6c5c7272c919/tasks/acc0165e9b3f73f40.output
Do NOT Read or tail this file via the shell tool — it is the full subagent JSONL transcript and reading it will overflow your context. If the user asks for progress, say the agent is still running; you'll get a completion notification.
````

</details>

**Bash**: Show the test services in compose and the running containers

````bash
sed -n 60,125p compose.yaml; docker ps --format '{{.Names}}\t{{.Status}}\t{{.Ports}}' | head -20
````

<details><summary>Result (65 lines)</summary>

````text
mockprovider:
    <<: *go
    command: ["mockprovider"]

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
    environment:
      TEST_DATABASE_URL: postgres://app:app@test-db:5432/app_test
    depends_on:
      test-db:
        condition: service_healthy

  # Throwaway Postgres for the integration tests: data on tmpfs, gone when the container stops.
  test-db:
    profiles: [test]
    image: postgres:18-alpine
… (cut; 65 lines in total)
````

</details>

**Bash**: Start the throwaway test database and build the test image

````bash
docker compose --profile test up -d test-db 2>&1 | tail -3 && docker compose --profile test build go-test 2>&1 | tail -3
````

<details><summary>Result (6 lines)</summary>

````text
Container work-item-9-65818c-test-db-1 Created 
 Container work-item-9-65818c-test-db-1 Starting 
 Container work-item-9-65818c-test-db-1 Started 
#13 resolving provenance for metadata file
#13 DONE 0.0s
 Image work-item-9-65818c-go-test Built
````

</details>

**Bash**: Run the existing integration tests against the stubs to see which ones are red

````bash
docker compose --profile test run --rm go-test go test -tags integration -p 1 ./internal/campaign/ ./internal/httpapi/ ./internal/db/ 2>&1 | grep -E '^(--- FAIL|FAIL|ok|panic)' | head -30
````

<details><summary>Result (9 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.311s
--- FAIL: TestApprovalWinsOverARunningGeneration (120.03s)
--- FAIL: TestSavingEditedCopy (0.04s)
--- FAIL: TestAudienceCanBeDerivedAgainUntilApproval (0.01s)
--- FAIL: TestAudienceIsTheModelsValidatedRule (0.02s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	120.367s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.026s
FAIL
````

</details>

The spec-writer is still writing `approval_spec_test.go`; I'll pick up as soon as it reports.

Meanwhile, the test database is up and the existing suite against the stubs gives the expected baseline. `internal/campaign` and `internal/db` pass. In `internal/httpapi`, exactly the four tests that approve without a version fail:

- `TestApprovalWinsOverARunningGeneration`
- `TestSavingEditedCopy`
- `TestAudienceCanBeDerivedAgainUntilApproval`
- `TestAudienceIsTheModelsValidatedRule`

They get updated at green.

Next is the red run of the new file, and then I'll need you for `make spec-lock`.

**Bash**: Format-check and vet the new spec file

````bash
wc -l internal/httpapi/approval_spec_test.go; gofmt -l internal/httpapi/; go vet -tags integration ./internal/httpapi/ && echo VET_OK
````

<details><summary>Result (2 lines)</summary>

````text
545 internal/httpapi/approval_spec_test.go
VET_OK
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/approval_spec_test.go`

**Bash**: Run only the new spec tests against the stubs to see each one fail on its assertion

````bash
docker compose --profile test run --rm --build go-test go test -tags integration -p 1 -v -run 'TestApprovalTwentyAtOnce|TestApproveAgainstCancel|TestApproveWith|TestApproveFromDraft|TestApprovalSkips|TestApprovalAfterCompletion|TestApprovalQueuesOneRow' ./internal/httpapi/ 2>&1 | grep -v -E '^(#|\s*$| Container| Image|time=)' | grep -E '^(=== RUN|--- |\s+---|FAIL|ok|panic|PASS)|_spec_test.go' | cut -c1-260
````

<details><summary>Result (68 lines)</summary>

````text
=== RUN   TestApprovalTwentyAtOnceQueueOneSetOfMessages
    approval_spec_test.go:201: approval 0 answered 500 internal, want 200
    approval_spec_test.go:201: approval 1 answered 500 internal, want 200
    approval_spec_test.go:201: approval 2 answered 500 internal, want 200
    approval_spec_test.go:201: approval 3 answered 500 internal, want 200
    approval_spec_test.go:201: approval 4 answered 500 internal, want 200
    approval_spec_test.go:201: approval 5 answered 500 internal, want 200
    approval_spec_test.go:201: approval 6 answered 500 internal, want 200
    approval_spec_test.go:201: approval 7 answered 500 internal, want 200
    approval_spec_test.go:201: approval 8 answered 500 internal, want 200
    approval_spec_test.go:201: approval 9 answered 500 internal, want 200
    approval_spec_test.go:201: approval 10 answered 500 internal, want 200
    approval_spec_test.go:201: approval 11 answered 500 internal, want 200
    approval_spec_test.go:201: approval 12 answered 500 internal, want 200
    approval_spec_test.go:201: approval 13 answered 500 internal, want 200
    approval_spec_test.go:201: approval 14 answered 500 internal, want 200
    approval_spec_test.go:201: approval 15 answered 500 internal, want 200
    approval_spec_test.go:201: approval 16 answered 500 internal, want 200
    approval_spec_test.go:201: approval 17 answered 500 internal, want 200
    approval_spec_test.go:201: approval 18 answered 500 internal, want 200
    approval_spec_test.go:201: approval 19 answered 500 internal, want 200
    approval_spec_test.go:220: the campaign has 0 message rows, want 10: 5 matched users times 2 channels
    approval_spec_test.go:223: the campaign has rows for 0 (user, channel) pairs, want 10: one row for each pair
    approval_spec_test.go:226: the campaign row is "content_ready", want sending
--- FAIL: TestApprovalTwentyAtOnceQueueOneSetOfMessages (0.05s)
=== RUN   TestApproveAgainstCancelHasExactlyOneWinner
    approval_spec_test.go:258: round 0: approve answered 500 internal and cancel 500 internal, want one 200 and one 409 wrong_status
--- FAIL: TestApproveAgainstCancelHasExactlyOneWinner (0.01s)
=== RUN   TestApproveWithAStaleVersionCreatesNoRows
=== RUN   TestApproveWithAStaleVersionCreatesNoRows/an_older_version
… (cut; 68 lines in total)
````

</details>

**Bash**: Confirm the locked spec tests are unchanged and the new file is named as not locked

````bash
make verify-spec 2>&1 | tail -12; git status --short
````

<details><summary>Result (9 lines)</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
not locked yet: internal/httpapi/approval_spec_test.go
?? internal/httpapi/approval_spec_test.go
````

</details>

The spec tests are written and red: all eight fail on their own assertions against the stubs, with no panic and no compile error. The next step is yours: `make spec-lock`.

#### What the spec-writer produced

[approval_spec_test.go](internal/httpapi/approval_spec_test.go) holds eight tests for the seven entries (entry 3 is split in two):

| Entry | Test | Fails today on |
|---|---|---|
| 1. Twenty concurrent approvals | `TestApprovalTwentyAtOnceQueueOneSetOfMessages` | 20 × "answered 500, want 200", 0 rows instead of 10 |
| 2. Approve against cancel | `TestApproveAgainstCancelHasExactlyOneWinner` | "want one 200 and one 409 wrong_status" |
| 3. Stale version, before approval | `TestApproveWithAStaleVersionCreatesNoRows` | "want 409 stale_version" |
| 3. Stale version, after approval | `TestApproveWithAnotherVersionAfterApprovalChangesNothing` | first approval "want 200" |
| 4. From `draft` or `audience_ready` | `TestApproveFromDraftOrAudienceReadyIsRefused` | "want 409 wrong_status", four cases |
| 5. No consent gives `skipped` | `TestApprovalSkipsTheChannelsWithoutConsent` | "want 200" |
| 6. After completion | `TestApprovalAfterCompletionIsANoOp` | first approval "want 200" |
| 7. Several events | `TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents` | "want 200" |

I read the file against the contract and the fixture, and the expected rows and counts are right. `make verify-spec` passes the six locked files and names this one as not locked yet.

#### Things the tests pin down that you may want to look at before locking

- **Entry 4 goes one step past the list.** A draft or `audience_ready` campaign answers `wrong_status` even when the request carries a version that is not its own, so the status decides before the version does.
- **The loser of approve against cancel** must carry the campaign in the winner's status in its 409.
- **"Nothing changed" compares every column of every message row.** A repeat that touched `next_attempt_at` would fail.
- **Entry 2 runs ten rounds** and checks the invariant in each. It does not require that both orders occur.
- **A draft approves with `content_version: 0`**, so 0 must not be treated as a missing version.

Outside the spec list, and mine to write as ordinary tests at green: `audience_empty`, the 422, cancel on its own, and the audience staying fixed after approval.

#### To lock

```bash
make -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c spec-lock
```

After that I commit the test file and the lock alone as the red commit, then implement.

I have not started the implementation; it waits for the lock.

Can you run `make spec-lock` and tell me when it is done?

## Prompt 3 (01 Dec 17:24 UTC)

*Ran in the terminal:*

````bash
make -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c spec-lock
````

<details><summary>Result</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
not locked yet: internal/httpapi/approval_spec_test.go
find cmd internal -name '*_spec_test.go' | sort | xargs -r shasum -a 256 > spec-tests.lock
````

</details>

### Claude

**Bash**: Check that the lock gained one line and changed none

````bash
git diff spec-tests.lock; git status --short; make verify-spec 2>&1 | tail -3
````

<details><summary>Result (16 lines)</summary>

````text
diff --git a/spec-tests.lock b/spec-tests.lock
index b7142bb..86230fb 100644
--- a/spec-tests.lock
+++ b/spec-tests.lock
@@ -1,5 +1,6 @@
 68945f695bb81287434762ad685b1ebe17848cca2ee7e28e532ef2ac3acc0fb2  internal/campaign/audience_spec_test.go
 d04ebd77e13571b53d3bc4ac6bedc7598d9d4210fc8d40aee99a9e2806fd2e03  internal/content/content_spec_test.go
+2de1878d551da0cc1e2662f03af78b3d82a7e836cfbb922bdbe8e95e6b84d2a4  internal/httpapi/approval_spec_test.go
 4aac3f364b32460ea94fbda846d7c7b98b7d9a766ab328177ec849573e4f93cf  internal/llm/rule_spec_test.go
 3eb69b1a5b821c50f1cef10654c8d66f13b71ccbc8f326034bfdc034762042d5  internal/segment/fuzz_spec_test.go
 5f7e7f88fdef3bd249e569f585202c13023ef61aa0636cb9bc498427140c45db  internal/segment/query_spec_test.go
 M spec-tests.lock
?? internal/httpapi/approval_spec_test.go
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
````

</details>

**Bash**: Commit the spec tests and the lock alone as the red commit

````bash
git add internal/httpapi/approval_spec_test.go spec-tests.lock && git commit -q -m "test(httpapi): approval spec tests (red)

Eight tests for the seven entries of item 9, through HTTP against
Postgres. Against the stubs each fails on its own assertion: approve and
cancel answer 500.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>" && git log --oneline -2
````

<details><summary>Result (2 lines)</summary>

````text
19898a8 test(httpapi): approval spec tests (red)
ad4d1dc feat(campaign): types and stubs for approval and cancel
````

</details>

**Bash**: Find uses of the audience_empty sentence, the preview handler, and how item 7 recorded its decisions

````bash
grep -rn -E 'nobody to write|Nobody can receive' --include='*' -r . 2>/dev/null | grep -v -E '^./(\.git|node_modules|web/node_modules|ai-sessions)/' | head; echo ---; grep -n -B3 -A22 'func (s \*server) emailPreview' internal/httpapi/content.go | head -50; echo ---; sed -n 315,362p docs/PLAN.md
````

<details><summary>Result (78 lines)</summary>

````text
internal/httpapi/content_test.go:652:// With nobody reachable there is nobody to write for: all three answer 409 audience_empty,
internal/httpapi/httpapi.go:374:	"audience_empty": "Nobody can receive this campaign, so there is nobody to write messages for.",
ai-sessions/12-content.md:2346:	"audience_empty": "Nobody can receive this campaign, so there is nobody to write messages for.",
---
245-
246-// emailPreview serves the saved email in the layout, for the first person of the sample: the
247-// HTML the worker sends to that person. The page shows it in a sandboxed iframe.
248:func (s *server) emailPreview(w http.ResponseWriter, r *http.Request) {
249-	c, err := campaign.Get(r.Context(), s.db, pathID(r))
250-	if err != nil {
251-		fail(w, err)
252-		return
253-	}
254-	if c.Content == nil {
255-		writeError(w, http.StatusNotFound, "not_found", "This campaign has no messages yet.", nil, nil)
256-		return
257-	}
258-	subject, body := c.Content.EmailSubject, c.Content.EmailBody
259-	if len(c.Audience.Sample) > 0 { // with nobody in the sample the variable is shown as written
260-		name := c.Audience.Sample[0].FirstName
261-		subject, body = content.Render(subject, name), content.Render(body, name)
262-	}
263-	html, err := content.Email(subject, body)
264-	if err != nil {
265-		fail(w, err)
266-		return
267-	}
268-	w.Header().Set("Content-Type", "text/html; charset=utf-8")
269-	// The layout holds no script and loads nothing. This keeps it so even opened outside the iframe.
270-	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
… (cut; 78 lines in total)
````

</details>

Red is committed (`19898a8`). Writing the implementation now: the approval transaction, cancel, and the audience read from the message rows.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
func Approve(ctx context.Context, db *pgxpool.Pool, id int64, version int) error {
	return ErrNotImplemented
}
````

With:

````text
func Approve(ctx context.Context, db *pgxpool.Pool, id int64, version int) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var rule segment.Rule
		err := tx.QueryRow(ctx, `
			UPDATE campaigns SET status = 'sending', approved_at = now(), updated_at = now()
			WHERE id = $1 AND status = 'content_ready' AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
		if errors.Is(err, pgx.ErrNoRows) {
			// Not this call's transition. If this version was approved before, that is the same
			// answer. An approved campaign keeps its status range and its version for good, so
			// reading them after the UPDATE lost is no race.
			var approved bool
… (cut; 49 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
func Cancel(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return ErrNotImplemented
}
````

With:

````text
func Cancel(ctx context.Context, db *pgxpool.Pool, id int64) error {
	// cancelled is in the list, so a repeat matches and changes nothing.
	return transition(ctx, db, `
		UPDATE campaigns SET status = 'cancelled', updated_at = now()
		WHERE id = $1 AND status IN ('draft', 'audience_ready', 'content_ready', 'cancelled')`, id)
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	ErrAudienceEmpty = fmt.Errorf("%w: nobody can receive it", ErrConflict)
	// ErrNotImplemented is what a stub returns until its work item is built.
	ErrNotImplemented = errors.New("not implemented")
)
````

With:

````text
	ErrAudienceEmpty = fmt.Errorf("%w: nobody can receive it", ErrConflict)
)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	"slices"
	"time"
````

With:

````text
	"slices"
	"strconv"
	"time"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Get returns the campaign with its rule described and its audience counted as the database
// is now.
````

With:

````text
// Get returns the campaign with its rule described and its audience: counted from the rule as
// the database is now, or, once the campaign is approved, read from its messages.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	audience := Audience{Sample: []Person{}}
	if len(rule.Conditions) > 0 {
		if audience, err = CountAudience(ctx, db, *rule); err != nil {
			return Campaign{}, err
		}
	}
````

With:

````text
	audience := Audience{Sample: []Person{}}
	switch {
	case c.ApprovedAt != nil:
		audience, err = recipients(ctx, db, id)
	case len(rule.Conditions) > 0:
		audience, err = CountAudience(ctx, db, *rule)
	}
	if err != nil {
		return Campaign{}, err
	}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	// moves with the users: Matched is the people who have messages, a channel's NoConsent its
	// skipped messages and Reachable the others, and Sample the five recipients with the lowest
	// ids, each with the consent their messages were queued with.
````

With:

````text
	// moves with the users: Matched is the people who have messages, a channel's NoConsent its
	// skipped messages and Reachable the others, and Sample the five recipients with the lowest
	// ids, each with consent for a channel unless their message on it is skipped.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/audience.go`

<details><summary>Change</summary>

Replaced:

````text
// readOnly is where a compiled rule runs.
````

With:

````text
// recipients is the audience of an approved campaign, read from its messages: who was matched
// when it was approved, whatever the users and their events are now. Only the name and the
// city of a sample person are read from users.
func recipients(ctx context.Context, db *pgxpool.Pool, id int64) (Audience, error) {
	var a Audience
	err := readOnly(ctx, db, func(tx pgx.Tx) error {
		var sms, email int64
		err := tx.QueryRow(ctx, `
			SELECT count(DISTINCT user_id),
			       count(*) FILTER (WHERE channel = 'sms' AND status <> 'skipped'),
			       count(*) FILTER (WHERE channel = 'email' AND status <> 'skipped')
			FROM messages WHERE campaign_id = $1`, id).Scan(&a.Matched, &sms, &email)
… (cut; 32 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/audience.go`

<details><summary>Change</summary>

Replaced:

````text
// readOnly is where a compiled rule runs. Read only, so a rule can change nothing even if the
// compiler were wrong. Repeatable read, so everything fn reads is one snapshot.
````

With:

````text
// readOnly is where an audience is read, and the only place a compiled rule runs on its own.
// Read only, so a rule can change nothing even if the compiler were wrong. Repeatable read, so
// everything fn reads is one snapshot.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
func (s *server) approve(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ContentVersion *int `json:"content_version"`
	}
	if !readJSON(w, r, &in) || !versionGiven(w, in.ContentVersion) {
		return
	}
	id := pathID(r)
	s.answer(w, r, id, campaign.Approve(r.Context(), s.db, id, *in.ContentVersion), nil)
}

func (s *server) cancel(w http.ResponseWriter, r *http.Request) {
````

With:

````text
// approve answers 200 for the approval and for every repeat of it: campaign.Approve is
// idempotent, so a double click and a client's retry get the campaign, not an error.
func (s *server) approve(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ContentVersion *int `json:"content_version"` // a pointer: 0 is a draft's version, not a missing one
	}
	if !readJSON(w, r, &in) || !versionGiven(w, in.ContentVersion) {
		return
	}
	id, version := pathID(r), *in.ContentVersion
	err := campaign.Approve(r.Context(), s.db, id, version)
	s.answer(w, r, id, err, func(c campaign.Campaign) string {
… (cut; 24 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi.go`

<details><summary>Change</summary>

Replaced:

````text
	"audience_empty": "Nobody can receive this campaign, so there is nobody to write messages for.",
````

With:

````text
	"audience_empty": "Nobody in this audience can be reached by SMS or email.",
````

</details>

**Bash**: Format-check, build and vet the implementation

````bash
gofmt -l internal cmd; go build ./... && go vet -tags integration ./... && echo BUILD_OK
````

<details><summary>Result (1 lines)</summary>

````text
BUILD_OK
````

</details>

**Bash**: Run the locked spec tests against the implementation

````bash
docker compose --profile test run --rm --build go-test go test -tags integration -p 1 -v -count=1 -run 'TestApprovalTwentyAtOnce|TestApproveAgainstCancel|TestApproveWith|TestApproveFromDraft|TestApprovalSkips|TestApprovalAfterCompletion|TestApprovalQueuesOneRow' ./internal/httpapi/ 2>&1 | grep -E '^(--- |\s+---|FAIL|ok|panic|PASS)|_spec_test.go' | cut -c1-300
````

<details><summary>Result (27 lines)</summary>

````text
--- PASS: TestApprovalTwentyAtOnceQueueOneSetOfMessages (0.07s)
--- PASS: TestApproveAgainstCancelHasExactlyOneWinner (0.05s)
--- PASS: TestApproveWithAStaleVersionCreatesNoRows (0.02s)
    --- PASS: TestApproveWithAStaleVersionCreatesNoRows/an_older_version (0.00s)
    --- PASS: TestApproveWithAStaleVersionCreatesNoRows/a_version_that_is_not_reached_yet (0.00s)
    --- PASS: TestApproveWithAStaleVersionCreatesNoRows/the_current_version_then_still_approves (0.00s)
--- PASS: TestApproveWithAnotherVersionAfterApprovalChangesNothing (0.02s)
    --- PASS: TestApproveWithAnotherVersionAfterApprovalChangesNothing/an_older_version (0.00s)
    --- PASS: TestApproveWithAnotherVersionAfterApprovalChangesNothing/a_version_that_is_not_reached_yet (0.00s)
--- PASS: TestApproveFromDraftOrAudienceReadyIsRefused (0.02s)
    --- PASS: TestApproveFromDraftOrAudienceReadyIsRefused/draft,_with_its_own_version (0.00s)
    --- PASS: TestApproveFromDraftOrAudienceReadyIsRefused/draft,_with_another_version (0.00s)
    --- PASS: TestApproveFromDraftOrAudienceReadyIsRefused/audience_ready,_with_its_own_version (0.00s)
    --- PASS: TestApproveFromDraftOrAudienceReadyIsRefused/audience_ready,_with_another_version (0.00s)
--- PASS: TestApprovalSkipsTheChannelsWithoutConsent (0.01s)
    --- PASS: TestApprovalSkipsTheChannelsWithoutConsent/consent_for_both_channels:_both_rows_are_pending (0.00s)
    --- PASS: TestApprovalSkipsTheChannelsWithoutConsent/no_SMS_consent:_the_SMS_row_is_skipped_and_the_email_row_is_pending (0.00s)
    --- PASS: TestApprovalSkipsTheChannelsWithoutConsent/no_email_consent:_the_email_row_is_skipped_and_the_SMS_row_is_pending (0.00s)
    --- PASS: TestApprovalSkipsTheChannelsWithoutConsent/not_matched_by_the_rule:_no_row (0.00s)
    --- PASS: TestApprovalSkipsTheChannelsWithoutConsent/consent_for_both_channels,_in_another_city:_both_rows_are_pending (0.00s)
    --- PASS: TestApprovalSkipsTheChannelsWithoutConsent/no_consent_for_either_channel:_both_rows_are_skipped (0.00s)
--- PASS: TestApprovalAfterCompletionIsANoOp (0.02s)
--- PASS: TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents (0.02s)
    --- PASS: TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents/four_events,_consent_for_both_channels:_one_pending_row_per_channel (0.00s)
    --- PASS: TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents/three_events,_no_SMS_consent:_one_skipped_SMS_row_and_one_pending_email_row (0.00s)
PASS
ok  	github.com/
… (cut; 27 lines in total)
````

</details>

All eight spec tests pass. Now updating the four older tests that approve, adding the ordinary tests, and the bare page's approve call.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
// Deriving the audience answers with the rule in words and the counts after consent. It can
````

With:

````text
// approve approves the campaign with the version c holds, and leaves it in c as it is afterwards.
func approve(t *testing.T, apiURL string, c *campaign.Campaign) {
	t.Helper()
	body := fmt.Sprintf(`{"content_version": %d}`, c.ContentVersion)
	request(t, "POST", fmt.Sprintf("%s/campaigns/%d/approve", apiURL, c.ID), body, http.StatusOK, c)
}

// Deriving the audience answers with the rule in words and the counts after consent. It can
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	// After approval the rule is frozen: 409 with the campaign as it is, and nothing written.
	saveContent()
	request(t, "POST", api.URL+"/campaigns/1/approve", ``, http.StatusOK, nil)
	queued := messages()
	if queued != 6*2 { // shortcut: every fixture user on two channels, until item 9 queues the audience
		t.Fatalf("approve queued %d messages, want 12", queued)
	}
	for _, path := range []string{"/campaigns/1/audience", "/campaigns/1/approve"} {
		env = envelope{}
		request(t, "POST", api.URL+path, `{"brief": "third"}`, http.StatusConflict, &env)
		if env.Error.Code != "wrong_status" || env.Campaign == nil || env.Campaign.Status != "sending" {
			t.Fatalf("POST %s after approval: want wrong_status with the sending campaign, got %+v", path, env)
… (cut; 14 lines in total)
````

With:

````text
	// After approval the rule is frozen: 409 with the campaign as it is, and nothing written.
	saveContent()
	approve(t, api.URL, &c)
	queued := messages()
	if queued != 3*2 { // the three matched users on two channels
		t.Fatalf("approve queued %d messages, want 6", queued)
	}
	env = envelope{}
	request(t, "POST", audience, `{"brief": "third"}`, http.StatusConflict, &env)
	if env.Error.Code != "wrong_status" || env.Campaign == nil || env.Campaign.Status != "sending" {
		t.Fatalf("deriving after approval: want wrong_status with the sending campaign, got %+v", env)
	}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/httpapi_test.go`

<details><summary>Change</summary>

Replaced:

````text
	saveCopy(t, api.URL, &c)
	request(t, "POST", api.URL+"/campaigns/1/approve", ``, http.StatusOK, nil)
	request(t, "POST", api.URL+"/campaigns/1/audience", ``, http.StatusConflict, nil)
````

With:

````text
	saveCopy(t, api.URL, &c)
	approve(t, api.URL, &c)
	request(t, "POST", api.URL+"/campaigns/1/audience", ``, http.StatusConflict, nil)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/content_test.go`

<details><summary>Change</summary>

Replaced:

````text
	done := start(t, context.Background(), model, url)
	request(t, "POST", url+"/approve", ``, http.StatusOK, nil)
	close(model.release)
````

With:

````text
	done := start(t, context.Background(), model, url)
	approve(t, api.URL, &c)
	close(model.release)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/content_test.go`

<details><summary>Change</summary>

Replaced:

````text
	draftURL := fmt.Sprintf("%s/campaigns/%d", api.URL, draft.ID)
	request(t, "POST", url+"/approve", ``, http.StatusOK, nil)
````

With:

````text
	draftURL := fmt.Sprintf("%s/campaigns/%d", api.URL, draft.ID)
	approve(t, api.URL, &c)
````

</details>

**Bash**: Read the held-model helpers and the preview test before adding tests

````bash
sed -n 436,452p internal/httpapi/content_test.go; grep -n -B3 -A22 '^func hold\|^func start\|^type held' internal/httpapi/content_test.go | sed -n 1,70p; sed -n 688,745p internal/httpapi/content_test.go
````

<details><summary>Result (117 lines)</summary>

````text
case <-model.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the model was never asked")
	}
	return done
}

// One generation runs per campaign. While it does, a second one, deriving the audience and
// saving copy answer 409 generating, and a check still works. A lease that a killed stream
// left behind runs out on the database clock.
func TestOneGenerationAtATime(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	model := hold(demo)
	api := httptest.NewServer(httpapi.New(pool, model))
	defer api.Close()
	_, url := ready(t, api.URL, "first")
399-
400-// held is a model whose copy waits. started says that a call has begun, and closing release
401-// lets every call go on.
402:type held struct {
403-	llm.Client
404-	started chan struct{}
405-	release chan struct{}
406-}
407-
408:func hold(model llm.Client) held {
409-	return held{model, make(chan struct{}, 8), make(chan struct{})}
410-}
411-
… (cut; 117 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/httpapi/approval_test.go` (160 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/db/schema_test.go`

<details><summary>Change</summary>

Replaced:

````text
		"sent without sent_at":          `UPDATE messages SET status = 'sent' WHERE id = 1`,
````

With:

````text
		"sending without approved_at":   `INSERT INTO campaigns (brief, status, rule, content, lengths) VALUES ('b', 'sending', '{}', '{}', '{}')`,
		"approved_at on a draft":        `UPDATE campaigns SET approved_at = now() WHERE id = 1`,
		"sent without sent_at":          `UPDATE messages SET status = 'sent' WHERE id = 1`,
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
export const approve = (id: string) => call<Campaign>('POST', `/campaigns/${id}/approve`)
````

With:

````text
// content_version is the version the page shows: what is approved is what was previewed.
export const approve = (id: string, content_version: number) =>
  call<Campaign>('POST', `/campaigns/${id}/approve`, { content_version })
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
  status: 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed'
````

With:

````text
  status: 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed' | 'cancelled'
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
@click="run(() => approve(id))">
````

With:

````text
@click="run(() => approve(id, campaign!.content_version))">
````

</details>

**Bash**: Vet, then run the campaign, HTTP and schema integration tests

````bash
gofmt -l internal cmd; go vet -tags integration ./... && docker compose --profile test run --rm --build go-test go test -tags integration -p 1 -count=1 ./internal/campaign/ ./internal/httpapi/ ./internal/db/ 2>&1 | grep -E '^(--- FAIL|\s+--- FAIL|FAIL|ok|panic)|_test.go:' | cut -c1-400
````

<details><summary>Result (3 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.315s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.590s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.030s
````

</details>

Everything is green. Now breaking each guard once to confirm a test catches it, then docs, the full `make test` and the review.

**Bash**: Try running the integration tests from the host against the test database container

````bash
IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-9-65818c-test-db-1); echo "$IP"; TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ 2>&1 | tail -3
````

<details><summary>Result (4 lines)</summary>

````text
192.168.158.2
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	0.654s
FAIL
````

</details>

**Bash**: See why the host run fails where the container run passes

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|\s+--- FAIL)|_test.go:' | head -12; go version; grep -n '^go ' go.mod; grep -n 'FROM golang' Dockerfile
````

<details><summary>Result (3 lines)</summary>

````text
go version go1.27.4 darwin/arm64
3:go 1.27.0
2:FROM golang:1.27-alpine AS build
````

</details>

**Bash**: Show the full output of the failing host run

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ 2>&1 | grep -v '^time=' | head -30
````

<details><summary>Result (1 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.335s
````

</details>

**Bash**: Repeat the host run eight times to catch the intermittent failure

````bash
for i in 1 2 3 4 5 6 7 8; do TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ 2>&1 | grep -v '^time=' | grep -E '^(--- FAIL|\s+--- FAIL|ok|FAIL|panic)|_test.go:' | cut -c1-500; done
````

<details><summary>Result (8 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.276s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.304s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.293s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.346s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.265s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.246s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.328s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.297s
````

</details>

**Bash**: Run the HTTP tests thirty more times and print the details of the first failure

````bash
for i in $(seq 1 6); do out=$(TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=5 ./internal/httpapi/ 2>&1 | grep -v '^time='); if ! echo "$out" | grep -q '^ok'; then echo "RUN $i FAILED"; echo "$out" | head -40; break; else echo "$out" | tail -1; fi; done
````

<details><summary>Result (6 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.831s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.690s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.624s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.839s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.789s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	4.650s
````

</details>

One host run of the HTTP tests failed and the 38 after it passed; I cut that run's output, so I'm reproducing it from a cold database before going on.

**Bash**: Recreate the test database three times and run the HTTP tests against each cold one

````bash
for i in 1 2 3; do docker compose --profile test rm --stop --force test-db >/dev/null 2>&1; docker compose --profile test up -d --wait test-db >/dev/null 2>&1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-9-65818c-test-db-1); out=$(TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ 2>&1 | grep -v '^time='); echo "cold run $i ($IP):"; echo "$out" | grep -E '^(--- FAIL|\s+--- FAIL|ok|FAIL|panic)|_test.go:' | cut -c1-600 | head -30; done
````

<details><summary>Result (6 lines)</summary>

````text
cold run 1 (192.168.158.2):
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.243s
cold run 2 (192.168.158.2):
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.326s
cold run 3 (192.168.158.2):
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.365s
````

</details>

**Bash**: Repeat the exact sequence of the failure three times: a container run, then a host run

````bash
for i in 1 2 3; do docker compose --profile test run --rm go-test go test -tags integration -p 1 -count=1 ./internal/campaign/ ./internal/httpapi/ ./internal/db/ 2>&1 | grep -E '^(ok|FAIL|--- FAIL)' | tr '\n' ' '; echo; out=$(TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ 2>&1 | grep -v '^time='); echo "host after container, run $i:"; echo "$out" | grep -E '^(--- FAIL|\s+--- FAIL|ok|FAIL|panic)|_test.go:' | cut -c1-700 | head -30; done
````

<details><summary>Result (9 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.309s ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.667s ok  	github.com/bercats/smart-campaign-composer/internal/db	0.028s 
host after container, run 1:
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.398s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.311s ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.573s ok  	github.com/bercats/smart-campaign-composer/internal/db	0.027s 
host after container, run 2:
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.380s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.305s ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.650s ok  	github.com/bercats/smart-campaign-composer/internal/db	0.028s 
host after container, run 3:
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.296s
````

</details>

*Progress note:* The failed run looks like a harness connection problem on the first host connection rather than a test failure, since 47 later runs are green and it finished in half the usual time. I'm stress-testing the race tests in the container next, then moving on to the guard checks.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
			WHERE id = $1 AND status = 'content_ready' AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
````

With:

````text
			WHERE id = $1 AND status = 'content_ready' AND $2 = $2
			RETURNING rule`, id, version).Scan(&rule)
````

</details>

**Bash**: Guard check 1: the version condition taken out of the approval UPDATE

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL)' | cut -c1-120
````

<details><summary>Result (1 lines)</summary>

````text
Command did not complete within its 120s timeout and was moved to the background (ID: blhtgxj3y). Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-9-65818c/68aee90c-0b5b-47f0-9016-6c5c7272c919/tasks/blhtgxj3y.output. You will be notified when it completes. It is running now: do not start a second copy while it runs. If it is no longer needed, stop it with TaskStop. No output had been read from it when it was moved. A program that buffers its output, or a pipe into one such as tail, can keep the output file empty until the command finishes. To check interim output, use Read on that file path.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
			WHERE id = $1 AND status = 'content_ready' AND $2 = $2
			RETURNING rule`, id, version).Scan(&rule)
````

With:

````text
			WHERE id = $1 AND status = 'content_ready' AND $2::int IS NOT NULL
			RETURNING rule`, id, version).Scan(&rule)
````

</details>

My first guard check used invalid SQL, so it proved nothing and hung on a 2-minute wait. Rerunning it properly.

**Bash**: Guard check 1 again: approval that ignores the version

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic: test timed out)' | cut -c1-120
````

<details><summary>Result (4 lines)</summary>

````text
--- FAIL: TestApproveWithAStaleVersionCreatesNoRows (0.03s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.600s
FAIL
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
			WHERE id = $1 AND status = 'content_ready' AND $2::int IS NOT NULL
			RETURNING rule`, id, version).Scan(&rule)
````

With:

````text
			WHERE id = $1 AND status = 'content_ready' AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
			if err == nil && !approved {
				err = ErrConflict
			}
````

With:

````text
			if err == nil {
				err = ErrConflict
			}
````

</details>

**Bash**: Guard check 2: a repeated approval treated as a conflict

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic: test timed out)' | cut -c1-120
````

<details><summary>Result (5 lines)</summary>

````text
--- FAIL: TestApprovalTwentyAtOnceQueueOneSetOfMessages (0.07s)
--- FAIL: TestApprovalAfterCompletionIsANoOp (0.02s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.436s
FAIL
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
			if err == nil {
				err = ErrConflict
			}
````

With:

````text
			if err == nil && !approved {
				err = ErrConflict
			}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
u.id, c.channel, CASE WHEN c.consent THEN 'pending' ELSE 'skipped' END
````

With:

````text
u.id, c.channel, CASE WHEN c.consent OR true THEN 'pending' ELSE 'skipped' END
````

</details>

**Bash**: Guard check 3: consent ignored when the rows are inserted

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic: test timed out)' | cut -c1-120
````

<details><summary>Result (7 lines)</summary>

````text
--- FAIL: TestApprovalSkipsTheChannelsWithoutConsent (0.02s)
--- FAIL: TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents (0.02s)
--- FAIL: TestApprovalIsRefusedWhenNobodyCanReceive (0.02s)
--- FAIL: TestAudienceIsFixedAtApproval (0.02s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.402s
FAIL
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
u.id, c.channel, CASE WHEN c.consent OR true THEN 'pending' ELSE 'skipped' END
````

With:

````text
u.id, c.channel, CASE WHEN c.consent THEN 'pending' ELSE 'skipped' END
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
		if err == nil && pending == 0 {
			err = ErrAudienceEmpty // the error rolls back the status and the skipped rows
		}
````

With:

````text
		if err == nil && pending < 0 {
			err = ErrAudienceEmpty // the error rolls back the status and the skipped rows
		}
````

</details>

**Bash**: Guard check 4: an approval that queues nothing is let through

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic: test timed out)' | cut -c1-120
````

<details><summary>Result (4 lines)</summary>

````text
--- FAIL: TestApprovalIsRefusedWhenNobodyCanReceive (0.02s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.386s
FAIL
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
		if err == nil && pending < 0 {
			err = ErrAudienceEmpty // the error rolls back the status and the skipped rows
		}
````

With:

````text
		if err == nil && pending == 0 {
			err = ErrAudienceEmpty // the error rolls back the status and the skipped rows
		}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
		WHERE id = $1 AND status IN ('draft', 'audience_ready', 'content_ready', 'cancelled')`, id)
````

With:

````text
		WHERE id = $1 AND status IN ('draft', 'audience_ready', 'content_ready', 'cancelled', 'sending')`, id)
````

</details>

**Bash**: Guard check 5: cancel allowed on a sending campaign

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic: test timed out)' | cut -c1-120
````

<details><summary>Result (4 lines)</summary>

````text
--- FAIL: TestCancel (0.04s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.440s
FAIL
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
		WHERE id = $1 AND status IN ('draft', 'audience_ready', 'content_ready', 'cancelled', 'sending')`, id)
````

With:

````text
		WHERE id = $1 AND status IN ('draft', 'audience_ready', 'content_ready', 'cancelled')`, id)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	case c.ApprovedAt != nil:
		audience, err = recipients(ctx, db, id)
````

With:

````text
	case c.ApprovedAt != nil && false:
		audience, err = recipients(ctx, db, id)
````

</details>

**Bash**: Guard check 6: the audience recounted from the rule after approval

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic: test timed out)' | cut -c1-120
````

<details><summary>Result (4 lines)</summary>

````text
--- FAIL: TestAudienceIsFixedAtApproval (0.02s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.557s
FAIL
````

</details>

Six guard checks done, each caught by a test. One more (the status condition of the approval), then docs and the full run.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	case c.ApprovedAt != nil && false:
		audience, err = recipients(ctx, db, id)
````

With:

````text
	case c.ApprovedAt != nil:
		audience, err = recipients(ctx, db, id)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
			WHERE id = $1 AND status = 'content_ready' AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
````

With:

````text
			WHERE id = $1 AND status IN ('content_ready', 'sending', 'completed') AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
````

</details>

**Bash**: Guard check 7: approval allowed again on a campaign that is already sending or completed

````bash
TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic: test timed out)' | cut -c1-120
````

<details><summary>Result (5 lines)</summary>

````text
--- FAIL: TestApprovalTwentyAtOnceQueueOneSetOfMessages (0.09s)
--- FAIL: TestApprovalAfterCompletionIsANoOp (0.03s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/httpapi	1.442s
FAIL
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
			WHERE id = $1 AND status IN ('content_ready', 'sending', 'completed') AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
````

With:

````text
			WHERE id = $1 AND status = 'content_ready' AND content_version = $2
			RETURNING rule`, id, version).Scan(&rule)
````

</details>

**Bash**: Confirm every guard is back in place and the tests are green again

````bash
git diff --stat && git diff internal/campaign/campaign.go | grep -E '^[+-]' | grep -v -E '^(\+\+\+|---)' | head -90 && TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -p 1 -count=1 -timeout 90s ./internal/httpapi/ ./internal/campaign/ ./internal/db/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic)' | cut -c1-120
````

<details><summary>Result (86 lines)</summary>

````text
internal/campaign/audience.go    | 36 +++++++++++++++++--
 internal/campaign/campaign.go    | 74 ++++++++++++++++++++++++++++++++++------
 internal/db/schema_test.go       |  2 ++
 internal/httpapi/content_test.go |  4 +--
 internal/httpapi/httpapi.go      | 20 ++++++++---
 internal/httpapi/httpapi_test.go | 27 +++++++++------
 web/src/CampaignPage.vue         |  2 +-
 web/src/api.ts                   |  6 ++--
 8 files changed, 138 insertions(+), 33 deletions(-)
+	"strconv"
-	// ErrNotImplemented is what a stub returns until its work item is built.
-	ErrNotImplemented = errors.New("not implemented")
-	// ids, each with the consent their messages were queued with.
+	// ids, each with consent for a channel unless their message on it is skipped.
-// Get returns the campaign with its rule described and its audience counted as the database
-// is now.
+// Get returns the campaign with its rule described and its audience: counted from the rule as
+// the database is now, or, once the campaign is approved, read from its messages.
-	if len(rule.Conditions) > 0 {
-		if audience, err = CountAudience(ctx, db, *rule); err != nil {
-			return Campaign{}, err
-		}
+	switch {
+	case c.ApprovedAt != nil:
+		audience, err = recipients(ctx, db, id)
+	case len(rule.Conditions) > 0:
+		audience, err = CountAudience(ctx, db, *rule)
+	}
+	if err != nil {
+		return Campaign{}, err
… (cut; 86 lines in total)
````

</details>

**Bash**: Run the concurrency spec tests fifty times in the container, and show the web test scripts

````bash
docker compose --profile test run --rm --build go-test go test -tags integration -p 1 -count=50 -run 'TestApprovalTwentyAtOnce|TestApproveAgainstCancel|TestApprovalAfterCompletion' ./internal/httpapi/ 2>&1 | grep -E '^(--- FAIL|ok|FAIL|panic)' | cut -c1-160; grep -n -A8 '"scripts"' web/package.json
````

<details><summary>Result (10 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	5.445s
6:  "scripts": {
7-    "build": "vue-tsc -b && vite build",
8-    "test": "vitest run"
9-  },
10-  "dependencies": {
11-    "vue": "^3.5.46"
12-  },
13-  "devDependencies": {
14-    "@types/node": "^26.6.6",
````

</details>

**Bash**: Count which side won the approve-against-cancel rounds in three runs

````bash
for i in 1 2 3; do TEST_DATABASE_URL="postgres://app:app@192.168.158.2:5432/app_test" go test -tags integration -count=1 -run 'TestApproveAgainstCancel' ./internal/httpapi/ >/dev/null 2>&1; docker exec work-item-9-65818c-test-db-1 psql -U app -d app_test -Atc "SELECT string_agg(status || '=' || n, ' ') FROM (SELECT status, count(*) n FROM campaigns GROUP BY 1 ORDER BY 1) s"; done
````

<details><summary>Result (3 lines)</summary>

````text
cancelled=9 sending=1
cancelled=8 sending=2
cancelled=10
````

</details>

**Bash**: Verify the lock and commit the implementation as the green commit

````bash
gofmt -l internal cmd; make verify-spec 2>&1 | grep -v ': OK' ; git add -A && git commit -q -m "feat(campaign): idempotent approval and cancel (green)

Approve carries the content_version. One transaction moves content_ready
to sending, sets approved_at and inserts one row per matched user and
channel from the compiled rule: pending with consent, skipped without.
A repeat of the approved version answers 200 and changes nothing; no
pending row means a rollback and 409 audience_empty. From approval on the
audience is read from the message rows. Cancel is one conditional UPDATE
and is refused from sending on.

The bare page sends the version it shows. The four tests that approved
without one now carry it, and the ordinary tests cover the 422, the empty
audience, cancel on its own and the fixed audience.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>" && git log --oneline -3
````

<details><summary>Result (4 lines)</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
0d5897d feat(campaign): idempotent approval and cancel (green)
19898a8 test(httpapi): approval spec tests (red)
ad4d1dc feat(campaign): types and stubs for approval and cancel
````

</details>

Green is committed (`0d5897d`). Running the end-of-session review next, then docs, the full `make test` and a check on the running stack.

**Skill** `ponytail:ponytail-review`

**Bash**: Gather what the review needs: the diff size, the seed, and stale lines in the docs

````bash
git diff 5adaa88..HEAD --stat | tail -15; ls README* 2>/dev/null; grep -rn -i -E 'approve|campaigns|generate_series|users' cmd/setup/*.go | head -12; grep -n -i 'approv\|queues every' CLAUDE.md docs/PLAN.md | grep -v '^docs/PLAN.md:4[0-3][0-9]' | head -20
````

<details><summary>Result (45 lines)</summary>

````text
internal/campaign/audience.go          |  36 ++-
 internal/campaign/campaign.go          | 121 ++++++--
 internal/db/schema_test.go             |   2 +
 internal/httpapi/approval_spec_test.go | 545 +++++++++++++++++++++++++++++++++
 internal/httpapi/approval_test.go      | 160 ++++++++++
 internal/httpapi/content_test.go       |   4 +-
 internal/httpapi/httpapi.go            |  28 +-
 internal/httpapi/httpapi_test.go       |  27 +-
 migrations/00001_init.sql              |   5 +-
 spec-tests.lock                        |   1 +
 web/src/CampaignPage.vue               |   2 +-
 web/src/api.ts                         |   6 +-
 12 files changed, 898 insertions(+), 39 deletions(-)
README.md
cmd/setup/main.go:26:// run migrates, then seeds only if there are no users yet, so it is safe on every start.
cmd/setup/main.go:38:	if err := conn.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&seeded); err != nil {
cmd/setup/main.go:42:		slog.Info("setup done, users already seeded")
cmd/setup/main.go:48:	slog.Info("setup done, users seeded")
cmd/setup/setup_test.go:16:	if _, err := pool.Exec(ctx, `TRUNCATE users, events RESTART IDENTITY CASCADE`); err != nil { // setup seeds only an empty table
cmd/setup/setup_test.go:24:			SELECT (SELECT count(*) FROM users) || '/' || (SELECT count(*) FROM events) || '/' ||
cmd/setup/setup_test.go:25:			       (SELECT md5(string_agg(u::text, ',' ORDER BY id)) FROM users u) || '/' ||
cmd/setup/setup_test.go:46:	if err := pool.QueryRow(ctx, `SELECT max(char_length(first_name)) FROM users`).Scan(&longest); err != nil {
cmd/setup/setup_test.go:58:		FROM users u
cmd/setup/setup_test.go:66:	t.Logf("example-brief cohort: %d users, %d with SMS consent, %d with email consent, %d with neither", total, sms, email, neither)
cmd/setup/setup_test.go:68:		t.Errorf("want a few hundred users in the example-brief cohort, got %d", total)
CLAUDE.md:3:Take-home case. A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves. A worker sends through a queue to a mock provider. A dashboard shows delivery live.
CLAUDE.md:10:**Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/evals.md` (item 8). The email layout is a placeholder until item 
… (cut; 45 lines in total)
````

</details>

**Bash**: Check the README for approval text and whether port 8080 is free for the stack

````bash
grep -n -i -E 'approv|cancel' README.md | head -10; docker ps --format '{{.Names}} {{.Ports}}' | grep -v test-db | head; (lsof -nP -iTCP:8080 -sTCP:LISTEN 2>/dev/null | tail -2)
````

<details><summary>Result (1 lines)</summary>

````text
3:A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves, a worker sends through a queue to a mock provider, and a dashboard shows delivery live.
````

</details>

Review reading is done; starting the stack in this worktree to check the bare page end to end (approve, double click, counts).

**Bash**: Build and start the full stack in the background and check its health

````bash
docker compose up --build -d 2>&1 | tail -8 && sleep 6 && curl -s localhost:8080/api/health && docker compose ps --format '{{.Service}} {{.State}}'
````

<details><summary>Result (15 lines)</summary>

````text
Container work-item-9-65818c-setup-1 Exited 
 Container work-item-9-65818c-api-1 Starting 
 Container work-item-9-65818c-setup-1 Exited 
 Container work-item-9-65818c-worker-1 Starting 
 Container work-item-9-65818c-worker-1 Started 
 Container work-item-9-65818c-api-1 Started 
 Container work-item-9-65818c-web-1 Starting 
 Container work-item-9-65818c-web-1 Started 
{"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: second attempt]"},{"label":"Messages fail three times","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: three failures]"},{"label":"Nobody to send to","brief":"Bugün sepetine ürün ekleyen kullanıcılara ücretsiz kargo fırsatını duyur. [demo: nobody]"},{"label":"Part of the brief can't be applied","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki premium üyelere %30 indirim hatırlatması gönder. [demo: not applied]"}],"status":"ok"}
api running
db running
mockprovider running
test-db running
web running
worker running
````

</details>

**Bash**: On the running stack: create a campaign, save copy, fire twenty approvals at once and count the rows

````bash
B=localhost:8080/api && ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul daki kullanıcılara %30 indirim hatırlatması gönder."}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])') && curl -s -X POST $B/campaigns/$ID/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c["audience"]; print("audience", c["status"], a["matched"], a["sms"], a["email"])' && curl -s -X PUT $B/campaigns/$ID/content -H 'Content-Type: application/json' -d '{"content_version":1,"sms":"Merhaba {{first_name}}, sepetin seni bekliyor.","email_subject":"Sepetin seni bekliyor","email_body":"Merhaba {{first_name}},\n\nSepetin seni bekliyor."}' | python3 -c 'import sys,json; c=json.load(sys.stdin); print("saved", c["status"], c["content_version"])' && for i in $(seq 1 20); do curl -s -o /dev/null -w '%{http_code} ' -X POST $B/campaigns/$ID/approve -H 'Content-Type: application/json' -d '{"content_version":2}' & done; wait; echo; curl -s $B/campaigns/$ID | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c["audience"]; print("after", c["status"], c["approved_at"], a["matched"], a["sms"], a["email"], [p["first_name"] for p in a["sample"]])'; docker compose exec -T db psql -U app -d app -Atc "SELECT channel, status, count(*) FROM messages WHERE campaign_id = $ID GROUP BY 1,2 ORDER BY 1,2" 2>/dev/null || docker compose exec -T db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atc 
… (cut; 1 lines in total)
````

<details><summary>Result (8 lines)</summary>

````text
audience audience_ready 472 {'reachable': 380, 'no_consent': 92} {'reachable': 401, 'no_consent': 71}
saved content_ready 2
200 200 200 200 200 200 200 200 200 200 200 200 200 200 200 200 200 200 200 200 
after sending 2026-12-01T17:39:39.884681Z 472 {'reachable': 380, 'no_consent': 92} {'reachable': 401, 'no_consent': 71} ['Elif', 'Mehmet', 'Can', 'Mustafa', 'Gizem']
email|pending|401
email|skipped|71
sms|pending|380
sms|skipped|92
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8080/"}}, {"name": "read_page", "input": {"filter": "interactive"}}]}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "wait", "duration": 1}}, {"name": "read_page", "input": {"filter": "all", "max_chars": 3000}}]}`

**browser_batch** `{"actions": [{"name": "form_input", "input": {"ref": "ref_4", "value": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama `

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_12", "action_summary": "Starts the content generation"}}, {"name": "computer", "input": {"action": "wait", "duration": `

Campaign 2 is at "Approve and send" on the bare page; double-clicking it now and checking the rows.

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "double_click", "ref": "ref_19", "action_summary": "Double-clicks Approve and send on campaign 2"}}, {"name": "computer", "input": {"action": "`

**Bash**: On the running stack: check row counts, the repeat, the refusals, cancel, and the plan of the sample query

````bash
B=localhost:8080/api && PSQL="docker compose exec -T db psql -U app -d app -At" && $PSQL -c "SELECT campaign_id, count(*), count(DISTINCT (user_id, channel)) FROM messages GROUP BY 1 ORDER BY 1" && curl -s -o /dev/null -w 'repeat approve: %{http_code}\n' -X POST $B/campaigns/2/approve -H 'Content-Type: application/json' -d '{"content_version":2}' && curl -s -X POST $B/campaigns/2/approve -H 'Content-Type: application/json' -d '{"content_version":1}' | python3 -c 'import sys,json; e=json.load(sys.stdin); print("other version:", e["error"]["code"], e["campaign"]["status"])' && curl -s -X POST $B/campaigns/2/cancel | python3 -c 'import sys,json; e=json.load(sys.stdin); print("cancel while sending:", e["error"]["code"], "-", e["error"]["message"])' && curl -s -X POST $B/campaigns/2/approve | python3 -c 'import sys,json; e=json.load(sys.stdin); print("no version:", e["error"]["code"], e["error"]["problems"][0]["field"], e["error"]["problems"][0]["code"])' && ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"to cancel"}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])') && for i in 1 2; do curl -s -X POST $B/campaigns/$ID/cancel | python3 -c 'import sys,json; c=json.load(sys.stdin); print("cancel draft:", c["status"], c["approved_at"])'; done && $PSQL -c "SELECT campaign_id, count(*) FROM messages GROUP BY 1 ORDER BY 1" && $PSQL -c "EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF) SELECT u.first_name, u.city, bool_or(m.channel = 'sms' AND 
… (cut; 1 lines in total)
````

<details><summary>Result (2 lines, error)</summary>

````text
Exit code 127
(eval):1: command not found: docker compose exec -T db psql -U app -d app -At
````

</details>

**Bash**: On the running stack: check row counts, the repeat, the refusals, cancel, and the plan of the sample query

````bash
B=localhost:8080/api && psql_() { docker compose exec -T db psql -U app -d app -At "$@"; } && psql_ -c "SELECT campaign_id, count(*), count(DISTINCT (user_id, channel)) FROM messages GROUP BY 1 ORDER BY 1" && curl -s -o /dev/null -w 'repeat approve: %{http_code}\n' -X POST $B/campaigns/2/approve -H 'Content-Type: application/json' -d '{"content_version":2}' && curl -s -X POST $B/campaigns/2/approve -H 'Content-Type: application/json' -d '{"content_version":1}' | python3 -c 'import sys,json; e=json.load(sys.stdin); print("other version:", e["error"]["code"], e["campaign"]["status"])' && curl -s -X POST $B/campaigns/2/cancel | python3 -c 'import sys,json; e=json.load(sys.stdin); print("cancel while sending:", e["error"]["code"], "-", e["error"]["message"])' && curl -s -X POST $B/campaigns/2/approve | python3 -c 'import sys,json; e=json.load(sys.stdin); print("no version:", e["error"]["code"], e["error"]["problems"][0]["field"], e["error"]["problems"][0]["code"])' && ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"to cancel"}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])') && for i in 1 2; do curl -s -X POST $B/campaigns/$ID/cancel | python3 -c 'import sys,json; c=json.load(sys.stdin); print("cancel draft:", c["status"], c["approved_at"])'; done && psql_ -c "SELECT campaign_id, count(*) FROM messages GROUP BY 1 ORDER BY 1" && psql_ -c "EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF) SELECT u.first_name, u.city, bool_or(m.channel =
… (cut; 1 lines in total)
````

<details><summary>Result (24 lines)</summary>

````text
1|944|944
2|944|944
repeat approve: 200
other version: stale_version sending
cancel while sending: wrong_status - The campaign changed, and this action is no longer possible.
no version: validation_failed content_version required
cancel draft: cancelled None
cancel draft: cancelled None
1|944
2|944
        ->  Nested Loop (actual rows=11.00 loops=1)
              Buffers: shared hit=39
              ->  Index Scan using messages_campaign_id_user_id_channel_key on messages m (actual rows=11.00 loops=1)
                    Index Cond: (campaign_id = 2)
                    Index Searches: 1
                    Buffers: shared hit=6
              ->  Index Scan using users_pkey on users u (actual rows=1.00 loops=11)
                    Index Cond: (id = m.user_id)
                    Index Searches: 11
                    Buffers: shared hit=33
Planning:
  Buffers: shared hit=238
Planning Time: 0.621 ms
Execution Time: 0.079 ms
````

</details>

**Bash**: Stop this worktree's stack and read the decision rows that need evidence

````bash
docker compose down --volumes 2>&1 | tail -2; sed -n 41p DECISIONS.md; sed -n 51p DECISIONS.md; sed -n 576,600p DECISIONS.md; sed -n 20,32p DECISIONS.md | cut -c1-260
````

<details><summary>Result (41 lines)</summary>

````text
Network work-item-9-65818c_default Resource is still in use 
 Volume work-item-9-65818c_dbdata Removed 
| 14 | Consent enforcement | In backend SQL at materialization and again at send, never in the rule. Users without consent get a `skipped` row. | The rule cannot remove a filter it never contained, and the second check covers a revocation between approval and send. |
| 29 | Audience numbers are counted, not stored | Until approval every response recounts the audience from the rule. After approval it is read from the message rows. The campaign list shows no audience size. | "The last 30 days" moves, so a stored count drifts. The approval dialog refetches, so the number on its button is current. It costs a count query per read, which a cache would take over at real scale. |
**Why.** An author who has not seen the implementation cannot write tests that mirror its bugs. Red-then-green commits show how AI output was verified.

**Cost, and when to revisit.** A spec test can be wrong; the fix is a separate, approved commit. The lock is tamper-evident, not tamper-proof: a lock that was rewritten or emptied by hand passes `make verify-spec`. It shows in the diff, where a red commit should add lines to the lock and change none, and a removed entry is named as not locked yet. The hook compares paths as written, so a path in another letter case gets past it on macOS, and `make verify-spec` then fails. A spec test that was never locked is named by `make verify-spec` and does not fail it. The hook needs `python3` on the host. A new `spec-writer` run cannot overwrite a file it did not write, so a correction continues the run that wrote the file.

**Status:** rails built in item 4; three of the six parts are done (items 5, 6 and 7), three are planned. **Evidence.** To fill: the red and green commits of the other three parts.

From item 7, the content validator:

- **Stubs `3293a44`, red `930b21e`, green `d6ade43`.** The red commit holds the spec file and one new line in `spec-tests.lock`, and nothing else. The green commit holds `internal/content/content.go` and nothing else.
- **The human approved the stubs first.** Item 6 had gone from stubs to the spec-writer without that step. Here the stubs were shown with the nine points they decided beyond the plan, and the spec-writer started only after "seems good".
- **One `spec-writer` run.** It got the `go doc -all` of the stubs, the item's spec list, the two lines of the case and what the stubs return. It got no function 
… (cut; 41 lines in total)
````

</details>

The stack check passed (twenty approvals at once gave 944 rows for 472 people, the double click sent one request). Writing the docs now: API contract, plan, decisions, CLAUDE.md.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- **After approval the audience is read from the campaign's message rows.** `no_consent` is the skipped rows, and `sample` is drawn from the recipients.
````

With:

````text
- **After approval the audience is read from the campaign's message rows.** `matched` is the people who have messages, `no_consent` is the skipped rows, and `sample` is the five recipients with the lowest ids. A sample person's `sms_consent` and `email_consent` then say that their message on that channel is not skipped. So the audience of an approved campaign no longer moves when a user moves, buys or withdraws consent; only the sample's name and city are the user's current ones.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- **A repeat is a 200 too.** If the campaign is already `sending` or `completed` and was approved with this `content_version`, the answer is 200 with the campaign as it is at that moment. `status` and `delivery` move as sending progresses, so two answers are the same campaign, not the same bytes.
- **409** `stale_version`: the content is not the version the marketer saw.
- **409** `wrong_status`: `draft`, `audience_ready` or `cancelled`.
- **409** `audience_empty`: no message would be queued. Nothing changes.
- **422** `validation_failed`: `content_version` is `required`.

### POST /campaigns/{id}/cancel

- **200** with the campaign, `status: "cancelled"`. A repeat on a cancelled campaign is a 200 too.
- **409** `wrong_status` from `sending` on.
````

With:

````text
- **A repeat is a 200 too.** If the campaign is already `sending` or `completed` and was approved with this `content_version`, the answer is 200 with the campaign as it is at that moment. `status` and `delivery` move as sending progresses, so two answers are the same campaign, not the same bytes. A repeat adds no message and touches none, and `approved_at` stays. Of any number of approvals sent at once, one makes the transition and all answer 200.
- **409** `stale_version`: the content is not the version the marketer saw. A `sending` or `completed` campaign answers the same to an approval that carries another version than the one it was approved with.
- **409** `wrong_status`: `draft`, `audience_ready` or `cancelled`, whatever version the request carries.
- **409** `audience_empty`: no 
… (cut; 13 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at` | `approved_at`; `audience` read from messages after approval | 9 |
| | | `completed_at` | 11 |
````

With:

````text
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at` | `completed_at` | 11 |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| Approve | No body. Queues every user on both channels, whatever the rule and the consent | `content_version`; `audience_empty`; the rule's audience, with `skipped` rows by consent | 9 |
| Cancel | Missing | As above | 9 |
````

With:

````text

````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| Schema | | `approved_at` | 9 |
| | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
````

With:

````text
| Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The email layout is a placeholder until item 15, and approval still queues every user.
````

With:

````text
Approval is idempotent and queues the rule's audience, with `skipped` rows where consent is missing, and a campaign can be cancelled before it (item 9). The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 9 | Approval and materialization | yes | M | todo |
````

With:

````text
| 9 | Approval and materialization | yes | M | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**Done when.** The spec tests are green, and a double click on the bare page is harmless.
````

With:

````text
**Done when.** The spec tests are green, and a double click on the bare page is harmless.

**Outcome.** Built as listed. The evidence is in `DECISIONS.md` entries 11, 15 and 22 and rows 14 and 29. Decided while building, each written into `docs/API.md`:

- An approved campaign answers 409 `stale_version` to an approval that carries another version than the one it was approved with.
- A draft, an `audience_ready` and a cancelled campaign answer `wrong_status` whatever version the request carries: the status decides before the version.
- `audience_empty` rolls the whole approval back. No row is kept, not even a skipped one.
- `campaign.Approve` is idempotent itself, so the handler decides nothing about a repeat. `ErrAudienceEmpty` is an `ErrConflict`.
- Cancel on a cancelled campaign is a 
… (cut; 12 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**Done when.** The spec tests are green, and a 5,000-user campaign under the default failure rates completes with zero duplicates at the provider.
````

With:

````text
**From item 9.**

- The locked `TestApprovalAfterCompletionIsANoOp` completes a campaign with `UPDATE campaigns SET status = 'completed'` and nothing else. So `completed_at` cannot get a CHECK that needs it set whenever the status is `completed`, as `approved_at` has: that statement would then fail and the locked test with it. A CHECK in one direction is fine: `completed_at IS NULL OR status = 'completed'`.
- The audience of an approved campaign is read from the message rows. A row that turns `skipped` at send therefore moves that person from `reachable` to `no_consent` on that channel.
- The same test compares every column of every message row before and after a repeated approval, so nothing in the approval path may touch a row that exists.
- Approval inserts `pending` rows with `
… (cut; 8 lines in total)
````

</details>

**Bash**: Read item 16 to add what it inherits from this item

````bash
grep -n -A14 '^### 16. Frontend' docs/PLAN.md
````

<details><summary>Result (15 lines)</summary>

````text
625:### 16. Frontend: approval, dashboard, states
626-
627-**Build.**
628-
629-- Approval: confirmation with per-channel counts, the button disabled while the request is in flight, a 409 handled by reloading the state.
630-- Dashboard: per-channel progress, retrying, failed with reasons, skipped, send rate, completed. "Finishing up" follows item 13's cut 6.
631-- Remaining states on every screen: loading, empty, not found, server error, refresh at every step.
632-- Vitest tests for the stream reducer and the helpers.
633-
634-**Done when.** Every failure path in the flow diagram has a visible, recoverable state, and `make test` includes the Vitest run.
635-
636-### 17. Scheduled sending (optional)
637-
638-**Build.** An optional `send_at` on approval sets the messages' initial `next_attempt_at`. The campaign shows as scheduled until then.
639-
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Vitest tests for the stream reducer and the helpers.

**Done when.** Every failure path in the flow diagram has a visible, recoverable state, and `make test` includes the Vitest run.
````

With:

````text
- Vitest tests for the stream reducer and the helpers.

**From item 9.** Approve sends the `content_version` of the campaign the dialog shows. A repeat answers 200, so a double click needs no special case. Approve can answer 409 `audience_empty` when everyone withdrew consent after the copy was saved. `POST /campaigns/{id}/cancel` exists and has no button yet; a repeat answers 200.

**Done when.** Every failure path in the flow diagram has a visible, recoverable state, and `make test` includes the Vitest run.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** the content version is implemented (item 7); approval is item 9. **Evidence.** A save carries
````

With:

````text
**Status:** implemented: the content version in item 7, approval and cancel in item 9. **Evidence.** A save carries
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
the condition is in the UPDATE of `campaign.StartGeneration`, see row 27). To fill: approval spec tests.
````

With:

````text
the condition is in the UPDATE of `campaign.StartGeneration`, see row 27).

Approval and cancel (item 9): stubs `ad4d1dc`, red `19898a8`, green `0d5897d`.

- **The spec.** `internal/httpapi/approval_spec_test.go` holds eight tests for the seven entries of the plan, through HTTP against Postgres. Against the stubs each failed on its own assertion, because approve and cancel answered 500.
- **The code.** `campaign.Approve` is one transaction. A conditional UPDATE on status and `content_version` sets `approved_at`, and one `INSERT … SELECT` from the compiled rule adds the rows. A call whose UPDATE matched nothing returns nil when that version is already approved, which is what makes a repeat a 200. A call that would insert no pending row returns `ErrAudienceEmpty` and rolls everything back. `
… (cut; 9 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| The rule cannot remove a filter it never contained, and the second check covers a revocation between approval and send. |
````

With:

````text
| The rule cannot remove a filter it never contained, and the second check covers a revocation between approval and send. Materialization is built (item 9, `0d5897d`): the statement that inserts the rows reads consent from `users` and writes `pending` or `skipped`, and `TestApprovalSkipsTheChannelsWithoutConsent` (`internal/httpapi/approval_spec_test.go`) asserts the exact rows of every fixture user. The check at send is item 11. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
It costs a count query per read, which a cache would take over at real scale. |
````

With:

````text
It costs a count query per read, which a cache would take over at real scale. The read from the rows is built (item 9, `recipients` in `internal/campaign/audience.go`): `TestAudienceIsFixedAtApproval` moves every user to another city and withdraws every consent after approval, and the audience stays. The sample's five people come off the unique index in order: 0.08 ms on a campaign of 944 rows. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** planned. **Evidence.** To fill: the chaos run asserted at the provider ledger.
````

With:

````text
**Status:** the approval guard is built (item 9); the worker's guards are item 11. **Evidence.** The first row: twenty concurrent approvals leave one row for each (user, channel) and one `approved_at` (`TestApprovalTwentyAtOnceQueueOneSetOfMessages`). The fifth row: a user with four matching events gets one row per channel (`TestApprovalQueuesOneRowPerChannelForAUserMatchedThroughSeveralEvents`). The last row: `TestApproveWithAStaleVersionCreatesNoRows`. All three are in `internal/httpapi/approval_spec_test.go`. To fill: the chaos run asserted at the provider ledger.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** rails built in item 4; three of the six parts are done (items 5, 6 and 7), three are planned. **Evidence.** To fill: the red and green commits of the other three parts.

From item 7, the content validator:
````

With:

````text
**Status:** rails built in item 4; four of the six parts are done (items 5, 6, 7 and 9), two are planned. **Evidence.** To fill: the red and green commits of the other two parts.

From item 9, idempotent approval:

- **Stubs `ad4d1dc`, red `19898a8`, green `0d5897d`.** The red commit holds the spec file and one new line in `spec-tests.lock`, and nothing else.
- **The human approved the stubs first.** They were shown with six points they decided beyond the plan, and the spec-writer started only after "Yes, go ahead".
- **One `spec-writer` run.** These tests go through HTTP, so beside the `go doc` of the stubs it got the endpoints' contract from `docs/API.md`, the schema, the fixture, the item's spec list and the lines of the case. It got no function body, and it made one Write call. It was 
… (cut; 14 lines in total)
````

</details>

Docs are written. Running the full `make test` now, then the docs commit and the session export.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
  content_version: number
  created_at: string
}
````

With:

````text
  content_version: number
  created_at: string
  approved_at: string | null
}
````

</details>

**Bash**: Run the whole test suite: spec lock check, Go unit and integration tests, and the web tests

````bash
make test 2>&1 | grep -E '^(ok|FAIL|---|\?|not locked|make|.*: OK$|.*FAILED)|Test Files|Tests |passed|failed|error' | cut -c1-200 | tail -40; echo "exit: ${PIPESTATUS[0]}"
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
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.012s
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.425s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.299s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.028s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.569s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.025s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.052s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
[2m Test Files [22m [1m[32m1 passed[39m[22m[90m (1)[39m
[2m      Tests [22m [1m[32m2 passed[39m[22m[90m (2)[39m
exit:
````

</details>

**Bash**: Type-check and build the web image, and confirm the spec file and lock are unchanged since red

````bash
docker compose build web 2>&1 | grep -E 'vue-tsc|error|built in|Built|ERROR' | tail -5; git status --short; git diff 19898a8 HEAD --stat -- internal/httpapi/approval_spec_test.go spec-tests.lock | tail -1; echo "spec diff since red: $(git diff 19898a8 -- internal/httpapi/approval_spec_test.go spec-tests.lock | wc -l | tr -d ' ') lines"
````

<details><summary>Result (7 lines)</summary>

````text
Image work-item-9-65818c-web Built 
 M CLAUDE.md
 M DECISIONS.md
 M docs/API.md
 M docs/PLAN.md
 M web/src/api.ts
spec diff since red: 0 lines
````

</details>

**Bash**: Commit the docs and look at how earlier sessions were exported

````bash
git add -A && git commit -q -m "docs: item 9 done; the contract, the plan and decisions 11, 14, 15, 22 and 29 carry it

docs/API.md says what the spec tests pinned: another version on an
approved campaign is stale_version, the status decides before the
version, an empty approval keeps no row, and what the audience is after
approval. The plan notes what items 11 and 16 inherit, among them that
the locked completion test limits how completed_at may be constrained.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>" && git log --oneline -5 && ls ai-sessions | tail -8 && sed -n 1,40p ai-sessions/render.py | head -60
````

<details><summary>Result (53 lines)</summary>

````text
75b3b3c docs: item 9 done; the contract, the plan and decisions 11, 14, 15, 22 and 29 carry it
0d5897d feat(campaign): idempotent approval and cancel (green)
19898a8 test(httpapi): approval spec tests (red)
ad4d1dc feat(campaign): types and stubs for approval and cancel
5adaa88 docs: export the evals session (work item 8)
07-design-handoff-review.md
08-verification-rails.md
09-segment-audience.md
10-llm-layer.md
11-phantom-rule-unknown-cities.md
12-content.md
13-evals-model-defaults.md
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

**Review (`/ponytail-review`) of `ad4d1dc`, `19898a8`, `0d5897d`**

What this change does: Approving a campaign now takes the version of the messages the marketer saw. One database transaction moves the campaign to `sending` and inserts one row per matched person and channel, `pending` with consent and `skipped` without. A repeat gets the same 200, a campaign can be cancelled before approval, and after approval the audience is read from those rows.

I assumed the load in the repo: one marketer, a seed of a few thousand users, one API process.

**Should fix**

1. **The contract still described the old approve** (`docs/API.md`, "Differences from the skeleton"; `CLAUDE.md` status line)
   - **What this is:** The table that lists where the code still differs from the contract, and the status paragraph every session reads first.
   - **Problem:** After the green commit both still said approval queues every user and that cancel is missing. The project rule is that a shape change updates the contract in the same change.
   - **Fix:** Done in `75b3b3c`: the rows are removed and the approve and cancel sections say what the tests pinned.
   - **If we skip it:** The next session builds on a wrong description.

2. **The locked completion test limits item 11** (`internal/httpapi/approval_spec_test.go:478`)
   - **What this is:** The test completes a campaign with `UPDATE campaigns SET status = 'completed'` and nothing else.
   - **Problem:** If item 11 gives `completed_at` the same two-way CHECK as `approved_at`, that statement fails and a locked test goes red.
   - **Fix:** Done as a note in item 11 of the plan: a one-way CHECK is fine.
   - **If we skip it:** Item 11 hits a locked test it may not edit.

**Nice to have**

3. **The page's type lacked `approved_at`** (`web/src/api.ts`)
   - **What this is:** The TypeScript shape of a campaign.
   - **Problem:** Its header says it follows the backend, and the backend now sends the field.
   - **Fix:** Done, one line.
   - **If we skip it:** Nothing breaks; item 14 rewrites these types.

Verdict: Ship. All three are already fixed or noted.

Not checked: one early run of the HTTP tests from the host failed before I had kept its output; more on that in the summary.

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`

**Bash**: Read the note on exporting a session and the header of the last exported session

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/export-the-session-yourself.md; cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-9-65818c && sed -n 1,16p ai-sessions/13-evals-model-defaults.md | cut -c1-600; git show --stat --format='%s%n%b' 5adaa88 | head -12
````

<details><summary>Result (39 lines)</summary>

````text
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
# Session 13: Evals and model defaults (work item 8)

It began with two things left from item 7. A regeneration note such as "Shorter" now travels with the saved copy, so Claude changes that copy and keeps a manual edit. The human's question about a generation racing a saved edit was answered from the SQL and with tests: the edit is never overwritten, and the reverse order, a stale tab generating over an edit, was a gap. That gap was closed in a side session (POST content carries content_version) and merged here. Then work item 8: an eval harness, cmd/eval, that runs 18 golden cases through the product's own model layer, with graders that are tes

Claude Code session, 01 Dec 2026 12:47 to 01 Dec 2026 15:47 UTC. Model `claude-fable-5-2`. 5 prompts, 274 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. 
… (cut; 39 lines in total)
````

</details>
