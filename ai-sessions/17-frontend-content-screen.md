# Session 17: Frontend content screen and email layout (work item 15)

Work item 15, not a TDD item. A session on work item 11 was running in parallel and item 12 was to follow, so the session first compared the files of all three and planned around the few real overlaps: one line of CLAUDE.md, the number of this export, BareSteps.vue and the host ports. It then ported the handoff's email layout into internal/content, with the Outlook wrapper held by a test, and built the Messages screen of frames M1 to M18: the paced reveal, the retry, the failure with its draft, the editor, the note for a rewrite and the email as the server's HTML in a sandboxed frame. Each state was shown in the browser and compared with its frame by measurement, which found four bugs. /ponytail-review found seven things, all fixed, and make test passed.

Claude Code session, 02 Dec 2026 09:11 to 02 Dec 2026 09:56 UTC. Model `claude-fable-5-2`. 1 prompts, 214 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

This export was taken before its own commit and before the merge to main: those steps, and the closing message, are not in it.

---

## Prompt 1 (02 Dec 09:11 UTC)

Let's start work item 15, but keep in mind that A parallel session for work item 11 is running and I will start work item 12 after it is finished. So consider any clashes before starting and plan accordingly.

### Claude

**Plan**

- [ ] Read items 15, 11, 12 in the plan
- [ ] Inspect item 11 session's branch and files
- [ ] Map file overlaps and clash risks
- [ ] Restate item 15 scope with clash plan

**Bash**: List the plan's headings and length

````bash
grep -n '^#\{1,4\} ' docs/PLAN.md | head -80 && wc -l docs/PLAN.md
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
553:### 13. Design handoff review
599:### 14. Frontend: foundation, brief, audience
628:### 15. Frontend: content screen and email layout
650:### 16. Frontend: approval, dashboard, states
663:### 17. Scheduled sending (optional)
673:### 18. Submission (mandatory)
683:## Suggested pace
699:## Deferred and out of scope
     734 docs/PLAN.md
````

</details>

**Bash**: List worktrees, recent branches and main's latest commits

````bash
git worktree list && git branch -a --sort=-committerdate | head -20 && git log --oneline -5 main
````

<details><summary>Result (44 lines)</summary>

````text
~/projects/smart-campaign-composer                                                      6020e4d [main]
~/projects/smart-campaign-composer/.claude/worktrees/case-study-architecture-2d3d30     c9c6d29 [claude/case-study-architecture-2d3d30]
~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def 38a2150 [claude/concurrent-campaign-content-f67def]
~/projects/smart-campaign-composer/.claude/worktrees/elegant-snyder-eb0f22              38bd62c [claude/elegant-snyder-eb0f22]
~/projects/smart-campaign-composer/.claude/worktrees/phantom-rule-unknown-cities-3a716e e7529a5 [claude/phantom-rule-unknown-cities-3a716e]
~/projects/smart-campaign-composer/.claude/worktrees/plan-work-item-4-54ca6e            ca84150 [claude/plan-work-item-4-54ca6e]
~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6       df42329 [claude/ponytail-docs-tooling-ffbec6]
~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959  7f4f40e [claude/product-screens-api-design-8ba959]
~/projects/smart-campaign-composer/.claude/worktrees/regeneration-race-condition-273126 5adaa88 [claude/regeneration-race-condition-273126]
~/projects/smart-campaign-composer/.claude/worktrees/wizardly-joliot-db5f91             3326f77 [claude/project-setup-bb31ea]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7                a147911 [claude/work-item-10-ebe1c7]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f         c2bed30 [claude/work-item-11-docker-b0ce5f]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-13-design-review-93a162  ac2695f [claude/work-item-13-design-review-93a162]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1         6020e4d [claude/work-item-14-docker-f944d1]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2       6020e4d [claude/work-item-15-planning-02a0b2]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd            abc42a3 [claude/work-item-5-plan-8382bd]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-6-plan-2516e6            1aa36ec [claude/work-item-6-plan-2516e6]
~/projects/smart-campaign-composer/.claude/
… (cut; 44 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/PLAN.md`

**Bash**: Show what the item 11 branch has committed and what is uncommitted in its worktree

````bash
echo '--- item 11 branch vs main: commits ---' && git log --oneline main..claude/work-item-11-docker-b0ce5f && echo '--- merge base ---' && git merge-base main claude/work-item-11-docker-b0ce5f && echo '--- committed files changed on item 11 branch ---' && git diff --stat main...claude/work-item-11-docker-b0ce5f && echo '--- uncommitted in item 11 worktree ---' && git -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f status --short
````

<details><summary>Result (13 lines)</summary>

````text
--- item 11 branch vs main: commits ---
c2bed30 feat(campaign): completed_at in the campaign
1d9eca5 feat(sender): types and stubs for the worker
--- merge base ---
a147911046d30a48074054e57a6d447ac3ab9069
--- committed files changed on item 11 branch ---
 cmd/worker/main.go            |  12 +-
 internal/campaign/campaign.go |   7 +-
 internal/db/schema_test.go    |   1 +
 internal/sender/sender.go     | 270 +++++++++++++++++++++++++++++-------------
 migrations/00001_init.sql     |   6 +-
 5 files changed, 209 insertions(+), 87 deletions(-)
--- uncommitted in item 11 worktree ---
````

</details>

**Bash**: Read the saved notes on parallel sessions, Docker, frames and the browser pane

````bash
cd ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory && for f in parallel-sessions-land-on-main docker-runtime-is-orbstack untracked-files-live-in-main-checkout browser-pane-blocks-sandboxed-iframes compare-frames-by-measurement run-button-commands-run-in-the-worktree name-the-leftover-test-campaigns; do echo "=== $f"; sed -n '1,60p' $f.md; done
````

<details><summary>Result (128 lines)</summary>

````text
=== parallel-sessions-land-on-main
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
=== docker-runtime-is-orbstack
---
name: docker-runtime-is-orbstack
description: "Docker on this Mac is OrbStack and may be stopped at session start; `orbctl start` brings it up in seconds"
metadata:
  node_type: memory
  type: reference
  originSessionId: db0283e7-4754-44c7-a937-65a789f58feb
  modified: 2026-12-02T08:21:37.744Z
---

Docker on this machine is provided by OrbStack, not Docker Desktop. On 2026-11-29, at the start of the walking-skeleton session, the daemon was down: `docker ps` failed with `dial unix ~/.orbstack/run/docker.sock: connect: no such file or directory`. `orbctl start` (at `/opt/homebrew/bin/orbctl`) brought it up in about two seconds.

I started it without asking, and the user has not said whether that is fine as a habit. It is their local container runtime and starting it is easy to undo, but say that you did it.
… (cut; 128 lines in total)
````

</details>

**Bash**: List frontend, content package, lock file, design handoff, sessions and compose files

````bash
echo '--- web/src' && wc -l web/src/* web/src/**/* 2>/dev/null | sort -k2 && echo '--- internal/content' && wc -l internal/content/* && echo '--- spec lock' && cat spec-tests.lock && echo '--- design' && ls design design/email design/frames 2>/dev/null | head -80 && echo '--- ai-sessions' && ls ai-sessions && echo '--- compose/override' && ls -la compose*.yaml docker-compose*.yaml 2>/dev/null; ls -la ~/projects/smart-campaign-composer/compose*.yaml ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/compose*.yaml ~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1/compose*.yaml 2>/dev/null
````

<details><summary>Result (158 lines)</summary>

````text
--- web/src
    5698 total
      40 web/src/App.vue
      40 web/src/App.vue
      77 web/src/AppIcon.vue
      77 web/src/AppIcon.vue
     476 web/src/AudienceStep.vue
     476 web/src/AudienceStep.vue
     143 web/src/BareSteps.vue
     143 web/src/BareSteps.vue
     627 web/src/CampaignPage.vue
     627 web/src/CampaignPage.vue
      69 web/src/ConfirmDialog.vue
      69 web/src/ConfirmDialog.vue
      55 web/src/DemoBanner.vue
      55 web/src/DemoBanner.vue
      89 web/src/DropMenu.vue
      89 web/src/DropMenu.vue
     430 web/src/HomePage.vue
     430 web/src/HomePage.vue
      68 web/src/StatusLabel.vue
      68 web/src/StatusLabel.vue
      50 web/src/api.test.ts
      50 web/src/api.test.ts
     202 web/src/api.ts
     202 web/src/api.ts
     331 web/src/base.css
     331 web/src/base.css
      20 web/src/format.test.ts
      20 web/src/format.test.ts
… (cut; 158 lines in total)
````

</details>

**Bash**: Show how the worker and others call the email renderer, and item 11's shared-file changes

````bash
echo '--- item 11 sender.go: content uses' && git show claude/work-item-11-docker-b0ce5f:internal/sender/sender.go | grep -n 'content\.' ; echo '--- main sender.go: content uses' && grep -n 'content\.' internal/sender/sender.go; echo '--- all callers of content.Email / Render / Measure' && grep -rn 'content\.\(Email\|Render\|Measure\)' --include=*.go . | grep -v '^./internal/content/'; echo '--- item 11 diff of campaign.go, migration, schema_test' && git diff main...claude/work-item-11-docker-b0ce5f -- internal/campaign/campaign.go migrations/00001_init.sql internal/db/schema_test.go
````

<details><summary>Result (75 lines)</summary>

````text
--- item 11 sender.go: content uses
174://  3. Length. An sms message whose SMS is over content.SMSLimit, and an email message whose
175://     subject is over content.SubjectLimit, counted as content.Measure counts with the
179://     is the recipient's phone or email, text is content.Render of the SMS, subject is
180://     content.Render of the subject, and html is content.Email of the rendered subject and
--- main sender.go: content uses
28:	Content   content.Content
75:	payload := map[string]string{"to": m.Phone, "text": content.Render(m.Content.SMS, m.FirstName)}
77:		subject := content.Render(m.Content.EmailSubject, m.FirstName)
78:		html, err := content.Email(subject, content.Render(m.Content.EmailBody, m.FirstName))
--- all callers of content.Email / Render / Measure
(eval):1: no matches found: --include=*.go
--- item 11 diff of campaign.go, migration, schema_test
diff --git a/internal/campaign/campaign.go b/internal/campaign/campaign.go
index 874529a..48b69d2 100644
--- a/internal/campaign/campaign.go
+++ b/internal/campaign/campaign.go
@@ -50,6 +50,9 @@ type Campaign struct {
 	// ApprovedAt is when sending started, on the database clock. It is null until the campaign
 	// is approved and never changes afterwards.
 	ApprovedAt *time.Time `json:"approved_at"`
+	// CompletedAt is when the worker found no open message left, on the database clock. It is
+	// null until the campaign is completed.
+	CompletedAt *time.Time `json:"completed_at"`
 }
 
 // Rule is a stored rule as the API shows it.
@@ -86,9 +89,9 @@ func Get(ctx context.Context, db *pgxpool.Pool, id int64) (Campaign, error) {
 	var c Campaign
 	var rule *segment.Rule
… (cut; 75 lines in total)
````

</details>

**Bash**: Read the email renderer, its template and tests, and find every caller

````bash
echo '--- email.go' && cat internal/content/email.go && echo '--- email.html' && cat internal/content/email.html && echo '--- email_test.go' && cat internal/content/email_test.go && echo '--- callers' && grep -rn "content\.\(Email\|Render\|Measure\)" --include='*.go' . | grep -v '^./internal/content/' && echo '--- spec test mentions of Email' && grep -n 'Email(' internal/content/content_spec_test.go | head -20 && echo '--- other tests that read the email html' && grep -rln "email-preview\|\"html\"\|<!doctype\|<html" --include='*_test.go' .
````

<details><summary>Result (110 lines)</summary>

````text
--- email.go
package content

import (
	_ "embed"
	"html/template"
	"regexp"
	"strings"
)

// The layout is a placeholder. Item 15 replaces the file with the layout of the design
// handoff, and this code stays.
//
//go:embed email.html
var layoutHTML string

var layout = template.Must(template.New("email").Parse(layoutHTML))

// blankLines is what separates two paragraphs: one empty line or more.
var blankLines = regexp.MustCompile(`\n([ \t]*\n)+`)

// Email returns the HTML of one email: the subject and the body as one recipient receives
// them, which is after Render, set into the layout.
//
// Both are plain text. They reach the layout as data of an html/template, so whatever they
// hold is escaped, and text never becomes markup. A blank line in the body separates two
// paragraphs, and a line break inside a paragraph stays a line break.
func Email(subject, body string) (string, error) {
	var paragraphs [][]string // each paragraph as its lines
	for _, paragraph := range blankLines.Split(strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n")), -1) {
… (cut; 110 lines in total)
````

</details>

**Bash**: Read item 11's send contract, the handoff email layout, compose file and Makefile

````bash
echo '--- item 11 sender.go lines 150-200' && git show claude/work-item-11-docker-b0ce5f:internal/sender/sender.go | sed -n '150,200p' && echo '--- design email layout' && cat -n design/email/email-layout.html && echo '--- compose.yaml' && cat compose.yaml && echo '--- item 11 override' && cat ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/compose.override.yaml && echo '--- Makefile' && cat Makefile
````

<details><summary>Result (281 lines)</summary>

````text
--- item 11 sender.go lines 150-200
// another attempt with the same Idempotency-Key can find that out, so the row is tried again
// even when its attempts are used up.
func Reap(ctx context.Context, db *pgxpool.Pool, stale time.Duration) (int64, error) {
	return 0, ErrNotImplemented
}

// Config is what Run runs with. Only ProviderURL is required. A zero value in any other field
// means its default.
type Config struct {
	ProviderURL string        // the provider's base URL, without a slash at its end
	Policy      Policy        // default DefaultPolicy
	Rate        float64       // requests a second on each channel; default 100
	Timeout     time.Duration // how long one request may take; default 5 s
	Stale       time.Duration // the age at which a claim is reaped; default 30 s. Keep it well above Timeout
}

// Run is the worker. It sends every message that can be claimed, on both channels, until ctx
// is cancelled. Exactly one Run may work on a database: the rate cap lives in its process.
//
// An attempt at a claimed message goes through these steps:
//
//  1. The recipient and the campaign's content are read from the database as they are now.
//  2. Consent. If the recipient does not consent to the message's channel now (sms_consent,
//     email_consent), the message is finalized Skipped and nothing is sent.
//  3. Length. An sms message whose SMS is over content.SMSLimit, and an email message whose
//     subject is over content.SubjectLimit, counted as content.Measure counts with the
//     recipient's own first name, is finalized Failed with TooLong and nothing is sent.
//  4. The attempt waits on the limiter of its channel.
//  5. One POST to ProviderURL + "/sms" or "/email", with the body the provider asks for: to
… (cut; 281 lines in total)
````

</details>

Still mapping the overlap: I've read items 11, 12 and 15 and item 11's branch so far; now reading the frontend files and the tests that both sessions could touch.

**Bash**: Read tests that check the email HTML, the preview handler, and the bare steps component

````bash
echo '--- tests that look at the email html' && grep -n "html\|<p \|<title\|email-preview" internal/mockprovider/mockprovider_test.go internal/httpapi/approval_test.go internal/httpapi/content_test.go | head -40 && echo '--- preview handler' && sed -n '246,275p' internal/httpapi/content.go && echo '--- BareSteps.vue' && cat web/src/BareSteps.vue && echo '--- where CampaignPage uses BareSteps / streaming / writing' && grep -n "BareSteps\|streaming\|writing\|AudienceStep\|import " web/src/CampaignPage.vue | head -60
````

<details><summary>Result (210 lines)</summary>

````text
--- tests that look at the email html
internal/httpapi/content_test.go:693:		resp, err := http.Get(url + "/email-preview")
internal/httpapi/content_test.go:699:			t.Fatalf("GET email-preview: %d, want %d", resp.StatusCode, want)
internal/httpapi/content_test.go:715:	request(t, "GET", api.URL+"/campaigns/999/email-preview", ``, http.StatusNotFound, nil)
internal/httpapi/content_test.go:722:	html, header := preview(http.StatusOK)
internal/httpapi/content_test.go:723:	for _, want := range []string{"text/html; charset=utf-8\n", "<title>Ayşe için &lt;b&gt;%30&lt;/b&gt;</title>", ">Merhaba Ayşe,</p>", "&lt;script&gt;alert(1)&lt;/script&gt;"} {
internal/httpapi/content_test.go:724:		if !strings.Contains(html, want) {
internal/httpapi/content_test.go:725:			t.Errorf("the preview does not hold %q:\n%s", want, html)
internal/httpapi/content_test.go:728:	if strings.Contains(html, "<script") || strings.Contains(html, "{{first_name}}") || header.Get("Content-Security-Policy") == "" {
internal/httpapi/content_test.go:729:		t.Errorf("the preview runs a script, kept the variable, or has no policy:\n%s", html)
internal/httpapi/content_test.go:736:	if html, _ := preview(http.StatusOK); !strings.Contains(html, ">Merhaba {{first_name}},</p>") {
internal/httpapi/content_test.go:737:		t.Errorf("with an empty sample:\n%s", html)
internal/httpapi/approval_test.go:98:	resp, err := http.Get(url + "/email-preview")
internal/mockprovider/mockprovider_test.go:19:		"email": `{"to":%q,"subject":"Merhaba","html":"<p>Merhaba Ayşe</p>"}`,
internal/mockprovider/mockprovider_test.go:150:		{"no subject", "email", "k", `{"to":"[email removed]","html":"<p>x</p>"}`, "invalid_request"},
internal/mockprovider/mockprovider_test.go:151:		{"no html", "email", "k", `{"to":"[email removed]","subject":"x"}`, "invalid_request"},
internal/mockprovider/mockprovider_test.go:152:		{"no recipient", "email", "k", `{"subject":"x","html":"<p>x</p>"}`, "invalid_request"},
--- preview handler
// emailPreview serves the saved email in the layout, for the first person of the sample: the
// HTML the worker sends to that person. The page shows it in a sandboxed iframe.
func (s *server) emailPreview(w http.ResponseWriter, r *http.Request) {
	c, err := campaign.Get(r.Context(), s.db, pathID(r))
	if err != nil {
		fail(w, err)
		return
	}
	if c.Content == nil {
		writeError(w, http.StatusNotFound, "not_found", "This campaign has no messages yet.", nil, nil)
		return
	}
… (cut; 210 lines in total)
````

</details>

**Bash**: List API client exports, contract and decision headings, shared doc lines, item 11 activity and running stacks

````bash
echo '--- api.ts exports' && grep -n "^export" web/src/api.ts && echo '--- API.md headings' && grep -n '^#\{1,4\} ' docs/API.md && echo '--- API.md mentions of completed_at / delivery' && grep -n "completed_at\|email-preview\|sandbox" docs/API.md | head -30 && echo '--- DECISIONS headings' && grep -n '^#\{1,3\} ' DECISIONS.md | head -60 && echo '--- CLAUDE.md lines both items rewrite' && grep -n "item 15\|item 11\|items 15\|placeholder\|skeleton's" CLAUDE.md && echo '--- item 11 worktree: last activity' && git -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f log -3 --format='%h %ci %s' && ls -la ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/ && echo '--- running stacks' && docker ps --format '{{.Names}}\t{{.Ports}}' 2>&1 | head -30
````

<details><summary>Result (99 lines)</summary>

````text
--- api.ts exports
7:export type Status = 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed' | 'cancelled'
8:export type Channel = 'sms' | 'email'
10:export interface Content {
16:export interface Rule {
22:export interface Reach {
27:export interface Audience {
34:export interface Length {
39:export interface ChannelDelivery {
49:export interface Delivery {
57:export interface Campaign {
73:export interface Summary {
81:export interface Problem {
89:export interface Health {
96:export interface Snapshot {
104:export type ContentEvent =
112:export class ApiError extends Error {
149:export const getHealth = () => call<Health>('GET', '/health')
150:export const listCampaigns = () => call<Summary[]>('GET', '/campaigns')
151:export const getCampaign = (id: string) => call<Campaign>('GET', `/campaigns/${id}`)
152:export const createCampaign = (brief: string) => call<Campaign>('POST', '/campaigns', { brief })
154:export const deriveAudience = (id: string, brief?: string) =>
157:export const approve = (id: string, content_version: number) =>
159:export const cancelCampaign = (id: string) => call<Campaign>('POST', `/campaigns/${id}/cancel`)
165:export async function* generateContent(
177:export async function* ndjson<T>(body: ReadableStream<Uint8Array>): AsyncGenerator<T> {
194:export function followDelivery(id: string, onSnapshot: (snapshot: Snapshot) => void): () => void {
--- API.md headings
1:# API contract
9:## Conventions
… (cut; 99 lines in total)
````

</details>

**Bash**: Check the provider's body limit, the API client's types and generation call, the step rule and the design README outline

````bash
echo '--- provider body limit' && grep -rn "MaxBytes\|LimitReader" internal/mockprovider internal/httpapi | head && echo '--- api.ts Campaign type' && sed -n '55,112p' web/src/api.ts && echo '--- api.ts generation and tail' && sed -n '149,202p' web/src/api.ts && echo '--- steps.ts' && cat web/src/steps.ts && echo '--- exclude file' && cat "$(git rev-parse --git-common-dir)/info/exclude" && echo '--- design README sections' && grep -n '^#\{1,4\} ' design/README.md && wc -l design/README.md
````

<details><summary>Result (164 lines)</summary>

````text
--- provider body limit
internal/mockprovider/mockprovider.go:223:		complete := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&msg) == nil && msg.To != "" &&
internal/httpapi/httpapi.go:319:	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(v)
--- api.ts Campaign type
}

export interface Campaign {
  id: number
  brief: string
  status: Status
  created_at: string
  approved_at: string | null
  completed_at: string | null
  generating: boolean
  rule: Rule | null
  audience: Audience | null // null when rule is
  content: Content | null
  content_version: number
  lengths: { sms: Length; email_subject: Length } | null // null when content is
  delivery: Delivery | null // null before approval
}

export interface Summary {
  id: number
  brief: string
  status: Status
  created_at: string
  delivery: Pick<Delivery, 'total' | 'sent' | 'failed'> | null
}

… (cut; 164 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/API.md`

Clash map is nearly done (the real overlaps are few); now reading the handoff's Messages frames and decision 21 so the scope restatement is accurate.

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/design/README.md`

**Bash**: Read decision 21 on the frontend and the design handoff

````bash
sed -n '521,573p' DECISIONS.md
````

<details><summary>Result (53 lines)</summary>

````text
## 21. Frontend: contract first, design handoff, review gate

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

**Status:** partly built. The contract and the brief are written (item 3), the handoff is reviewed and accepted with cuts (item 13), and Home and the Audience step are ported inside the campaign shell (item 14). The content screen is item 15, and the approval and the delivery are item 16; until then the skeleton's bare steps stand in for them. **Evidence.** The port so far is under "Port, part one" below. From item 3 (`3eb89a6`): the screens were agreed one at a time before either document was written, and rows 28 to 34 record what was decided. `docs/API.md` defines 12 endpoints, 5 stream events and 11 error codes, and ends with the differences from the skeleton and the item that applies each. `docs/DESIGN_BRIEF.md` asks for 57 named frames; a script checked 18 sums in its sample data. `/ponytail-review` found five problems in the two documents, all fixed before the commit. Two would have reached the screen: a speed figure that could never show the rate cap on a four-second campaign, and a time-left division by zero in the first snapshot. From item 1 (`6d1914c`, `92408e8`): in the browser, a refresh at every step restored that step. The two routes are read from `location.pathname` with no router library, and item 14 decides whether the design needs one.

**Port, part one (item 14, Wed 2 Dec 2026, `5029a6f`).** Home and the Audience step, inside the campaign shell: banner, header, stepper, menu, context 
… (cut; 53 lines in total)
````

</details>

**Plan**

- [x] Map clashes with items 11 and 12
- [ ] Set up stack on 8015, frames server
- [ ] Port handoff email layout, with wrapper test
- [ ] Read Messages frames M1 to M18
- [ ] Build generation states: thinking, stream, retry, failure
- [ ] Build SMS and email previews
- [ ] Build edit mode and ask for changes
- [ ] Wire into CampaignPage, trim BareSteps
- [ ] Check every state against frames
- [ ] Run ponytail-review and make test
- [ ] Rebase on main, update docs, export
- [ ] Merge to main fast-forward only

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/compose.override.yaml` (7 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/.claude/launch.json` (11 lines)

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/compare-frames-by-measurement.md`

<details><summary>Change</summary>

Replaced:

````text
`python3 -m http.server 8015 --bind 127.0.0.1 --directory design/frames`, then `preview_start` with `name: "frames"`. Stop it when done.
````

With:

````text
`python3 -m http.server 89NN --bind 127.0.0.1 --directory design/frames` with NN the work item (8915 for item 15), then `preview_start` with `name: "frames"`. Stop it when done. Not 80NN: that range is the stacks' ([[docker-runtime-is-orbstack]]), and item 14's frames port, 8015, is item 15's stack.
````

</details>

**Bash**: Find the memory index line for the frames note and confirm the new files are untracked and ignored

````bash
cd ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory && grep -n "compare-frames" MEMORY.md && git -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2 status --short
````

<details><summary>Result (2 lines)</summary>

````text
13:- [Compare frames by measurement](compare-frames-by-measurement.md) — serve design/frames on 8015, one script in both tabs; pane screenshots lag animations; fake states through `fetch`
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2
````

</details>

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/MEMORY.md`

<details><summary>Change</summary>

Replaced:

````text
serve design/frames on 8015, one script
````

With:

````text
serve design/frames on 89NN (never 80NN, the stacks' range), one script
````

</details>

**Bash**: Pretty-print the Messages frames one element per line into the scratchpad for diffing

````bash
mkdir -p "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames" && S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames" && for f in design/frames/M*.html design/frames/A2.html; do b=$(basename $f .html); python3 -I - "$f" > "$S/$b.txt" <<'EOF'
import re, sys
html = open(sys.argv[1], encoding='utf-8').read()
body = html[html.find('<body'):]
# one element per line
body = re.sub(r'>\s*<', '>\n<', body)
print(body)
EOF
done; wc -l "$S"/*.txt | tail -25; wc -c design/frames/M4.html; grep -c . "$S/M4.txt"
````

<details><summary>Result (25 lines)</summary>

````text
260 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/A2.txt
     188 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M1.txt
     197 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M10.txt
     204 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M11.txt
     209 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M12-failed.txt
     183 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M12.txt
     206 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M13.txt
     198 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M14.txt
     205 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M15.txt
     195 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M16.txt
     184 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M17.txt
     195 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M18.txt
     182 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M2.txt
     166 /private/tmp/
… (cut; 25 lines in total)
````

</details>

*Progress note:* Item 11's branch only touches files unrelated to item 15, so the real clashes are a handful I've planned around: the CLAUDE.md status line (I'll edit it last after rebasing), the ai-sessions number (picked after the final rebase), and the content.Email signature (unchanged). I'm continuing with item 15 now.

**Read** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/M4.txt`

**Bash**: Split each Messages frame into its main area and show how the shell differs from the Ready frame

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames"; cd "$S" && for f in M*.txt; do awk '/<main/{p=1} p{print} /<\/main>/{p=0}' "$f" > "main-$f"; done; wc -l main-M*.txt | head -30; echo; echo '=== header/strip differences per frame vs M4 (non-main lines added)'; for f in M1 M5 M6 M7 M9 M11 M12 M13 M14 M15 M17 M18; do echo "--- $f"; diff <(awk '/<main/{p=1} !p{print} /<\/main>/{p=0}' M4.txt) <(awk '/<main/{p=1} !p{print} /<\/main>/{p=0}' $f.txt) | grep '^>' | cut -c1-400 | head -12; done
````

<details><summary>Result (80 lines)</summary>

````text
110 main-M1.txt
     120 main-M10.txt
     127 main-M11.txt
     132 main-M12-failed.txt
     106 main-M12.txt
     129 main-M13.txt
     121 main-M14.txt
     118 main-M15.txt
     118 main-M16.txt
     118 main-M17.txt
     118 main-M18.txt
     104 main-M2.txt
      88 main-M3.txt
     118 main-M4.txt
     105 main-M5.txt
     130 main-M6.txt
      20 main-M7.txt
      20 main-M8-dropped.txt
      20 main-M8.txt
     109 main-M9.txt
       0 main-Main.txt
    2031 total

=== header/strip differences per frame vs M4 (non-main lines added)
--- M1
> <span style="display: inline-flex; align-items: center; gap: 6px; height: 28px; padding: 0 10px 0 8px; box-sizing: border-box; border-radius: 999px; background: #E8EEFC; color: #1B3FB0; border: 1px solid transparent; font-size: 13px; line-height: 18px; font-weight: 600; white-space: nowrap">
> <circle cx="9" cy="8.5" r="3.2"/>
> <path d="M3 19c.6-3.2 3-5 6-5s5.4 1.8 6 5"/>
> <path d="M15.5 5.6a3.2 3.2 0 010 5.8M17.5 14.4c1.9.7 3.1 2.3 3.5 4.6"/>
> </svg>Audience ready</span>
… (cut; 80 lines in total)
````

</details>

**Bash**: Read the Thinking frame's main area and how the two streaming frames differ from it

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames"; cd "$S" && echo '=================== M1 (full main)'; cat main-M1.txt; echo; echo '=================== M2 vs M1 (added lines)'; diff main-M1.txt main-M2.txt | grep '^[<>]' ; echo '=================== M3 vs M2 (added/removed lines)'; diff main-M2.txt main-M3.txt | grep '^[<>]'
````

<details><summary>Result (149 lines)</summary>

````text
=================== M1 (full main)
<main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 24px">
<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px; min-height: 44px">
<div role="status" style="flex: 1 1 320px; display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; font-size: 16px; line-height: 24px; font-weight: 600">
<svg class="spin" aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#2450D6" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex: none">
<circle cx="12" cy="12" r="8.5" opacity="0.3"/>
<path d="M12 3.5a8.5 8.5 0 018.5 8.5"/>
</svg>
<span>Claude is writing…</span>
</div>
<button type="button" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; height: 36px; padding: 0 12px; box-sizing: border-box; border-radius: 8px; font-size: 14px; line-height: 20px; font-weight: 600; white-space: nowrap; background: #FFFFFF; color: #141B26; border: 1px solid #808A98; cursor: pointer">
<svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex: none">
<rect x="6.5" y="6.5" width="11" height="11" rx="1.5"/>
</svg>Stop</button>
</div>
<div style="display: flex; flex-wrap: wrap; align-items: flex-start; gap: 32px 48px">
<section aria-label="SMS preview" style="flex: 0 1 360px; min-width: 300px; display: flex; flex-direction: column; gap: 16px">
<h2 style="margin: 0; display: flex; align-items: center; gap: 8px; font-size: 16px; line-height: 24px; font-weight: 600">
<svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#47515F" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex: none">
<path d="M4 5.5h16v11H10l-4.5 3.5v-3.5H4z"/>
</svg>SMS</h2>
<div style="position: relative; height: 380px; overflow: hidden; display: flex; justify-content: center">
<div style="width: 320px; height: 480px; flex: none; box-sizing: border-box; border: 8px solid #141B26; border-radius: 44px; background: #FFFFFF; overflow: hidden">
<div style="display: flex; align-items: center; justify-content: space-between; padding: 12px 24px 6px; font-size: 13px; line-height: 18px; font-weight: 600; font-variant-numeric: tabular-nums">
<span>14:02</span>
<svg aria-hidden="true" width="46" height="12" viewBox="
… (cut; 149 lines in total)
````

</details>

**Bash**: Read the retrying, failed, declined and unavailable frames as differences from the frames already read

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames"; cd "$S" && echo '=================== M5 vs M2'; diff main-M2.txt main-M5.txt | grep '^[<>]'; echo '=================== M6 vs M4'; diff main-M4.txt main-M6.txt | grep '^[<>]'; echo '=================== M7 full'; cat main-M7.txt; echo '=================== M8 vs M7'; diff main-M7.txt main-M8.txt | grep '^[<>]'; echo '=================== M8-dropped vs M7'; diff main-M7.txt main-M8-dropped.txt | grep '^[<>]'
````

<details><summary>Result (107 lines)</summary>

````text
=================== M5 vs M2
< <span>Claude is writing…</span>
> <span>The SMS came out 7 characters too long. Claude is rewriting it.</span>
> <span style="flex: none; padding: 2px 10px; border-radius: 999px; background: #FCF1D9; color: #7A4206; font-size: 13px; line-height: 18px; font-weight: 600; font-variant-numeric: tabular-nums">Attempt 2 of 3</span>
< <div lang="tr" style="max-width: 86%; padding: 10px 14px; box-sizing: border-box; border-radius: 18px 18px 18px 4px; background: #ECEEF1; color: #141B26; font-size: 15px; line-height: 21px; overflow-wrap: anywhere;">Merhaba <span title="First name, changes per person" style="padding: 0 3px; border-radius: 4px; background: #E8EEFC; color: #1B3FB0; border-bottom: 1px dashed #2450D6">Ayşe</span>, sepetindeki ürünler seni bek<span class="caret" aria-hidden="true">
> <div lang="tr" style="max-width: 86%; padding: 10px 14px; box-sizing: border-box; border-radius: 18px 18px 18px 4px; background: #ECEEF1; color: #141B26; font-size: 15px; line-height: 21px; overflow-wrap: anywhere; box-shadow: 0 0 0 2px #E9A21B;">Merhaba <span title="First name, changes per person" style="padding: 0 3px; border-radius: 4px; background: #E8EEFC; color: #1B3FB0; border-bottom: 1px dashed #2450D6">Ayşe</span>, sepetindeki ürünler seni bekliyor! Sana öz<span class="caret" aria-hidden="true">
=================== M6 vs M4
> <div role="alert" style="display: flex; flex-wrap: wrap; align-items: center; gap: 12px 16px; padding: 12px 16px; background: #FCE9E6; border: 1px solid #F3C6C0; border-radius: 8px; color: #141B26; font-size: 15px; line-height: 22px">
> <div style="flex: 1 1 320px; display: flex; align-items: flex-start; gap: 12px">
> <span style="display: flex; padding-top: 2px">
> <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#B42318" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex: none">
> <path d="M12 3.5l9.5 16.5h-19z"/>
> <path d="M12 10v4.5M12 17.4v.01"/>
> </svg>
> </span>
> <span style="text-wrap: pretty">
> <strong style="font-weight: 600">Claude couldn't fit the limits in three attempts.</strong>
> </span>
> </div>
> <div style="flex: none; display: flex; flex-wrap: wrap; gap: 8px">
> <button type="button" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; height: 44px; padding: 0 20px; box-sizing: border-box; border-radius: 8px; font-size: 15px; line-height: 20px; font-weight: 600; white-space: nowrap; background: #
… (cut; 107 lines in total)
````

</details>

**Bash**: Read the editing frames and the ask-for-changes frame as differences from the Ready frame

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames"; cd "$S" && echo '=================== M9 vs M4'; diff main-M4.txt main-M9.txt | grep '^[<>]' | grep -v '^< '; echo '=================== M10 vs M9'; diff main-M9.txt main-M10.txt | grep '^[<>]'; echo '=================== M11 vs M4'; diff main-M4.txt main-M11.txt | grep '^[<>]'
````

<details><summary>Result (59 lines)</summary>

````text
=================== M9 vs M4
> <label for="sms-edit" style="position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap">SMS text</label>
> <textarea id="sms-edit" rows="6" lang="tr" style="display: block; width: 100%; padding: 10px 14px; box-sizing: border-box; border: 1.5px solid #2450D6; border-radius: 18px 18px 18px 4px; background: #FFFFFF; color: #141B26; font-size: 15px; line-height: 21px; resize: vertical">Merhaba {​{first_name}​}, sepetindeki ürünler seni bekliyor! Sana özel %30 indirimle alışverişini bugün tamamla.</textarea>
> <section aria-label="Email" style="flex: 1 1 520px; min-width: 0; display: flex; flex-direction: column; gap: 16px">
> <div style="display: flex; align-items: center; min-height: 40px; margin: -8px 0">
> <div style="padding: 16px 20px 20px; display: flex; flex-direction: column; gap: 6px">
> <label for="subj-edit" style="color: #5F6977; font-size: 13px; line-height: 18px; font-weight: 500">Subject</label>
> <input id="subj-edit" type="text" lang="tr" value="Sepetindeki ürünlerde %30 indirim seni bekliyor" style="height: 44px; padding: 0 12px; box-sizing: border-box; border: 1px solid #808A98; border-radius: 8px; background: #FFFFFF; color: #141B26; font-size: 15px; line-height: 22px; font-weight: 600">
> <span style="height: 8px">
> </span>
> <label for="body-edit" style="color: #5F6977; font-size: 13px; line-height: 18px; font-weight: 500">Body</label>
> <textarea id="body-edit" rows="9" lang="tr" style="display: block; width: 100%; min-height: 220px; padding: 10px 12px; box-sizing: border-box; border: 1px solid #808A98; border-radius: 8px; background: #FFFFFF; color: #141B26; font-size: 15px; line-height: 22px; resize: vertical">Merhaba {​{first_name}​},
> 
> Sepetine eklediğin ürünler hâlâ seni bekliyor. Alışverişini tamamlaman için sana özel %30 indirim tanımladık.
> 
> Görüşmek üzere!</textarea>
> <path d="M12 5v14M5 12h14"/>
> </svg>Insert first name</button>
> <button type="button" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; height: 44px; padding: 0 20px; box-sizing: border-box; border-radius: 8px; font-size: 15px; line-height: 20px; font-weight: 600; white-space: nowrap; background: #FFFFFF; color: #141B26; border: 1px solid #808A98; cursor: pointer">Discard</button>
> <button type="button" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; height: 44px; padding: 0 20px; box-sizing: border-box; 
… (cut; 59 lines in total)
````

</details>

**Bash**: Read the whole Editing frame's main area without the icon shapes

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames"; cd "$S" && echo '=================== M9 full, phone status bar and svg paths dropped'; grep -v '^<rect\|^<path\|^<circle\|^</svg>$\|^</span>$' main-M9.txt | sed -n '1,200p'
````

<details><summary>Result (87 lines)</summary>

````text
=================== M9 full, phone status bar and svg paths dropped
<main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 24px">
<div style="display: flex; flex-wrap: wrap; align-items: flex-start; gap: 32px 48px">
<section aria-label="SMS preview" style="flex: 0 1 360px; min-width: 300px; display: flex; flex-direction: column; gap: 16px">
<h2 style="margin: 0; display: flex; align-items: center; gap: 8px; font-size: 16px; line-height: 24px; font-weight: 600">
<svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#47515F" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex: none">
</svg>SMS</h2>
<div style="position: relative; height: 380px; overflow: hidden; display: flex; justify-content: center">
<div style="width: 320px; height: 480px; flex: none; box-sizing: border-box; border: 8px solid #141B26; border-radius: 44px; background: #FFFFFF; overflow: hidden">
<div style="display: flex; align-items: center; justify-content: space-between; padding: 12px 24px 6px; font-size: 13px; line-height: 18px; font-weight: 600; font-variant-numeric: tabular-nums">
<span>14:02</span>
<svg aria-hidden="true" width="46" height="12" viewBox="0 0 46 12" fill="#141B26">
</div>
<div style="padding: 8px 16px 10px; border-bottom: 1px solid #D9DDE3; text-align: center; font-size: 13px; line-height: 18px; font-weight: 600; letter-spacing: 0.02em">YOURSTORE</div>
<div style="padding: 16px 14px; display: flex; flex-direction: column; align-items: flex-start">
<label for="sms-edit" style="position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap">SMS text</label>
<textarea id="sms-edit" rows="6" lang="tr" style="display: block; width: 100%; padding: 10px 14px; box-sizing: border-box; border: 1.5px solid #2450D6; border-radius: 18px 18px 18px 4px; background: #FFFFFF; color: #141B26; font-size: 15px; line-height: 21px; resize: vertical">Merhaba {​{first_name}​}, sepetindeki ürünler seni bekliyor! Sana özel %30 indirimle alışverişini bugün tamamla.</textarea>
</div>
</div>
<div aria-hidden="true" style="position: absolute; left: 0; right: 0; bottom: 0; height: 36px; background: linear-gradient(to bottom, rgba(244,245,247,0), #F4F5F7)">
</div>
</div>
<div style="min-height: 28px; display: flex; flex-wrap: wrap; align-items: center; gap: 4px 10px; font-variant-numeric: tabular-nums">
<span style="
… (cut; 87 lines in total)
````

</details>

**Bash**: Read the remaining Messages frames as differences and note where their notices sit

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames"; cd "$S" && echo '=================== M12 vs M2'; diff main-M2.txt main-M12.txt | grep '^[<>]'; echo '=================== M12-failed vs M4'; diff main-M4.txt main-M12-failed.txt | grep '^[<>]'; echo '=================== M13 vs M4'; diff main-M4.txt main-M13.txt | grep '^[<>]'; echo '=================== M14 vs M9'; diff main-M9.txt main-M14.txt | grep '^[<>]'; echo '=================== M16 vs M4'; diff main-M4.txt main-M16.txt | grep '^[<>]'; echo '=================== M17 vs M4'; diff main-M4.txt main-M17.txt | grep '^[<>]'; echo '=================== M18 vs M4'; diff main-M4.txt main-M18.txt | grep '^[<>]'; echo '=================== M10: where the body alert sits'; grep -n 'role="alert"\|body-edit\|</textarea>\|min-height: 28px' main-M10.txt | cut -c1-140; echo '=================== M6/M12-failed/M13/M14: order of top-level blocks'; for f in M6 M12-failed M13 M14 M17; do echo "-- $f"; awk 'NR>1' main-$f.txt | grep -n '^<div role="alert"\|^<div role="status"\|^<div style="display: flex; flex-wrap: wrap; align-items: flex-start; gap: 32px 48px"\|^<p style="margin: 0; display: flex; align-items: flex-start\|^<div style="display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between' | cut -c1-110; done
````

<details><summary>Result (119 lines)</summary>

````text
=================== M12 vs M2
> <div style="display: flex; flex-direction: column; gap: 24px">
< <div lang="tr" style="max-width: 86%; padding: 10px 14px; box-sizing: border-box; border-radius: 18px 18px 18px 4px; background: #ECEEF1; color: #141B26; font-size: 15px; line-height: 21px; overflow-wrap: anywhere;">Merhaba <span title="First name, changes per person" style="padding: 0 3px; border-radius: 4px; background: #E8EEFC; color: #1B3FB0; border-bottom: 1px dashed #2450D6">Ayşe</span>, sepetindeki ürünler seni bek<span class="caret" aria-hidden="true">
> <div lang="tr" style="max-width: 86%; padding: 10px 14px; box-sizing: border-box; border-radius: 18px 18px 18px 4px; background: #ECEEF1; color: #141B26; font-size: 15px; line-height: 21px; overflow-wrap: anywhere;">Merhaba <span title="First name, changes per person" style="padding: 0 3px; border-radius: 4px; background: #E8EEFC; color: #1B3FB0; border-bottom: 1px dashed #2450D6">Ayşe</span>, sepetindeki ürünlerde %30 indirim pazar günü bit<span class="caret" aria-hidden="true">
> </div>
=================== M12-failed vs M4
> <div style="display: flex; flex-direction: column; gap: 24px">
> <div role="alert" style="display: flex; flex-wrap: wrap; align-items: center; gap: 12px 16px; padding: 12px 16px; background: #FCE9E6; border: 1px solid #F3C6C0; border-radius: 8px; color: #141B26; font-size: 15px; line-height: 22px">
> <div style="flex: 1 1 320px; display: flex; align-items: flex-start; gap: 12px">
> <span style="display: flex; padding-top: 2px">
> <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#B42318" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex: none">
> <path d="M12 3.5l9.5 16.5h-19z"/>
> <path d="M12 10v4.5M12 17.4v.01"/>
> </svg>
> </span>
> <span style="text-wrap: pretty">
> <strong style="font-weight: 600">Couldn't write a new version.</strong> Your previous messages are unchanged.</span>
> </div>
> </div>
> </div>
=================== M13 vs M4
> <div role="status" style="display: flex; flex-wrap: wrap; align-items: center; gap: 12px 16px; padding: 12px 16px; background: #E8EEFC; border: 1px solid #C3D1F7; border-radius: 8px; color: #141B26; font-size: 15px; line-height: 22px">
> <div style="flex: 1 1 320px; display: flex; align-items: flex-start; gap: 12px">
> <span style="display: flex; padding-top: 2px">
> <svg class="spin" aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#2450D6" 
… (cut; 119 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/base.css`

Finished reading all 20 Messages frames and the page shell they plug into. Next: the handoff's motion rules and icons, then the email layout port (the small backend piece) before the screen itself.

**Bash**: Read the handoff's motion rules, the tokens and the icon component

````bash
echo '--- design/motion.css' && cat design/motion.css && echo '--- tokens.css' && cat web/src/tokens.css && echo '--- AppIcon.vue' && cat web/src/AppIcon.vue
````

<details><summary>Result (231 lines)</summary>

````text
--- design/motion.css
/* Shared rules used by every frame: focus, hover, keyframes and their reduced-motion form.
   Durations and easings are written out here; their token names are in tokens.css and README. */
body{margin:0}
button,textarea,input{font:inherit}
a{color:#2450D6}
a:hover{color:#1B3FB0}
:focus-visible{outline:2px solid #2450D6;outline-offset:2px}
.composer:focus-within{border-color:#2450D6;box-shadow:0 0 0 3px rgba(36,80,214,0.22)}
.composer textarea:focus-visible{outline:none}
.row:hover{background:#F4F5F7}
.sk{background:linear-gradient(90deg,#ECEEF1 0%,#F8F9FB 50%,#ECEEF1 100%);background-size:200% 100%;animation:shimmer 1800ms cubic-bezier(0.4,0,0.2,1) infinite}
@keyframes shimmer{from{background-position:100% 0}
to{background-position:-100% 0}
}
.spin{animation:spin 800ms linear infinite}
@keyframes spin{to{transform:rotate(360deg)}
}
.pulse{animation:pulse 1600ms cubic-bezier(0.4,0,0.2,1) infinite}
@keyframes pulse{50%{opacity:0.55}
}
.fly{animation:fly 2400ms cubic-bezier(0.4,0,0.2,1) infinite}
@keyframes fly{0%{transform:translate(-6px,6px);opacity:0}
20%,70%{transform:translate(0,0);opacity:1}
100%{transform:translate(8px,-8px);opacity:0}
}
.flip{animation:flip 2400ms cubic-bezier(0.4,0,0.2,1) infinite}
@keyframes flip{0%,55%{transform:rotate(0)}
100%{transform:rotate(180deg)}
}
… (cut; 231 lines in total)
````

</details>

**Bash**: Compare the handoff's sample email with its layout and check what the test image contains

````bash
echo '--- sample vs layout' && diff design/email/email-layout.html design/email/email-sample.html; echo '--- Dockerfile' && cat Dockerfile && echo '--- .dockerignore' && cat .dockerignore 2>/dev/null; echo '--- go version' && go version && grep -n '^go ' go.mod
````

<details><summary>Result (43 lines)</summary>

````text
--- sample vs layout
2c2
< <html>
---
> <html lang="tr">
7c7
< <title>%%SUBJECT%%</title>
---
> <title>Sepetindeki ürünlerde %30 indirim seni bekliyor</title>
21c21
< <p style="margin:0 0 16px 0; font-family:-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; font-size:16px; line-height:24px; color:#141B26;">%%PARAGRAPH%%</p>
---
> <p style="margin:0 0 16px 0; font-family:-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; font-size:16px; line-height:24px; color:#141B26;">Merhaba Ayşe,</p>
22a23,28
> <!-- paragraph:start -->
> <p style="margin:0 0 16px 0; font-family:-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; font-size:16px; line-height:24px; color:#141B26;">Sepetine eklediğin ürünler hâlâ seni bekliyor. Alışverişini tamamlaman için sana özel %30 indirim tanımladık.</p>
> <!-- paragraph:end -->
> <!-- paragraph:start -->
> <p style="margin:0 0 16px 0; font-family:-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; font-size:16px; line-height:24px; color:#141B26;">Görüşmek üzere!</p>
> <!-- paragraph:end -->
--- Dockerfile
# One image holds the four Go binaries. Each Compose service picks its own with `command`.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...

FROM alpine:3.24
… (cut; 43 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/internal/content/email.html` (32 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/internal/content/email.go`

<details><summary>Change</summary>

Replaced:

````text
// The layout is a placeholder. Item 15 replaces the file with the layout of the design
// handoff, and this code stays.
//
//go:embed email.html
var layoutHTML string

var layout = template.Must(template.New("email").Parse(layoutHTML))
````

With:

````text
// The layout of the design handoff, design/email/email-layout.html, with its placeholders as
// template actions. It has no lang attribute: a campaign has no language field.
//
//go:embed email.html
var layoutHTML string

var layout = template.Must(template.New("email").Parse(layoutHTML))

// The two halves of the handoff's Outlook wrapper, lines 13 and 29 of its layout: a table of
// 600 pixels that only Outlook reads, which is what holds the width there. html/template
// removes every comment from a layout's own text, and this one with it, so the halves reach
// the layout as values. They are text of this code and never of a campaign.
… (cut; 16 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/internal/content/email.go`

<details><summary>Change</summary>

Replaced:

````text
	err := layout.Execute(&html, map[string]any{"Subject": subject, "Paragraphs": paragraphs})
````

With:

````text
	err := layout.Execute(&html, map[string]any{
		"Subject": subject, "Paragraphs": paragraphs, "OutlookOpen": outlookOpen, "OutlookClose": outlookClose,
	})
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/internal/content/email_test.go`

<details><summary>Change</summary>

Replaced:

````text
	if strings.Contains(html, "<script") || strings.Contains(html, "<b>") {
		t.Errorf("text became markup:\n%s", html)
	}
}
````

With:

````text
	if strings.Contains(html, "<script") || strings.Contains(html, "<b>") {
		t.Errorf("text became markup:\n%s", html)
	}
}

// The Outlook wrapper is a comment, and html/template drops the comments of a layout without
// a word. Each half is in the email once, around the paragraphs, and the same text in a
// subject or a body stays text.
func TestEmailKeepsTheOutlookWrapper(t *testing.T) {
	const (
		open  = `<!--[if mso]><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" align="center"><tr><td><![endif]-->`
		close = `<!--[if mso]></td></tr></table><![endif]-->`
… (cut; 35 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/internal/content/zz_handoff_sample_test.go` (21 lines)

**Bash**: Run the content package's tests and diff the rendered sample against the handoff's sample email

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad" && gofmt -l internal/content; SAMPLE_OUT="$S/email-out.html" go test ./internal/content/... 2>&1 | tail -15; echo '--- diff against the handoff sample (markers and lang removed from the sample)'; grep -v '^<!-- paragraph:\(start\|end\) -->$' design/email/email-sample.html | sed 's/<html lang="tr">/<html>/' > "$S/email-sample-expected.html"; diff "$S/email-sample-expected.html" "$S/email-out.html" && echo IDENTICAL; wc -c "$S/email-out.html"
````

<details><summary>Result (4 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.424s
--- diff against the handoff sample (markers and lang removed from the sample)
IDENTICAL
    2226 /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/email-out.html
````

</details>

Email layout is ported and its output matches the handoff's sample byte for byte; removing the throwaway check and committing that piece alone before the screen work.

**Bash**: Delete the throwaway test and read the existing preview handler test

````bash
rm internal/content/zz_handoff_sample_test.go && sed -n '684,740p' internal/httpapi/content_test.go && git status --short
````

<details><summary>Result (59 lines)</summary>

````text
// The preview is the saved email in the layout for the first person of the sample, with the
// text as text. Without content there is nothing to preview.
func TestEmailPreview(t *testing.T) {
	pool := db.Open(t)
	api := httptest.NewServer(httpapi.New(pool, demo))
	defer api.Close()
	c, url := ready(t, api.URL, "first")
	preview := func(want int) (string, http.Header) {
		t.Helper()
		resp, err := http.Get(url + "/email-preview")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("GET email-preview: %d, want %d", resp.StatusCode, want)
		}
		var body strings.Builder
		fmt.Fprint(&body, resp.Header.Get("Content-Type"), "\n")
		buf := make([]byte, 1<<16)
		for {
			n, err := resp.Body.Read(buf)
			body.Write(buf[:n])
			if err != nil {
				break
			}
		}
		return body.String(), resp.Header
	}

… (cut; 59 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/internal/httpapi/content_test.go`

<details><summary>Change</summary>

Replaced:

````text
	if strings.Contains(html, "<script") || strings.Contains(html, "{{first_name}}") || header.Get("Content-Security-Policy") == "" {
		t.Errorf("the preview runs a script, kept the variable, or has no policy:\n%s", html)
	}
````

With:

````text
	if strings.Contains(html, "<script") || strings.Contains(html, "{{first_name}}") || header.Get("Content-Security-Policy") == "" {
		t.Errorf("the preview runs a script, kept the variable, or has no policy:\n%s", html)
	}
	// Byte for byte the worker's email to that person: the two functions the sender calls.
	sent, _ := content.Email(content.Render("{{first_name}} için <b>%30</b>", "Ayşe"), content.Render("Merhaba {{first_name}},\n\n<script>alert(1)</script>", "Ayşe"))
	if html != "text/html; charset=utf-8\n"+sent {
		t.Errorf("the preview is not the email the worker sends:\n%s\nwant:\n%s", html, sent)
	}
````

</details>

**Bash**: Read the saved note on running integration tests from the host and list containers

````bash
sed -n '1,40p' ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/integration-tests-from-the-host.md; docker ps -a --format '{{.Names}}\t{{.Status}}' | head
````

<details><summary>Result (22 lines)</summary>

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
work-item-11-docker-b0ce5f-test-db-1	Up 55 minutes (healthy)
````

</details>

**Bash**: Start this worktree's test database and run the API, content and sender tests from the host

````bash
docker compose --profile test up -d --wait test-db 2>&1 | tail -3 && IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-15-planning-02a0b2-test-db-1) && echo "ip $IP" && gofmt -l internal && go vet -tags integration ./internal/httpapi/ ./internal/content/ && TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/httpapi/ ./internal/content/ ./internal/sender/ 2>&1
````

<details><summary>Result (7 lines)</summary>

````text
Container work-item-15-planning-02a0b2-test-db-1 Started 
 Container work-item-15-planning-02a0b2-test-db-1 Waiting 
 Container work-item-15-planning-02a0b2-test-db-1 Healthy 
ip 192.168.163.2
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.423s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.369s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
````

</details>

**Bash**: Commit the email layout change on the session branch

````bash
git add internal/content/email.go internal/content/email.html internal/content/email_test.go internal/httpapi/content_test.go && git commit -q -F - <<'EOF'
feat(content): the handoff's email layout replaces the placeholder

The layout is design/email/email-layout.html with its placeholders as template
actions. Rendered with the handoff's sample it is byte for byte
design/email/email-sample.html, less the paragraph markers and the lang attribute
(item 13, cut 5).

html/template drops the comments of a layout's text, and the Outlook wrapper is
one, so its two halves are constants handed to the layout as template.HTML.
TestEmailKeepsTheOutlookWrapper holds them there and holds the same text in a
subject or a body as text.

content.Email keeps its signature, so the worker and the preview are untouched.
TestEmailPreview now compares the preview with the sender's two calls byte for
… (cut; 20 lines in total)
````

<details><summary>Result (1 lines)</summary>

````text
3159dab feat(content): the handoff's email layout replaces the placeholder
````

</details>

**Bash**: Check the design brief on editing versus asking for changes, the API client's types, the demo markers and the API's failure messages

````bash
grep -n -i "unsaved\|saves first\|save first\|Ask for changes\|Rewrite\|Insert first name\|Discard\|Stop\b" docs/DESIGN_BRIEF.md | cut -c1-420 | head -40; echo '--- Length type and Rule/Audience'; sed -n '8,54p' web/src/api.ts; echo '--- demo markers'; grep -rn "demo:" internal/llm/*.go | grep -v _test | cut -c1-220 | head -30; echo '--- failed messages in the api'; grep -n '"llm_refused"\|"llm_unavailable"\|"invalid_output"\|"conflict"\|"internal"\|"stale_version"\|"generating"\|"audience_empty"\|"wrong_status"' internal/httpapi/*.go | grep -v _test | cut -c1-260
````

<details><summary>Result (84 lines)</summary>

````text
13:3. **Messages.** Claude writes an SMS and an email, streamed onto the screen. The marketer can edit them or ask for changes.
192:**Status line.** Above the previews while Claude works: what is happening, the attempt count when it is past the first, and a "Stop" button.
196:- **Edit.** One edit mode for all three texts. The SMS bubble becomes editable. The email window becomes a compose form with a subject input and a body text area. An "Insert first name" button puts `{{first_name}}` at the cursor. The counters follow the typing with a short delay, because they come from the server. One "Save" and one "Discard". Saving reports every problem at once, each at its field.
197:- **Ask for changes.** A short note field, up to 500 characters, placeholder "Shorter, and say the discount ends on Sunday". One line under it: "This writes all three texts again and replaces the current ones." Button: "Rewrite".
199:- **Edit brief** (context strip). Asks first: "Change the brief? The audience will be found again and the current messages will be discarded." Buttons: "Keep messages", "Change brief".
210:| M1 | Thinking | Typing indicator, skeleton email, "Claude is writing…", Stop. |
218:| M9 | Editing | The editable bubble and the compose form, live counters, "Insert first name", Save, Discard. |
220:| M11 | Ask for changes | The note field open over M4. |
221:| M12 | Rewriting over existing messages | The previous texts wiped, new text streaming, Stop. If it fails, the previous messages come back with: "Couldn't write a new version. Your previous messages are unchanged." |
--- Length type and Rule/Audience
export type Channel = 'sms' | 'email'

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Rule {
  // field, op, value and within_days are the stored rule. The UI renders only text.
  conditions: { field: string; op: string; value: string | string[] | null; within_days: number | null; text: string }[]
  unmapped: string[]
}

export interface Reach {
  reachable: number
  no_consent: number
}

export interface Audience {
… (cut; 84 lines in total)
````

</details>

Design is settled from the frames and the contract; starting this worktree's stack on 8015 in the background while I write the screen.

**Bash**: Build and start this worktree's stack on port 8015, detached

````bash
docker compose up --build -d 2>&1 | tail -15
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: bqk55xfg5. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/tasks/bqk55xfg5.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: See how the Audience step words its failures and how its script is organised, plus the web package setup

````bash
grep -n "reached\|declined\|error\b\|error?\.\|message" web/src/AudienceStep.vue | head -30 && echo '--- AudienceStep template head' && sed -n '1,60p' web/src/AudienceStep.vue && echo '--- ConfirmDialog' && sed -n '1,40p' web/src/ConfirmDialog.vue && echo '--- vitest config / package' && cat web/package.json && ls web
````

<details><summary>Result (146 lines)</summary>

````text
11:  error?: ApiError // why the last reading failed
87:    <div v-if="error?.code === 'llm_unavailable'" class="card message-card" role="alert">
90:        <h1>Claude can't be reached right now.</h1>
96:    <!-- A6, and Claude declining, whose reason is the API's message. Not a problem with the
98:    <div v-else-if="error && error.code !== 'validation_failed'" class="refused" role="alert">
101:        {{ error.code === 'rule_invalid' ? "We couldn't turn this brief into an audience." : error.message }}
103:      <ul v-if="error.problems.length">
104:        <li v-for="problem in error.problems" :key="problem.message">{{ problem.message }}</li>
194:          <span>The messages are being written in another tab. This page will follow when they're ready.</span>
198:          <button v-if="reachable" type="button" class="btn primary" :disabled="editing" @click="$emit('write')">Write the messages</button>
205:    <p v-else-if="!error && !readOnly" class="hint">
--- AudienceStep template head
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import type { ApiError, Campaign } from './api'
import { num } from './format'

// The Audience step: how many people, who they are, and how many each channel can reach.
const props = defineProps<{
  campaign: Campaign
  deriving: boolean // the brief is being read
  error?: ApiError // why the last reading failed
  editing: boolean // the brief is open in the context strip
}>()
defineEmits<{ write: []; edit: []; retry: [] }>()

const rule = computed(() => props.campaign.rule)
const audience = computed(() => props.campaign.audience)
const matched = computed(() => audience.value?.matched ?? 0)
… (cut; 146 lines in total)
````

</details>

**Bash**: Check for Node on the host and read the web image, proxy and Vite setup

````bash
(node -v; npm -v) 2>&1; cat .gitignore; echo '--- web Dockerfile'; cat web/Dockerfile; echo '--- nginx'; cat web/nginx.conf; echo '--- vite config'; cat web/vite.config.ts; echo '--- main checkout node_modules?'; ls -d ~/projects/smart-campaign-composer/web/node_modules ~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1/web/node_modules 2>&1 | head
````

<details><summary>Result (90 lines)</summary>

````text
v26.13.1
11.20.0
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
*.coverprofile
profile.cov

# Dependency directories (remove the comment below to include it)
# vendor/

# Go workspace file
go.work
go.work.sum

… (cut; 90 lines in total)
````

</details>

**Bash**: Install the web packages from the lockfile for a host type-check loop, and read the content validator and renderer

````bash
(cd web && npm ci --no-audit --no-fund 2>&1 | tail -3) ; sed -n '1,191p' internal/content/content.go
````

<details><summary>Result (194 lines)</summary>

````text
npm warn install-scripts   fsevents@2.3.3 (install: (install scripts present))
npm warn install-scripts
npm warn install-scripts Run `npm install-scripts ls` to review, or `npm install-scripts approve <pkg>` to allow.
// Package content is a campaign's copy: what it may hold, how long it may be, and how a
// recipient's first name gets into it. It does no I/O.
//
// The copy is text that Claude or the marketer wrote. It is never parsed as a template. The
// only thing ever replaced in it is the exact text {{first_name}}.
//
// # Variables
//
// A variable is two opening braces, then any text that holds no brace, then two closing
// braces. {{first_name}}, {{last_name}}, {{ first_name }}, {{.Foo}} and {{}} are variables.
// A text is read from left to right, and a brace belongs to at most one variable.
//
// One variable is known: {{first_name}}, written exactly like that. Every other variable is
// unknown, and so is {{ first_name }} with its spaces.
//
// A brace that belongs to no variable is malformed: both braces of {first_name}, all three of
// {{first_name}, and the outer two of {{{first_name}}}, which holds the variable
// {{first_name}} between them.
package content

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)
… (cut; 194 lines in total)
````

</details>

**Bash**: Confirm the web packages installed and compare the notice styles of the Audience and Messages frames

````bash
ls web/node_modules | wc -l && grep -o '<div role="status"[^>]*>' design/frames/A12.html | head -2 && grep -o '<div role="status"[^>]*>' design/frames/M17.html | head -2 && grep -o '<div role="status"[^>]*>' design/frames/A10.html | head -2 && grep -o '<div role="status"[^>]*>' design/frames/S3.html | head -3 && sed -n '180,204p' web/src/AudienceStep.vue
````

<details><summary>Result (29 lines)</summary>

````text
48
<div role="status" style="display: flex; align-items: center; gap: 12px; padding: 14px 16px; background: #ECEEF1; border: 1px solid #D9DDE3; border-radius: 8px; color: #141B26; font-size: 15px; line-height: 22px">
<div role="status" style="display: flex; flex-wrap: wrap; align-items: center; gap: 12px 16px; padding: 12px 16px; background: #ECEEF1; border: 1px solid #D9DDE3; border-radius: 8px; color: #141B26; font-size: 15px; line-height: 22px">
<div role="status" style="display: flex; align-items: center; gap: 12px; padding: 14px 16px; background: #FFFFFF; border: 1px solid #D9DDE3; border-radius: 8px; color: #141B26; font-size: 15px; line-height: 22px">
      <!-- A3. The sentence is about parts the audience leaves out, so not for a rule without conditions. -->
      <div v-if="rule.unmapped.length && rule.conditions.length" class="notice warning" role="note">
        <AppIcon name="alert" :size="18" />
        <span>
          <strong>Not applied: {{ quoted }}.</strong>
          {{ rule.unmapped.length === 1 ? 'This part of your brief' : 'These parts of your brief' }} couldn't be turned into a rule, so the
          audience is wider than {{ rule.unmapped.length === 1 ? 'it describes' : 'they describe' }}.
        </span>
      </div>

      <template v-if="!readOnly">
        <!-- A10 -->
        <div v-if="campaign.generating" class="notice" role="status">
          <AppIcon name="spinner" :size="18" class="spin accent" />
          <span>The messages are being written in another tab. This page will follow when they're ready.</span>
        </div>
        <div v-else class="actions">
          <!-- Disabled while the brief is being edited: it would write for the old brief. -->
          <button v-if="reachable" type="button" class="btn primary" :disabled="editing" @click="$emit('write')">Write the messages</button>
          <button v-else type="button" class="btn primary" :disabled="editing" @click="$emit('edit')"><AppIcon name="pencil" /> Edit brief</button>
        </div>
      </template>
    </template>

    <!-- A8 -->
````

</details>

The stack is up on 8015. Writing the screen now: first the small pure pieces (the paced reveal and its tests, API client calls, icons), then the Messages step itself.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/reveal.ts` (47 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/reveal.test.ts` (41 lines)

**Bash**: Run the web unit tests on the host

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web && npx vitest run 2>&1 | tail -30
````

<details><summary>Result (7 lines)</summary>

````text
RUN  v5.1.2 ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web


 Test Files  4 passed (4)
      Tests  12 passed (12)
   Start at  12:23:41
   Duration  168ms (transform 54%, import 24%, tests 16%, worker 6%)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/api.ts`

<details><summary>Change</summary>

Replaced:

````text
export const cancelCampaign = (id: string) => call<Campaign>('POST', `/campaigns/${id}/cancel`)
````

With:

````text
export const cancelCampaign = (id: string) => call<Campaign>('POST', `/campaigns/${id}/cancel`)
// What the server thinks of edited texts, with its lengths. Nothing is saved.
export const checkContent = (id: string, content: Content) =>
  call<{ problems: Problem[]; lengths: NonNullable<Campaign['lengths']> }>('POST', `/campaigns/${id}/content/check`, content)
// content_version is the version the editor started from. On 422 nothing is saved.
export const saveContent = (id: string, content_version: number, content: Content) =>
  call<Campaign>('PUT', `/campaigns/${id}/content`, { content_version, ...content })
// The saved email in the layout, for the first person of the sample: the worker's bytes.
export const emailPreviewURL = (id: string) => `/api/campaigns/${id}/email-preview`
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/AppIcon.vue`

<details><summary>Change</summary>

Replaced:

````text
  retry: [['path', { d: 'M19.5 12a7.5 7.5 0 11-2.2-5.3M19.5 4v4h-4' }]],
````

With:

````text
  retry: [['path', { d: 'M19.5 12a7.5 7.5 0 11-2.2-5.3M19.5 4v4h-4' }]],
  plus: [['path', { d: 'M12 5v14M5 12h14' }]],
  stop: [['rect', { x: 6.5, y: 6.5, width: 11, height: 11, rx: 1.5 }]],
````

</details>

**Bash**: Read the API client's error class and request helpers, and the icon used by the insert button

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2 && sed -n '112,148p' web/src/api.ts && grep -n "class=\"draw\"\|Insert first name" -B3 "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/frames/main-M9.txt" | grep -n "svg\|path" | head
````

<details><summary>Result (42 lines)</summary>

````text
export class ApiError extends Error {
  status: number
  code: string
  problems: Problem[]
  campaign: Campaign | null

  constructor(status: number, code: string, message: string, problems: Problem[], campaign: Campaign | null) {
    super(message)
    this.status = status
    this.code = code
    this.problems = problems
    this.campaign = campaign
  }
}

async function apiError(res: Response): Promise<ApiError> {
  // No envelope when the answer is not the api's: nginx answers 502 in HTML while the api is down.
  const body = await res.json().catch(() => null)
  const error = body?.error
  return new ApiError(res.status, error?.code ?? 'internal', error?.message ?? `${res.status} ${res.statusText}`, error?.problems ?? [], body?.campaign ?? null)
}

function send(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<Response> {
  return fetch('/api' + path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal,
  })
}
… (cut; 42 lines in total)
````

</details>

**Bash**: Compare the main area's spacing across frames and see how Home shows its character counter

````bash
for f in A2 A12 M4 M17 S3 D2; do printf "$f: "; grep -o '<main style="[^"]*"' design/frames/$f.html | head -1; done; echo '--- A12 main children heads'; python3 -I - <<'EOF'
import re
html=open('design/frames/A12.html',encoding='utf-8').read()
m=html[html.find('<main'):]
print(re.sub(r'>\s*<','>\n<',m)[:1500])
EOF
echo '--- counter-show-at usage'; grep -n "counter-show-at\|showAt\|counter" web/src/HomePage.vue | head -12
````

<details><summary>Result (26 lines)</summary>

````text
A2: <main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 32px"
A12: <main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 32px"
M4: <main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 24px"
M17: <main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 24px"
S3: <main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 24px"
D2: <main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 24px"
--- A12 main children heads
<main style="max-width: 1120px; margin: 0 auto; padding: 32px 32px 64px; box-sizing: border-box; display: flex; flex-direction: column; gap: 32px">
<div role="status" style="display: flex; align-items: center; gap: 12px; padding: 14px 16px; background: #ECEEF1; border: 1px solid #D9DDE3; border-radius: 8px; color: #141B26; font-size: 15px; line-height: 22px">
<svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#47515F" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex: none">
<circle cx="12" cy="12" r="9"/>
<path d="M5.6 5.6l12.8 12.8"/>
</svg>
<span>
<strong style="font-weight: 600">Cancelled.</strong> Nothing was sent.</span>
</div>
<div style="display: flex; flex-wrap: wrap; align-items: flex-start; gap: 32px 48px">
<div style="flex: 1 1 360px; display: flex; flex-direction: column; gap: 20px">
<h1 style="margin: 0; font-size: 40px; line-height: 44px; font-weight: 650; letter-spacing: -0.02em; font-variant-numeric: tabular-nums">472 people match</h1>
<div style="display: flex; flex-direction: column; gap: 8px">
<div style="color: #47515F; font-size: 14px; line-height: 20px; font-weight: 500">People who …</div>
<ul style="list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px">
<li style="display: flex; align-items: baseline; gap: 10px; font-size: 16px; line-height: 24px">
<span aria-hidden="true" style="flex: none; width: 6px; height: 6px; border-radius: 999px; background: #141B2
--- counter-show-at usage
9:const SHOW_COUNT_AT = 0.9 // 
… (cut; 26 lines in total)
````

</details>

Checked spacing differences between the Audience and Messages frames (main gap 24 vs 32, slimmer banner). Now writing the counter component and the Messages step.

**Bash**: Read how Home renders its brief counter and the shared formatting helpers

````bash
grep -n "SHOW_COUNT_AT\|class=\"count\|\.count\b" -A6 web/src/HomePage.vue | sed -n '1,60p'; cat web/src/format.ts
````

<details><summary>Result (60 lines)</summary>

````text
9:const SHOW_COUNT_AT = 0.9 // tokens.css, --counter-show-at
10-
11-const examples = [
12-  ['Cart reminder in İstanbul', "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."],
13-  ['Thank recent buyers', 'Thank people in Ankara and İzmir who purchased in the last 14 days, and offer 10% off their next order.'],
14-  ['Win back after 60 days', "Remind people in Antalya who haven't purchased in the last 60 days that we miss them."],
15-]
--
25:const counting = computed(() => length.value >= LIMIT * SHOW_COUNT_AT)
26-
27-async function load() {
28-  listFailed.value = false
29-  try {
30-    campaigns.value = await listCampaigns()
31-  } catch {
--
95:          <span v-if="counting" id="brief-count" class="count tabular" :class="{ over: tooLong }">
96-            <template v-if="tooLong">
97-              <AppIcon name="alert" />
98-              <span class="sr">Brief too long:</span>
99-            </template>
100-            {{ num(length) }} / {{ num(LIMIT) }}
101-          </span>
--
301:.count {
302-  display: inline-flex;
303-  align-items: center;
304-  gap: 6px;
305-  color: var(--ink-2);
306-  font: 600 14px/20px var(--font-sans);
… (cut; 60 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CharCounter.vue` (113 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue` (1109 lines)

Messages step is written; wiring it into the campaign page and trimming the bare steps to approval and delivery, then type-checking.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
        // The campaign was approved or cancelled meanwhile: the page shows what it is now.
        if (event.code === 'conflict' && event.campaign) emit('adopt', event.campaign)
        else fail({ ...event, draft: saved.value ? null : event.draft })
      }
    }
    if (!final) fail({ code: 'dropped', message: '', problems: [], draft: null })
  } catch (e) {
    if (abort.signal.aborted) {
      if (!saved.value) emit('stop')
    } else if (e instanceof ApiError && e.campaign) {
      emit('adopt', e.campaign)
      // The campaign that comes back looks the same when its audience has just emptied.
… (cut; 15 lines in total)
````

With:

````text
        // The campaign was approved or cancelled meanwhile.
        if (event.code === 'conflict' && event.campaign) adopt(event.campaign)
        else fail({ ...event, draft: saved.value ? null : event.draft })
      }
    }
    if (!final) fail({ code: 'dropped', message: '', problems: [], draft: null })
  } catch (e) {
    if (abort.signal.aborted) {
      if (!saved.value) emit('stop')
    } else if (e instanceof ApiError && e.code === 'audience_empty') {
      // The campaign that comes back looks the same, so the card says why nothing was written.
      if (e.campaign) emit('adopt', e.campaign)
… (cut; 16 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
function fail(to: Failure) {
````

With:

````text
// A refusal carries the campaign as it is now: the page shows it and says what changed. With
// no messages in it there is nothing to show on this step.
function adopt(current: Campaign) {
  emit('adopt', current)
  if (!current.content) emit('stop')
}

function fail(to: Failure) {
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
    } else {
      if (e.campaign) emit('adopt', e.campaign)
      refusal.value = e.message
    }
  }
  saving.value = false
}
````

With:

````text
    } else {
      // The text stays in its editor, whatever became of the campaign.
      if (e.campaign) emit('adopt', e.campaign)
      refusal.value = e.message
    }
  }
  saving.value = false
}
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/BareSteps.vue` (80 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
import ConfirmDialog from './ConfirmDialog.vue'
import DropMenu from './DropMenu.vue'
````

With:

````text
import ConfirmDialog from './ConfirmDialog.vue'
import ContentStep from './ContentStep.vue'
import DropMenu from './DropMenu.vue'
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
const streaming = ref(false) // and its generation is running
const briefText = ref<HTMLElement>()
````

With:

````text
const streaming = ref(false) // and its generation is running
const reviewing = ref(false) // "Review and send" was pressed; until item 16 that shows the bare approval
const briefText = ref<HTMLElement>()
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
// A 409 carries the campaign as it is now. The notice is for a state this page did not show:
// an action that lost a race to this tab's own cancel finds the status it already has.
function adopt(current: Campaign) {
  changed.value = current.status !== status.value
  campaign.value = current
}
````

With:

````text
// A 409 carries the campaign as it is now. The notice is for a state this page did not show,
// a status or messages of another tab: an action that lost a race to this tab's own cancel
// finds the status it already has.
function adopt(current: Campaign) {
  changed.value = current.status !== status.value || current.content_version !== campaign.value?.content_version
  campaign.value = current
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
      <BareSteps v-else v-model="campaign" v-model:streaming="streaming" :start="writing" />
    </template>
  </main>
````

With:

````text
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
… (cut; 14 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
  <main class="column" :aria-busy="!campaign && !fault">
````

With:

````text
  <main class="column" :class="{ close: step > 1 }" :aria-busy="!campaign && !fault">
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
  padding-block: var(--space-6) var(--space-8);
}

.changed {
````

With:

````text
  padding-block: var(--space-6) var(--space-8);
}

/* Past the Audience step the frames set their parts closer, and their banners lower (M17). */
main.close {
  gap: var(--space-5);
}

main.close .notice {
  padding-block: var(--space-3);
}

… (cut; 13 lines in total)
````

</details>

**Bash**: Type-check the web app, run its unit tests and confirm no v-html exists

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web && npx vue-tsc -b 2>&1 | head -40; npx vitest run 2>&1 | tail -6; cd .. && grep -rn "v-html" web/src | head
````

<details><summary>Result (10 lines)</summary>

````text
src/ContentStep.vue(79,66): error TS2339: Property 'findLast' does not exist on type 'readonly ["sms", "email_subject", "email_body"]'.
src/ContentStep.vue(79,76): error TS7006: Parameter 'field' implicitly has an 'any' type.
src/ContentStep.vue(79,86): error TS7053: Element implicitly has an 'any' type because expression of type 'any' can't be used to index type '{ sms: string; email_subject: string; email_body: string; }'.
src/ContentStep.vue(470,23): error TS2322: Type '"email_subject"' is not assignable to type '"sms"'.
src/ContentStep.vue(479,23): error TS2322: Type '"email_body"' is not assignable to type '"sms"'.

 Test Files  4 passed (4)
      Tests  12 passed (12)
   Start at  12:30:10
   Duration  154ms (import 35%, transform 31%, tests 25%, worker 9%)
````

</details>

**Bash**: Find every use of the focused-field variable in the Messages step

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web && python3 -I - <<'EOF'
import sys
sys.exit(0)
EOF
grep -n "focused" src/ContentStep.vue
````

<details><summary>Result (6 lines)</summary>

````text
57:let focused: keyof Content = 'sms'
232:  const field = document.getElementById({ sms: 'sms-edit', email_subject: 'subject-edit', email_body: 'body-edit' }[focused]) as HTMLTextAreaElement
234:  form[focused] = field.value
399:                  @focus="focused = 'sms'"
470:              @focus="focused = 'email_subject'"
479:              @focus="focused = 'email_body'"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
let focused: keyof Content = 'sms'
````

With:

````text
const focused = ref<keyof Content>('sms') // where "Insert first name" puts it
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
  const field = document.getElementById({ sms: 'sms-edit', email_subject: 'subject-edit', email_body: 'body-edit' }[focused]) as HTMLTextAreaElement
  field.setRangeText(variable, field.selectionStart, field.selectionEnd, 'end')
  form[focused] = field.value
````

With:

````text
  const field = document.getElementById({ sms: 'sms-edit', email_subject: 'subject-edit', email_body: 'body-edit' }[focused.value]) as HTMLTextAreaElement
  field.setRangeText(variable, field.selectionStart, field.selectionEnd, 'end')
  form[focused.value] = field.value
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
const active = computed(() => (view.value === 'writing' ? fields.findLast((field) => shown.value[field]) : undefined))
````

With:

````text
const active = computed(() => (view.value === 'writing' ? [...fields].reverse().find((field) => shown.value[field]) : undefined))
````

</details>

**Bash**: Type-check again, rebuild the web container and check the app answers on 8015

````bash
npx vue-tsc -b 2>&1 | head -40 && echo TYPES-OK && cd .. && docker compose up --build -d web 2>&1 | tail -4 && curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8015/ && curl -s http://127.0.0.1:8015/api/health
````

<details><summary>Result (7 lines)</summary>

````text
TYPES-OK
 Container work-item-15-planning-02a0b2-setup-1 Exited 
 Container work-item-15-planning-02a0b2-db-1 Healthy 
 Container work-item-15-planning-02a0b2-web-1 Starting 
 Container work-item-15-planning-02a0b2-web-1 Started 
200
{"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: second attempt]"},{"label":"Messages fail three times","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: three failures]"},{"label":"Nobody to send to","brief":"Bugün sepetine ürün ekleyen kullanıcılara ücretsiz kargo fırsatını duyur. [demo: nobody]"},{"label":"Part of the brief can't be applied","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki premium üyelere %30 indirim hatırlatması gönder. [demo: not applied]"}],"status":"ok"}
````

</details>

**Bash**: Create three test campaigns on the 8015 stack: a plain one, one that needs a second attempt, one that fails three times

````bash
B="Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun." && for suffix in "" " [demo: second attempt]" " [demo: three failures]"; do id=$(curl -s -X POST http://127.0.0.1:8015/api/campaigns -H 'Content-Type: application/json' --data "$(python3 -I -c 'import json,sys; print(json.dumps({"brief": sys.argv[1]}))' "$B$suffix")" | python3 -I -c 'import json,sys; print(json.load(sys.stdin)["id"])'); curl -s -X POST http://127.0.0.1:8015/api/campaigns/$id/audience | python3 -I -c 'import json,sys; c=json.load(sys.stdin); print(c["id"], c["status"], c["audience"]["matched"], c["audience"]["sample"][0]["first_name"])'; done
````

<details><summary>Result (3 lines)</summary>

````text
1 audience_ready 472 Elif
2 audience_ready 472 Elif
3 audience_ready 472 Elif
````

</details>

**preview_start** `{"url": "http://localhost:8015/campaigns/1"}`

Screen is built and type-checks; now driving it in the browser on the 8015 stack, starting with a plain generation.

**browser_batch** `{"actions": [{"name": "resize_window", "input": {"width": 1280, "height": 900}}, {"name": "find", "input": {"query": "Write the messages"}}]}`

**browser_batch** `{"actions": [{"name": "javascript_tool", "input": {"action": "javascript_exec", "text": "window.__log = []; window.__t0 = performance.now(); window.__iv = setInterval(() => { const m = `

**computer** `{"action": "screenshot"}`

**preview_start** `{"name": "frames"}`

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8915/M4.html", "tabId": "tab-1"}}, {"name": "resize_window", "input": {"width": 1280, "height": 900, "tabId": "tab-1"}}, {"name": "`

**Bash**: Save the handoff's sample texts into test campaign 1 so the page and the frame hold the same words

````bash
v=$(curl -s http://127.0.0.1:8015/api/campaigns/1 | python3 -I -c 'import json,sys; print(json.load(sys.stdin)["content_version"])') && python3 -I -c '
import json,sys
print(json.dumps({"content_version": int(sys.argv[1]), "sms": "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! Sana özel %30 indirimle alışverişini bugün tamamla.", "email_subject": "Sepetindeki ürünlerde %30 indirim seni bekliyor", "email_body": "Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor. Alışverişini tamamlaman için sana özel %30 indirim tanımladık.\n\nGörüşmek üzere!"}))' "$v" > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/m4.json" && curl -s -X PUT http://127.0.0.1:8015/api/campaigns/1/content -H 'Content-Type: application/json' --data @"/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/m4.json" | python3 -I -c 'import json,sys; c=json.load(sys.stdin); print(c["status"], c["content_version"], c["lengths"])'
````

<details><summary>Result (1 lines)</summary>

````text
content_ready 3 {'sms': {'length': 116, 'limit': 160}, 'email_subject': {'length': 47, 'limit': 80}}
````

</details>

Generation works end to end in the browser. Now comparing the Ready screen against frame M4 by measurement, with the frame's own sample text saved into the test campaign.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/1", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 2, "tabId": "seed"}}, {"name": "`

**Bash**: List every use of the tabular-numbers class in the web app

````bash
grep -n "tabular" web/src/*.vue web/src/*.css | cut -c1-170
````

<details><summary>Result (13 lines)</summary>

````text
web/src/AudienceStep.vue:114:      <h1 v-if="matched && !reachable" class="nobody tabular">
web/src/AudienceStep.vue:123:          <h1 v-else-if="reachable" class="headline tabular">{{ num(shown) }} {{ matched === 1 ? 'person matches' : 'people match' }}</h1>
web/src/AudienceStep.vue:146:            <p class="receive tabular">
web/src/AudienceStep.vue:149:            <p class="opted-out tabular">{{ num(channel.reach.no_consent) }} haven't opted in</p>
web/src/CharCounter.vue:20:  <div class="counter tabular" :class="{ counted: length }">
web/src/ContentStep.vue:338:        <span v-if="attempt.n > 1" class="pill tabular">Attempt {{ attempt.n }} of {{ attempt.of }}</span>
web/src/ContentStep.vue:377:            <div class="bar tabular" aria-hidden="true">
web/src/ContentStep.vue:567:          <span v-if="note.length >= NOTE_LIMIT * SHOW_COUNT_AT" class="count tabular">{{ num(note.length) }} / {{ num(NOTE_LIMIT) }}</span>
web/src/CampaignPage.vue:210:        <p v-if="reach && !deriving" class="reach tabular"><AppIcon name="people" /> {{ reach }}</p>
web/src/HomePage.vue:95:          <span v-if="counting" id="brief-count" class="count tabular" :class="{ over: tooLong }">
web/src/HomePage.vue:137:            <span class="fact tabular">
web/src/base.css:93:.tabular {
web/src/base.css:94:  font-variant-numeric: tabular-nums;
````

</details>

**javascript_tool** `{"action": "javascript_exec", "tabId": "seed", "text": "[...document.querySelectorAll('.tabular')].map(e => e.className + ' → ' + getComputedStyle(e).fontVariantNumeric).join('\\n')"}`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/base.css`

<details><summary>Change</summary>

Replaced:

````text
.tabular {
  font-variant-numeric: tabular-nums;
}
````

With:

````text
/* !important: a `font` shorthand in a component's rule resets this, and that rule is the more specific. */
.tabular {
  font-variant-numeric: tabular-nums !important;
}
````

</details>

**Bash**: Rebuild the web container with the tabular-numbers fix

````bash
docker compose up --build -d web 2>&1 | tail -2
````

<details><summary>Result (2 lines)</summary>

````text
Container work-item-15-planning-02a0b2-web-1 Starting 
 Container work-item-15-planning-02a0b2-web-1 Started
````

</details>

*Progress note:* The ready screen matches frame M4, apart from the email's own margin, which is expected. I also fixed a shared bug where tabular digits were silently off everywhere, and I'm checking edit mode against M9/M10 next.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/1", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 2, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_50", "tabId": "seed", "action_summary": "Opens the message editor on test campaign 1"}}, {"name": "javascript_tool", "`

**javascript_tool** `{"action": "javascript_exec", "tabId": "seed", "text": "const el = document.getElementById('sms-edit'); const rules = []; for (const sheet of document.styleSheets) for (const rule of sheet.cssRules) `

**browser_batch** `{"actions": [{"name": "find", "input": {"query": "textbox", "tabId": "seed"}}, {"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "const set = (id, v) => { `

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
[aria-invalid='true'],
[aria-invalid='true']:focus-visible {
  border-color: var(--danger);
}
````

With:

````text
/* Under .previews, to win over the rules that draw each field's own border. */
.previews [aria-invalid='true'],
.previews [aria-invalid='true']:focus-visible {
  border-color: var(--danger);
}
````

</details>

**Bash**: Rebuild the web container with the invalid-field border fix

````bash
docker compose up --build -d web 2>&1 | tail -1
````

<details><summary>Result (1 lines)</summary>

````text
Container work-item-15-planning-02a0b2-web-1 Started
````

</details>

Edit mode matches M9 and M10 to the pixel (the server even returns the frame's own 167/160). Fixed a border-colour miss on invalid fields; now exercising save, insert, discard and the note field.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/1", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "find", "input": {"query": "Edit", "tabId": "seed"}}]}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_50", "tabId": "seed", "action_summary": "Opens the message editor on test campaign 1"}}, {"name": "find", "input": {"`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_56", "tabId": "seed", "action_summary": "Puts the cursor in the subject field of the editor"}}, {"name": "computer", "`

**browser_batch** `{"actions": [{"name": "find", "input": {"query": "Save", "tabId": "seed"}}]}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_61", "tabId": "seed", "action_summary": "Saves the edited messages of test campaign 1"}}, {"name": "computer", "input": `

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_72", "tabId": "seed", "action_summary": "Opens the note field for asking Claude for changes"}}, {"name": "`

Note field (M11) matches the frame exactly. Checking one colour that may have been measured mid-transition, then moving on to the retry, failure and other-tab states.

**javascript_tool** `{"action": "javascript_exec", "tabId": "seed", "text": "const b = [...document.querySelectorAll('.actions button')].find(b => b.innerText.trim() === 'Ask for changes'); b.getAttribute('aria-expanded')`

**browser_batch** `{"actions": [{"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "window.__rec = () => { const log = []; const t0 = performance.now(); let prev = ''; const `

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/2", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**Bash**: Write a small helper that creates a test campaign with an audience, and make one that needs a second attempt

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad"; cat > "$S/mk.sh" <<'EOF'
#!/bin/sh
# mk.sh "<marker or empty>": a campaign with an audience on the 8015 stack; prints its id.
B="Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.$1"
id=$(curl -s -X POST http://127.0.0.1:8015/api/campaigns -H 'Content-Type: application/json' --data "$(python3 -I -c 'import json,sys; print(json.dumps({"brief": sys.argv[1]}))' "$B")" | python3 -I -c 'import json,sys; print(json.load(sys.stdin)["id"])')
curl -s -o /dev/null -X POST http://127.0.0.1:8015/api/campaigns/$id/audience
echo $id
EOF
chmod +x "$S/mk.sh"; "$S/mk.sh" " [demo: second attempt]"
````

<details><summary>Result (1 lines)</summary>

````text
4
````

</details>

The retry status line works; the streamed text didn't show in that run only because the test tab was in the background (animation frames pause there). Re-running the retry with the tab in front.

**browser_batch** `{"actions": [{"name": "tabs_select", "input": {"tabId": "seed"}}, {"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/4", "tabId": "seed"}}, {"name": "computer", "input": {"action":`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_69", "tabId": "seed", "action_summary": "Starts writing the messages for the second-attempt test campaign"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/3", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_69", "tabId": "seed", "action_summary": "Starts writing the messages for the three-failures test campaign"}}, {"name": "`

**javascript_tool** `{"action": "javascript_exec", "tabId": "seed", "text": "const sleep = (ms) => new Promise(r => setTimeout(r, ms)); const btn = (t) => [...document.querySelectorAll('main button')].find(b => `

*Progress note:* Both retry (M5) and the three-failures case (M6) behave as designed, including hand-fixing a failed draft. I found a wrong banner shown while editing a failed draft and a focus gap after Save/Discard, and I'm fixing both now.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
    <div v-else-if="failure" class="banner danger rise" role="alert">
````

With:

````text
    <div v-else-if="view === 'ready' && failure" class="banner danger rise" role="alert">
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
  waiting.value = editing.value = stale.value = false
  refusal.value = ''
}
````

With:

````text
  waiting.value = editing.value = stale.value = false
  refusal.value = ''
  nextTick(() => document.getElementById('edit')?.focus()) // focus goes back to where the editor was opened
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
        <button type="button" class="btn primary" @click="edit"><AppIcon name="pencil" /> Edit it yourself</button>
````

With:

````text
        <button id="edit" type="button" class="btn primary" @click="edit"><AppIcon name="pencil" /> Edit it yourself</button>
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
          <button type="button" class="btn" :disabled="elsewhere" @click="edit"><AppIcon name="pencil" /> Edit</button>
````

With:

````text
          <button id="edit" type="button" class="btn" :disabled="elsewhere" @click="edit"><AppIcon name="pencil" /> Edit</button>
````

</details>

**Bash**: Type-check, rebuild the web container and create three more test campaigns

````bash
(cd web && npx vue-tsc -b 2>&1 | head -20) && docker compose up --build -d web 2>&1 | tail -1 && S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad" && echo "plain: $("$S/mk.sh" "")  plain: $("$S/mk.sh" "")  fail3: $("$S/mk.sh" " [demo: three failures]")"
````

<details><summary>Result (2 lines)</summary>

````text
Container work-item-15-planning-02a0b2-web-1 Started 
plain: 5  plain: 6  fail3: 7
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/5", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "const main = document.querySelector('main'); const o = main.getBoundingClientRect(); const `

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/7", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

M6 and M7 match their frames by measurement. Now the other-tab states (M13, M14), the phone-width switch, cancelled and tablet views.

**Bash**: Start a regeneration of test campaign 4 from outside the page, as another tab would

````bash
v=$(curl -s http://127.0.0.1:8015/api/campaigns/4 | python3 -I -c 'import json,sys; c=json.load(sys.stdin); print(c["content_version"])') && echo "version $v" && (curl -s -N -X POST http://127.0.0.1:8015/api/campaigns/4/content -H 'Content-Type: application/json' --data "{\"content_version\": $v}" > /dev/null &) ; sleep 0.5; curl -s http://127.0.0.1:8015/api/campaigns/4 | python3 -I -c 'import json,sys; c=json.load(sys.stdin); print("generating", c["generating"])'
````

<details><summary>Result (2 lines)</summary>

````text
version 2
generating True
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/4", "tabId": "seed"}}, {"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "`

**Bash**: List every disabled button in the handoff's frames with its colours

````bash
for f in design/frames/*.html; do python3 -I - "$f" <<'EOF'
import re, sys
html = open(sys.argv[1], encoding='utf-8').read()
for m in re.finditer(r'<button[^>]*\bdisabled\b[^>]*style="([^"]*)"[^>]*>(.*?)</button>', html, re.S):
    style = m.group(1)
    label = re.sub(r'<[^>]+>', '', m.group(2)).strip()
    bg = re.search(r'background: ([^;]+)', style).group(1)
    color = re.search(r'(?<!-)color: ([^;]+)', style).group(1)
    border = re.search(r'border: ([^;]+)', style)
    print(sys.argv[1].split('/')[-1], '|', label, '|', bg, '|', color, '|', border.group(1) if border else None)
EOF
done | sort | uniq
````

<details><summary>Result (20 lines)</summary>

````text
H1.html | Find audience | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
H2.html | Find audience | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
H3.html | Find audience | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
H4.html | Find audience | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
H5.html | Cart reminder in İstanbul | #FFFFFF | #5F6977 | 1px solid #D9DDE3
H5.html | Find audience | #141B26 | #FFFFFF | 1px solid #141B26
H5.html | Thank recent buyers | #FFFFFF | #5F6977 | 1px solid #D9DDE3
H5.html | Win back after 60 days | #FFFFFF | #5F6977 | 1px solid #D9DDE3
H7.html | Find audience | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
H8.html | Find audience | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
M11.html | Rewrite | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
M13.html | Ask for changes | #FFFFFF | #5F6977 | 1px solid #D9DDE3
M13.html | Edit | #FFFFFF | #5F6977 | 1px solid #D9DDE3
M13.html | Review and send | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
Main.html | Find audience | #141B26 | #FFFFFF | 1px solid #141B26
Main.html | Find audience | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
P1.html | Send  messages | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
P4.html | Send 0 messages | #ECEEF1 | #5F6977 | 1px solid #D9DDE3
P5.html | Back | #FFFFFF | #5F6977 | 1px solid #D9DDE3
P5.html | Queuing 781 messages… | #141B26 | #FFFFFF | 1px solid #141B26
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/base.css`

<details><summary>Change</summary>

Replaced:

````text
.btn:disabled:not([aria-busy='true']) {
  border-color: var(--line);
  background: var(--sunken);
  color: var(--ink-3);
}
````

With:

````text
.btn:disabled:not([aria-busy='true']) {
  border-color: var(--line);
  background: var(--sunken);
  color: var(--ink-3);
}

/* A secondary one stays on its white (H5's chips, M13, P5). */
.btn:not(.primary, .danger, .quiet):disabled:not([aria-busy='true']) {
  background: var(--surface);
}
````

</details>

**Bash**: Rebuild the web container with the disabled-button fix and read test campaign 1's version

````bash
docker compose up --build -d web 2>&1 | tail -1; v=$(curl -s http://127.0.0.1:8015/api/campaigns/1 | python3 -I -c 'import json,sys; c=json.load(sys.stdin); print(c["content_version"], c["status"])'); echo "campaign 1: $v"
````

<details><summary>Result (2 lines)</summary>

````text
Container work-item-15-planning-02a0b2-web-1 Started 
campaign 1: 5 content_ready
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/1", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

Stale-version handling works on both paths (M14 on save, the page notice on rewrite). Now the phone-width switch, cancelled, tablet, and the hand-off to approval.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/4", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "const f = document.querySelector('iframe'); const d = f.contentDocument; const cell = `

**Bash**: Find every use of the word phone in the Messages step

````bash
grep -n "phone" web/src/ContentStep.vue
````

<details><summary>Result (8 lines)</summary>

````text
64:const phone = ref(false) // the email window's width
375:        <!-- The top half of a phone. -->
377:          <div class="phone">
429:            <button v-for="narrow in [true, false]" :key="String(narrow)" type="button" :aria-pressed="phone === narrow" @click="phone = narrow">
430:              <AppIcon v-if="phone === narrow" name="check" :size="14" :weight="2.5" />
488:          <div v-else class="stage" :class="{ phone }">
726:.phone {
949:.stage.phone {
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
          <div v-else class="stage" :class="{ phone }">
````

With:

````text
          <div v-else class="stage" :class="{ narrow: phone }">
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
.stage.phone {
````

With:

````text
.stage.narrow {
````

</details>

**Bash**: Rebuild the web container with the class-name fix for the phone-width preview

````bash
docker compose up --build -d web 2>&1 | tail -1
````

<details><summary>Result (1 lines)</summary>

````text
Container work-item-15-planning-02a0b2-web-1 Started
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/4", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "window.__heights = []; const f = document.querySelector('iframe'); new ResizeObserver(() => `

**Bash**: Cancel test campaign 4, which has saved messages

````bash
curl -s -X POST http://127.0.0.1:8015/api/campaigns/4/cancel | python3 -I -c 'import json,sys; c=json.load(sys.stdin); print(c["status"], bool(c["content"]))'
````

<details><summary>Result (1 lines)</summary>

````text
cancelled True
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/4", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "resize_window", "input": {"width": 768, "height": 1024, "tabId": "seed"}}, {"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/1", "tabId": "seed"}}, {"name":`

**browser_batch** `{"actions": [{"name": "resize_window", "input": {"width": 1280, "height": 900, "tabId": "seed"}}, {"name": "resize_window", "input": {"width": 1280, "height": 900, "tabId": "tab-1"}}, {"name": "`

**Bash**: Create three more plain test campaigns

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad"; echo "plain: $("$S/mk.sh" "") $("$S/mk.sh" "") $("$S/mk.sh" "")"
````

<details><summary>Result (1 lines)</summary>

````text
plain: 8 9 10
````

</details>

**browser_batch** `{"actions": [{"name": "tabs_select", "input": {"tabId": "seed"}}, {"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/1", "tabId": "seed"}}, {"name": "computer", "input": {"action":`

Stop-during-rewrite, the M12 failure banner and the half-variable hold-back all work. A few edge paths left: reduced motion, and the campaign being approved or cancelled from another tab mid-work.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/8", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/1", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": "`

**Bash**: Locate the lines to change for the two remaining motions

````bash
grep -n "view === 'writing'\" class=\"status\"\|<div v-else-if=\"view === 'failed'\" class=\"banner\|<div v-else class=\"bubble\"\|<div v-else class=\"sheet plain\"\|^\.status {\|^\.bubble {\|^textarea.bubble {\|^const loaded\|^function reveal" web/src/ContentStep.vue
````

<details><summary>Result (9 lines)</summary>

````text
66:const loaded = ref<number>() // the version whose layout is in the window
117:function reveal(budget: number) {
335:    <div v-if="view === 'writing'" class="status">
345:    <div v-else-if="view === 'failed'" class="banner danger rise" role="alert">
409:              <div v-else class="bubble" :class="{ edge }">
510:            <div v-else class="sheet plain">
600:.status {
759:.bubble {
800:textarea.bubble {
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

All states are verified in the browser. Adding the last two specified motions (the status line folding away, text boxes growing smoothly), then on to review and tests.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
    <!-- M1 to M3, M5, M12: the status line, while Claude works. -->
    <div v-if="view === 'writing'" class="status">
      <div class="what" role="status">
        <AppIcon name="spinner" :size="18" class="spin accent" />
        <span>{{ reason ? `${reason} Claude is rewriting it.` : 'Claude is writing…' }}</span>
        <span v-if="attempt.n > 1" class="pill tabular">Attempt {{ attempt.n }} of {{ attempt.of }}</span>
      </div>
      <button type="button" class="btn small" @click="abort?.abort()"><AppIcon name="stop" /> Stop</button>
    </div>

    <!-- M6: the last draft stays on screen, to try again or to fix by hand. -->
    <div v-else-if="view === 'failed'" class="banner danger rise" role="alert">
````

With:

````text
    <!-- M1 to M3, M5, M12: the status line, while Claude works. It folds away when the writing ends. -->
    <Transition name="fold">
      <div v-if="view === 'writing'" class="status">
        <div class="what" role="status">
          <AppIcon name="spinner" :size="18" class="spin accent" />
          <span>{{ reason ? `${reason} Claude is rewriting it.` : 'Claude is writing…' }}</span>
          <span v-if="attempt.n > 1" class="pill tabular">Attempt {{ attempt.n }} of {{ attempt.of }}</span>
        </div>
        <button type="button" class="btn small" @click="abort?.abort()"><AppIcon name="stop" /> Stop</button>
      </div>
    </Transition>

… (cut; 14 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
.status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2) var(--space-4);
  min-height: 44px;
}
````

With:

````text
.status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2) var(--space-4);
  min-height: 44px;
}

/* Folding away: the row closes and takes the gap under it along, so what is below moves up
   in one motion. 80px is taller than the row, so the fold starts at once. */
.fold-leave-active {
  overflow: hidden;
… (cut; 29 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
function reveal(budget: number) {
````

With:

````text
// The bubble and the email body grow by height when their text takes another line.
const bubble = ref<HTMLElement>()
const body = ref<HTMLElement>()
const fast = token('--dur-fast')
watch(shown, async () => {
  if (!fast) return
  const boxes = [bubble.value, body.value]
  const before = boxes.map((box) => box?.offsetHeight)
  await nextTick()
  boxes.forEach((box, i) => {
    const from = before[i]
    if (from && box!.isConnected && box!.offsetHeight !== from) box!.animate({ height: [from + 'px', box!.offsetHeight + 'px'] }, fast)
… (cut; 16 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
              <div v-else class="bubble" :class="{ edge }">
````

With:

````text
              <div v-else ref="bubble" class="bubble" :class="{ edge }">
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
            <div v-else class="sheet plain">
````

With:

````text
            <div v-else ref="body" class="sheet plain">
````

</details>

**Bash**: Read the bubble's style rules and where the duration helper is defined

````bash
sed -n '755,790p' web/src/ContentStep.vue && grep -n "^function token" -B2 -A6 web/src/ContentStep.vue | head -20
````

<details><summary>Result (45 lines)</summary>

````text
}

.half {
  position: relative;
  display: flex;
  justify-content: center;
  height: 380px;
  overflow: hidden;
}

.phone {
  flex: none;
  width: 320px;
  height: 480px;
  overflow: hidden;
  border: 8px solid var(--ink);
  border-radius: 44px;
  background: var(--surface);
}

.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-3) var(--space-5) 6px;
  font: 600 13px/18px var(--font-sans);
}

.sender {
  padding: var(--space-2) var(--space-4) 10px;
… (cut; 45 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  transition: box-shadow var(--dur-slow) var(--ease-out);
}
````

With:

````text
  overflow: hidden; /* while it grows to its new height, the last line waits inside */
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  transition: box-shadow var(--dur-slow) var(--ease-out);
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
textarea.bubble {
  display: block;
  width: 100%;
  max-width: none;
````

With:

````text
textarea.bubble {
  display: block;
  width: 100%;
  max-width: none;
  overflow: auto;
````

</details>

**Bash**: Type-check and rebuild the web container with the two motions

````bash
(cd web && npx vue-tsc -b 2>&1 | head -20) && docker compose up --build -d web 2>&1 | tail -1
````

<details><summary>Result (1 lines)</summary>

````text
Container work-item-15-planning-02a0b2-web-1 Started
````

</details>

**browser_batch** `{"actions": [{"name": "tabs_select", "input": {"tabId": "seed"}}, {"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/10", "tabId": "seed"}}, {"name": "computer", "input": {"action"`

**browser_batch** `{"actions": [{"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "window.__s = []; const t0 = performance.now(); const tick = () => { const m = `

Both motions work (measured frame by frame). The screen is done; running the project's review step on the session's changes now.

**Skill** `ponytail:ponytail-review`

**Bash**: Show the changed files against main and read the Messages step's script in full

````bash
git status --short && git diff --stat main && sed -n '1,330p' web/src/ContentStep.vue
````

<details><summary>Result (349 lines)</summary>

````text
M web/src/AppIcon.vue
 M web/src/BareSteps.vue
 M web/src/CampaignPage.vue
 M web/src/api.ts
 M web/src/base.css
?? web/src/CharCounter.vue
?? web/src/ContentStep.vue
?? web/src/reveal.test.ts
?? web/src/reveal.ts
 internal/content/email.go        | 17 ++++++--
 internal/content/email.html      | 29 ++++++++++++--
 internal/content/email_test.go   | 31 +++++++++++++++
 internal/httpapi/content_test.go |  5 +++
 web/src/AppIcon.vue              |  2 +
 web/src/BareSteps.vue            | 83 +++++-----------------------------------
 web/src/CampaignPage.vue         | 33 +++++++++++++---
 web/src/api.ts                   |  8 ++++
 web/src/base.css                 |  8 +++-
 9 files changed, 130 insertions(+), 86 deletions(-)
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import CharCounter from './CharCounter.vue'
import { ApiError, type Campaign, type Content, type ContentEvent, type Problem, checkContent, emailPreviewURL, generateContent, saveContent } from './api'
import { num } from './format'
import { advance, empty, fields, pieces, variable } from './reveal'

// The Messages step: Claude writes an SMS and an email onto the screen, and the marketer
// edits them or asks for changes. What is saved is the server's: its numbers in the counters,
// its words under a text it refuses, its HTML in the email window.
… (cut; 349 lines in total)
````

</details>

**Review of this session's changes (work item 15)** — load assumed: one marketer on one machine, a few tabs.

What this change does: It replaces the placeholder email layout with the handoff's (keeping the Outlook-only wrapper that the template engine would otherwise delete), and it replaces the bare "messages" step with the handoff's Messages screen: streaming, retry, failure, editing, asking for changes, and the email shown as the server's real HTML in a sandboxed frame. The bare approval and delivery stay as a stand-in until item 16.

**Must fix**

1. **A failed draft with an empty text looks like Claude is still writing** (`web/src/ContentStep.vue`, the bubble / subject / body conditions)
   - **What this is:** After three failed attempts the screen shows the last draft so it can be fixed by hand.
   - **Problem:** The typing dots and the grey skeleton show whenever a text is empty, not only while writing. A reply that was cut off before the email (the API says the draft holds the texts "as far as they arrived") leaves dots or shimmer on screen for good, under a banner that says it failed.
   - **Fix:** Show dots and skeleton only when `view === 'writing'`. Otherwise show the text, empty or not.
   - **If we skip it:** A cut-off reply looks like a frozen page.

**Should fix**

2. **The raw `{{first_name}}` flashes when the check passes** (`ContentStep.vue`, the placeholder inside the ready sheet)
   - **What this is:** Between "validated" and the email frame finishing its load, a plain-text copy of the body stands in.
   - **Problem:** That copy prints the saved text as written, braces included, where a moment before the streamed text showed the tinted sample name. Locally it is about 15 ms; on a slow link it is visible.
   - **Fix:** Render the stand-in through the same pieces as the stream.
   - **If we skip it:** A flicker of template braces at the best moment of the screen.

3. **The same name-tinting loop is written three times** (`ContentStep.vue`, SMS bubble, subject row, email body)
   - **What this is:** Four template lines that turn a text into plain parts and tinted names.
   - **Problem:** Three copies that must change together, and finding 2 would add a fourth. Item 16 needs it again (D6).
   - **Fix:** One ten-line component, `SampleText.vue`, used in all places.
   - **If we skip it:** A change to the tint is made in one place and missed in another.

4. **`docs/API.md` says the frame is a bare `sandbox`** (`docs/API.md:411`, code: `sandbox="allow-same-origin"`)
   - **What this is:** The contract sentence about how the page loads the preview.
   - **Problem:** The code now adds `allow-same-origin` so the page can measure the email's height. The sentence is false, and the project rule is that the contract changes in the same change.
   - **Fix:** Rewrite that sentence and say why (no script runs either way; the CSP header stays).
   - **If we skip it:** The next reader "fixes" the code back and the window stops fitting its email.

**Nice to have**

5. **The skeleton lines block appears twice** (`ContentStep.vue`, stage) — same widths array in two `v-for`s. One block with a combined condition. Skipping it costs nothing but six lines.
6. **`token()` and `SHOW_COUNT_AT` are copies** (`ContentStep.vue` vs `AudienceStep.vue:35-36`, `HomePage.vue:9`) — move both to `format.ts`. Skipping it: the minifier caveat lives in two places.
7. **"Review and send" stays pressed** (`CampaignPage.vue`, `reviewing`) — after a new brief the bare "Approve and send" comes back by itself once new messages exist. Reset it where `writing` is reset. It is a stand-in for one day, so low stakes.

Verdict: fix 1 first; 2 to 4 before the item is called done.
Lean: about -15 lines possible (3, 5, 6).
Not checked: Safari and Firefox; real mail clients; a real Claude stream (only the demo fake and hand-fed streams).

Fixing all seven now.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/SampleText.vue` (27 lines)

**Bash**: Locate the repeated tinting loops and skeleton blocks in the Messages step

````bash
grep -n "pieces(\|class=\"name\"\|<template v-else>{{ piece\|class=\"text\"\|</span>$\|typing\|class=\"sk\"\|lines\|fresh\|\.name {\|^\.text\|rejected \.text" web/src/ContentStep.vue | sed -n '1,80p'
````

<details><summary>Result (47 lines)</summary>

````text
44:const fresh = ref(false) // the text on screen was just written, and the layout takes over from it
164:        final = fresh.value = true
239:// The counters follow the typing with a short delay, because they are the server's.
312:  fresh.value = false
354:          <span>{{ reason ? `${reason} Claude is rewriting it.` : 'Claude is writing…' }}</span>
355:          <span v-if="attempt.n > 1" class="pill tabular">Attempt {{ attempt.n }} of {{ attempt.of }}</span>
377:        <span><strong>Couldn't write a new version.</strong> Your previous messages are unchanged.</span>
385:        <span>A new version is being written in another tab. This page will update when it's ready.</span>
396:              <span>14:02</span>
421:              <div v-else-if="!texts.sms" class="bubble typing" role="status">
422:                <span class="sr">Claude is writing</span>
423:                <span v-for="n in 3" :key="n" class="dot" :style="{ animationDelay: (n - 1) * 200 + 'ms' }"></span>
427:                <span class="text">
428:                  <template v-for="(piece, i) in pieces(texts.sms, person)" :key="i">
429:                    <span v-if="piece.name" class="name" title="First name, changes per person">{{ piece.text }}</span>
430:                    <template v-else>{{ piece.text }}</template>
432:                </span>
433:                <span v-if="active === 'sms'" class="caret" aria-hidden="true"></span>
466:                <span v-if="!texts.email_subject" class="sk" style="width: 280px; max-width: 100%; height: 14px"></span>
468:                  <span class="text">
469:                    <template v-for="(piece, i) in pieces(texts.email_subject, person)" :key="i">
470:                      <span v-if="piece.name" class="name" title="First name, changes per person">{{ piece.text }}</span>
471:                      <template v-else>{{ piece.text }}</template>
473:                  </span>
474:                  <span v-if="active === 'email_subject'" class="caret" aria-hidden="true"></span>
501:              <AppIcon name="alert" /> <span>{{ problem.message }}</span>
518:              <div v-if="loaded !== campaign.content_version && fresh" class="plain">{{ saved!.email_body }}</div>
519:              <div v-else-if="loaded !== campaign.content_version" class="lines" aria-hidden="true">
520:                <span v-for="(width, i) in ['120px', '', '100%', '92%', '64%', '', '140px']" :key="i" :class="{ sk: width }" :style="{ width }"></span>
523:    
… (cut; 47 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
              <div v-else-if="!texts.sms" class="bubble typing" role="status">
                <span class="sr">Claude is writing</span>
                <span v-for="n in 3" :key="n" class="dot" :style="{ animationDelay: (n - 1) * 200 + 'ms' }"></span>
              </div>
              <!-- Campaign text: no lang attribute and never text-transform (item 13, cut 5). -->
              <div v-else ref="bubble" class="bubble" :class="{ edge }">
                <span class="text">
                  <template v-for="(piece, i) in pieces(texts.sms, person)" :key="i">
                    <span v-if="piece.name" class="name" title="First name, changes per person">{{ piece.text }}</span>
                    <template v-else>{{ piece.text }}</template>
                  </template>
                <
… (cut; 14 lines in total)
````

With:

````text
              <!-- Dots and skeletons mean "being written". A draft that failed with a text missing shows it empty. -->
              <div v-else-if="view === 'writing' && !texts.sms" class="bubble typing" role="status">
                <span class="sr">Claude is writing</span>
                <span v-for="n in 3" :key="n" class="dot" :style="{ animationDelay: (n - 1) * 200 + 'ms' }"></span>
              </div>
              <div v-else ref="bubble" class="bubble" :class="{ edge }">
                <SampleText class="text" :text="texts.sms" :name="person" />
                <span v-if="active === 'sms'" class="caret" aria-hidden="true"></span>
              </div>
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
                <span v-if="!texts.email_subject" class="sk" style="width: 280px; max-width: 100%; height: 14px"></span>
                <template v-else>
                  <span class="text">
                    <template v-for="(piece, i) in pieces(texts.email_subject, person)" :key="i">
                      <span v-if="piece.name" class="name" title="First name, changes per person">{{ piece.text }}</span>
                      <template v-else>{{ piece.text }}</template>
                    </template>
                  </span>
                  <span v-if="active === 'email_subject'" class="caret" aria-hidden="true"></span>
                </template>
````

With:

````text
                <span v-if="view === 'writing' && !texts.email_subject" class="sk" style="width: 280px; max-width: 100%; height: 14px"></span>
                <template v-else>
                  <SampleText class="text" :text="texts.email_subject" :name="person" />
                  <span v-if="active === 'email_subject'" class="caret" aria-hidden="true"></span>
                </template>
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
            <!-- The saved email is the server's HTML, the bytes the worker sends, in a sandbox. -->
            <div v-if="view === 'ready'" class="sheet">
              <iframe
                :key="campaign.content_version"
                ref="preview"
                :class="{ loaded: loaded === campaign.content_version }"
                :src="emailPreviewURL(id)"
                sandbox="allow-same-origin"
                title="The email as it is sent"
                @load="arrive"
              ></iframe>
              <!-- Until it is there: the text that was just written, or a skeleton. -->
… (cut; 31 lines in total)
````

With:

````text
            <div ref="body" class="sheet">
              <!-- The saved email is the server's HTML, the bytes the worker sends, in a sandbox. -->
              <iframe
                v-if="view === 'ready'"
                :key="campaign.content_version"
                ref="preview"
                :class="{ loaded: inWindow }"
                :src="emailPreviewURL(id)"
                sandbox="allow-same-origin"
                title="The email as it is sent"
                @load="arrive"
              ></iframe>
… (cut; 25 lines in total)
````

</details>

**Bash**: Locate the remaining spots to tidy: imports, the duration helper, the old tint style, and the copy in the Audience step

````bash
grep -n "^const loaded\|^import { advance\|^import CharCounter\|^// A duration token\|^function token\|token(\|^/\* The first name\|^\.name {\|resized = new\|^import { num }" web/src/ContentStep.vue && sed -n '845,862p' web/src/ContentStep.vue && grep -n "import { num } from\|getPropertyValue\|const token\|const duration" -A2 web/src/AudienceStep.vue | head -20
````

<details><summary>Result (37 lines)</summary>

````text
4:import CharCounter from './CharCounter.vue'
6:import { num } from './format'
7:import { advance, empty, fields, pieces, variable } from './reveal'
66:const loaded = ref<number>() // the version whose layout is in the window
97:// A duration token in milliseconds. The build's minifier writes 200ms as .2s.
98:function token(name: string): number {
120:const fast = token('--dur-fast')
202:  }, token('--dur-base'))
315:const resized = new ResizeObserver(() => loaded.value === campaign.value.content_version && fit())
835:/* The first name, as the sample person's: it changes per recipient. */
836:.name {
  display: inline-block;
  width: 2px;
  height: 1.1em;
  margin-left: 1px;
  background: var(--accent);
  vertical-align: text-bottom;
  animation: blink var(--dur-caret) steps(2, start) infinite;
}

@keyframes blink {
  to {
    visibility: hidden;
  }
}

/* A refused attempt's text fades out before the next one streams in. */
.text {
  transition: opacity var(--dur-base) var(--ease-in);
5:import { num } from './format'
… (cut; 37 lines in total)
````

</details>

**Bash**: Read the exact lines of the duration helper, the old tint style and the Audience step's copy before editing

````bash
sed -n '94,102p;832,843p' web/src/ContentStep.vue && sed -n '30,40p' web/src/AudienceStep.vue
````

<details><summary>Result (32 lines)</summary>

````text
return code === 'internal' ? 'Something went wrong on our side.' : failure.value?.message
})

// A duration token in milliseconds. The build's minifier writes 200ms as .2s.
function token(name: string): number {
  const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return parseFloat(value) * (value.endsWith('ms') ? 1 : 1000)
}

  color: var(--ink);
}

/* The first name, as the sample person's: it changes per recipient. */
.name {
  padding: 0 3px;
  border-bottom: 1px dashed var(--accent);
  border-radius: var(--radius-sm);
  background: var(--accent-tint);
  color: var(--accent-hover);
}

const shown = ref(0)
watch(
  () => (props.deriving ? undefined : audience.value?.matched),
  (to, from) => {
    if (to === undefined) return
    // The token is written 600ms, and the build's minifier turns that into .6s.
    const token = getComputedStyle(document.documentElement).getPropertyValue('--dur-count').trim()
    const duration = parseFloat(token) * (token.endsWith('ms') ? 1 : 1000)
    if (from !== undefined || !duration || shown.value === to) return void (shown.value = to)
… (cut; 32 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/format.ts`

<details><summary>Change</summary>

Replaced:

````text
const ago = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })
````

With:

````text
// A duration token of tokens.css in milliseconds, 0 under reduced motion. The token is written
// 600ms, and the build's minifier turns that into .6s: never read one without its unit.
export function duration(token: string): number {
  const value = getComputedStyle(document.documentElement).getPropertyValue(token).trim()
  return parseFloat(value) * (value.endsWith('ms') ? 1 : 1000)
}

const ago = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/AudienceStep.vue`

<details><summary>Change</summary>

Replaced:

````text
    // The token is written 600ms, and the build's minifier turns that into .6s.
    const token = getComputedStyle(document.documentElement).getPropertyValue('--dur-count').trim()
    const duration = parseFloat(token) * (token.endsWith('ms') ? 1 : 1000)
    if (from !== undefined || !duration || shown.value === to) return void (shown.value = to)
````

With:

````text
    const lasts = duration('--dur-count')
    if (from !== undefined || !lasts || shown.value === to) return void (shown.value = to)
````

</details>

**Bash**: Read the rest of the count-up code that used the old variable name

````bash
sed -n '38,50p' web/src/AudienceStep.vue
````

<details><summary>Result (13 lines)</summary>

````text
const tick = (now: number) => {
      if (audience.value?.matched !== to) return
      const t = Math.min(1, (now - start) / duration)
      shown.value = Math.round(to * (1 - (1 - t) ** 3))
      if (t < 1) requestAnimationFrame(tick)
    }
    tick(start)
  },
  { immediate: true },
)
</script>

<template>
````

</details>

Applying the review's fixes (shared tint component, dots only while writing, one duration helper); a few more edits, then rebuild and re-check.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/AudienceStep.vue`

<details><summary>Change</summary>

Replaced:

````text
      const t = Math.min(1, (now - start) / duration)
````

With:

````text
      const t = Math.min(1, (now - start) / lasts)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/AudienceStep.vue`

<details><summary>Change</summary>

Replaced:

````text
import { num } from './format'
````

With:

````text
import { duration, num } from './format'
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
import { num } from './format'
import { advance, empty, fields, pieces, variable } from './reveal'
````

With:

````text
import SampleText from './SampleText.vue'
import { duration, num } from './format'
import { advance, empty, fields, variable } from './reveal'
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
// A duration token in milliseconds. The build's minifier writes 200ms as .2s.
function token(name: string): number {
  const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return parseFloat(value) * (value.endsWith('ms') ? 1 : 1000)
}
````

With:

````text

````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
const fast = token('--dur-fast')
````

With:

````text
const fast = duration('--dur-fast')
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
  }, token('--dur-base'))
````

With:

````text
  }, duration('--dur-base'))
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
const loaded = ref<number>() // the version whose layout is in the window
````

With:

````text
const loaded = ref<number>() // the version whose layout has arrived
const inWindow = computed(() => view.value === 'ready' && loaded.value === campaign.value.content_version)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
const resized = new ResizeObserver(() => loaded.value === campaign.value.content_version && fit())
````

With:

````text
const resized = new ResizeObserver(() => inWindow.value && fit())
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/ContentStep.vue`

<details><summary>Change</summary>

Replaced:

````text
/* The first name, as the sample person's: it changes per recipient. */
.name {
  padding: 0 3px;
  border-bottom: 1px dashed var(--accent);
  border-radius: var(--radius-sm);
  background: var(--accent-tint);
  color: var(--accent-hover);
}
````

With:

````text

````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/web/src/CampaignPage.vue`

<details><summary>Change</summary>

Replaced:

````text
    writing.value = false // the messages, if there were any, are discarded with the old audience
````

With:

````text
    writing.value = reviewing.value = false // the messages, if there were any, are discarded with the old audience
````

</details>

**Bash**: Type-check, run web tests, confirm no v-html, rebuild the web container and create two more test campaigns

````bash
(cd web && npx vue-tsc -b 2>&1 | head -20 && npx vitest run 2>&1 | tail -5) && grep -rn "v-html" web/src; docker compose up --build -d web 2>&1 | tail -1 && S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad" && echo "plain: $("$S/mk.sh" "") $("$S/mk.sh" "")"
````

<details><summary>Result (7 lines)</summary>

````text
Test Files  4 passed (4)
      Tests  12 passed (12)
   Start at  12:51:32
   Duration  165ms (import 36%, transform 31%, tests 24%, worker 9%)

 Container work-item-15-planning-02a0b2-web-1 Started 
plain: 11 12
````

</details>

**browser_batch** `{"actions": [{"name": "tabs_select", "input": {"tabId": "seed"}}, {"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/11", "tabId": "seed"}}, {"name": "computer", "input": {"action"`

**browser_batch** `{"actions": [{"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "seed", "text": "window.__log = []; let prev = ''; const t0 = performance.now(); const snap = () => { const m =`

Review fixes verified: no template braces ever reach the screen and the layout is unchanged. One last check of the cut-off-draft fix, then the full test run.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8015/campaigns/12", "tabId": "seed"}}, {"name": "computer", "input": {"action": "wait", "duration": 1, "tabId": "seed"}}, {"name": `

**Bash**: Run the project's full test suite, keeping its whole output in a log

````bash
make test > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/make-test-1.log" 2>&1; echo "exit $?"
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: b8bxjzlx8. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/tasks/b8bxjzlx8.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Look at main and at item 11's branch again before the shared-file edits

````bash
git fetch -q 2>/dev/null; echo '--- main now'; git log --oneline -4 main; echo '--- item 11 branch now'; git log --oneline -6 claude/work-item-11-docker-b0ce5f; echo '--- files item 11 has touched since main'; git diff --stat main...claude/work-item-11-docker-b0ce5f | tail -25; echo '--- uncommitted there'; git -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f status --short | head -20; echo '--- main checkout'; git -C ~/projects/smart-campaign-composer status --short | head
````

<details><summary>Result (25 lines)</summary>

````text
--- main now
6020e4d docs: export the frontend foundation session again, with its second prompt
96f7037 docs: the list row's departure from H1 is kept; a report of looping text was the demo's three failures
735cefa docs: export the frontend foundation session (work item 14)
5abe869 docs: item 14 done; the plan, decision 21 and the notes for the content screen carry it
--- item 11 branch now
c2bed30 feat(campaign): completed_at in the campaign
1d9eca5 feat(sender): types and stubs for the worker
a147911 docs: export the mock provider session (work item 10)
c2ee473 docs: item 10 done; the plan, decision 36 and the notes for the worker carry it
b708999 feat(mockprovider): failures by rate, a delivery ledger, a limit and stats
bec0229 docs: export the approval session (work item 9)
--- files item 11 has touched since main
 cmd/worker/main.go            |  12 +-
 internal/campaign/campaign.go |   7 +-
 internal/db/schema_test.go    |   1 +
 internal/sender/sender.go     | 270 +++++++++++++++++++++++++++++-------------
 migrations/00001_init.sql     |   6 +-
 5 files changed, 209 insertions(+), 87 deletions(-)
--- uncommitted there
?? internal/sender/policy_spec_test.go
?? internal/sender/worker_spec_test.go
--- main checkout
?? design/handoff-README.html
?? design/smart-campaign-composer-handoff.zip
````

</details>

**Bash**: Check, read-only, whether item 11's new spec tests pin the email's HTML

````bash
cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f && grep -n "content\.Email\|\"html\"\|<p\|<title\|<!doctype\|<html" internal/sender/worker_spec_test.go | head -20; wc -l internal/sender/*_spec_test.go
````

<details><summary>Result (4 lines)</summary>

````text
264 internal/sender/policy_spec_test.go
    1037 internal/sender/worker_spec_test.go
    1301 total
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2
````

</details>

**Bash**: Find where the decisions file and the plan mention the email layout, and read the summary and deferred lists

````bash
grep -n -i "outlook\|mso\|email layout\|email\.html\|placeholder" DECISIONS.md | cut -c1-260 | head -20; echo '--- summary table'; sed -n '12,58p' DECISIONS.md | cut -c1-240; echo '--- deferred section head'; sed -n '699,734p' docs/PLAN.md | cut -c1-220
````

<details><summary>Result (90 lines)</summary>

````text
18:| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and turns event checks into `EXISTS`. | LLM output is only e
39:| 8 | Email: text from Claude, fixed layout | Claude returns a subject and a plain-text body. The layout is fixed and email-safe, comes from the Claude Design handoff, and is embedded as `html/template` with the text passed as data. | Text passed as data is
123:**Decision.** The flat list. Conditions are attribute checks (`eq`, `in`) and event checks (did or did not, `within_days`). The compiler takes identifiers from the catalog, passes values as placeholders, and turns event checks into `EXISTS` or `NOT EXISTS`
141:- **Fuzz.** `go test -fuzz FuzzRuleIsRefusedOrCompiles -fuzztime 60s ./internal/segment/` on the green commit: 13,958,034 executions from 28 seeds, 485 new interesting inputs, no failure. For every input that decodes into a rule, either `Validate` reports 
564:- **Email layout.** Two presentation tables, no style block, each placeholder and marker exactly once. At 320 and 600 wide in an iframe there is no horizontal scroll, and the text column is 248 and 528 pixels.
--- summary table
## Summary

| # | Decision | Choice | Why |
|---|---|---|---|
| [1](#1-two-claude-calls) | Two Claude calls | The rule as JSON without streaming, then the copy as streamed JSON. | Each output gets its own schema, validator and retry loop, and the marketer fixes the audience before any copy is written.
| [2](#2-structured-output-and-streaming-of-structured-content) | Structured output and streaming | Structured outputs on both calls. Copy fields are forwarded as they stream, then the complete JSON is parsed and validated. | The case wants
| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and turns event checks into `EXISTS`. | LLM
| [4](#4-validation-loop-and-failure-classes) | Validation loop | Up to three attempts, each retry carrying the validator's messages. Truncation is retried once with a larger `max_tokens`. A refusal is not retried. | Feedback converges quic
| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the known 
… (cut; 90 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
The page loads it as the `src` of an `<iframe sandbox>`. The HTML contains no script, and the answer carries `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'`, so it runs none even when it is opened outside the iframe. The phone and desktop widths are the iframe's width, 320 or 600 pixels.
````

With:

````text
The page loads it as the `src` of an `<iframe sandbox="allow-same-origin">`. That one token lets the page read the height of the document, so the window fits the email; it allows no script. The HTML contains no script, and the answer carries `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'`, so it runs none even when it is opened outside the iframe. The phone and desktop widths are the iframe's width, 320 or 600 pixels.
````

</details>

**Bash**: Read decision row 8, find entry 21's status line, and read how the last session was exported

````bash
sed -n '39p' DECISIONS.md && echo '--- entry 21 status paragraph start' && grep -n '^\*\*Status:\*\* partly built' DECISIONS.md && echo '--- how item 14 phrased the sessions list' && sed -n '1,40p' ai-sessions/16-frontend-foundation-audience.md | cut -c1-200 && sed -n '1,60p' ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/export-the-session-yourself.md
````

<details><summary>Result (63 lines)</summary>

````text
| 8 | Email: text from Claude, fixed layout | Claude returns a subject and a plain-text body. The layout is fixed and email-safe, comes from the Claude Design handoff, and is embedded as `html/template` with the text passed as data. | Text passed as data is escaped automatically, what is previewed is what is sent, and one layout does not justify MJML and a build step. Built in item 7 with a placeholder file (`94e2e9d`): `content.Email` in `internal/content/email.go`, and `TestEmailEscapesTheTextAndKeepsItsParagraphs` sees `<script>` and `{{.Foo}}` come out as text. The preview endpoint and the skeleton's worker both call it, so they agree by construction. The handoff's layout replaces the file in item 15. Outlook is not a requirement (asked on 2026-12-01): nothing reaches a real mailbox, and the handoff already carries the `<!--[if mso]>` wrapper. |
--- entry 21 status paragraph start
541:**Status:** partly built. The contract and the brief are written (item 3), the handoff is reviewed and accepted with cuts (item 13), and Home and the Audience step are ported inside the campaign shell (item 14). The content screen is item 15, and the approval and the delivery are item 16; until then the skeleton's bare steps stand in for them. **Evidence.** The port so far is under "Port, part one" below. From item 3 (`3eb89a6`): the screens were agreed one at a time before either document was written, and rows 28 to 34 record what was decided. `docs/API.md` defines 12 endpoints, 5 stream events and 11 error codes, and ends with the differences from the skeleton and the item that applies each. `docs/DESIGN_BRIEF.md` asks for 57 named frames; a script checked 18 sums in its sample data. `/ponytail-review` found five problems in the two documents, all fixed before the commit. Two would have reached the screen: a speed figure that could never show the rate cap on a four-second campaign, and a time-left division by zero in the first snapshot. From item 1 (`6d1914c`, `92408e8`): in the browser, a refresh at every step restored that step. The two routes are read from `location.pathname` with no router library, and item 14 decides whether the design needs one.
--- how item 14 phrased the sessions list
# Session 16: Frontend foundation, brief and audience (work item 14)

Work item 14, not a TDD item. The session first planned how its Docker stack would stay clear of a parallel session on work item 11: only host port 8080 is shared between stacks, so this worktree's st

Claude 
… (cut; 63 lines in total)
````

</details>

**Bash**: Read the full test run's results from its log

````bash
L="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-15-planning-02a0b2/e968c7b4-e469-4f0f-87c1-ae419bcb707a/scratchpad/make-test-1.log" && grep -n "^ok\|^FAIL\|^---\|no test files\|Test Files\|Tests \|OK$\|not locked\|exit\|Error\|error" "$L" | head -40; tail -5 "$L"; git status --short
````

<details><summary>Result (42 lines)</summary>

````text
2:internal/campaign/audience_spec_test.go: OK
3:internal/content/content_spec_test.go: OK
4:internal/httpapi/approval_spec_test.go: OK
5:internal/llm/rule_spec_test.go: OK
6:internal/segment/fuzz_spec_test.go: OK
7:internal/segment/query_spec_test.go: OK
8:internal/segment/segment_spec_test.go: OK
9:docker compose run --rm --build go-test; status=$?; docker compose rm --stop --force test-db; exit $status
69:?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
70:ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.012s
71:?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
72:ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.435s
73:?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
74:ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.300s
75:ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
76:ok  	github.com/bercats/smart-campaign-composer/internal/db	0.030s
77:ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.620s
78:ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.031s
79:ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.539s
80:ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.053s
81:?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
82:?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
156:[2m Test Files [22m [1m[32m4 passed[39m[22m[90m (4)[39m
157:[2m      Tests [22m [1m[32m12 passed[39m[22m[90m (12)[39m
[2m Test Files [22m [1m[32m4 passed[39m[22m[90m (4)[39m
[2m      Tests [22m [1m[32m12 passed[39m[22m[90m (12)[39m
[2m   Start at [22m 09:53:12
[2m   Duration [22m 138ms[2m (transform 65%, import 16%, tests 15%, worker 4%)[22m

 M docs/API.md
… (cut; 42 lines in total)
````

</details>

**Bash**: Commit the Messages screen, then the wiring and the trimmed bare steps as a second small commit

````bash
git add web/src/ContentStep.vue web/src/CharCounter.vue web/src/SampleText.vue web/src/reveal.ts web/src/reveal.test.ts web/src/api.ts web/src/AppIcon.vue web/src/base.css web/src/format.ts web/src/AudienceStep.vue docs/API.md && git commit -q -F - <<'EOF'
feat(web): the handoff's Messages screen

ContentStep is frames M1 to M18: Claude's text revealed at a steady pace while it
streams, the retry with its reason and attempt count, the failure after three
attempts with the last draft, the editor, the note for a rewrite, and the email
as the server's HTML in a sandboxed frame at phone or desktop width.

- The counters are the server's numbers (CharCounter), and a text the server
  refuses shows the server's words at its field.
- reveal.ts paces the stream and holds back a variable that has half arrived;
  SampleText shows the sample person's name where the variable stands. No v-html.
- The frame is sandbox="allow-same-origin", so the window can fit the email's
  height. No script runs in it either way. docs/API.md says so.
- base.css: .tabular now holds against a component's font shorthand, which had
… (cut; 39 lines in total)
````

<details><summary>Result (4 lines)</summary>

````text
b21406b feat(web): the campaign page shows the Messages screen; the bare steps keep approval and delivery
8efe7c9 feat(web): the handoff's Messages screen
3159dab feat(content): the handoff's email layout replaces the placeholder
6020e4d docs: export the frontend foundation session again, with its second prompt
````

</details>

Tests are green and the code is committed in three commits. Writing the docs now (plan status and outcome, decision evidence, CLAUDE.md), then the session export and the merge check.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 15 | Frontend: content screen and email layout | no | L | todo |
````

With:

````text
| 15 | Frontend: content screen and email layout | no | L | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**Done when.** The screen matches the handoff apart from item 13's cuts, the preview shows exactly what the worker sends, and there is no `v-html` anywhere.
````

With:

````text
**Done when.** The screen matches the handoff apart from item 13's cuts, the preview shows exactly what the worker sends, and there is no `v-html` anywhere.

**Outcome** (Wed 2 Dec). Built as listed: the layout in `internal/content`, the screen in `web/src/ContentStep.vue`. The evidence is in `DECISIONS.md` entry 21, "Port, part two". What items 16, 11 and 12 need to know:

- **"Review and send" is a stand-in.** `ContentStep` emits `review`, and `CampaignPage` sets `reviewing`, which shows `BareSteps` with its "Approve and send" under the messages. Item 16 opens the approval dialog there instead. The editor can be open at that moment, and the bare button would approve the saved version under it: the dialog has to deal with that.
- **`BareSteps.vue` is approval and delivery only.** Its 
… (cut; 17 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- The mock provider's stats are not on the page and its port is not published.
````

With:

````text
- An email preview that fails to load. The window then shows the API's error as text, with no way to ask again but a reload.
- A check of the Messages screen under the system's reduced-motion setting, and in Safari and Firefox. The script's reduced-motion path was driven in Chromium; the styles follow the tokens, which are 0ms there.
- The mock provider's stats are not on the page and its port is not published.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
so the worker of item 11 calls it as before. The email is now 2,226 bytes for the handoff's sample, where the placeholder was a few hundred.
````

With:

````text
so the worker of item 11 calls it as before. Only the bytes changed: the handoff's sample comes out at 2,226.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
tabular figures had been off everywhere since item 14, and the strip's numbers are a pixel or two wider now.
````

With:

````text
tabular figures had been off everywhere since item 14. The counter's "116 / 160" measured 59px wide before and 66px after, which is the frame's.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The preview endpoint and the skeleton's worker both call it, so they agree by construction. The handoff's layout replaces the file in item 15. Outlook is not a requirement (asked on 2026-12-01): nothing reaches a real mailbox, and the handoff already carries the `<!--[if mso]>` wrapper. |
````

With:

````text
The preview endpoint and the skeleton's worker both call it, so they agree by construction. Outlook is not a requirement (asked on 2026-12-01): nothing reaches a real mailbox, and the handoff already carries the `<!--[if mso]>` wrapper. The handoff's layout replaced the file in item 15 (`3159dab`). Rendered with the handoff's sample, `content.Email` gives `design/email/email-sample.html` byte for byte, 2,226 bytes, once the sample's paragraph markers and its `lang` attribute are taken out (item 13, cut 5). `html/template` drops the comments of a layout's text, and the wrapper is one, so its two halves are constants handed over as `template.HTML`; `TestEmailKeepsTheOutlookWrapper` in `internal/content/email_test.go` finds each half once, around the paragraphs, and finds `<!--[if mso]>` 
… (cut; 1 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** partly built. The contract and the brief are written (item 3), the handoff is reviewed and accepted with cuts (item 13), and Home and the Audience step are ported inside the campaign shell (item 14). The content screen is item 15, and the approval and the delivery are item 16; until then the skeleton's bare steps stand in for them. **Evidence.** The port so far is under "Port, part one" below.
````

With:

````text
**Status:** partly built. The contract and the brief are written (item 3), the handoff is reviewed and accepted with cuts (item 13), Home and the Audience step are ported inside the campaign shell (item 14), and so is the Messages step (item 15). The approval and the delivery are item 16; until then the skeleton's bare steps stand in for them. **Evidence.** The port so far is under "Port, part one" and "Port, part two" below.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Review verdict (item 13, Mon 30 Nov 2026): accept, with cuts.**
````

With:

````text
**Port, part two (item 15, Wed 2 Dec 2026, `3159dab`, `8efe7c9`, `b21406b`).** The Messages step, frames M1 to M18, and the handoff's email layout behind it.

- **Planned around two other sessions.** Item 11 was running and item 12 was to follow. Before any code the files of all three were compared: item 11's branch had touched `internal/sender`, `cmd/worker`, `internal/campaign`, the migration and a schema test, none of them this item's. The overlaps were one line of `CLAUDE.md` that all three rewrite, the number of the session export, `BareSteps.vue` (item 12 proves itself on its delivery half), and the host ports. So `content.Email` kept its signature, `BareSteps.vue` changed in a commit of its own that leaves the delivery lines alone, the stack ran on port 8015 and the frames on 8915, 
… (cut; 19 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11.
````

With:

````text
The email layout is the handoff's (item 15), and the worker is the skeleton's until item 11.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
**Frontend.** Home and the Audience step are the handoff's design, inside the campaign shell (item 14). The messages, the approval and the delivery are still the skeleton's bare steps, in `web/src/BareSteps.vue`, until items 15 and 16.
````

With:

````text
**Frontend.** Home, the Audience step and the Messages step are the handoff's design, inside the campaign shell (items 14 and 15). The approval and the delivery are still the skeleton's bare steps, in `web/src/BareSteps.vue`, until item 16: "Review and send" shows its "Approve and send" under the messages.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
- Until items 15 and 16 replace it, keep `web/src/BareSteps.vue` able to complete the whole flow.
````

With:

````text
- Until item 16 replaces it, keep `web/src/BareSteps.vue` able to complete the flow from the approval on.
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8915/M13.html", "tabId": "tab-1"}}, {"name": "javascript_tool", "input": {"action": "javascript_exec", "tabId": "tab-1", "text": "`

Docs are written; double-checking two claims in them against the browser (M13's box in the frame, and the M15 "Change the brief?" dialog) before committing.

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_24", "tabId": "seed", "action_summary": "Presses Edit brief on a campaign that has messages"}}, {"name": "computer", "`

**computer** `{"action": "left_click", "ref": "ref_55", "tabId": "seed", "action_summary": "Closes the dialog and keeps the messages"}`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The paced reveal: 79 characters in 1.97 s.
````

With:

````text
The paced reveal: 78 characters in 1.94 s, which is 40 a second.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-15-planning-02a0b2/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
With a tab in the background the browser gives it no animation frames, so the reveal waits and then shows what it owes at once.
````

With:

````text
In a background tab the browser gives the page no animation frames, and the reveal showed nothing until the check passed and the saved text took over. That was seen by accident, when the test tab was not in front.
````

</details>

**Bash**: Check main has not moved and commit the plan, decisions and CLAUDE.md updates

````bash
git log --oneline -1 main && git status --short && git add docs/PLAN.md DECISIONS.md CLAUDE.md && git commit -q -F - <<'EOF'
docs: item 15 done; the plan, decision 21 and the notes for items 16, 11 and 12 carry it

docs/PLAN.md: the status, and an outcome under item 15 that says what the next
items meet: "Review and send" is a stand-in for the approval dialog, BareSteps is
approval and delivery only with its delivery lines untouched, content.Email kept
its signature, and what in the port is not the frames'.

DECISIONS.md: row 8 has the layout's evidence, and entry 21 a "Port, part two"
with the measurements, the four bugs the browser found, the motions read frame by
frame, how each state was reached, the review's seven findings and what was not
verified.

CLAUDE.md: the status and the frontend paragraph.

… (cut; 18 lines in total)
````

<details><summary>Result (9 lines)</summary>

````text
6020e4d docs: export the frontend foundation session again, with its second prompt
 M CLAUDE.md
 M DECISIONS.md
 M docs/PLAN.md
d997ed0 docs: item 15 done; the plan, decision 21 and the notes for items 16, 11 and 12 carry it
b21406b feat(web): the campaign page shows the Messages screen; the bare steps keep approval and delivery
8efe7c9 feat(web): the handoff's Messages screen
3159dab feat(content): the handoff's email layout replaces the placeholder
6020e4d docs: export the frontend foundation session again, with its second prompt
````

</details>

**browser_batch** `{"actions": [{"name": "resize_window", "input": {"preset": "desktop", "tabId": "seed"}}, {"name": "resize_window", "input": {"preset": "desktop", "tabId": "tab-1"}}, {"name": "tabs_close", "input": {"`

**preview_stop** `{"serverId": "595e3c2f-58a8-44f3-98f2-0e0f66fa56f8"}`

**Bash**: Remove the frames server config, reset this worktree's stack to a clean database and bring it back up on 8015

````bash
rm .claude/launch.json && docker compose down --volumes 2>&1 | tail -2 && docker compose up -d 2>&1 | tail -3 && sleep 4; curl -s -o /dev/null -w 'app %{http_code}\n' http://127.0.0.1:8015/ && curl -s http://127.0.0.1:8015/api/campaigns | head -c 100; echo; docker ps --format '{{.Names}}' | grep -c work-item-15; git rev-parse --short origin/main main; git status --short
````

<details><summary>Result (10 lines)</summary>

````text
Volume work-item-15-planning-02a0b2_dbdata Removed 
 Network work-item-15-planning-02a0b2_default Removed 
 Container work-item-15-planning-02a0b2-web-1 Starting 
 Container work-item-15-planning-02a0b2-worker-1 Started 
 Container work-item-15-planning-02a0b2-web-1 Started 
app 200
[]

5
onulmaz: Tek bir revizyon gerekiyordu
````

</details>

**Bash**: Compare main with its remote and confirm the working tree is clean

````bash
echo "origin/main $(git rev-parse --short origin/main)  main $(git rev-parse --short main)  HEAD $(git rev-parse --short HEAD)"; git status --short; echo '--- ahead of origin'; git log --oneline origin/main..main | wc -l
````

<details><summary>Result (3 lines)</summary>

````text
origin/main 6020e4d  main 6020e4d  HEAD d997ed0
--- ahead of origin
       0
````

</details>

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/compare-frames-by-measurement.md`

<details><summary>Change</summary>

Replaced:

````text
The pane's screenshots lag behind CSS animations and transitions by a second or more, and timers are throttled now and then.
````

With:

````text
**Front the tab before timing anything** (item 15, 2026-12-02): `navigate` and `javascript_tool` leave the tab in the background, where `requestAnimationFrame` never fires, so a rAF-paced reveal showed nothing and looked broken. `tabs_select` or a real `computer` click fronts it. In the same way `el.focus()` from a script moved `activeElement` but ran no `@focus` handler; a real click did. And a `Response` built in the console ignores the page's `AbortSignal`, so a Stop button cannot end a hand-fed stream.

The pane's screenshots lag behind CSS animations and transitions by a second or more, and timers are throttled now and then.
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`
